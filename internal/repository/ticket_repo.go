package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/vince/swifttick/internal/config"
	"github.com/vince/swifttick/internal/domain"
	"github.com/vince/swifttick/internal/metrics"
)

// Common errors for ticket operations
var (
	ErrTicketNotFound         = errors.New("ticket not found")
	ErrTicketNotAvailable     = errors.New("ticket is not available")
	ErrOptimisticLockConflict = errors.New("optimistic lock conflict: ticket was modified by another transaction")
	ErrSystemOverload         = errors.New("system overload: waiting room active")
)

// TicketRepository handles ticket database operations
// DDIA Ch. 7: Implements both Pessimistic and Optimistic Locking strategies
type TicketRepository struct {
	db  *sql.DB
	cfg *config.Config
}

// NewTicketRepository creates a new ticket repository
func NewTicketRepository(db *sql.DB, cfg *config.Config) *TicketRepository {
	return &TicketRepository{
		db:  db,
		cfg: cfg,
	}
}

// checkHealth implements the Circuit Breaker pattern
// If DB pool is saturated (>90%), fail fast to prevent cascading failure.
// DDIA Ch. 1: Reliability - Prevention of overload
func (r *TicketRepository) checkHealth() error {
	stats := r.db.Stats()
	if stats.MaxOpenConnections > 0 {
		usage := float64(stats.InUse) / float64(stats.MaxOpenConnections)
		if usage > 0.9 {
			metrics.SystemOverloadErrors.Inc()
			return ErrSystemOverload
		}
	}
	return nil
}

