package user

import (
	"context"
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestUserRepository_Insert(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer func() { _ = db.Close() }()
	repo := &UserRepository{DB: db}

	payload := dto.CreateUserRequest{
		Name: "Chintu", Email: "c@test.com", Phone: "123", Password: "password123",
	}

	t.Run("Success", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(fmt.Sprintf("INSERT INTO %s", utils.USERS))).
			WithArgs(sqlmock.AnyArg(), payload.Name, payload.Email, payload.Phone, sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		tx, _ := db.Begin()
		user, err := repo.Insert(payload, tx)
		_ = tx.Commit()

		assert.NoError(t, err)
		assert.Equal(t, models.UserStatusActive, user.Status)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("Failure - DB Error", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(fmt.Sprintf("INSERT INTO %s", utils.USERS))).
			WillReturnError(fmt.Errorf("query error"))
		mock.ExpectRollback()

		tx, _ := db.Begin()
		_, err := repo.Insert(payload, tx)
		_ = tx.Rollback()

		assert.Error(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestUserRepository_GetById(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer func() { _ = db.Close() }()
	repo := &UserRepository{DB: db}
	userID := "uuid-123"

	t.Run("Success", func(t *testing.T) {
		rows := sqlmock.NewRows([]string{"id", "name", "email", "phone", "status", "created_at", "updated_at"}).
			AddRow(userID, "Chintu", "c@test.com", "123", models.UserStatusActive, time.Now(), time.Now())

		mock.ExpectQuery(regexp.QuoteMeta(fmt.Sprintf("SELECT BIN_TO_UUID(id), name, email, phone, status, created_at, updated_at FROM %s", utils.USERS))).
			WithArgs(userID).
			WillReturnRows(rows)

		user, err := repo.GetById(context.Background(), userID)

		assert.NoError(t, err)
		assert.Equal(t, userID, user.ID)
		assert.Equal(t, models.UserStatusActive, user.Status)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestUserRepository_DeleteUser(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer func() { _ = db.Close() }()
	repo := &UserRepository{DB: db}
	userID := "uuid-123"

	t.Run("Success", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(fmt.Sprintf("DELETE FROM %s", utils.USERS))).
			WithArgs(userID).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		tx, _ := db.Begin()
		err := repo.DeleteUser(userID, tx)
		_ = tx.Commit()

		assert.NoError(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}
