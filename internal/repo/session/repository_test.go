package session

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// Creates an isolated repository and database mock.
func setupSessionRepositoryTest(t *testing.T) (*SessionRepository, sqlmock.Sqlmock) {
	t.Helper()

	db, mock, err := sqlmock.New(
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, db.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return NewRepository(db), mock
}

// Starts a transaction for testing.
func beginSessionTestTransaction(
	t *testing.T,
	db *sql.DB,
	mock sqlmock.Sqlmock,
) *sql.Tx {
	t.Helper()

	mock.ExpectBegin()

	tx, err := db.BeginTx(context.Background(), nil)
	require.NoError(t, err)

	return tx
}

// Generates valid session test data.
func newTestSession() models.Session {
	now := time.Now().UTC()

	return models.Session{
		ID:        uuid.NewString(),
		UserID:    uuid.NewString(),
		CreatedAt: now,
		ExpiresAt: now.Add(48 * time.Hour),
	}
}

// Returns columns in the same order as the repository queries.
func sessionColumns() []string {
	return []string{
		"id",
		"user_id",
		"revoked_at",
		"revocation_reason",
		"created_at",
		"expires_at",
	}
}

func TestSessionRepository_Create(t *testing.T) {
	session := newTestSession()

	query := `INSERT INTO sessions (id, user_id, expires_at)
		VALUES ($1, $2, $3)`

	t.Run("Success", func(t *testing.T) {
		repo, mock := setupSessionRepositoryTest(t)
		tx := beginSessionTestTransaction(t, repo.db, mock)

		mock.ExpectExec(query).
			WithArgs(session.ID, session.UserID, session.ExpiresAt).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err := repo.Create(context.Background(), tx, session)

		mock.ExpectCommit()
		require.NoError(t, tx.Commit())

		require.NoError(t, err)
	})

	t.Run("Database failure", func(t *testing.T) {
		repo, mock := setupSessionRepositoryTest(t)
		tx := beginSessionTestTransaction(t, repo.db, mock)

		dbErr := errors.New("insert failed")

		mock.ExpectExec(query).
			WithArgs(session.ID, session.UserID, session.ExpiresAt).
			WillReturnError(dbErr)

		err := repo.Create(context.Background(), tx, session)

		mock.ExpectRollback()
		require.NoError(t, tx.Rollback())

		require.ErrorIs(t, err, dbErr)
		require.ErrorContains(t, err, "failed to create session")
	})
}

func TestSessionRepository_GetByIDForUpdate(t *testing.T) {
	session := newTestSession()

	query := `SELECT id, user_id, revoked_at,
		revocation_reason, created_at, expires_at
		FROM sessions
		WHERE id = $1
		FOR UPDATE`

	t.Run("Active session", func(t *testing.T) {
		repo, mock := setupSessionRepositoryTest(t)
		tx := beginSessionTestTransaction(t, repo.db, mock)

		rows := sqlmock.NewRows(sessionColumns()).
			AddRow(
				session.ID,
				session.UserID,
				nil,
				nil,
				session.CreatedAt,
				session.ExpiresAt,
			)

		mock.ExpectQuery(query).
			WithArgs(session.ID).
			WillReturnRows(rows).
			RowsWillBeClosed()

		result, err := repo.GetByIDForUpdate(
			context.Background(), tx, session.ID,
		)

		mock.ExpectCommit()
		require.NoError(t, tx.Commit())

		require.NoError(t, err)
		require.Equal(t, session, result)
		require.Nil(t, result.RevokedAt)
		require.Nil(t, result.RevocationReason)
	})

	t.Run("Revoked session", func(t *testing.T) {
		repo, mock := setupSessionRepositoryTest(t)
		tx := beginSessionTestTransaction(t, repo.db, mock)

		revokedAt := session.CreatedAt.Add(time.Hour)
		reason := models.SessionRevocationReasonLogout

		rows := sqlmock.NewRows(sessionColumns()).
			AddRow(
				session.ID,
				session.UserID,
				revokedAt,
				reason,
				session.CreatedAt,
				session.ExpiresAt,
			)

		mock.ExpectQuery(query).
			WithArgs(session.ID).
			WillReturnRows(rows).
			RowsWillBeClosed()

		result, err := repo.GetByIDForUpdate(
			context.Background(), tx, session.ID,
		)

		mock.ExpectCommit()
		require.NoError(t, tx.Commit())

		require.NoError(t, err)
		require.Equal(t, session.ID, result.ID)
		require.Equal(t, session.UserID, result.UserID)
		require.Equal(t, session.CreatedAt, result.CreatedAt)
		require.Equal(t, session.ExpiresAt, result.ExpiresAt)
		require.Equal(t, &revokedAt, result.RevokedAt)
		require.Equal(t, &reason, result.RevocationReason)
	})

	t.Run("Session not found", func(t *testing.T) {
		repo, mock := setupSessionRepositoryTest(t)
		tx := beginSessionTestTransaction(t, repo.db, mock)

		mock.ExpectQuery(query).
			WithArgs(session.ID).
			WillReturnRows(sqlmock.NewRows(sessionColumns()))

		result, err := repo.GetByIDForUpdate(
			context.Background(), tx, session.ID,
		)

		mock.ExpectRollback()
		require.NoError(t, tx.Rollback())

		require.ErrorIs(t, err, sql.ErrNoRows)
		require.Equal(t, models.Session{}, result)
	})

	t.Run("Database failure", func(t *testing.T) {
		repo, mock := setupSessionRepositoryTest(t)
		tx := beginSessionTestTransaction(t, repo.db, mock)

		dbErr := errors.New("session lock failed")

		mock.ExpectQuery(query).
			WithArgs(session.ID).
			WillReturnError(dbErr)

		result, err := repo.GetByIDForUpdate(
			context.Background(), tx, session.ID,
		)

		mock.ExpectRollback()
		require.NoError(t, tx.Rollback())

		require.ErrorIs(t, err, dbErr)
		require.ErrorContains(t, err, "failed to lock session")
		require.Equal(t, models.Session{}, result)
	})
}

func TestSessionRepository_Revoke(t *testing.T) {
	session := newTestSession()
	reason := models.SessionRevocationReasonLogout

	query := `UPDATE sessions
		SET revoked_at = CURRENT_TIMESTAMP,
			revocation_reason = $1
		WHERE id = $2
		AND revoked_at IS NULL`

	t.Run("Success", func(t *testing.T) {
		repo, mock := setupSessionRepositoryTest(t)
		tx := beginSessionTestTransaction(t, repo.db, mock)

		mock.ExpectExec(query).
			WithArgs(reason, session.ID).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err := repo.Revoke(
			context.Background(), tx, session.ID, reason,
		)

		mock.ExpectCommit()
		require.NoError(t, tx.Commit())

		require.NoError(t, err)
	})

	t.Run("Already revoked", func(t *testing.T) {
		repo, mock := setupSessionRepositoryTest(t)
		tx := beginSessionTestTransaction(t, repo.db, mock)

		// Zero affected rows must not cause an error.
		mock.ExpectExec(query).
			WithArgs(reason, session.ID).
			WillReturnResult(sqlmock.NewResult(0, 0))

		err := repo.Revoke(
			context.Background(), tx, session.ID, reason,
		)

		mock.ExpectCommit()
		require.NoError(t, tx.Commit())

		require.NoError(t, err)
	})

	t.Run("Database failure", func(t *testing.T) {
		repo, mock := setupSessionRepositoryTest(t)
		tx := beginSessionTestTransaction(t, repo.db, mock)

		dbErr := errors.New("session update failed")

		mock.ExpectExec(query).
			WithArgs(reason, session.ID).
			WillReturnError(dbErr)

		err := repo.Revoke(
			context.Background(), tx, session.ID, reason,
		)

		mock.ExpectRollback()
		require.NoError(t, tx.Rollback())

		require.ErrorIs(t, err, dbErr)
		require.ErrorContains(t, err, "failed to revoke session")
	})
}

func TestSessionRepository_GetByID(t *testing.T) {
	session := newTestSession()

	query := `SELECT id, user_id, revoked_at,
		revocation_reason, created_at, expires_at
		FROM sessions
		WHERE id = $1`

	t.Run("Active session", func(t *testing.T) {
		repo, mock := setupSessionRepositoryTest(t)

		rows := sqlmock.NewRows(sessionColumns()).
			AddRow(
				session.ID,
				session.UserID,
				nil,
				nil,
				session.CreatedAt,
				session.ExpiresAt,
			)

		mock.ExpectQuery(query).
			WithArgs(session.ID).
			WillReturnRows(rows).
			RowsWillBeClosed()

		result, err := repo.GetByID(
			context.Background(), session.ID,
		)

		require.NoError(t, err)
		require.Equal(t, session, result)
		require.Nil(t, result.RevokedAt)
		require.Nil(t, result.RevocationReason)
	})

	t.Run("Revoked session", func(t *testing.T) {
		repo, mock := setupSessionRepositoryTest(t)

		revokedAt := session.CreatedAt.Add(time.Hour)
		reason := models.SessionRevocationReasonCompromised

		rows := sqlmock.NewRows(sessionColumns()).
			AddRow(
				session.ID,
				session.UserID,
				revokedAt,
				reason,
				session.CreatedAt,
				session.ExpiresAt,
			)

		mock.ExpectQuery(query).
			WithArgs(session.ID).
			WillReturnRows(rows).
			RowsWillBeClosed()

		result, err := repo.GetByID(
			context.Background(), session.ID,
		)

		require.NoError(t, err)
		require.Equal(t, session.ID, result.ID)
		require.Equal(t, session.UserID, result.UserID)
		require.Equal(t, session.CreatedAt, result.CreatedAt)
		require.Equal(t, session.ExpiresAt, result.ExpiresAt)
		require.Equal(t, &revokedAt, result.RevokedAt)
		require.Equal(t, &reason, result.RevocationReason)
	})

	t.Run("Session not found", func(t *testing.T) {
		repo, mock := setupSessionRepositoryTest(t)

		mock.ExpectQuery(query).
			WithArgs(session.ID).
			WillReturnRows(sqlmock.NewRows(sessionColumns()))

		result, err := repo.GetByID(
			context.Background(), session.ID,
		)

		require.ErrorIs(t, err, sql.ErrNoRows)
		require.Equal(t, models.Session{}, result)
	})

	t.Run("Database failure", func(t *testing.T) {
		repo, mock := setupSessionRepositoryTest(t)

		dbErr := errors.New("session lookup failed")

		mock.ExpectQuery(query).
			WithArgs(session.ID).
			WillReturnError(dbErr)

		result, err := repo.GetByID(
			context.Background(), session.ID,
		)

		require.ErrorIs(t, err, dbErr)
		require.ErrorContains(t, err, "failed to fetch session")
		require.Equal(t, models.Session{}, result)
	})
}
