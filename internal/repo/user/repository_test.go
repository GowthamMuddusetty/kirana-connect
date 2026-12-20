package user

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

// Creates an isolated repository and database mock for each test.
func setupUserRepositoryTest(t *testing.T) (*UserRepository, sqlmock.Sqlmock) {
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

	return &UserRepository{DB: db}, mock
}

// Starts a transaction for repository tests.
func beginUserTestTransaction(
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

// Rolls back a test transaction and verifies cleanup.
func rollbackUserTestTransaction(
	t *testing.T,
	tx *sql.Tx,
	mock sqlmock.Sqlmock,
) {
	t.Helper()

	mock.ExpectRollback()
	require.NoError(t, tx.Rollback())
}

// Verifies that the generated ID is a valid UUID.
type validUserUUID struct{}

func (validUserUUID) Match(value driver.Value) bool {
	id, ok := value.(string)
	return ok && uuid.Validate(id) == nil
}

// Verifies that the password is correctly hashed.
type validPasswordHash struct {
	password string
}

func (h validPasswordHash) Match(value driver.Value) bool {
	hash, ok := value.(string)
	if !ok {
		return false
	}

	return bcrypt.CompareHashAndPassword(
		[]byte(hash),
		[]byte(h.password),
	) == nil
}

func userSelectColumns() []string {
	return []string{
		"id", "name", "email", "phone",
		"status", "created_at", "updated_at",
	}
}

func TestUserRepository_Insert(t *testing.T) {
	payload := dto.CreateUserRequest{
		Name:     "Chintu",
		Email:    "Chintu@Example.com",
		Phone:    "1234567890",
		Password: "password123",
	}

	query := fmt.Sprintf(
		`INSERT INTO %s (id, name, email, phone, password_hash)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING status, created_at, updated_at`,
		utils.USERS,
	)

	t.Run("Success with normalized email and hashed password", func(t *testing.T) {
		repo, mock := setupUserRepositoryTest(t)
		tx := beginUserTestTransaction(t, repo.DB, mock)
		now := time.Now()

		mock.ExpectQuery(query).
			WithArgs(
				validUserUUID{},
				payload.Name,
				"chintu@example.com",
				payload.Phone,
				validPasswordHash{password: payload.Password},
			).
			WillReturnRows(
				sqlmock.NewRows([]string{
					"status", "created_at", "updated_at",
				}).AddRow(models.UserStatusActive, now, now),
			)

		user, err := repo.Insert(context.Background(), payload, tx)

		mock.ExpectCommit()
		require.NoError(t, tx.Commit())

		require.NoError(t, err)
		require.NoError(t, uuid.Validate(user.ID))
		require.Equal(t, payload.Name, user.Name)
		require.Equal(t, "chintu@example.com", user.Email)
		require.Equal(t, payload.Phone, user.Phone)
		require.Equal(t, models.UserStatusActive, user.Status)
		require.Equal(t, now, user.CreatedAt)
		require.Equal(t, now, user.UpdatedAt)
		require.Empty(t, user.PasswordHash)
	})

	tests := []struct {
		name        string
		dbErr       error
		expectedErr error
	}{
		{
			name: "Duplicate email",
			dbErr: &pgconn.PgError{
				Code:           "23505",
				ConstraintName: "users_email_key",
			},
			expectedErr: apperrors.ErrEmailAlreadyExists,
		},
		{
			name: "Duplicate phone",
			dbErr: &pgconn.PgError{
				Code:           "23505",
				ConstraintName: "users_phone_key",
			},
			expectedErr: apperrors.ErrPhoneAlreadyExists,
		},
		{
			name:  "Unexpected database failure",
			dbErr: errors.New("database connection failure"),
		},
		{
			name: "Unknown unique constraint",
			dbErr: &pgconn.PgError{
				Code:           "23505",
				ConstraintName: "users_pkey",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, mock := setupUserRepositoryTest(t)
			tx := beginUserTestTransaction(t, repo.DB, mock)

			mock.ExpectQuery(query).
				WithArgs(
					sqlmock.AnyArg(),
					payload.Name,
					"chintu@example.com",
					payload.Phone,
					sqlmock.AnyArg(),
				).
				WillReturnError(tt.dbErr)

			user, err := repo.Insert(context.Background(), payload, tx)

			rollbackUserTestTransaction(t, tx, mock)

			require.ErrorIs(t, err, tt.dbErr)
			require.Equal(t, models.User{}, user)

			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
			} else {
				require.False(t, errors.Is(err, apperrors.ErrEmailAlreadyExists))
				require.False(t, errors.Is(err, apperrors.ErrPhoneAlreadyExists))
			}
		})
	}

	t.Run("Password hashing failure", func(t *testing.T) {
		repo, mock := setupUserRepositoryTest(t)
		tx := beginUserTestTransaction(t, repo.DB, mock)

		invalidPayload := payload
		invalidPayload.Password = strings.Repeat("a", 73)

		user, err := repo.Insert(
			context.Background(), invalidPayload, tx,
		)

		rollbackUserTestTransaction(t, tx, mock)

		require.ErrorIs(t, err, bcrypt.ErrPasswordTooLong)
		require.Equal(t, models.User{}, user)
	})
}

