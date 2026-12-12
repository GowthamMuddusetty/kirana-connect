package infra

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

// Creates an isolated transaction manager for each test.
func setupTransactionTest(t *testing.T) (*TransactionManager, sqlmock.Sqlmock) {
	t.Helper()

	db, mock, err := sqlmock.New()
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, db.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return NewTransactionManager(db), mock
}

// Verifies that a successful operation commits the transaction.
func TestWithinTransaction_Success(t *testing.T) {
	manager, mock := setupTransactionTest(t)

	mock.ExpectBegin()
	mock.ExpectCommit()

	called := false

	err := manager.WithinTransaction(context.Background(), func(tx *sql.Tx) error {
		called = true
		require.NotNil(t, tx)
		return nil
	})

	require.NoError(t, err)
	require.True(t, called)
}

// Verifies that the operation is not executed if transaction creation fails.
func TestWithinTransaction_BeginFailure(t *testing.T) {
	manager, mock := setupTransactionTest(t)
	beginErr := errors.New("database unavailable")

	mock.ExpectBegin().WillReturnError(beginErr)

	called := false

	err := manager.WithinTransaction(context.Background(), func(tx *sql.Tx) error {
		called = true
		return nil
	})

	require.ErrorIs(t, err, beginErr)
	require.ErrorContains(t, err, "failed to begin transaction")
	require.False(t, called)
}

// Verifies that an operation failure triggers rollback.
func TestWithinTransaction_OperationFailure(t *testing.T) {
	manager, mock := setupTransactionTest(t)
	operationErr := errors.New("operation failed")

	mock.ExpectBegin()
	mock.ExpectRollback()

	err := manager.WithinTransaction(context.Background(), func(tx *sql.Tx) error {
		return operationErr
	})

	require.ErrorIs(t, err, operationErr)
}

// Verifies that commit failures are returned to the caller.
func TestWithinTransaction_CommitFailure(t *testing.T) {
	manager, mock := setupTransactionTest(t)
	commitErr := errors.New("commit failed")

	mock.ExpectBegin()
	mock.ExpectCommit().WillReturnError(commitErr)

	err := manager.WithinTransaction(context.Background(), func(tx *sql.Tx) error {
		return nil
	})

	require.ErrorIs(t, err, commitErr)
	require.ErrorContains(t, err, "failed to commit transaction")
}

// Verifies that both operation and rollback errors are preserved.
func TestWithinTransaction_RollbackFailure(t *testing.T) {
	manager, mock := setupTransactionTest(t)

	operationErr := errors.New("operation failed")
	rollbackErr := errors.New("rollback failed")

	mock.ExpectBegin()
	mock.ExpectRollback().WillReturnError(rollbackErr)

	err := manager.WithinTransaction(context.Background(), func(tx *sql.Tx) error {
		return operationErr
	})

	require.ErrorIs(t, err, operationErr)
	require.ErrorIs(t, err, rollbackErr)
	require.ErrorContains(t, err, "failed to rollback transaction")
}

// Verifies that a cancelled context prevents transaction creation.
func TestWithinTransaction_CancelledContext(t *testing.T) {
	manager, _ := setupTransactionTest(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	called := false

	err := manager.WithinTransaction(ctx, func(tx *sql.Tx) error {
		called = true
		return nil
	})

	require.ErrorIs(t, err, context.Canceled)
	require.False(t, called)
}

// Verifies that a panic triggers rollback without suppressing the panic.
func TestWithinTransaction_Panic(t *testing.T) {
	manager, mock := setupTransactionTest(t)

	mock.ExpectBegin()
	mock.ExpectRollback()

	require.PanicsWithValue(t, "unexpected panic", func() {
		_ = manager.WithinTransaction(context.Background(), func(tx *sql.Tx) error {
			panic("unexpected panic")
		})
	})
}
