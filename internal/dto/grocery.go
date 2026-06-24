package dto

type CreateGroceryRequest struct {
	ItemName string `json:"item_name" binding:"required"`
	Quantity int    `json:"quantity" binding:"required,gt=0"`
	Category string `json:"category" binding:"required"`
	Price    int    `json:"price" binding:"gte=0"`
}

type UpdateGroceryRequest struct {
	ItemName *string `json:"item_name,omitempty"`
	Quantity *int    `json:"quantity,omitempty"`
	Category *string `json:"category,omitempty"`
	Price    *int    `json:"price,omitempty"`
	UserID   *string `json:"user_id,omitempty"`
}