func TestUserRepository_GetAll(t *testing.T) {
	query := fmt.Sprintf(
		`SELECT id, name, email, phone, status, created_at, updated_at
		FROM %s`,
		utils.USERS,
	)

	t.Run("Success", func(t *testing.T) {
		repo, mock := setupUserRepositoryTest(t)
		now := time.Now()
		userID := uuid.NewString()

		rows := sqlmock.NewRows(userSelectColumns()).
			AddRow(
				userID, "Chintu", "chintu@example.com",
				"1234567890", models.UserStatusActive, now, now,
			)

		mock.ExpectQuery(query).
			WillReturnRows(rows).
			RowsWillBeClosed()

		users, err := repo.GetAll(context.Background())

		require.NoError(t, err)
		require.Len(t, users, 1)
		require.Equal(t, userID, users[0].ID)
		require.Equal(t, "chintu@example.com", users[0].Email)
		require.Empty(t, users[0].PasswordHash)
	})

	t.Run("Empty result", func(t *testing.T) {
		repo, mock := setupUserRepositoryTest(t)

		mock.ExpectQuery(query).
			WillReturnRows(sqlmock.NewRows(userSelectColumns())).
			RowsWillBeClosed()

		users, err := repo.GetAll(context.Background())

		require.NoError(t, err)
		require.NotNil(t, users)
		require.Empty(t, users)
	})

	t.Run("Query failure", func(t *testing.T) {
		repo, mock := setupUserRepositoryTest(t)
		dbErr := errors.New("query failed")

		mock.ExpectQuery(query).WillReturnError(dbErr)

		users, err := repo.GetAll(context.Background())

		require.ErrorIs(t, err, dbErr)
		require.Nil(t, users)
	})

	t.Run("Row iteration failure", func(t *testing.T) {
		repo, mock := setupUserRepositoryTest(t)
		dbErr := errors.New("row iteration failed")
		now := time.Now()

		rows := sqlmock.NewRows(userSelectColumns()).
			AddRow(
				uuid.NewString(), "Chintu", "chintu@example.com",
				"1234567890", models.UserStatusActive, now, now,
			).
			RowError(0, dbErr)

		mock.ExpectQuery(query).
			WillReturnRows(rows).
			RowsWillBeClosed()

		users, err := repo.GetAll(context.Background())

		require.ErrorIs(t, err, dbErr)
		require.Nil(t, users)
	})

	t.Run("Scan and cleanup failure", func(t *testing.T) {
		repo, mock := setupUserRepositoryTest(t)
		closeErr := errors.New("failed to close rows")
		now := time.Now()

		rows := sqlmock.NewRows(userSelectColumns()).
			AddRow(
				nil, "Chintu", "chintu@example.com",
				"1234567890", models.UserStatusActive, now, now,
			).
			CloseError(closeErr)

		mock.ExpectQuery(query).
			WillReturnRows(rows).
			RowsWillBeClosed()

		users, err := repo.GetAll(context.Background())

		require.ErrorContains(t, err, "failed to scan user row")
		require.ErrorIs(t, err, closeErr)
		require.Nil(t, users)
	})
}

