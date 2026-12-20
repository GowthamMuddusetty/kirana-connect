package grocerylist

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// Creates an isolated repository and database mock.
func setupGroceryRepositoryTest(t *testing.T) (*GroceryRepository, sqlmock.Sqlmock) {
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

	return &GroceryRepository{DB: db}, mock
}

// Starts a transaction for repository tests.
func beginGroceryTestTransaction(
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

// Generates valid grocery test data.
func newTestGroceryItem() models.GroceryItem {
	return models.GroceryItem{
		ID:        uuid.NewString(),
		ItemName:  "Milk",
		Quantity:  2,
		Category:  "Dairy",
		AddedDate: time.Now().UTC(),
		Price:     60,
		UserID:    uuid.NewString(),
	}
}

// Returns columns in repository SELECT order.
func groceryColumns() []string {
	return []string{
		"id",
		"item_name",
		"quantity",
		"category",
		"added_date",
		"price",
		"user_id",
	}
}

// Creates a database row from a grocery item.
func groceryTestRows(item models.GroceryItem) *sqlmock.Rows {
	return sqlmock.NewRows(groceryColumns()).
		AddRow(
			item.ID,
			item.ItemName,
			item.Quantity,
			item.Category,
			item.AddedDate.In(time.FixedZone("IST", 19800)),
			item.Price,
			item.UserID,
		)
}

func TestGroceryRepository_Create(t *testing.T) {
	item := newTestGroceryItem()

	payload := dto.CreateGroceryRequest{
		ItemName: item.ItemName,
		Quantity: item.Quantity,
		Category: item.Category,
		Price:    item.Price,
	}

	query := `INSERT INTO grocery_list
		(item_name, quantity, category, price, user_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, added_date`

	t.Run("Success", func(t *testing.T) {
		repo, mock := setupGroceryRepositoryTest(t)
		tx := beginGroceryTestTransaction(t, repo.DB, mock)

		mock.ExpectQuery(query).
			WithArgs(
				payload.ItemName,
				payload.Quantity,
				payload.Category,
				payload.Price,
				item.UserID,
			).
			WillReturnRows(
				sqlmock.NewRows([]string{"id", "added_date"}).
					AddRow(item.ID, item.AddedDate.In(time.FixedZone("IST", 19800))),
			).
			RowsWillBeClosed()

		result, err := repo.Create(
			context.Background(), payload, item.UserID, tx,
		)

		require.NoError(t, err)

		mock.ExpectCommit()
		require.NoError(t, tx.Commit())

		// Verify actual database-generated values.
		require.Equal(t, item, result)
		require.NoError(t, uuid.Validate(result.ID))
	})

	t.Run("Database failure", func(t *testing.T) {
		repo, mock := setupGroceryRepositoryTest(t)
		tx := beginGroceryTestTransaction(t, repo.DB, mock)

		dbErr := errors.New("grocery insert failed")

		mock.ExpectQuery(query).
			WithArgs(
				payload.ItemName,
				payload.Quantity,
				payload.Category,
				payload.Price,
				item.UserID,
			).
			WillReturnError(dbErr)

		result, err := repo.Create(
			context.Background(), payload, item.UserID, tx,
		)

		mock.ExpectRollback()
		require.NoError(t, tx.Rollback())

		require.ErrorIs(t, err, dbErr)
		require.ErrorContains(t, err, "failed to create grocery item")
		require.Equal(t, models.GroceryItem{}, result)
	})
}

func TestGroceryRepository_List(t *testing.T) {
	item := newTestGroceryItem()

	query := `SELECT id, item_name, quantity, category,
		added_date, price, user_id
		FROM grocery_list
		WHERE user_id = $1`

	t.Run("Success", func(t *testing.T) {
		repo, mock := setupGroceryRepositoryTest(t)

		secondItem := newTestGroceryItem()
		secondItem.UserID = item.UserID
		secondItem.ItemName = "Rice"

		rows := groceryTestRows(item).
			AddRow(
				secondItem.ID,
				secondItem.ItemName,
				secondItem.Quantity,
				secondItem.Category,
				secondItem.AddedDate,
				secondItem.Price,
				secondItem.UserID,
			)

		mock.ExpectQuery(query).
			WithArgs(item.UserID).
			WillReturnRows(rows).
			RowsWillBeClosed()

		result, err := repo.List(
			context.Background(), item.UserID,
		)

		require.NoError(t, err)
		require.Equal(t, []models.GroceryItem{item, secondItem}, result)
	})

	t.Run("Empty result", func(t *testing.T) {
		repo, mock := setupGroceryRepositoryTest(t)

		mock.ExpectQuery(query).
			WithArgs(item.UserID).
			WillReturnRows(sqlmock.NewRows(groceryColumns())).
			RowsWillBeClosed()

		result, err := repo.List(
			context.Background(), item.UserID,
		)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Empty(t, result)
	})

	t.Run("Query failure", func(t *testing.T) {
		repo, mock := setupGroceryRepositoryTest(t)
		dbErr := errors.New("grocery query failed")

		mock.ExpectQuery(query).
			WithArgs(item.UserID).
			WillReturnError(dbErr)

		result, err := repo.List(
			context.Background(), item.UserID,
		)

		require.ErrorIs(t, err, dbErr)
		require.Nil(t, result)
	})

	t.Run("Row iteration failure", func(t *testing.T) {
		repo, mock := setupGroceryRepositoryTest(t)
		dbErr := errors.New("row iteration failed")

		rows := groceryTestRows(item).
			RowError(0, dbErr)

		mock.ExpectQuery(query).
			WithArgs(item.UserID).
			WillReturnRows(rows).
			RowsWillBeClosed()

		result, err := repo.List(
			context.Background(), item.UserID,
		)

		require.ErrorIs(t, err, dbErr)
		require.Nil(t, result)
	})

	t.Run("Scan and cleanup failure", func(t *testing.T) {
		repo, mock := setupGroceryRepositoryTest(t)
		closeErr := errors.New("failed to close rows")

		// A NULL ID cannot be scanned into a string.
		rows := sqlmock.NewRows(groceryColumns()).
			AddRow(
				nil,
				item.ItemName,
				item.Quantity,
				item.Category,
				item.AddedDate,
				item.Price,
				item.UserID,
			).
			CloseError(closeErr)

		mock.ExpectQuery(query).
			WithArgs(item.UserID).
			WillReturnRows(rows).
			RowsWillBeClosed()

		result, err := repo.List(
			context.Background(), item.UserID,
		)

		require.ErrorContains(t, err, "failed to scan grocery item")
		require.ErrorIs(t, err, closeErr)
		require.Nil(t, result)
	})
}

func TestGroceryRepository_GetByID(t *testing.T) {
	item := newTestGroceryItem()

	query := `SELECT id, item_name, quantity,
		category, added_date, price, user_id
		FROM grocery_list
		WHERE id = $1 AND user_id = $2`

	t.Run("Success", func(t *testing.T) {
		repo, mock := setupGroceryRepositoryTest(t)

		mock.ExpectQuery(query).
			WithArgs(item.ID, item.UserID).
			WillReturnRows(groceryTestRows(item)).
			RowsWillBeClosed()

		result, err := repo.GetByID(
			context.Background(), item.ID, item.UserID,
		)

		require.NoError(t, err)
		require.Equal(t, item, result)
	})

	t.Run("Not found for different user", func(t *testing.T) {
		repo, mock := setupGroceryRepositoryTest(t)
		anotherUserID := uuid.NewString()

		mock.ExpectQuery(query).
			WithArgs(item.ID, anotherUserID).
			WillReturnRows(sqlmock.NewRows(groceryColumns()))

		result, err := repo.GetByID(
			context.Background(), item.ID, anotherUserID,
		)

		require.ErrorIs(t, err, apperrors.ErrGroceryItemNotFound)
		require.Equal(t, models.GroceryItem{}, result)
	})

	t.Run("Database failure", func(t *testing.T) {
		repo, mock := setupGroceryRepositoryTest(t)
		dbErr := errors.New("grocery lookup failed")

		mock.ExpectQuery(query).
			WithArgs(item.ID, item.UserID).
			WillReturnError(dbErr)

		result, err := repo.GetByID(
			context.Background(), item.ID, item.UserID,
		)

		require.ErrorIs(t, err, dbErr)
		require.Equal(t, models.GroceryItem{}, result)
	})
}

func TestGroceryRepository_Update(t *testing.T) {
	item := newTestGroceryItem()

	newName := "Updated Milk"
	newQuantity := 4
	newCategory := "Beverages"
	newPrice := 0

	t.Run("Update single field", func(t *testing.T) {
		repo, mock := setupGroceryRepositoryTest(t)
		tx := beginGroceryTestTransaction(t, repo.DB, mock)

		query := `UPDATE grocery_list SET price = $1
			WHERE id = $2 AND user_id = $3`

		// A zero price is valid and must not be ignored.
		mock.ExpectExec(query).
			WithArgs(newPrice, item.ID, item.UserID).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err := repo.Update(
			context.Background(),
			item.ID,
			item.UserID,
			dto.UpdateGroceryRequest{Price: &newPrice},
			tx,
		)

		require.NoError(t, err)

		mock.ExpectCommit()
		require.NoError(t, tx.Commit())
	})

	t.Run("Update multiple fields", func(t *testing.T) {
		repo, mock := setupGroceryRepositoryTest(t)
		tx := beginGroceryTestTransaction(t, repo.DB, mock)

		query := `UPDATE grocery_list
			SET item_name = $1, quantity = $2, category = $3, price = $4
			WHERE id = $5 AND user_id = $6`

		mock.ExpectExec(query).
			WithArgs(
				newName,
				newQuantity,
				newCategory,
				newPrice,
				item.ID,
				item.UserID,
			).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err := repo.Update(
			context.Background(),
			item.ID,
			item.UserID,
			dto.UpdateGroceryRequest{
				ItemName: &newName,
				Quantity: &newQuantity,
				Category: &newCategory,
				Price:    &newPrice,
			},
			tx,
		)

		require.NoError(t, err)

		mock.ExpectCommit()
		require.NoError(t, tx.Commit())
	})

	t.Run("Empty payload", func(t *testing.T) {
		repo, mock := setupGroceryRepositoryTest(t)
		tx := beginGroceryTestTransaction(t, repo.DB, mock)

		err := repo.Update(
			context.Background(),
			item.ID,
			item.UserID,
			dto.UpdateGroceryRequest{},
			tx,
		)

		mock.ExpectRollback()
		require.NoError(t, tx.Rollback())

		require.ErrorContains(t, err, "no valid fields to update")
	})

	t.Run("Update unchanged value", func(t *testing.T) {
		repo, mock := setupGroceryRepositoryTest(t)
		tx := beginGroceryTestTransaction(t, repo.DB, mock)

		query := `UPDATE grocery_list SET price = $1
              WHERE id = $2 AND user_id = $3`

		mock.ExpectExec(query).
			WithArgs(item.Price, item.ID, item.UserID).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err := repo.Update(
			context.Background(),
			item.ID,
			item.UserID,
			dto.UpdateGroceryRequest{Price: &item.Price},
			tx,
		)

		require.NoError(t, err)

		mock.ExpectCommit()
		require.NoError(t, tx.Commit())
	})

	tests := []struct {
		name        string
		result      driver.Result
		dbErr       error
		expectedErr error
		message     string
	}{
		{
			name:        "Not found for different user",
			result:      sqlmock.NewResult(0, 0),
			expectedErr: apperrors.ErrGroceryItemNotFound,
		},
		{
			name:    "Unexpected affected rows",
			result:  sqlmock.NewResult(0, 2),
			message: "unexpected number of updated grocery rows",
		},
		{
			name:  "Database failure",
			dbErr: errors.New("grocery update failed"),
		},
		{
			name:        "RowsAffected failure",
			expectedErr: errors.New("cannot get affected rows"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, mock := setupGroceryRepositoryTest(t)
			tx := beginGroceryTestTransaction(t, repo.DB, mock)

			anotherUserID := uuid.NewString()

			query := `UPDATE grocery_list SET price = $1
				WHERE id = $2 AND user_id = $3`

			expectation := mock.ExpectExec(query).
				WithArgs(newPrice, item.ID, anotherUserID)

			switch {
			case tt.dbErr != nil:
				expectation.WillReturnError(tt.dbErr)

			case tt.result != nil:
				expectation.WillReturnResult(tt.result)

			default:
				expectation.WillReturnResult(
					sqlmock.NewErrorResult(tt.expectedErr),
				)
			}

			err := repo.Update(
				context.Background(),
				item.ID,
				anotherUserID,
				dto.UpdateGroceryRequest{Price: &newPrice},
				tx,
			)

			mock.ExpectRollback()
			require.NoError(t, tx.Rollback())

			require.Error(t, err)

			if tt.dbErr != nil {
				require.ErrorIs(t, err, tt.dbErr)
			}

			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
			}

			if tt.message != "" {
				require.ErrorContains(t, err, tt.message)
			}
		})
	}
}

