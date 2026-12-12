package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type UserRepository struct {
	DB *sql.DB
}

func (repo *UserRepository) Insert(ctx context.Context, payload dto.CreateUserRequest, tx *sql.Tx) (models.User, error) {
	newUUID := uuid.New().String()
	payload.Email = strings.ToLower(payload.Email)

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(payload.Password), bcrypt.DefaultCost)
	if err != nil {
		return models.User{}, fmt.Errorf("failed to hash password: %w", err)
	}

	query := fmt.Sprintf(
		`INSERT INTO %s (id, name, email, phone, password_hash)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING status, created_at, updated_at`,
		utils.USERS,
	)

	var user models.User

	err = tx.QueryRowContext(ctx,
		query,
		newUUID,
		payload.Name,
		payload.Email,
		payload.Phone,
		string(hashedPassword),
	).Scan(
		&user.Status,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return models.User{}, fmt.Errorf("failed to insert user: %w", mapUserDBError(err))
	}
	return models.User{
		ID:        newUUID,
		Name:      payload.Name,
		Email:     payload.Email,
		Phone:     payload.Phone,
		Status:    user.Status,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

func (repo *UserRepository) GetAll(ctx context.Context) (users []models.User, runErr error) {
	query := fmt.Sprintf(
		`SELECT id, name, email, phone, status, created_at, updated_at
		FROM %s`,
		utils.USERS,
	)

	rows, err := repo.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch users: %w", err)
	}

	// Preserve any error that occurs while closing database rows.
	defer func() {
		if err := rows.Close(); err != nil {
			runErr = errors.Join(
				runErr,
				fmt.Errorf("closing user rows: %w", err),
			)
		}
	}()

	users = make([]models.User, 0)

	for rows.Next() {
		var u models.User
		err := rows.Scan(
			&u.ID,
			&u.Name,
			&u.Email,
			&u.Phone,
			&u.Status,
			&u.CreatedAt,
			&u.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user row: %w", err)
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to fetch users: %w", err)
	}

	return users, nil
}

func (repo *UserRepository) GetById(ctx context.Context, userID string) (models.User, error) {
	query := fmt.Sprintf(
		`SELECT id, name, email, phone, status, created_at, updated_at
		FROM %s WHERE id = $1`,
		utils.USERS,
	)

	var u models.User
	err := repo.DB.QueryRowContext(ctx, query, userID).Scan(
		&u.ID,
		&u.Name,
		&u.Email,
		&u.Phone,
		&u.Status,
		&u.CreatedAt,
		&u.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, fmt.Errorf("%w: %s", apperrors.ErrUserNotFound, userID)
	}

	if err != nil {
		return models.User{}, fmt.Errorf("failed to fetch user: %w", err)
	}

	return u, nil
}

func (repo *UserRepository) GetByEmail(ctx context.Context, email string) (models.User, error) {
	email = strings.ToLower(email)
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

	var user models.User

	err := repo.DB.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Phone,
		&user.PasswordHash,
		&user.Status,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, fmt.Errorf("%w", apperrors.ErrUserNotFound)
	}

	if err != nil {
		return models.User{}, fmt.Errorf("failed to fetch user: %w", err)
	}

	return user, nil
}

func (repo *UserRepository) UpdateUser(ctx context.Context, userID string, payload dto.UpdateUserRequest, tx *sql.Tx) error {
	setClause := []string{}
	values := []any{}

	if payload.Name != nil {
		values = append(values, *payload.Name)
		setClause = append(setClause, fmt.Sprintf("name = $%d", len(values)))
	}

	if payload.Email != nil {
		values = append(values, strings.ToLower(*payload.Email))
		setClause = append(setClause, fmt.Sprintf("email = $%d", len(values)))
	}

	if payload.Phone != nil {
		values = append(values, *payload.Phone)
		setClause = append(setClause, fmt.Sprintf("phone = $%d", len(values)))
	}

	if len(setClause) == 0 {
		return fmt.Errorf("no valid fields to update")
	}

	values = append(values, userID)

	query := fmt.Sprintf(
		"UPDATE %s SET %s WHERE id = $%d",
		utils.USERS,
		strings.Join(setClause, ", "),
		len(values),
	)

	res, err := tx.ExecContext(ctx, query, values...)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", mapUserDBError(err))
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("%w: %s", apperrors.ErrUserNotFound, userID)
	}

	if rows != 1 {
		return fmt.Errorf("unexpected number of updated user rows: %d", rows)
	}

	return nil
}

// Maps PostgreSQL unique constraint violations to application errors.
func mapUserDBError(err error) error {
	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "users_email_key":
			return errors.Join(apperrors.ErrEmailAlreadyExists, err)

		case "users_phone_key":
			return errors.Join(apperrors.ErrPhoneAlreadyExists, err)
		}
	}

	return err
}
