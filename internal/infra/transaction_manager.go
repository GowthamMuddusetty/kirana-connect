package infra

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type TransactionManager struct {
	db *sql.DB
}

func NewTransactionManager(db *sql.DB) *TransactionManager {
	return &TransactionManager{db: db}
}

func (m *TransactionManager) WithinTransaction(
	ctx context.Context,
	fn func(tx *sql.Tx) error,
) (runErr error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	// Rollback if the transaction has not completed.
	defer func() {
		if err := tx.Rollback(); err != nil &&
			!errors.Is(err, sql.ErrTxDone) {
			runErr = errors.Join(
				runErr,
				fmt.Errorf("failed to rollback transaction: %w", err),
			)
		}
	}()

	// Preserve the original operation error.
	if err := fn(tx); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