func TestGroceryRepository_RemoveGroceryItem(t *testing.T) {
	item := newTestGroceryItem()

	query := `DELETE FROM grocery_list
		WHERE id = $1 AND user_id = $2`

	t.Run("Success", func(t *testing.T) {
		repo, mock := setupGroceryRepositoryTest(t)
		tx := beginGroceryTestTransaction(t, repo.DB, mock)

		mock.ExpectExec(query).
			WithArgs(item.ID, item.UserID).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err := repo.RemoveGroceryItem(
			context.Background(), item.ID, item.UserID, tx,
		)

		require.NoError(t, err)

		mock.ExpectCommit()
		require.NoError(t, tx.Commit())
	})

	tests := []struct {
		name        string
		result      driver.Result
		dbErr       error
		expectedErr error
		message     string
	}{
		{
			name:        "Not found for different user",
			result:      sqlmock.NewResult(0, 0),
			expectedErr: apperrors.ErrGroceryItemNotFound,
		},
		{
			name:    "Unexpected affected rows",
			result:  sqlmock.NewResult(0, 2),
			message: "unexpected number of deleted grocery rows",
		},
		{
			name:  "Database failure",
			dbErr: errors.New("grocery delete failed"),
		},
		{
			name:        "RowsAffected failure",
			expectedErr: errors.New("cannot get affected rows"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, mock := setupGroceryRepositoryTest(t)
			tx := beginGroceryTestTransaction(t, repo.DB, mock)

			anotherUserID := uuid.NewString()

			expectation := mock.ExpectExec(query).
				WithArgs(item.ID, anotherUserID)

			switch {
			case tt.dbErr != nil:
				expectation.WillReturnError(tt.dbErr)

			case tt.result != nil:
				expectation.WillReturnResult(tt.result)

			default:
				expectation.WillReturnResult(
					sqlmock.NewErrorResult(tt.expectedErr),
				)
			}

			err := repo.RemoveGroceryItem(
				context.Background(), item.ID, anotherUserID, tx,
			)

			mock.ExpectRollback()
			require.NoError(t, tx.Rollback())

			require.Error(t, err)

			if tt.dbErr != nil {
				require.ErrorIs(t, err, tt.dbErr)
			}

			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
			}

			if tt.message != "" {
				require.ErrorContains(t, err, tt.message)
			}
		})
	}
}