func TestUserRepository_GetById(t *testing.T) {
	userID := uuid.NewString()

	query := fmt.Sprintf(
		`SELECT id, name, email, phone, status, created_at, updated_at
		FROM %s WHERE id = $1`,
		utils.USERS,
	)

	t.Run("Success", func(t *testing.T) {
		repo, mock := setupUserRepositoryTest(t)
		now := time.Now()

		rows := sqlmock.NewRows(userSelectColumns()).
			AddRow(
				userID, "Chintu", "chintu@example.com",
				"1234567890", models.UserStatusActive, now, now,
			)

		mock.ExpectQuery(query).
			WithArgs(userID).
			WillReturnRows(rows)

		user, err := repo.GetById(context.Background(), userID)

		require.NoError(t, err)
		require.Equal(t, userID, user.ID)
		require.Equal(t, models.UserStatusActive, user.Status)
		require.Empty(t, user.PasswordHash)
	})

	t.Run("User not found", func(t *testing.T) {
		repo, mock := setupUserRepositoryTest(t)

		mock.ExpectQuery(query).
			WithArgs(userID).
			WillReturnRows(sqlmock.NewRows(userSelectColumns()))

		user, err := repo.GetById(context.Background(), userID)

		require.ErrorIs(t, err, apperrors.ErrUserNotFound)
		require.Equal(t, models.User{}, user)
	})

	t.Run("Database failure", func(t *testing.T) {
		repo, mock := setupUserRepositoryTest(t)
		dbErr := errors.New("query failed")

		mock.ExpectQuery(query).
			WithArgs(userID).
			WillReturnError(dbErr)

		_, err := repo.GetById(context.Background(), userID)

		require.ErrorIs(t, err, dbErr)
	})
}

func TestUserRepository_GetByEmail(t *testing.T) {
	email := "Chintu@Example.com"
	normalizedEmail := "chintu@example.com"

	query := fmt.Sprintf(
		`SELECT
		id,
		name,
		email,
		phone,
		password_hash,
		status,
		created_at,
		updated_at
		FROM %s
		WHERE email = $1`,
		utils.USERS,
	)

	columns := []string{
		"id", "name", "email", "phone", "password_hash",
		"status", "created_at", "updated_at",
	}

	t.Run("Success with normalized email", func(t *testing.T) {
		repo, mock := setupUserRepositoryTest(t)
		now := time.Now()
		userID := uuid.NewString()

		rows := sqlmock.NewRows(columns).
			AddRow(
				userID, "Chintu", normalizedEmail,
				"1234567890", "stored_password_hash",
				models.UserStatusActive, now, now,
			)

		mock.ExpectQuery(query).
			WithArgs(normalizedEmail).
			WillReturnRows(rows)

		user, err := repo.GetByEmail(context.Background(), email)

		require.NoError(t, err)
		require.Equal(t, userID, user.ID)
		require.Equal(t, normalizedEmail, user.Email)
		require.Equal(t, "stored_password_hash", user.PasswordHash)
	})

	t.Run("User not found", func(t *testing.T) {
		repo, mock := setupUserRepositoryTest(t)

		mock.ExpectQuery(query).
			WithArgs(normalizedEmail).
			WillReturnRows(sqlmock.NewRows(columns))

		user, err := repo.GetByEmail(context.Background(), email)

		require.ErrorIs(t, err, apperrors.ErrUserNotFound)
		require.Equal(t, models.User{}, user)
	})

	t.Run("Database failure", func(t *testing.T) {
		repo, mock := setupUserRepositoryTest(t)
		dbErr := errors.New("query failed")

		mock.ExpectQuery(query).
			WithArgs(normalizedEmail).
			WillReturnError(dbErr)

		_, err := repo.GetByEmail(context.Background(), email)

		require.ErrorIs(t, err, dbErr)
	})
}

