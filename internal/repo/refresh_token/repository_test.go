package refreshtoken

import (
	"context"
	"crypto/sha256"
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
func setupRefreshTokenRepositoryTest(t *testing.T) (*RefreshTokenRepository, sqlmock.Sqlmock) {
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

// Starts a transaction for repository testing.
func beginRefreshTokenTestTransaction(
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

// Generates valid refresh token test data.
func newTestRefreshToken() models.RefreshToken {
	now := time.Now().UTC()

	return models.RefreshToken{
		ID:        uuid.NewString(),
		UserID:    uuid.NewString(),
		SessionID: uuid.NewString(),
		TokenHash: sha256.Sum256([]byte("test-refresh-token")),
		CreatedAt: now,
		ExpiresAt: now.Add(24 * time.Hour),
	}
}

// Returns columns in repository SELECT order.
func refreshTokenColumns() []string {
	return []string{
		"id",
		"user_id",
		"session_id",
		"revoked_at",
		"revocation_reason",
		"created_at",
		"expires_at",
	}
}

func TestRefreshTokenRepository_GetByHash(t *testing.T) {
	token := newTestRefreshToken()

	query := `SELECT id, user_id, session_id,
		revoked_at, revocation_reason,
		created_at, expires_at
		FROM refresh_tokens
		WHERE token_hash = $1`

	t.Run("Active token", func(t *testing.T) {
		repo, mock := setupRefreshTokenRepositoryTest(t)

		rows := sqlmock.NewRows(refreshTokenColumns()).
			AddRow(
				token.ID,
				token.UserID,
				token.SessionID,
				nil,
				nil,
				token.CreatedAt,
				token.ExpiresAt,
			)

		mock.ExpectQuery(query).
			WithArgs(token.TokenHash[:]).
			WillReturnRows(rows).
			RowsWillBeClosed()

		result, err := repo.GetByHash(
			context.Background(), token.TokenHash,
		)

		require.NoError(t, err)
		require.Equal(t, token, result)
		require.Nil(t, result.RevokedAt)
		require.Nil(t, result.RevocationReason)
	})

	t.Run("Revoked token", func(t *testing.T) {
		repo, mock := setupRefreshTokenRepositoryTest(t)

		revokedAt := token.CreatedAt.Add(time.Hour)
		reason := models.RevocationReasonRotation

		rows := sqlmock.NewRows(refreshTokenColumns()).
			AddRow(
				token.ID,
				token.UserID,
				token.SessionID,
				revokedAt,
				reason,
				token.CreatedAt,
				token.ExpiresAt,
			)

		mock.ExpectQuery(query).
			WithArgs(token.TokenHash[:]).
			WillReturnRows(rows).
			RowsWillBeClosed()

		result, err := repo.GetByHash(
			context.Background(), token.TokenHash,
		)

		require.NoError(t, err)

		expected := token
		expected.RevokedAt = &revokedAt
		expected.RevocationReason = &reason

		require.Equal(t, expected, result)
	})

	t.Run("Token not found", func(t *testing.T) {
		repo, mock := setupRefreshTokenRepositoryTest(t)

		mock.ExpectQuery(query).
			WithArgs(token.TokenHash[:]).
			WillReturnRows(
				sqlmock.NewRows(refreshTokenColumns()),
			)

		result, err := repo.GetByHash(
			context.Background(), token.TokenHash,
		)

		require.ErrorIs(t, err, sql.ErrNoRows)
		require.Equal(t, models.RefreshToken{}, result)
	})

	t.Run("Database failure", func(t *testing.T) {
		repo, mock := setupRefreshTokenRepositoryTest(t)

		dbErr := errors.New("token lookup failed")

		mock.ExpectQuery(query).
			WithArgs(token.TokenHash[:]).
			WillReturnError(dbErr)

		result, err := repo.GetByHash(
			context.Background(), token.TokenHash,
		)

		require.ErrorIs(t, err, dbErr)
		require.ErrorContains(t, err, "failed to fetch refresh token")
		require.Equal(t, models.RefreshToken{}, result)
	})
}

func TestRefreshTokenRepository_RevokeForRotation(t *testing.T) {
	token := newTestRefreshToken()

	query := `UPDATE refresh_tokens
		SET revoked_at = clock_timestamp(),
			revocation_reason = $1
		WHERE token_hash = $2
		AND revoked_at IS NULL
		AND expires_at > clock_timestamp()`

	t.Run("Success", func(t *testing.T) {
		repo, mock := setupRefreshTokenRepositoryTest(t)
		tx := beginRefreshTokenTestTransaction(t, repo.db, mock)

		mock.ExpectExec(query).
			WithArgs(
				models.RevocationReasonRotation,
				token.TokenHash[:],
			).
			WillReturnResult(sqlmock.NewResult(0, 1))

		revoked, err := repo.RevokeForRotation(
			context.Background(), tx, token.TokenHash,
		)

		mock.ExpectCommit()
		require.NoError(t, tx.Commit())

		require.NoError(t, err)
		require.True(t, revoked)
	})

	t.Run("Zero affected rows", func(t *testing.T) {
		repo, mock := setupRefreshTokenRepositoryTest(t)
		tx := beginRefreshTokenTestTransaction(t, repo.db, mock)

		// The token may be expired, revoked or nonexistent.
		mock.ExpectExec(query).
			WithArgs(
				models.RevocationReasonRotation,
				token.TokenHash[:],
			).
			WillReturnResult(sqlmock.NewResult(0, 0))

		revoked, err := repo.RevokeForRotation(
			context.Background(), tx, token.TokenHash,
		)

		mock.ExpectRollback()
		require.NoError(t, tx.Rollback())

		require.NoError(t, err)
		require.False(t, revoked)
	})

	t.Run("Unexpected affected rows", func(t *testing.T) {
		repo, mock := setupRefreshTokenRepositoryTest(t)
		tx := beginRefreshTokenTestTransaction(t, repo.db, mock)

		// Token hashes are unique, so multiple rows are unexpected.
		mock.ExpectExec(query).
			WithArgs(
				models.RevocationReasonRotation,
				token.TokenHash[:],
			).
			WillReturnResult(sqlmock.NewResult(0, 2))

		revoked, err := repo.RevokeForRotation(
			context.Background(), tx, token.TokenHash,
		)

		mock.ExpectRollback()
		require.NoError(t, tx.Rollback())

		require.ErrorContains(t, err, "unexpected number")
		require.False(t, revoked)
	})

	t.Run("Execution failure", func(t *testing.T) {
		repo, mock := setupRefreshTokenRepositoryTest(t)
		tx := beginRefreshTokenTestTransaction(t, repo.db, mock)

		dbErr := errors.New("token rotation failed")

		mock.ExpectExec(query).
			WithArgs(
				models.RevocationReasonRotation,
				token.TokenHash[:],
			).
			WillReturnError(dbErr)

		revoked, err := repo.RevokeForRotation(
			context.Background(), tx, token.TokenHash,
		)

		mock.ExpectRollback()
		require.NoError(t, tx.Rollback())

		require.ErrorIs(t, err, dbErr)
		require.ErrorContains(t, err, "failed to revoke refresh token for rotation")
		require.False(t, revoked)
	})

	t.Run("RowsAffected failure", func(t *testing.T) {
		repo, mock := setupRefreshTokenRepositoryTest(t)
		tx := beginRefreshTokenTestTransaction(t, repo.db, mock)

		dbErr := errors.New("cannot get affected rows")

		mock.ExpectExec(query).
			WithArgs(
				models.RevocationReasonRotation,
				token.TokenHash[:],
			).
			WillReturnResult(sqlmock.NewErrorResult(dbErr))

		revoked, err := repo.RevokeForRotation(
			context.Background(), tx, token.TokenHash,
		)

		mock.ExpectRollback()
		require.NoError(t, tx.Rollback())

		require.ErrorIs(t, err, dbErr)
		require.ErrorContains(t, err, "failed to get affected refresh token rows")
		require.False(t, revoked)
	})
}

func TestRefreshTokenRepository_CreateWithTx(t *testing.T) {
	token := newTestRefreshToken()

	query := `INSERT INTO refresh_tokens
		(user_id, session_id, token_hash, expires_at)
		VALUES ($1, $2, $3, $4)`

	t.Run("Success", func(t *testing.T) {
		repo, mock := setupRefreshTokenRepositoryTest(t)
		tx := beginRefreshTokenTestTransaction(t, repo.db, mock)

		mock.ExpectExec(query).
			WithArgs(
				token.UserID,
				token.SessionID,
				token.TokenHash[:],
				token.ExpiresAt,
			).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err := repo.CreateWithTx(
			context.Background(), tx, token,
		)

		mock.ExpectCommit()
		require.NoError(t, tx.Commit())

		require.NoError(t, err)
	})

	t.Run("Database failure", func(t *testing.T) {
		repo, mock := setupRefreshTokenRepositoryTest(t)
		tx := beginRefreshTokenTestTransaction(t, repo.db, mock)

		dbErr := errors.New("token insert failed")

		mock.ExpectExec(query).
			WithArgs(
				token.UserID,
				token.SessionID,
				token.TokenHash[:],
				token.ExpiresAt,
			).
			WillReturnError(dbErr)

		err := repo.CreateWithTx(
			context.Background(), tx, token,
		)

		mock.ExpectRollback()
		require.NoError(t, tx.Rollback())

		require.ErrorIs(t, err, dbErr)
		require.ErrorContains(t, err, "failed to create refresh token")
	})
}

func TestRefreshTokenRepository_RevokeSessionWithTx(t *testing.T) {
	token := newTestRefreshToken()
	reason := models.RevocationReasonCompromised

	query := `UPDATE refresh_tokens
		SET revoked_at = clock_timestamp(),
			revocation_reason = $1
		WHERE session_id = $2
		AND revoked_at IS NULL`

	t.Run("Success", func(t *testing.T) {
		repo, mock := setupRefreshTokenRepositoryTest(t)
		tx := beginRefreshTokenTestTransaction(t, repo.db, mock)

		// Multiple tokens can belong to the same session.
		mock.ExpectExec(query).
			WithArgs(reason, token.SessionID).
			WillReturnResult(sqlmock.NewResult(0, 3))

		err := repo.RevokeSessionWithTx(
			context.Background(), tx, token.SessionID, reason,
		)

		mock.ExpectCommit()
		require.NoError(t, tx.Commit())

		require.NoError(t, err)
	})

	t.Run("Zero affected rows", func(t *testing.T) {
		repo, mock := setupRefreshTokenRepositoryTest(t)
		tx := beginRefreshTokenTestTransaction(t, repo.db, mock)

		// All tokens may already be revoked.
		mock.ExpectExec(query).
			WithArgs(reason, token.SessionID).
			WillReturnResult(sqlmock.NewResult(0, 0))

		err := repo.RevokeSessionWithTx(
			context.Background(), tx, token.SessionID, reason,
		)

		mock.ExpectCommit()
		require.NoError(t, tx.Commit())

		require.NoError(t, err)
	})

	t.Run("Database failure", func(t *testing.T) {
		repo, mock := setupRefreshTokenRepositoryTest(t)
		tx := beginRefreshTokenTestTransaction(t, repo.db, mock)

		dbErr := errors.New("session token revocation failed")

		mock.ExpectExec(query).
			WithArgs(reason, token.SessionID).
			WillReturnError(dbErr)

		err := repo.RevokeSessionWithTx(
			context.Background(), tx, token.SessionID, reason,
		)

		mock.ExpectRollback()
		require.NoError(t, tx.Rollback())

		require.ErrorIs(t, err, dbErr)
		require.ErrorContains(t, err, "failed to revoke session refresh tokens")
	})
}
