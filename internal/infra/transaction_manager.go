package infra

import (
    "context"
    "database/sql"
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
) error {
    tx, err := m.db.BeginTx(ctx, nil)
    if err != nil {
        return err
    }

    defer tx.Rollback()

    if err := fn(tx); err != nil {
        return err
    }

    return tx.Commit()
}