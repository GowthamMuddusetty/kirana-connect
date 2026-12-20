package models

import "time"

type GroceryItem struct {
	ID        string    `json:"id" db:"id"`
	ItemName  string    `json:"item_name" db:"item_name"`
	Quantity  int       `json:"quantity" db:"quantity"`
	Category  string    `json:"category" db:"category"`
	AddedDate time.Time `json:"added_date" db:"added_date"`
	// Price is in INR paise (100 paise = 1 rupee).
	Price  int    `json:"price" db:"price"`
	UserID string `json:"user_id" db:"user_id"`
}
