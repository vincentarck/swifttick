package saga_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/vince/swifttick/internal/repository"
	"github.com/vince/swifttick/internal/saga"
)

// MockSagaRepository mocks the interaction with saga_transactions table.
// This is the only mock defined here, others are in booking_saga_test.go
type MockSagaRepository struct {
	mock.Mock
}

func (m *MockSagaRepository) Save(ctx context.Context, tx *sql.Tx, s *repository.SagaTransaction) error {
	args := m.Called(ctx, tx, s)
	return args.Error(0)
}

func (m *MockSagaRepository) GetByID(ctx context.Context, sagaID uuid.UUID) (*repository.SagaTransaction, error) {
	args := m.Called(ctx, sagaID)
	// Return the object if found, or nil if not found
	if obj := args.Get(0); obj != nil {
		return obj.(*repository.SagaTransaction), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockSagaRepository) FindExpiredReservations(ctx context.Context, ttl time.Duration) ([]repository.SagaTransaction, error) {
	args := m.Called(ctx, ttl)
	if obj := args.Get(0); obj != nil {
		return obj.([]repository.SagaTransaction), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockSagaRepository) CompensateExpired(ctx context.Context, sagaID uuid.UUID) error {
	args := m.Called(ctx, sagaID)
	return args.Error(0)
}

// --- IDEMPOTENCY TEST ---

func TestBookingSaga_Execute_IdempotentReplay(t *testing.T) {
	// Scenario: User sends request with SagaID.
	// SagaRepository says: "Wait, this ID already has status 'PAID'".
	// Expectation: Saga should return NIL (Success) immediately without calling Reserve or Payment again.

	// 1. Arrange
	db, _, _ := sqlmock.New()
	defer db.Close()

	sagaRepo := new(MockSagaRepository)
	ticketRepo := new(MockRepository)  // Reusing from booking_saga_test.go
	payment := new(MockPaymentGateway) // Reusing from booking_saga_test.go

	s := saga.NewBookingSaga(db, ticketRepo, payment, sagaRepo)

	ctx := context.Background()
	sagaID := uuid.New()
	tID := uuid.New()
	uID := uuid.New()
	version := 1

	// Mock: GetByID returns an existing COMPLETED transaction
	existingState := &repository.SagaTransaction{
		SagaID: sagaID,
		Status: repository.SagaStatusPaid,
	}
	sagaRepo.On("GetByID", ctx, sagaID).Return(existingState, nil)

	// TicketRepo & Payment SHOULD NOT BE CALLED
	// (Logic should short-circuit)

	// 2. Act
	err := s.Execute(ctx, sagaID, tID, uID, version)

	// 3. Assert
	assert.NoError(t, err)
	sagaRepo.AssertExpectations(t)
	// mock.Anything is not used here, we verify strict interaction
	ticketRepo.AssertNotCalled(t, "ReserveOptimisticTx")
	payment.AssertNotCalled(t, "Process")
}
