package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

// ReservationTTL is the default time-to-live for a RESERVED ticket.
// After this duration, the Janitor considers it a zombie.
const ReservationTTL = 5 * time.Minute

// SagaStatus constants for type safety
type SagaStatus string

const (
	SagaStatusStarted     SagaStatus = "STARTED"
	SagaStatusReserved    SagaStatus = "RESERVED"
	SagaStatusPaid        SagaStatus = "PAID"
	SagaStatusCompensated SagaStatus = "COMPENSATED"
	SagaStatusFailed      SagaStatus = "FAILED"
)

// SagaTransaction represents the state of a distributed transaction.
// It maps to the `saga_transactions` table.
type SagaTransaction struct {
	SagaID     uuid.UUID // Idempotency Key
	TicketID   uuid.UUID
	UserID     uuid.UUID
	Status     SagaStatus
	StepResult []byte // JSON B payload for step details
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// SagaRepository defines the interface for persisting Saga state.
// This is the "Memory" of our system.
type SagaRepository interface {
	// Save saves or updates the Saga state.
	// It uses UPSERT logic (Insert if new, Update if exists) based on SagaID.
	Save(ctx context.Context, tx *sql.Tx, saga *SagaTransaction) error

	// GetByID retrieves the current state of a Saga.
	// Used to check if a request is a replay (Idempotency Check).
	GetByID(ctx context.Context, sagaID uuid.UUID) (*SagaTransaction, error)

	// FindExpiredReservations finds all sagas stuck in RESERVED status
	// longer than the given TTL. Uses SELECT ... FOR UPDATE SKIP LOCKED
	// to prevent race conditions with active payment processing.
	// DDIA Ch. 7: "Preventing Lost Updates" via row-level locking.
	FindExpiredReservations(ctx context.Context, ttl time.Duration) ([]SagaTransaction, error)

	// CompensateExpired atomically releases a zombie ticket and updates
	// the saga status to COMPENSATED. Must run inside a transaction.
	// SRE Principle: "Automate recovery, don't rely on humans."
	CompensateExpired(ctx context.Context, sagaID uuid.UUID) error
}

// PostgresSagaRepository implements SagaRepository.
type PostgresSagaRepository struct {
	DB *sql.DB
}

func NewPostgresSagaRepository(db *sql.DB) *PostgresSagaRepository {
	return &PostgresSagaRepository{DB: db}
}

// Save implements the UPSERT logic for Saga state.
func (r *PostgresSagaRepository) Save(ctx context.Context, tx *sql.Tx, saga *SagaTransaction) error {
	// Gopher Sensei: "Use parameters properly to prevent SQL Injection."
	// Chaos Architect: "What if the DB is down? Ensure context propagation!"

	// Fix for "invalid input syntax for type json":
	// Postgres JSONB requires valid JSON. Empty slice/nil is not valid JSON.
	// Default to empty object "{}" if nil.
	stepResult := saga.StepResult
	if len(stepResult) == 0 {
		stepResult = []byte("{}")
	}

	query := `INSERT INTO saga_transactions (saga_id, ticket_id, user_id,
		status, step_result, updated_at)
		VALUES($1,$2,$3,$4,$5,NOW())
		ON CONFLICT (saga_id) DO UPDATE SET
		status = EXCLUDED.status,
		step_result = EXCLUDED.step_result,
		updated_at = NOW()`

	_, err := tx.ExecContext(
		ctx, query,
		saga.SagaID,
		saga.TicketID,
		saga.UserID,
		saga.Status,
		stepResult,
	)
	if err != nil {
		return err
	}
	return nil
}

// GetByID retrieves the Saga state.
// GetByID retrieves the Saga state.
func (r *PostgresSagaRepository) GetByID(ctx context.Context, sagaID uuid.UUID) (*SagaTransaction, error) {
	// TODO: Implement SELECT query.
	// Query hint: SELECT saga_id, ticket_id, user_id, status FROM saga_transactions WHERE saga_id = $1
	query := `SELECT saga_id, ticket_id, user_id, status, step_result, created_at, updated_at
		FROM saga_transactions WHERE saga_id = $1`

	// pass only object
	var s SagaTransaction

	// scan also write in object
	err := r.DB.QueryRowContext(ctx, query, sagaID).Scan(
		&s.SagaID,
		&s.TicketID,
		&s.UserID,
		&s.Status,
		&s.StepResult,
		&s.CreatedAt,
		&s.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	// return pass by reference, usin *s to get actual obj and change this
	return &s, nil
}

// FindExpiredReservations finds zombie reservations.
// TODO: Implement the query logic.
// Hints:
//   - SELECT * FROM saga_transactions WHERE status = 'RESERVED' AND updated_at < NOW() - $1
//   - Use FOR UPDATE SKIP LOCKED to avoid conflicts with active payments
//   - $1 is the TTL interval (e.g., '5 minutes')
//   - Return all matching SagaTransaction rows
func (r *PostgresSagaRepository) FindExpiredReservations(ctx context.Context, ttl time.Duration) ([]SagaTransaction, error) {
	// Fix: Postgres interval syntax requires valid string or integer multiplication
	// Safest way: Pass integer seconds
	query := `
		SELECT saga_id, ticket_id, user_id, status, step_result, created_at, updated_at
		FROM saga_transactions
		WHERE status = $1
			AND updated_at < NOW() - make_interval(secs => $2)
		FOR UPDATE SKIP LOCKED
	`

	rows, err := r.DB.QueryContext(ctx, query, SagaStatusReserved, ttl.Seconds())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var zombies []SagaTransaction
	for rows.Next() {
		var s SagaTransaction
		err := rows.Scan(
			&s.SagaID,
			&s.TicketID,
			&s.UserID,
			&s.Status,
			&s.StepResult,
			&s.CreatedAt,
			&s.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		zombies = append(zombies, s)
	}

	return zombies, nil
}

// CompensateExpired atomically releases a zombie ticket.
// TODO: Implement the compensation logic.
// Hints:
//   - Begin a transaction
//   - UPDATE tickets SET status = 'available', user_id = NULL, version = version + 1
//     WHERE id = (SELECT ticket_id FROM saga_transactions WHERE saga_id = $1)
//   - UPDATE saga_transactions SET status = 'COMPENSATED', updated_at = NOW()
//     WHERE saga_id = $1
//   - Commit the transaction
//   - If any step fails, rollback
func (r *PostgresSagaRepository) CompensateExpired(ctx context.Context, sagaID uuid.UUID) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		UPDATE tickets 
		SET status = 'AVAILABLE', user_id = NULL, version = version + 1
		WHERE id = (SELECT ticket_id FROM saga_transactions WHERE saga_id = $1)
	`
	if _, err := tx.ExecContext(ctx, query, sagaID); err != nil {
		return err
	}

	updateSaga := `
		UPDATE saga_transactions
		SET status = $1, updated_at = NOW()
		WHERE saga_id = $2
	`

	if _, err := tx.ExecContext(ctx, updateSaga, SagaStatusCompensated, sagaID); err != nil {
		return err
	}

	return tx.Commit()
}
