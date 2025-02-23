package model

import "time"

type GroceryItem struct {
	ID        string    `db:"id"`                         // binary(16) for UUID
	ItemName  string    `json:"item_name" db:"item_name"` // varchar(255)
	Quantity  int       `json:"quantity" db:"quantity"`   // int
	Category  string    `json:"category" db:"category"`   // varchar(100)
	AddedDate time.Time `db:"added_date"`                 // timestamp
}
