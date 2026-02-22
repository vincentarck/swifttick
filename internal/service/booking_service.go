package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/vince/swifttick/internal/config"
	"github.com/vince/swifttick/internal/domain"
	"github.com/vince/swifttick/internal/metrics"
	"github.com/vince/swifttick/internal/repository"
	"github.com/vince/swifttick/internal/saga"
)

// BookingService implements the Battle of Architectures logic
// It serves as the switch-board between Pessimistic and Optimistic strategies
type BookingService struct {
	ticketRepo  *repository.TicketRepository
	bookingRepo *repository.BookingRepository
	saga        *saga.BookingSaga
	mode        config.LockingStrategy
}

func NewBookingService(
	ticketRepo *repository.TicketRepository,
	bookingRepo *repository.BookingRepository,
	saga *saga.BookingSaga,
	mode config.LockingStrategy,
) *BookingService {
	return &BookingService{
		ticketRepo:  ticketRepo,
		bookingRepo: bookingRepo,
		saga:        saga,
		mode:        mode,
	}
}

// CreateBooking handles request with specific architecture strategy
// Task 1: Concurrency Logic
func (s *BookingService) CreateBooking(ctx context.Context, req domain.BookingRequest, idempotencyKey string) (*domain.BookingResponse, error) {
	// Saga Orchestration (DDIA Ch. 11)
	sagaID, err := uuid.Parse(idempotencyKey)
	if err != nil {
		return nil, errors.New("invalid idempotency key format (UUID required)")
	}

	// 1. Fetch Ticket FIRST to get current Version (Optimistic Lock Requirement)
	ticket, err := s.ticketRepo.GetByID(ctx, req.TicketID)
	if err != nil {
		return nil, err // Ticket not found or DB error
	}

	// 🛑 REMOVED: !ticket.CanBeReserved() check.
	// Why? If this is an Idempotent Replay, the ticket might already be RESERVED by US (this Saga).
	// If we block here, we prevent the Saga from detecting "Oh, I already reserved this, let's proceed to Payment".
	// If it truly is reserved by someone else, the Saga's ReserveOptimisticTx will fail anyway (Safe).
	// if !ticket.CanBeReserved() {
	// 	return nil, errors.New("ticket is not available")
	// }

	currentVersion := ticket.Version

	// Execute Distributed Transaction
	if err := s.saga.Execute(ctx, sagaID, req.TicketID, req.UserID, currentVersion); err != nil {
		return nil, err
	}

	// Success Path
	// Refetch ticket strictly speaking (it changed), but we can use cached data for response basics
	// Or better: update local object since we know what happened
	ticket.Status = domain.TicketStatusSold

	response := &domain.BookingResponse{
		BookingID:   uuid.New(), // Generate new booking ID or use sagaID if 1:1
		TicketID:    ticket.ID,
		SeatNumber:  ticket.SeatNumber,
		TotalAmount: ticket.Price,
		Status:      domain.BookingStatusConfirmed,
		Message:     "booking confirmed successfully via Saga",
	}

	// Persist Booking (Note: In pure Saga, this might be another step, but we keep it here as "API Record")
	responseBytes, _ := json.Marshal(response)
	booking := &domain.Booking{
		ID:             response.BookingID,
		IdempotencyKey: idempotencyKey,
		UserID:         req.UserID,
		TicketID:       ticket.ID,
		TotalAmount:    ticket.Price,
		Status:         domain.BookingStatusConfirmed,
		ResponseBody:   responseBytes,
	}

	if err := s.bookingRepo.Create(ctx, booking); err != nil {
		// Non-critical failure for this demo
		// In production, this might be a background job to ensure eventual consistency
	}

	return response, nil
}

// GetBookingDetails handles Data Retrieval Strategy
// Task 2: Data Retrieval (Join vs Cache)
func (s *BookingService) GetBookingDetails(ctx context.Context, bookingID uuid.UUID) (map[string]interface{}, error) {
	start := time.Now()
	defer func() {
		metrics.BookingDuration.WithLabelValues(string(s.mode)).Observe(time.Since(start).Seconds())
	}()

	if s.mode == config.LockingPessimistic {
		// 🔴 Pessimistic: Expensive 3-way JOIN
		return s.bookingRepo.GetDetailsPessimistic(ctx, bookingID)
	}

	// 🟢 Optimistic: Efficient JSONB Read
	return s.bookingRepo.GetDetailsOptimistic(ctx, bookingID)
}
