package grocerylist

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/GowthamMuddusetty/grocery_shop/internal/types"
	"github.com/GowthamMuddusetty/grocery_shop/pkg/logger"
	"github.com/GowthamMuddusetty/grocery_shop/pkg/utils"

	"github.com/google/uuid"
)

type GroceryRepository struct {
	DB *sql.DB
}

func (repo *GroceryRepository) Insert(grocery_item types.GroceryItem, tableName string, tx *sql.Tx) (types.GroceryItem, error) {

	newUUID := uuid.New().String()
	// Convert time to IST
	loc, _ := time.LoadLocation("Asia/Kolkata")
	currentTime := time.Now().In(loc) // Get IST time

	// Format time to MySQL DATETIME format
	formattedTime := currentTime.Format("2006-01-02 15:04:05")

	// Manually extract struct fields (assuming GroceryItem has these fields)
	query := fmt.Sprintf("INSERT INTO %s (id, item_name, quantity, category, added_date, price) VALUES (UUID_TO_BIN(?), ?, ?, ?, ?, ?)", tableName)

	// Log the query (without values for security)
	logger.Logger.Println("Executing Query:", query)

	result, err := tx.Exec(query, newUUID, grocery_item.ItemName, grocery_item.Quantity, grocery_item.Category, formattedTime, grocery_item.Price)
	if err != nil {
		return types.GroceryItem{}, fmt.Errorf("failed to insert record: %v", err)
	}

	logger.Logger.Println("result: ", result)

	grocery_item.ID = newUUID
	grocery_item.AddedDate = currentTime

	return grocery_item, nil
}

func (repo *GroceryRepository) GetAll(tableName string, db_fields []string, tx *sql.Tx) ([]types.GroceryItem, error) {
	// Construct the dynamic query
	query := fmt.Sprintf("SELECT %v FROM %s", utils.ConstructDBColumns(db_fields), tableName)
	logger.Logger.Print(query)
	rows, err := tx.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch records: %v", err)
	}
	defer rows.Close()

	// Slice to hold the results
	var groceryItems []types.GroceryItem

	// Iterate over the rows
	for rows.Next() {
		var item types.GroceryItem
		var idBytes []byte      // Temporary variable to hold the binary UUID
		var addedDate time.Time // Scan into []byte first

		// Scan the row into the GroceryItem struct
		err := rows.Scan(
			&idBytes,
			&item.ItemName,
			&item.Quantity,
			&item.Category,
			&addedDate,
			&item.Price,
			&item.UserID,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		// Convert binary UUID to a readable format (if needed)
		item.ID = utils.ConvertBinaryToUUID(idBytes)

		item.AddedDate = addedDate

		groceryItems = append(groceryItems, item)
	}
	return groceryItems, nil
}

func (repo *GroceryRepository) GetById(groceryId string, db_fields []string, tx *sql.Tx) (types.GroceryItem, error) {
	query := fmt.Sprintf("SELECT %v FROM %s WHERE id = UUID_TO_BIN(?)", utils.ConstructDBColumns(db_fields), utils.GROCERY)
	logger.Logger.Print(query)

	rows, err := tx.Query(query, groceryId)
	if err != nil {
		return types.GroceryItem{}, fmt.Errorf("failed to fetch records: %v", err)
	}
	defer rows.Close()

	var groceryItem types.GroceryItem

	for rows.Next() {
		var idBytes []byte
		var addedDate time.Time

		err := rows.Scan(
			&idBytes,
			&groceryItem.ItemName,
			&groceryItem.Quantity,
			&groceryItem.Category,
			&addedDate,
			&groceryItem.Price,
			&groceryItem.UserID,
		)
		if err != nil {
			return types.GroceryItem{}, fmt.Errorf("failed to scan row: %v", err)
		}

		groceryItem.ID = utils.ConvertBinaryToUUID(idBytes)

		groceryItem.AddedDate = addedDate
	}
	return groceryItem, nil
}

func (repo *GroceryRepository) UpdateGrocery(groceryId string, payload map[string]interface{}, tx *sql.Tx) error {

	allowedFields := map[string]bool{
		"item_name": true,
		"quantity":  true,
		"category":  true,
		"price":     true,
		"user_id":   true,
	}

	setClause := []string{}
	values := []interface{}{}

	for field, value := range payload {
		if !allowedFields[field] {
			continue
		}
		setClause = append(setClause, fmt.Sprintf("%s = ?", field))
		values = append(values, value)
	}

	if len(setClause) == 0 {
        return fmt.Errorf("no valid fields to update")
    }

	values = append(values, groceryId)

	query := fmt.Sprintf("UPDATE %s SET %s WHERE id = UUID_TO_BIN(?)", utils.GROCERY, strings.Join(setClause, ", "))

	logger.Logger.Print(query)

	res, err := tx.Exec(query, values...)
	if err != nil {
		return fmt.Errorf("failed to update grocery item: %v", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}

	if rows != 1 {
		return fmt.Errorf("no grocery item updated for id: %s", groceryId)
	}

	return nil
}
