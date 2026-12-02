package grocerylist

import (
	"context"
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGroceryRepository_Insert(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer func() { _ = db.Close() }()
	repo := &GroceryRepository{DB: db}

	payload := dto.CreateGroceryRequest{
		ItemName: "Milk", Quantity: 2, Category: "Dairy", Price: 60,
	}
	userID := "user-uuid-123"

	t.Run("Success", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(fmt.Sprintf("INSERT INTO %s", utils.GROCERY))).
			WithArgs(sqlmock.AnyArg(), payload.ItemName, payload.Quantity, payload.Category, sqlmock.AnyArg(), payload.Price, userID).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		tx, _ := db.Begin()
		item, err := repo.Create(payload, utils.GROCERY, userID, tx)
		_ = tx.Commit()

		assert.NoError(t, err)
		assert.Equal(t, payload.ItemName, item.ItemName)
		assert.Equal(t, userID, item.UserID)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("Failure - DB Error", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(fmt.Sprintf("INSERT INTO %s", utils.GROCERY))).
			WillReturnError(fmt.Errorf("insert failed"))
		mock.ExpectRollback()

		tx, _ := db.Begin()
		_, err := repo.Create(payload, utils.GROCERY, userID, tx)
		_ = tx.Rollback()

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to create record")
	})
}

func TestGroceryRepository_GetById(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer func() { _ = db.Close() }()
	repo := &GroceryRepository{DB: db}
	groceryID := "123e4567-e89b-42d3-a456-426614174000"
	userID := "123e4567-e89b-42d3-a456-426614174001"
	expectedQuery := "SELECT BIN_TO_UUID(id), item_name, quantity, category, added_date, price, BIN_TO_UUID(user_id) FROM grocery_list WHERE id = UUID_TO_BIN(?) AND user_id = UUID_TO_BIN(?)"

	t.Run("Success", func(t *testing.T) {
		rows := sqlmock.NewRows([]string{"id", "item_name", "quantity", "category", "added_date", "price", "user_id"}).
			AddRow(groceryID, "Milk", 2, "Dairy", time.Now(), 60, userID)

		mock.ExpectQuery(regexp.QuoteMeta(expectedQuery)).
			WithArgs(groceryID, userID).
			WillReturnRows(rows)

		item, err := repo.GetByID(context.Background(), groceryID, userID, []string{})

		assert.NoError(t, err)
		assert.Equal(t, groceryID, item.ID)
		assert.Equal(t, userID, item.UserID)
		assert.Equal(t, "Milk", item.ItemName)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("Not Found For Different User", func(t *testing.T) {
		mock.ExpectQuery(regexp.QuoteMeta(expectedQuery)).
			WithArgs(groceryID, userID).
			WillReturnRows(sqlmock.NewRows([]string{"id", "item_name", "quantity", "category", "added_date", "price", "user_id"}))

		_, err := repo.GetByID(context.Background(), groceryID, userID, []string{})

		assert.ErrorIs(t, err, apperrors.ErrGroceryItemNotFound)
		assert.EqualError(t, err, apperrors.ErrGroceryItemNotFound.Error())
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGroceryRepository_GetAllByUser(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer func() { _ = db.Close() }()
	repo := &GroceryRepository{DB: db}
	userID := "61626364-6566-6768-696a-6b6c6d6e6f70"
	ownedItemID := []byte("1234567890123456")
	ownedUserID := []byte("abcdefghijklmnop")
	rows := sqlmock.NewRows([]string{"id", "item_name", "quantity", "category", "added_date", "price", "user_id"}).
		AddRow(ownedItemID, "Milk", 2, "Dairy", time.Now(), 60, ownedUserID)

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT id, item_name, quantity, category, added_date, price, user_id FROM grocery_list WHERE user_id = UUID_TO_BIN(?)",
	)).
		WithArgs(userID).
		WillReturnRows(rows)

	items, err := repo.List(context.Background(), userID, utils.GROCERY, nil)

	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, "Milk", items[0].ItemName)
	assert.Equal(t, userID, items[0].UserID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGroceryRepository_UpdateGrocery(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer func() { _ = db.Close() }()
	repo := &GroceryRepository{DB: db}

	groceryID := "grocery-uuid"
	userID := "user-uuid"
	newPrice := 70
	payload := dto.UpdateGroceryRequest{Price: &newPrice}

	t.Run("Success", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(fmt.Sprintf("UPDATE %s", utils.GROCERY))).
			WithArgs(newPrice, groceryID, userID).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		tx, _ := db.Begin()
		err := repo.Update(groceryID, userID, payload, tx)
		_ = tx.Commit()

		assert.NoError(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("Not Found For Different User", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(fmt.Sprintf("UPDATE %s", utils.GROCERY))).
			WithArgs(newPrice, groceryID, userID).
			WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectRollback()

		tx, _ := db.Begin()
		err := repo.Update(groceryID, userID, payload, tx)
		_ = tx.Rollback()

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrGroceryItemNotFound)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGroceryRepository_DeleteGrocery(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer func() { _ = db.Close() }()
	repo := &GroceryRepository{DB: db}

	groceryID := "grocery-uuid"
	userID := "user-uuid"

	t.Run("Success", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(fmt.Sprintf("DELETE FROM %s", utils.GROCERY))).
			WithArgs(groceryID, userID).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		tx, _ := db.Begin()
		err := repo.RemoveGroceryItem(groceryID, userID, tx)
		_ = tx.Commit()

		assert.NoError(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("Not Found For Different User", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(fmt.Sprintf("DELETE FROM %s", utils.GROCERY))).
			WithArgs(groceryID, userID).
			WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectRollback()

		tx, _ := db.Begin()
		err := repo.RemoveGroceryItem(groceryID, userID, tx)
		_ = tx.Rollback()

		assert.Error(t, err)
		assert.ErrorIs(t, err, apperrors.ErrGroceryItemNotFound)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}
