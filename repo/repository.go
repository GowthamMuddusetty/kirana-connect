package repo

import (
	"database/sql"
	"fmt"
	"grocery/common"
)

type Repository struct {
	DB *sql.DB
}

func (repo *Repository) Insert(payload map[string]interface{}) error {
	query := `INSERT INTO grocery_list (item_name, quantity, category) VALUES (?, ?, ?)`
	common.Logger.Println("Executing Query:", query)
	result, err := repo.DB.Exec(query, payload["item_name"], payload["quantity"], payload["category"])
	if err != nil {
		// common.Logger.Fatalf("failed to insert record: %v", err)
		return fmt.Errorf("failed to insert record: %v", err)
	}

	rowsAffected, _ := result.RowsAffected()
	common.Logger.Printf("Record inserted successfully, Rows Affected: %d", rowsAffected)

	return nil
}

func (repo *Repository) GetAll() ([]map[string]interface{}, error) {
	query := `SELECT bin_to_uuid(id), item_name, quantity, category, added_date FROM grocery_list`
	rows, err := repo.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch records: %v", err)
	}
	defer rows.Close()

	var items []map[string]interface{}

	for rows.Next() {
		var id, itemName, category string
		var quantity int
		var addedDate string

		if err := rows.Scan(&id, &itemName, &quantity, &category, &addedDate); err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		item := map[string]interface{}{
			"id":         id,
			"item_name":  itemName,
			"quantity":   quantity,
			"category":   category,
			"added_date": addedDate,
		}
		items = append(items, item)
	}

	return items, nil
}
