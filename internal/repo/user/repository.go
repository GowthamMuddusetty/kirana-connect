package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/utils"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserRepository struct {
	DB *sql.DB
}

func (repo *UserRepository) Insert(payload dto.CreateUserRequest, tx *sql.Tx) (models.User, error) {
	newUUID := uuid.New().String()

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(payload.Password), bcrypt.DefaultCost)
	if err != nil {
		return models.User{}, fmt.Errorf("failed to hash password: %w", err)
	}

	query := fmt.Sprintf(
		"INSERT INTO %s (id, name, email, phone, password_hash) VALUES (UUID_TO_BIN(?), ?, ?, ?, ?)",
		utils.USERS,
	)

	_, err = tx.Exec(query, newUUID, payload.Name, payload.Email, payload.Phone, string(hashedPassword))
	if err != nil {
		return models.User{}, fmt.Errorf("failed to insert user: %w", err)
	}

	return models.User{
		ID:        newUUID,
		Name:      payload.Name,
		Email:     payload.Email,
		Phone:     payload.Phone,
		Status:    models.UserStatusActive,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}, nil
}

func (repo *UserRepository) GetAll(ctx context.Context) ([]models.User, error) {
	query := fmt.Sprintf(
		"SELECT BIN_TO_UUID(id), name, email, phone, status, created_at, updated_at FROM %s",
		utils.USERS,
	)

	rows, err := repo.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch users: %w", err)
	}
	defer func() { _ = rows.Close() }()

	users := make([]models.User, 0)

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
		"SELECT BIN_TO_UUID(id), name, email, phone, status, created_at, updated_at FROM %s WHERE id = UUID_TO_BIN(?)",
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
	query := fmt.Sprintf(
		`SELECT
			BIN_TO_UUID(id),
			name,
			email,
			phone,
			password_hash,
			status,
			created_at,
			updated_at
		FROM %s
		WHERE email = ?`,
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

func (repo *UserRepository) UpdateUser(userID string, payload dto.UpdateUserRequest, tx *sql.Tx) error {
	setClause := []string{}
	values := []any{}

	if payload.Name != nil {
		setClause = append(setClause, "name = ?")
		values = append(values, *payload.Name)
	}
	if payload.Email != nil {
		setClause = append(setClause, "email = ?")
		values = append(values, *payload.Email)
	}
	if payload.Phone != nil {
		setClause = append(setClause, "phone = ?")
		values = append(values, *payload.Phone)
	}

	if len(setClause) == 0 {
		return fmt.Errorf("no valid fields to update")
	}

	values = append(values, userID)

	query := fmt.Sprintf(
		"UPDATE %s SET %s WHERE id = UUID_TO_BIN(?)",
		utils.USERS,
		strings.Join(setClause, ", "),
	)

	res, err := tx.Exec(query, values...)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows != 1 {
		return fmt.Errorf("no user found for id: %s", userID)
	}

	return nil
}

func (repo *UserRepository) DeleteUser(userID string, tx *sql.Tx) error {
	query := fmt.Sprintf("DELETE FROM %s WHERE id = UUID_TO_BIN(?)", utils.USERS)

	res, err := tx.Exec(query, userID)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows != 1 {
		return fmt.Errorf("no user found for id: %s", userID)
	}

	return nil
}
