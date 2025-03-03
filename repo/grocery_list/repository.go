package grocerylist

import (
	"database/sql"
	"fmt"
	"grocery/common"
	"grocery/model"
	"log"
	"time"
)

type GroceryRepository struct {
	DB *sql.DB
}

func (repo *GroceryRepository) Insert(grocery_item model.GroceryItem, tableName string, tx *sql.Tx) error {

	// Manually extract struct fields (assuming GroceryItem has these fields)
	query := fmt.Sprintf("INSERT INTO %s (item_name, quantity,category) VALUES (?, ?, ?)", tableName)

	// Log the query (without values for security)
	log.Println("Executing Query:", query)

	result, err := tx.Exec(query, grocery_item.ItemName, grocery_item.Quantity, grocery_item.Category)
	if err != nil {
		_ = tx.Rollback() // Rollback on failure
		return fmt.Errorf("failed to insert record: %v", err)
	}

	rowsAffected, _ := result.RowsAffected()
	common.Logger.Printf("Record inserted successfully, Rows Affected: %d", rowsAffected)

	return nil
}

func (repo *GroceryRepository) GetAll(tableName string, db_fields []string, tx *sql.Tx) ([]model.GroceryItem, error) {
	// Construct the dynamic query
	query := fmt.Sprintf("SELECT %v FROM %s", common.ConstructDBColumns(db_fields), tableName)
	common.Logger.Print(query) // Use Logger.Print instead of Logger.Printf
	rows, err := tx.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch records: %v", err)
	}
	defer rows.Close()

	// Slice to hold the results
	var groceryItems []model.GroceryItem

	// Iterate over the rows
	for rows.Next() {
		var item model.GroceryItem
		var idBytes []byte        // Temporary variable to hold the binary UUID
		var addedDateBytes []byte // Scan into []byte first

		// Scan the row into the GroceryItem struct
		err := rows.Scan(
			&idBytes,
			&item.ItemName,
			&item.Quantity,
			&item.Category,
			&addedDateBytes,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		// Convert binary UUID to a readable format (if needed)
		item.ID = common.ConvertBinaryToUUID(idBytes)

		// Convert the raw added_date value to time.Time
		addedDate, err := time.Parse("2006-01-02 15:04:05", string(addedDateBytes))
		if err != nil {
			return nil, fmt.Errorf("failed to parse added_date: %v", err)
		}
		item.AddedDate = addedDate

		groceryItems = append(groceryItems, item)
	}
	return groceryItems, nil
}

func (repo *GroceryRepository) GetById(groceryId string, db_fields []string, tx *sql.Tx) (model.GroceryItem, error) {
	query := fmt.Sprintf("SELECT %v FROM %s WHERE id = UUID_TO_BIN(?)", common.ConstructDBColumns(db_fields), common.GROCERY)
	common.Logger.Print(query)

	rows, err := tx.Query(query, groceryId)
	if err != nil {
		return model.GroceryItem{}, fmt.Errorf("failed to fetch records: %v", err)
	}
	defer rows.Close()

	var groceryItem model.GroceryItem

	for rows.Next() {
		var idBytes []byte
		var addedDateBytes []byte

		err := rows.Scan(
			&idBytes,
			&groceryItem.ItemName,
			&groceryItem.Quantity,
			&groceryItem.Category,
			&addedDateBytes,
		)
		if err != nil {
			return model.GroceryItem{}, fmt.Errorf("failed to scan row: %v", err)
		}

		groceryItem.ID = common.ConvertBinaryToUUID(idBytes)

		addedDate, err := time.Parse("2006-01-02 15:04:05", string(addedDateBytes))
		if err != nil {
			return model.GroceryItem{}, fmt.Errorf("failed to parse added_date: %v", err)
		}
		groceryItem.AddedDate = addedDate
	}
	return groceryItem, nil
}

func (repo *GroceryRepository) UpdateGrocery(filters map[string]interface{}, tx *sql.Tx) error{
	return nil
}