package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/vince/swifttick/internal/domain"
)

// Common errors for booking operations
var (
	ErrBookingNotFound      = errors.New("booking not found")
	ErrIdempotencyKeyExists = errors.New("idempotency key already exists")
)

// BookingRepository handles booking database operations
// DDIA Ch. 11: Implements Idempotency for Exactly-Once Semantics
type BookingRepository struct {
	db *sql.DB
}

// NewBookingRepository creates a new booking repository
func NewBookingRepository(db *sql.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

// GetByIdempotencyKey retrieves a booking by its idempotency key
// If found, the cached response can be returned to avoid reprocessing
func (r *BookingRepository) GetByIdempotencyKey(ctx context.Context, key string) (*domain.Booking, error) {
	query := `
		SELECT id, idempotency_key, user_id, ticket_id, total_amount, status, response_body, created_at
		FROM bookings
		WHERE idempotency_key = $1
	`

	var b domain.Booking
	var amount string
	var responseBody sql.NullString
	err := r.db.QueryRowContext(ctx, query, key).Scan(
		&b.ID, &b.IdempotencyKey, &b.UserID, &b.TicketID, &amount, &b.Status, &responseBody, &b.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrBookingNotFound
		}
		return nil, err
	}
	b.TotalAmount, _ = decimal.NewFromString(amount)
	if responseBody.Valid {
		b.ResponseBody = json.RawMessage(responseBody.String)
	}

	return &b, nil
}

// Create inserts a new booking with idempotency key
func (r *BookingRepository) Create(ctx context.Context, booking *domain.Booking) error {
	query := `
		INSERT INTO bookings (id, idempotency_key, user_id, ticket_id, total_amount, status, response_body)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	booking.ID = uuid.New()
	_, err := r.db.ExecContext(ctx, query,
		booking.ID,
		booking.IdempotencyKey,
		booking.UserID,
		booking.TicketID,
		booking.TotalAmount.String(),
		booking.Status,
		booking.ResponseBody,
	)

	return err
}

// UpdateStatus updates the booking status and caches the response
func (r *BookingRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.BookingStatus, response json.RawMessage) error {
	query := `
		UPDATE bookings
		SET status = $1, response_body = $2
		WHERE id = $3
	`

	_, err := r.db.ExecContext(ctx, query, status, response, id)
	return err
}

// GetByID retrieves a booking by its ID
func (r *BookingRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	query := `
		SELECT id, idempotency_key, user_id, ticket_id, total_amount, status, response_body, created_at
		FROM bookings
		WHERE id = $1
	`

	var b domain.Booking
	var amount string
	var responseBody sql.NullString
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&b.ID, &b.IdempotencyKey, &b.UserID, &b.TicketID, &amount, &b.Status, &responseBody, &b.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrBookingNotFound
		}
		return nil, err
	}
	b.TotalAmount, _ = decimal.NewFromString(amount)
	if responseBody.Valid {
		b.ResponseBody = json.RawMessage(responseBody.String)
	}

	return &b, nil
}

// GetDetailsPessimistic performs a 3-way JOIN (Inefficient)
// Task 2: Data Retrieval - Pessimistic Mode
func (r *BookingRepository) GetDetailsPessimistic(ctx context.Context, bookingID uuid.UUID) (map[string]interface{}, error) {
	query := `
		SELECT 
			b.id, b.status, b.total_amount,
			t.seat_number, t.price,
			e.name as event_name, e.venue, e.event_date
		FROM bookings b
		JOIN tickets t ON b.ticket_id = t.id
		JOIN events e ON t.event_id = e.id
		WHERE b.id = $1
	`

	row := r.db.QueryRowContext(ctx, query, bookingID)

	var (
		id, status, seat, eventName, venue string
		total, price                       decimal.Decimal
		date                               time.Time
	)

	if err := row.Scan(&id, &status, &total, &seat, &price, &eventName, &venue, &date); err != nil {
		return nil, err
	}

	details := make(map[string]interface{})
	details["id"] = id
	details["status"] = status
	details["amount"] = total
	details["seat"] = seat
	details["event"] = eventName
	details["venue"] = venue
	details["date"] = date

	return details, nil
}

// GetDetailsOptimistic uses JSONB Cache (Efficient)
// Task 2: Data Retrieval - Optimistic Mode
func (r *BookingRepository) GetDetailsOptimistic(ctx context.Context, bookingID uuid.UUID) (map[string]interface{}, error) {
	query := `SELECT response_body FROM bookings WHERE id = $1`
	var body []byte
	if err := r.db.QueryRowContext(ctx, query, bookingID).Scan(&body); err != nil {
		return nil, err
	}

	var details map[string]interface{}
	if err := json.Unmarshal(body, &details); err != nil {
		return nil, err
	}
	return details, nil
}
