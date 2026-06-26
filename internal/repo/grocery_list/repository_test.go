package grocerylist

import (
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/GowthamMuddusetty/grocery_shop/internal/dto"
	"github.com/GowthamMuddusetty/grocery_shop/pkg/utils"
	"github.com/stretchr/testify/assert"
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
		item, err := repo.Insert(payload, utils.GROCERY, userID, tx)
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
		_, err := repo.Insert(payload, utils.GROCERY, userID, tx)
		_ = tx.Rollback()

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to insert record")
	})
}

func TestGroceryRepository_GetById(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer func() { _ = db.Close() }()
	repo := &GroceryRepository{DB: db}
	groceryID := "grocery-uuid"
	userID := "user-uuid"

	t.Run("Success", func(t *testing.T) {
		// Note: Binary UUIDs are simulated as byte slices
		rows := sqlmock.NewRows([]string{"id", "item_name", "quantity", "category", "added_date", "price", "user_id"}).
			AddRow([]byte(groceryID), "Milk", 2, "Dairy", time.Now(), 60, []byte(userID))

		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta("SELECT")).
			WithArgs(groceryID, userID).
			WillReturnRows(rows)

		tx, _ := db.Begin()
		item, err := repo.GetById(groceryID, userID, []string{}, tx)

		assert.NoError(t, err)
		assert.Equal(t, "Milk", item.ItemName)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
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
		err := repo.UpdateGrocery(groceryID, userID, payload, tx)
		_ = tx.Commit()

		assert.NoError(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("Failure - Not Found", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(fmt.Sprintf("UPDATE %s", utils.GROCERY))).
			WithArgs(newPrice, groceryID, userID).
			WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectRollback()

		tx, _ := db.Begin()
		err := repo.UpdateGrocery(groceryID, userID, payload, tx)
		_ = tx.Rollback()

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "grocery item not found")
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
		err := repo.DeleteGrocery(groceryID, userID, tx)
		_ = tx.Commit()

		assert.NoError(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("Failure - Not Found", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(fmt.Sprintf("DELETE FROM %s", utils.GROCERY))).
			WithArgs(groceryID, userID).
			WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectRollback()

		tx, _ := db.Begin()
		err := repo.DeleteGrocery(groceryID, userID, tx)
		_ = tx.Rollback()

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "grocery item not found")
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}
