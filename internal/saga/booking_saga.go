package saga

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/vince/swifttick/internal/repository"
)

// BookingSaga orchestrates the distributed transaction for booking a ticket.
// It follows the SEC (Saga Execution Coordinator) pattern.
type BookingSaga struct {
	DB             *sql.DB
	Repo           TicketRepository // Using interface for easy mocking
	Payment        Payment          // Using interface for easy mocking
	SagaRepository repository.SagaRepository
}

// Payment defines the interface for payment processing.
type Payment interface {
	Process(ctx context.Context, userID uuid.UUID) error
}

// NewBookingSaga creates a new Saga coordinator.
func NewBookingSaga(db *sql.DB, repo TicketRepository, payment Payment, sagaRepository repository.SagaRepository) *BookingSaga {
	return &BookingSaga{
		DB:             db,
		Repo:           repo,
		Payment:        payment,
		SagaRepository: sagaRepository,
	}
}

// TicketRepository definitions to avoid circular imports if needed.
type TicketRepository interface {
	ReserveOptimisticTx(ctx context.Context, tx *sql.Tx, ticketID, userID uuid.UUID, currentVersion int) error
}

// Execute runs the booking saga steps.
func (s *BookingSaga) Execute(ctx context.Context, sagaID uuid.UUID, ticketID, userID uuid.UUID, currentVersion int) error {
	// 1. Idempotency Check (The Memory)
	saga, err := s.SagaRepository.GetByID(ctx, sagaID)
	if err != nil {
		return fmt.Errorf("failed to fetch saga state: %w", err)
	}

	// If already PAID, we are done. Return success (Idempotent).
	if saga != nil && (saga.Status == repository.SagaStatusPaid) {
		return nil
	}

	// 2. Initialize Saga if new
	if saga == nil {
		saga = &repository.SagaTransaction{
			SagaID:   sagaID,
			TicketID: ticketID,
			UserID:   userID,
			Status:   repository.SagaStatusStarted,
		}
		// Use a quick transaction to save initial state
		// Note from Chaos Architect: "This could fail if DB is down, but that's okay, we haven't reserved purely yet."
		tx, err := s.DB.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("failed to begin tx for saga init: %w", err)
		}
		if err := s.SagaRepository.Save(ctx, tx, saga); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to save saga init: %w", err)
		}
		tx.Commit()
	}

	// 3. Step 1: Reserve Ticket (Optimistic Lock)
	// Only run if not yet reserved
	if saga.Status == repository.SagaStatusStarted {
		tx, err := s.DB.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("failed to begin tx for reservation: %w", err)
		}
		// Defer rollback just in case of panic/error, but strict commit logic applies
		defer tx.Rollback()

		if err := s.Repo.ReserveOptimisticTx(ctx, tx, ticketID, userID, currentVersion); err != nil {
			// If reservation fails, we don't necessarily update Saga status to FAILED yet,
			// because the user might just be conflicting with another user (retryable).
			// But for now, we just return error.
			return fmt.Errorf("reservation failed: %w", err)
		}

		// Update Saga State to RESERVED within the SAME transaction
		saga.Status = repository.SagaStatusReserved
		if err := s.SagaRepository.Save(ctx, tx, saga); err != nil {
			return fmt.Errorf("failed to update saga status to RESERVED: %w", err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit reservation: %w", err)
		}
	}

	// 4. Step 2: Payment (External Call)
	// No DB transaction here to prevent blocking.
	// If Saga is RESERVED (from previous step or replay), we do Payment.
	if saga.Status == repository.SagaStatusReserved {
		if err := s.processPayment(ctx, userID); err != nil {
			// COMPENSATION LOGIC
			// 1. Revert Ticket
			if compErr := s.compensateReservation(ctx, ticketID); compErr != nil {
				return fmt.Errorf("payment failed (%v) AND compensation failed: %w", err, compErr)
			}

			// 2. Update Saga to COMPENSATED
			failSaga := &repository.SagaTransaction{
				SagaID: sagaID,
				Status: repository.SagaStatusCompensated,
			}
			txComp, _ := s.DB.BeginTx(ctx, nil)
			s.SagaRepository.Save(ctx, txComp, failSaga)
			txComp.Commit()

			return fmt.Errorf("payment failed, ticket released: %w", err)
		}

		// 5. Step 3: Finalize (Success)
		if err := s.finalizeBooking(ctx, ticketID); err != nil {
			return fmt.Errorf("payment success but failed to finalize: %w", err)
		}

		// Update Saga to PAID
		successSaga := &repository.SagaTransaction{
			SagaID: sagaID,
			Status: repository.SagaStatusPaid,
		}
		txFin, _ := s.DB.BeginTx(ctx, nil)
		s.SagaRepository.Save(ctx, txFin, successSaga)
		txFin.Commit()
	}

	return nil
}

func (s *BookingSaga) compensateReservation(ctx context.Context, ticketId uuid.UUID) error {
	query := `UPDATE tickets SET status = 'available', user_id = NULL WHERE id = $1`
	_, err := s.DB.ExecContext(ctx, query, ticketId)
	return err
}

func (s *BookingSaga) finalizeBooking(ctx context.Context, ticketId uuid.UUID) error {
	query := `UPDATE tickets SET status = 'sold' WHERE id = $1`
	_, err := s.DB.ExecContext(ctx, query, ticketId)
	return err
}

func (s *BookingSaga) processPayment(ctx context.Context, userID uuid.UUID) error {
	// Delegate to Payment Interface
	if err := s.Payment.Process(ctx, userID); err != nil {
		return fmt.Errorf("payment gateway error: %w", err)
	}
	return nil
}