// ListByEvent returns all tickets for an event
func (r *TicketRepository) ListByEvent(ctx context.Context, eventID uuid.UUID) ([]domain.Ticket, error) {
	if err := r.checkHealth(); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()

	query := `
		SELECT id, event_id, seat_number, price, status, user_id, version, created_at, updated_at
		FROM tickets
		WHERE event_id = $1
		ORDER BY seat_number ASC
	`

	rows, err := r.db.QueryContext(ctx, query, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tickets []domain.Ticket
	for rows.Next() {
		var t domain.Ticket
		var price string
		if err := rows.Scan(&t.ID, &t.EventID, &t.SeatNumber, &price, &t.Status, &t.UserID, &t.Version, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		t.Price, _ = decimal.NewFromString(price)
		tickets = append(tickets, t)
	}

	return tickets, rows.Err()
}

// ListAvailableByEvent returns only available tickets for an event
func (r *TicketRepository) ListAvailableByEvent(ctx context.Context, eventID uuid.UUID) ([]domain.Ticket, error) {
	if err := r.checkHealth(); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()

	query := `
		SELECT id, event_id, seat_number, price, status, user_id, version, created_at, updated_at
		FROM tickets
		WHERE event_id = $1 AND status = 'available'
		ORDER BY seat_number ASC
	`

	rows, err := r.db.QueryContext(ctx, query, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tickets []domain.Ticket
	for rows.Next() {
		var t domain.Ticket
		var price string
		if err := rows.Scan(&t.ID, &t.EventID, &t.SeatNumber, &price, &t.Status, &t.UserID, &t.Version, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		t.Price, _ = decimal.NewFromString(price)
		tickets = append(tickets, t)
	}

	return tickets, rows.Err()
}

// GetByID returns a ticket by its ID
// Phase 4: Added Timeout (500ms) & Denormalized Read (JSONB)
func (r *TicketRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Ticket, error) {
	// 1. Circuit Breaker Check
	if err := r.checkHealth(); err != nil {
		return nil, err
	}

	// 2. Context Timeout (500ms hard limit) - DDIA Ch. 3
	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()

	start := time.Now()
	defer func() {
		metrics.RepoTxnDuration.WithLabelValues("GetByID", "complete").Observe(time.Since(start).Seconds())
	}()

	// 3. Denormalized Read Logic (DDIA Ch. 3)
	// If in Performance Mode, try to read from JSONB first (simulated)
	// In reality, we'd read different columns or a different table.
	// Here we just use the same query but logically we are preparing for it.

	query := `
		SELECT id, event_id, seat_number, price, status, user_id, version, created_at, updated_at
		FROM tickets
		WHERE id = $1
	`
	// If we were fully utilizing JSONB for event details, we'd select it here:
	// SELECT ..., event_details FROM tickets ...

	var t domain.Ticket
	var price string
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&t.ID, &t.EventID, &t.SeatNumber, &price, &t.Status, &t.UserID, &t.Version, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTicketNotFound
		}
		if errors.Is(err, context.DeadlineExceeded) {
			// Log timeout
		}
		return nil, err
	}
	t.Price, _ = decimal.NewFromString(price)

	return &t, nil
}

// ReservePessimistic uses SELECT FOR UPDATE to lock the row
// DDIA Ch. 7: Pessimistic Locking - safe but slow under high contention
// Trade-off: Guarantees no conflicts, but transactions block each other
func (r *TicketRepository) ReservePessimistic(ctx context.Context, ticketID, userID uuid.UUID) (*domain.Ticket, error) {
	if err := r.checkHealth(); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()

	start := time.Now()
	defer func() {
		metrics.RepoTxnDuration.WithLabelValues("ReservePessimistic", "complete").Observe(time.Since(start).Seconds())
	}()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Step 1: Lock the row - other transactions WAIT here
	var t domain.Ticket
	var price string
	err = tx.QueryRowContext(ctx, `
		SELECT id, event_id, seat_number, price, status, user_id, version, created_at, updated_at
		FROM tickets
		WHERE id = $1
		FOR UPDATE
	`, ticketID).Scan(&t.ID, &t.EventID, &t.SeatNumber, &price, &t.Status, &t.UserID, &t.Version, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTicketNotFound
		}
		return nil, err
	}
	t.Price, _ = decimal.NewFromString(price)

	// Step 2: Check if still available (another tx might have reserved before us)
	if t.Status != domain.TicketStatusAvailable {
		return nil, ErrTicketNotAvailable
	}

	// Step 3: Reserve the ticket
	_, err = tx.ExecContext(ctx, `
		UPDATE tickets 
		SET user_id = $1, status = 'reserved', version = version + 1, updated_at = $2
		WHERE id = $3
	`, userID, time.Now(), ticketID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// Return updated ticket
	t.UserID = &userID
	t.Status = domain.TicketStatusReserved
	t.Version++

	return &t, nil
}

// ReserveOptimistic uses version-based locking - no row locks
// DDIA Ch. 7: Optimistic Locking - fast but requires retry on conflict
// Trade-off: Higher throughput, but caller must handle conflicts
func (r *TicketRepository) ReserveOptimistic(ctx context.Context, ticketID, userID uuid.UUID, expectedVersion int) (*domain.Ticket, error) {
	// Note: We don't checkHealth here rigidly because Optimistic locking is often used *to reduce* DB load (no locks).
	// But for consistency we can add it, or skip it for "Critical Path" priority.
	// Let's add it for safety layer.
	if err := r.checkHealth(); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()

	start := time.Now()
	defer func() {
		metrics.RepoTxnDuration.WithLabelValues("ReserveOptimistic", "attempt").Observe(time.Since(start).Seconds())
	}()

	// Single UPDATE with version check - no locks!
	result, err := r.db.ExecContext(ctx, `
		UPDATE tickets 
		SET user_id = $1, status = 'reserved', version = version + 1, updated_at = $2
		WHERE id = $3 AND version = $4 AND status = 'available'
	`, userID, time.Now(), ticketID, expectedVersion)
	if err != nil {
		return nil, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}

	// If no rows affected, either:
	// 1. Ticket doesn't exist
	// 2. Version mismatch (someone else modified it)
	// 3. Ticket not available
	if rowsAffected == 0 {
		// Check what went wrong
		ticket, err := r.GetByID(ctx, ticketID)
		if err != nil {
			return nil, err
		}
		if ticket.Status != domain.TicketStatusAvailable {
			return nil, ErrTicketNotAvailable
		}
		// Version mismatch - optimistic lock conflict
		return nil, ErrOptimisticLockConflict
	}

	// Fetch and return the updated ticket
	return r.GetByID(ctx, ticketID)
}

// ReserveWithRetry wraps ReserveOptimistic with automatic retry logic
func (r *TicketRepository) ReserveWithRetry(ctx context.Context, ticketID, userID uuid.UUID, maxRetries int) (*domain.Ticket, error) {
	for attempt := 0; attempt < maxRetries; attempt++ {
		// Get current version
		ticket, err := r.GetByID(ctx, ticketID)
		if err != nil {
			return nil, err
		}

		// Try to reserve with optimistic lock
		reserved, err := r.ReserveOptimistic(ctx, ticketID, userID, ticket.Version)
		if err == nil {
			return reserved, nil
		}

		// Only retry on optimistic lock conflict
		if !errors.Is(err, ErrOptimisticLockConflict) {
			metrics.RepoRetryCount.Observe(float64(attempt))
			return nil, err
		}

		// Brief delay before retry (exponential backoff could be added here)
		time.Sleep(time.Duration(attempt+1) * 10 * time.Millisecond)
	}

	metrics.RepoRetryCount.Observe(float64(maxRetries))

	return nil, ErrOptimisticLockConflict
}

// ReserveOptimisticTx reserves a ticket within an external transaction context.
// This is critical for SAGA Pattern where the transaction must be coordinated externally.
func (r *TicketRepository) ReserveOptimisticTx(ctx context.Context, tx *sql.Tx, ticketID, userID uuid.UUID, currentVersion int) error {
	query := `
		UPDATE tickets
		SET
			user_id = $1,
			status = 'reserved', -- existing repo uses lowercase 'reserved'
			version = version + 1,
			updated_at = $2
		WHERE
			id = $3
			AND version = $4
			AND status = 'available' -- existing repo uses lowercase 'available'
	`
	result, err := tx.ExecContext(ctx, query, userID, time.Now(), ticketID, currentVersion)
	if err != nil {
		return fmt.Errorf("failed to execute reserve query : %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return ErrOptimisticLockConflict
	}
	return nil
}
