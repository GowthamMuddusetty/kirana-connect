package models

import "time"

type GroceryItem struct {
	ID        string    `db:"id"`
	ItemName  string    `json:"item_name" db:"item_name"`
	Quantity  int       `json:"quantity" db:"quantity"`
	Category  string    `json:"category" db:"category"`
	AddedDate time.Time `db:"added_date"`
	Price     int       `json:"price" db:"price"`
	UserID    *string   `json:"user_id" db:"user_id"`
}
