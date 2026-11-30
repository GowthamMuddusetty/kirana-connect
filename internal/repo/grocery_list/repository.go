package grocerylist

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
	"github.com/GowthamMuddusetty/kirana-connect/pkg/logger"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/utils"

	"github.com/google/uuid"
)

type GroceryRepository struct {
	DB *sql.DB
}

func (repo *GroceryRepository) Insert(grocery_item dto.CreateGroceryRequest, tableName string, userID string, tx *sql.Tx) (models.GroceryItem, error) {
	newUUID := uuid.New().String()
	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		loc = time.UTC
	}
	currentTime := time.Now().In(loc)
	formattedTime := currentTime.Format("2006-01-02 15:04:05")

	query := fmt.Sprintf(
		"INSERT INTO %s (id, item_name, quantity, category, added_date, price, user_id) VALUES (UUID_TO_BIN(?), ?, ?, ?, ?, ?, UUID_TO_BIN(?))",
		tableName,
	)

	_, err = tx.Exec(query, newUUID, grocery_item.ItemName, grocery_item.Quantity, grocery_item.Category, formattedTime, grocery_item.Price, userID)
	if err != nil {
		return models.GroceryItem{}, fmt.Errorf("failed to insert record: %w", err)
	}

	return models.GroceryItem{
		ID:        newUUID,
		ItemName:  grocery_item.ItemName,
		Quantity:  grocery_item.Quantity,
		Category:  grocery_item.Category,
		AddedDate: currentTime,
		Price:     grocery_item.Price,
		UserID:    userID,
	}, nil
}

func (repo *GroceryRepository) GetAll(ctx context.Context, userID string, tableName string, db_fields []string) ([]models.GroceryItem, error) {
	query := `SELECT id, item_name, quantity, category,
                 added_date, price, user_id
          FROM grocery_list
          WHERE user_id = UUID_TO_BIN(?)`

	rows, err := repo.DB.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch records: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Logger.Errorf("failed to close rows: %v", err)
		}
	}()

	groceryItems := make([]models.GroceryItem, 0)

	for rows.Next() {
		var item models.GroceryItem
		var idBytes, userIDBytes []byte
		var addedDate time.Time

		err := rows.Scan(
			&idBytes,
			&item.ItemName,
			&item.Quantity,
			&item.Category,
			&addedDate,
			&item.Price,
			&userIDBytes,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		item.ID = utils.ConvertBinaryToUUID(idBytes)
		item.UserID = utils.ConvertBinaryToUUID(userIDBytes)
		item.AddedDate = addedDate
		groceryItems = append(groceryItems, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to fetch records: %w", err)
	}

	return groceryItems, nil
}

func (repo *GroceryRepository) GetById(ctx context.Context, groceryId string, userID string, dbFields []string) (models.GroceryItem, error) {
	query := fmt.Sprintf(
		"SELECT %v FROM %s WHERE id = UUID_TO_BIN(?) AND user_id = UUID_TO_BIN(?)",
		utils.ConstructDBColumns(dbFields),
		utils.GROCERY,
	)
	logger.Logger.Debug(query)

	var groceryItem models.GroceryItem
	var idBytes, userIDBytes []byte
	var addedDate time.Time

	err := repo.DB.QueryRowContext(ctx, query, groceryId, userID).Scan(
		&idBytes,
		&groceryItem.ItemName,
		&groceryItem.Quantity,
		&groceryItem.Category,
		&addedDate,
		&groceryItem.Price,
		&userIDBytes,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return models.GroceryItem{}, apperrors.ErrGroceryItemNotFound
	}
	if err != nil {
		return models.GroceryItem{}, fmt.Errorf("failed to fetch record: %w", err)
	}

	groceryItem.ID = utils.ConvertBinaryToUUID(idBytes)
	groceryItem.UserID = utils.ConvertBinaryToUUID(userIDBytes)
	groceryItem.AddedDate = addedDate

	return groceryItem, nil
}

func (repo *GroceryRepository) UpdateGrocery(groceryId string, userID string, payload dto.UpdateGroceryRequest, tx *sql.Tx) error {
	setClause := []string{}
	values := []any{}

	if payload.ItemName != nil {
		setClause = append(setClause, "item_name = ?")
		values = append(values, *payload.ItemName)
	}
	if payload.Quantity != nil {
		setClause = append(setClause, "quantity = ?")
		values = append(values, *payload.Quantity)
	}
	if payload.Category != nil {
		setClause = append(setClause, "category = ?")
		values = append(values, *payload.Category)
	}
	if payload.Price != nil {
		setClause = append(setClause, "price = ?")
		values = append(values, *payload.Price)
	}

	if len(setClause) == 0 {
		return fmt.Errorf("no valid fields to update")
	}

	values = append(values, groceryId, userID)

	query := fmt.Sprintf(
		"UPDATE %s SET %s WHERE id = UUID_TO_BIN(?) AND user_id = UUID_TO_BIN(?)",
		utils.GROCERY,
		strings.Join(setClause, ", "),
	)
	logger.Logger.Debug(query)

	res, err := tx.Exec(query, values...)
	if err != nil {
		return fmt.Errorf("failed to update grocery item: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows != 1 {
		return apperrors.ErrGroceryItemNotFound
	}

	return nil
}

func (repo *GroceryRepository) DeleteGrocery(groceryId string, userID string, tx *sql.Tx) error {
	query := fmt.Sprintf(
		"DELETE FROM %s WHERE id = UUID_TO_BIN(?) AND user_id = UUID_TO_BIN(?)",
		utils.GROCERY,
	)
	logger.Logger.Debug(query)

	res, err := tx.Exec(query, groceryId, userID)
	if err != nil {
		return fmt.Errorf("failed to delete grocery item: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows != 1 {
		return apperrors.ErrGroceryItemNotFound
	}

	return nil
}
