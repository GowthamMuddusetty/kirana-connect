package grocerylist

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
)

type GroceryRepository struct {
	DB *sql.DB
}

func (repo *GroceryRepository) Create(
	ctx context.Context,
	groceryItem dto.CreateGroceryRequest,
	userID string,
	tx *sql.Tx,
) (models.GroceryItem, error) {
	query := `INSERT INTO grocery_list
		(item_name, quantity, category, price, user_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, added_date`

	var item models.GroceryItem

	err := tx.QueryRowContext(
		ctx,
		query,
		groceryItem.ItemName,
		groceryItem.Quantity,
		groceryItem.Category,
		groceryItem.Price,
		userID,
	).Scan(
		&item.ID,
		&item.AddedDate,
	)

	if err != nil {
		return models.GroceryItem{}, fmt.Errorf("failed to create grocery item: %w", err)
	}

	item.ItemName = groceryItem.ItemName
	item.Quantity = groceryItem.Quantity
	item.Category = groceryItem.Category
	item.Price = groceryItem.Price
	item.UserID = userID
	item.AddedDate = item.AddedDate.UTC()

	return item, nil
}

func (repo *GroceryRepository) List(
	ctx context.Context,
	userID string,
) (groceryItems []models.GroceryItem, runErr error) {
	query := `SELECT id, item_name, quantity, category,
		added_date, price, user_id
		FROM grocery_list
		WHERE user_id = $1`

	rows, err := repo.DB.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch grocery items: %w", err)
	}

	// Preserve any error that occurs while closing rows.
	defer func() {
		if err := rows.Close(); err != nil {
			runErr = errors.Join(
				runErr,
				fmt.Errorf("failed to close grocery rows: %w", err),
			)
		}
	}()

	groceryItems = make([]models.GroceryItem, 0)

	for rows.Next() {
		var item models.GroceryItem

		err := rows.Scan(
			&item.ID,
			&item.ItemName,
			&item.Quantity,
			&item.Category,
			&item.AddedDate,
			&item.Price,
			&item.UserID,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan grocery item: %w", err)
		}
		item.AddedDate = item.AddedDate.UTC()

		groceryItems = append(groceryItems, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate grocery rows: %w", err)
	}

	return groceryItems, nil
}

func (repo *GroceryRepository) GetByID(
	ctx context.Context,
	groceryID string,
	userID string,
) (models.GroceryItem, error) {
	query := `SELECT id, item_name, quantity,
		category, added_date, price, user_id
		FROM grocery_list
		WHERE id = $1 AND user_id = $2`

	var item models.GroceryItem

	err := repo.DB.QueryRowContext(ctx, query, groceryID, userID).Scan(
		&item.ID,
		&item.ItemName,
		&item.Quantity,
		&item.Category,
		&item.AddedDate,
		&item.Price,
		&item.UserID,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return models.GroceryItem{}, apperrors.ErrGroceryItemNotFound
	}

	if err != nil {
		return models.GroceryItem{}, fmt.Errorf("failed to fetch grocery item: %w", err)
	}

	item.AddedDate = item.AddedDate.UTC()
	return item, nil
}

func (repo *GroceryRepository) Update(
	ctx context.Context,
	groceryID string,
	userID string,
	payload dto.UpdateGroceryRequest,
	tx *sql.Tx,
) error {
	setClause := []string{}
	values := []any{}

	if payload.ItemName != nil {
		values = append(values, *payload.ItemName)
		setClause = append(setClause, fmt.Sprintf("item_name = $%d", len(values)))
	}

	if payload.Quantity != nil {
		values = append(values, *payload.Quantity)
		setClause = append(setClause, fmt.Sprintf("quantity = $%d", len(values)))
	}

	if payload.Category != nil {
		values = append(values, *payload.Category)
		setClause = append(setClause, fmt.Sprintf("category = $%d", len(values)))
	}

	if payload.Price != nil {
		values = append(values, *payload.Price)
		setClause = append(setClause, fmt.Sprintf("price = $%d", len(values)))
	}

	if len(setClause) == 0 {
		return fmt.Errorf("no valid fields to update")
	}

	values = append(values, groceryID, userID)

	query := fmt.Sprintf(
		"UPDATE grocery_list SET %s WHERE id = $%d AND user_id = $%d",
		strings.Join(setClause, ", "),
		len(values)-1,
		len(values),
	)

	res, err := tx.ExecContext(ctx, query, values...)
	if err != nil {
		return fmt.Errorf("failed to update grocery item: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return apperrors.ErrGroceryItemNotFound
	}

	if rows != 1 {
		return fmt.Errorf("unexpected number of updated grocery rows: %d", rows)
	}

	return nil
}

func (repo *GroceryRepository) RemoveGroceryItem(
	ctx context.Context,
	groceryID string,
	userID string,
	tx *sql.Tx,
) error {
	query := `DELETE FROM grocery_list
		WHERE id = $1 AND user_id = $2`

	res, err := tx.ExecContext(ctx, query, groceryID, userID)
	if err != nil {
		return fmt.Errorf("failed to delete grocery item: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return apperrors.ErrGroceryItemNotFound
	}

	if rows != 1 {
		return fmt.Errorf("unexpected number of deleted grocery rows: %d", rows)
	}

	return nil
}
