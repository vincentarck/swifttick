package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// TicketStatus represents the state of a ticket
type TicketStatus string

const (
	TicketStatusAvailable TicketStatus = "available"
	TicketStatusReserved  TicketStatus = "reserved"
	TicketStatusSold      TicketStatus = "sold"
)

// Ticket represents a bookable seat for an event
// DDIA Ch. 7: The Version field enables Optimistic Concurrency Control
type Ticket struct {
	ID         uuid.UUID       `json:"id"`
	EventID    uuid.UUID       `json:"event_id"`
	SeatNumber string          `json:"seat_number"`
	Price      decimal.Decimal `json:"price"`
	Status     TicketStatus    `json:"status"`
	UserID     *uuid.UUID      `json:"user_id,omitempty"`
	Version    int             `json:"version"` // Critical for Optimistic Locking
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

// CanBeReserved checks if the ticket is available for booking
func (t *Ticket) CanBeReserved() bool {
	return t.Status == TicketStatusAvailable
}
