package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// BookingStatus represents the state of a booking
type BookingStatus string

const (
	BookingStatusPending   BookingStatus = "pending"
	BookingStatusConfirmed BookingStatus = "confirmed"
	BookingStatusFailed    BookingStatus = "failed"
)

// Booking represents a ticket purchase transaction
// DDIA Ch. 11: IdempotencyKey enables Exactly-Once Semantics
type Booking struct {
	ID             uuid.UUID       `json:"id"`
	IdempotencyKey string          `json:"idempotency_key"` // Critical for Exactly-Once
	UserID         uuid.UUID       `json:"user_id"`
	TicketID       uuid.UUID       `json:"ticket_id"`
	TotalAmount    decimal.Decimal `json:"total_amount"`
	Status         BookingStatus   `json:"status"`
	ResponseBody   json.RawMessage `json:"response_body,omitempty"` // Cached response
	CreatedAt      time.Time       `json:"created_at"`
}

// BookingRequest represents the incoming booking API request
type BookingRequest struct {
	UserID   uuid.UUID `json:"user_id"`
	TicketID uuid.UUID `json:"ticket_id"`
}

// BookingResponse represents the API response for a booking
type BookingResponse struct {
	BookingID   uuid.UUID       `json:"booking_id"`
	TicketID    uuid.UUID       `json:"ticket_id"`
	SeatNumber  string          `json:"seat_number"`
	TotalAmount decimal.Decimal `json:"total_amount"`
	Status      BookingStatus   `json:"status"`
	Message     string          `json:"message"`
}
