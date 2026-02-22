package saga_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/vince/swifttick/internal/repository"
	"github.com/vince/swifttick/internal/saga"
)

// MockRepository mocks the TicketRepository interface.
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) ReserveOptimisticTx(ctx context.Context, tx *sql.Tx, ticketID, userID uuid.UUID, version int) error {
	args := m.Called(ctx, tx, ticketID, userID, version)
	return args.Error(0)
}

type MockPaymentGateway struct {
	mock.Mock
}

func (m *MockPaymentGateway) Process(ctx context.Context, userID uuid.UUID) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

// --- TESTS ---

func TestBookingSaga_Execute_Success(t *testing.T) {
	// 1. Arrange (Persiapan)
	db, mockDB, _ := sqlmock.New()
	defer db.Close()

	repo := new(MockRepository)
	payment := new(MockPaymentGateway)
	sagaRepo := new(MockSagaRepository) // Assumes defined in booking_saga_idempotency_test.go

	s := saga.NewBookingSaga(db, repo, payment, sagaRepo)

	ctx := context.Background()
	sagaID := uuid.New()
	tID := uuid.New()
	uID := uuid.New()
	version := 1

	// Expectations:
	// 1. Check Memory (GetByID) -> Return nil (New Saga)
	sagaRepo.On("GetByID", ctx, sagaID).Return(nil, nil)

	// 2. Init Saga (Begin -> Save STARTED -> Commit)
	mockDB.ExpectBegin()
	sagaRepo.On("Save", ctx, mock.Anything, mock.MatchedBy(func(s *repository.SagaTransaction) bool {
		return s.Status == repository.SagaStatusStarted
	})).Return(nil)
	mockDB.ExpectCommit()

	// 3. Reseserve Ticket (Begin -> Reserve -> Update Saga RESERVED -> Commit)
	mockDB.ExpectBegin()
	repo.On("ReserveOptimisticTx", ctx, mock.Anything, tID, uID, version).Return(nil)
	sagaRepo.On("Save", ctx, mock.Anything, mock.MatchedBy(func(s *repository.SagaTransaction) bool {
		return s.Status == repository.SagaStatusReserved
	})).Return(nil)
	mockDB.ExpectCommit()

	// 4. Payment (External)
	payment.On("Process", ctx, uID).Return(nil)

	// 5. Finalize (SQL Update -> Begin -> Save PAID -> Commit)
	// Finalize SQL
	mockDB.ExpectExec("UPDATE tickets SET status = 'sold'").
		WithArgs(tID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Update Saga PAID
	mockDB.ExpectBegin()
	sagaRepo.On("Save", ctx, mock.Anything, mock.MatchedBy(func(s *repository.SagaTransaction) bool {
		return s.Status == repository.SagaStatusPaid
	})).Return(nil)
	mockDB.ExpectCommit()

	// 2. Act (Eksekusi)
	err := s.Execute(ctx, sagaID, tID, uID, version)

	// 3. Assert (Verifikasi)
	assert.NoError(t, err)
	repo.AssertExpectations(t)
	payment.AssertExpectations(t)
	sagaRepo.AssertExpectations(t)
}

func TestBookingSaga_Execute_PaymentFailure(t *testing.T) {
	// 1. Arrange
	db, mockDB, _ := sqlmock.New()
	defer db.Close()

	repo := new(MockRepository)
	payment := new(MockPaymentGateway)
	sagaRepo := new(MockSagaRepository)
	s := saga.NewBookingSaga(db, repo, payment, sagaRepo)

	ctx := context.Background()
	sagaID := uuid.New()
	tID := uuid.New()
	uID := uuid.New()
	version := 1

	// 1. Check Memory (GetByID) -> Return nil
	sagaRepo.On("GetByID", ctx, sagaID).Return(nil, nil)

	// 2. Init Saga (STARTED)
	mockDB.ExpectBegin()
	sagaRepo.On("Save", ctx, mock.Anything, mock.MatchedBy(func(s *repository.SagaTransaction) bool {
		return s.Status == repository.SagaStatusStarted
	})).Return(nil)
	mockDB.ExpectCommit()

	// 3. Reserve Ticket (RESERVED)
	mockDB.ExpectBegin()
	repo.On("ReserveOptimisticTx", ctx, mock.Anything, tID, uID, version).Return(nil)
	sagaRepo.On("Save", ctx, mock.Anything, mock.MatchedBy(func(s *repository.SagaTransaction) bool {
		return s.Status == repository.SagaStatusReserved
	})).Return(nil)
	mockDB.ExpectCommit()

	// 4. Payment GAGAL
	payment.On("Process", ctx, uID).Return(errors.New("insufficient funds"))

	// 5. Compensate (SQL Update -> Begin -> Save COMPENSATED -> Commit)
	mockDB.ExpectExec("UPDATE tickets SET status = 'available'").
		WithArgs(tID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	mockDB.ExpectBegin()
	sagaRepo.On("Save", ctx, mock.Anything, mock.MatchedBy(func(s *repository.SagaTransaction) bool {
		return s.Status == repository.SagaStatusCompensated
	})).Return(nil)
	mockDB.ExpectCommit()

	// 2. Act
	err := s.Execute(ctx, sagaID, tID, uID, version)

	// 3. Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "payment failed")
	repo.AssertExpectations(t)
	payment.AssertExpectations(t)
	sagaRepo.AssertExpectations(t)
}
