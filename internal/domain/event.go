package domain

import (
	"time"

	"github.com/google/uuid"
)

// Event represents a concert, match, or any ticketed event
type Event struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Venue        string    `json:"venue"`
	EventDate    time.Time `json:"event_date"`
	TotalTickets int       `json:"total_tickets"`
	CreatedAt    time.Time `json:"created_at"`
}