func TestUserRepository_UpdateUser(t *testing.T) {
	userID := uuid.NewString()
	name := "Updated Chintu"
	email := "Updated@Example.com"
	phone := "9876543210"

	t.Run("Update single field", func(t *testing.T) {
		repo, mock := setupUserRepositoryTest(t)
		tx := beginUserTestTransaction(t, repo.DB, mock)

		query := fmt.Sprintf(
			"UPDATE %s SET name = $1 WHERE id = $2",
			utils.USERS,
		)

		mock.ExpectExec(query).
			WithArgs(name, userID).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err := repo.UpdateUser(
			context.Background(),
			userID,
			dto.UpdateUserRequest{Name: &name},
			tx,
		)

		mock.ExpectCommit()
		require.NoError(t, tx.Commit())
		require.NoError(t, err)
	})

	t.Run("Update multiple fields with normalized email", func(t *testing.T) {
		repo, mock := setupUserRepositoryTest(t)
		tx := beginUserTestTransaction(t, repo.DB, mock)

		query := fmt.Sprintf(
			"UPDATE %s SET name = $1, email = $2, phone = $3 WHERE id = $4",
			utils.USERS,
		)

		mock.ExpectExec(query).
			WithArgs(name, "updated@example.com", phone, userID).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err := repo.UpdateUser(
			context.Background(),
			userID,
			dto.UpdateUserRequest{
				Name:  &name,
				Email: &email,
				Phone: &phone,
			},
			tx,
		)

		mock.ExpectCommit()
		require.NoError(t, tx.Commit())
		require.NoError(t, err)
	})

	t.Run("Empty payload", func(t *testing.T) {
		repo, mock := setupUserRepositoryTest(t)
		tx := beginUserTestTransaction(t, repo.DB, mock)

		err := repo.UpdateUser(
			context.Background(),
			userID,
			dto.UpdateUserRequest{},
			tx,
		)

		rollbackUserTestTransaction(t, tx, mock)

		require.ErrorContains(t, err, "no valid fields to update")
	})

	t.Run("User not found", func(t *testing.T) {
		repo, mock := setupUserRepositoryTest(t)
		tx := beginUserTestTransaction(t, repo.DB, mock)

		query := fmt.Sprintf(
			"UPDATE %s SET name = $1 WHERE id = $2",
			utils.USERS,
		)

		mock.ExpectExec(query).
			WithArgs(name, userID).
			WillReturnResult(sqlmock.NewResult(0, 0))

		err := repo.UpdateUser(
			context.Background(),
			userID,
			dto.UpdateUserRequest{Name: &name},
			tx,
		)

		rollbackUserTestTransaction(t, tx, mock)

		require.ErrorIs(t, err, apperrors.ErrUserNotFound)
	})

	t.Run("Unexpected affected rows", func(t *testing.T) {
		repo, mock := setupUserRepositoryTest(t)
		tx := beginUserTestTransaction(t, repo.DB, mock)

		query := fmt.Sprintf(
			"UPDATE %s SET name = $1 WHERE id = $2",
			utils.USERS,
		)

		mock.ExpectExec(query).
			WithArgs(name, userID).
			WillReturnResult(sqlmock.NewResult(0, 2))

		err := repo.UpdateUser(
			context.Background(),
			userID,
			dto.UpdateUserRequest{Name: &name},
			tx,
		)

		rollbackUserTestTransaction(t, tx, mock)

		require.ErrorContains(t, err, "unexpected number")
	})

	t.Run("RowsAffected failure", func(t *testing.T) {
		repo, mock := setupUserRepositoryTest(t)
		tx := beginUserTestTransaction(t, repo.DB, mock)
		dbErr := errors.New("cannot get affected rows")

		query := fmt.Sprintf(
			"UPDATE %s SET name = $1 WHERE id = $2",
			utils.USERS,
		)

		mock.ExpectExec(query).
			WithArgs(name, userID).
			WillReturnResult(sqlmock.NewErrorResult(dbErr))

		err := repo.UpdateUser(
			context.Background(),
			userID,
			dto.UpdateUserRequest{Name: &name},
			tx,
		)

		rollbackUserTestTransaction(t, tx, mock)

		require.ErrorIs(t, err, dbErr)
	})

	t.Run("Update unchanged value", func(t *testing.T) {
		repo, mock := setupUserRepositoryTest(t)
		tx := beginUserTestTransaction(t, repo.DB, mock)

		existingName := "Chintu"

		query := fmt.Sprintf(
			"UPDATE %s SET name = $1 WHERE id = $2",
			utils.USERS,
		)

		mock.ExpectExec(query).
			WithArgs(existingName, userID).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err := repo.UpdateUser(
			context.Background(),
			userID,
			dto.UpdateUserRequest{Name: &existingName},
			tx,
		)

		require.NoError(t, err)

		mock.ExpectCommit()
		require.NoError(t, tx.Commit())
	})

	tests := []struct {
		name        string
		dbErr       error
		expectedErr error
	}{
		{
			name: "Duplicate email",
			dbErr: &pgconn.PgError{
				Code:           "23505",
				ConstraintName: "users_email_key",
			},
			expectedErr: apperrors.ErrEmailAlreadyExists,
		},
		{
			name: "Duplicate phone",
			dbErr: &pgconn.PgError{
				Code:           "23505",
				ConstraintName: "users_phone_key",
			},
			expectedErr: apperrors.ErrPhoneAlreadyExists,
		},
		{
			name:  "Database failure",
			dbErr: errors.New("update failed"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, mock := setupUserRepositoryTest(t)
			tx := beginUserTestTransaction(t, repo.DB, mock)

			query := fmt.Sprintf(
				"UPDATE %s SET email = $1, phone = $2 WHERE id = $3",
				utils.USERS,
			)

			mock.ExpectExec(query).
				WithArgs("updated@example.com", phone, userID).
				WillReturnError(tt.dbErr)

			err := repo.UpdateUser(
				context.Background(),
				userID,
				dto.UpdateUserRequest{
					Email: &email,
					Phone: &phone,
				},
				tx,
			)

			rollbackUserTestTransaction(t, tx, mock)

			require.ErrorIs(t, err, tt.dbErr)

			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
			}
		})
	}
}
