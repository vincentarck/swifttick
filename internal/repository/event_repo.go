package repository

import (
	"context"
	"database/sql"

	"github.com/google/uuid"

	"github.com/vince/swifttick/internal/domain"
)

// EventRepository handles event database operations
type EventRepository struct {
	db *sql.DB
}

// NewEventRepository creates a new event repository
func NewEventRepository(db *sql.DB) *EventRepository {
	return &EventRepository{db: db}
}

// List returns all events
func (r *EventRepository) List(ctx context.Context) ([]domain.Event, error) {
	query := `
		SELECT id, name, venue, event_date, total_tickets, created_at
		FROM events
		ORDER BY event_date ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		var e domain.Event
		if err := rows.Scan(&e.ID, &e.Name, &e.Venue, &e.EventDate, &e.TotalTickets, &e.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}

	return events, rows.Err()
}

// GetByID returns an event by its ID
func (r *EventRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	query := `
		SELECT id, name, venue, event_date, total_tickets, created_at
		FROM events
		WHERE id = $1
	`

	var e domain.Event
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&e.ID, &e.Name, &e.Venue, &e.EventDate, &e.TotalTickets, &e.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &e, nil
}
