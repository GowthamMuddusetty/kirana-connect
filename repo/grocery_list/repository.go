package grocerylist

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/GowthamMuddusetty/grocery_shop/common"
	"github.com/GowthamMuddusetty/grocery_shop/types"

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
	query := fmt.Sprintf("INSERT INTO %s (id, item_name, quantity, category, added_date) VALUES (UUID_TO_BIN(?), ?, ?, ?, ?)", tableName)

	// Log the query (without values for security)
	common.Logger.Println("Executing Query:", query)

	result, err := tx.Exec(query, newUUID, grocery_item.ItemName, grocery_item.Quantity, grocery_item.Category, formattedTime)
	if err != nil {
		return types.GroceryItem{}, fmt.Errorf("failed to insert record: %v", err)
	}

	common.Logger.Println("result: ", result)

	// Convert before returning
	insertedGrocery := types.GroceryItem{
		ID:        newUUID,
		ItemName:  grocery_item.ItemName,
		Quantity:  grocery_item.Quantity,
		Category:  grocery_item.Category,
		AddedDate: currentTime.In(loc), // Ensure IST before returning
	}

	return insertedGrocery, nil
}

func (repo *GroceryRepository) GetAll(tableName string, db_fields []string, tx *sql.Tx) ([]types.GroceryItem, error) {
	// Construct the dynamic query
	query := fmt.Sprintf("SELECT %v FROM %s", common.ConstructDBColumns(db_fields), tableName)
	common.Logger.Print(query) // Use Logger.Print instead of Logger.Printf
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

func (repo *GroceryRepository) GetById(groceryId string, db_fields []string, tx *sql.Tx) (types.GroceryItem, error) {
	query := fmt.Sprintf("SELECT %v FROM %s WHERE id = UUID_TO_BIN(?)", common.ConstructDBColumns(db_fields), common.GROCERY)
	common.Logger.Print(query)

	rows, err := tx.Query(query, groceryId)
	if err != nil {
		return types.GroceryItem{}, fmt.Errorf("failed to fetch records: %v", err)
	}
	defer rows.Close()

	var groceryItem types.GroceryItem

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
			return types.GroceryItem{}, fmt.Errorf("failed to scan row: %v", err)
		}

		groceryItem.ID = common.ConvertBinaryToUUID(idBytes)

		addedDate, err := time.Parse("2006-01-02 15:04:05", string(addedDateBytes))
		if err != nil {
			return types.GroceryItem{}, fmt.Errorf("failed to parse added_date: %v", err)
		}
		groceryItem.AddedDate = addedDate
	}
	return groceryItem, nil
}

func (repo *GroceryRepository) UpdateGrocery(groceryId string, payload map[string]interface{}, tx *sql.Tx) error {
	setClause := []string{}
	values := []interface{}{}

	for field, value := range payload {
		setClause = append(setClause, fmt.Sprintf("%s = ?", field))
		values = append(values, value)
	}
	values = append(values, groceryId)

	query := fmt.Sprintf("UPDATE %s SET %s WHERE id = UUID_TO_BIN(?)", common.GROCERY, strings.Join(setClause, ", "))

	common.Logger.Print(query)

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
