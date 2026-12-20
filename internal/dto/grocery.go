package dto

type CreateGroceryRequest struct {
	ItemName string `json:"item_name" binding:"required,notblank,max=255"`
	Quantity int    `json:"quantity" binding:"required,gt=0,lte=2147483647"`
	Category string `json:"category" binding:"required,notblank,max=100"`
	// Price is in INR paise (100 paise = 1 rupee).
	Price int `json:"price" binding:"gte=0,lte=2147483647"`
}

type UpdateGroceryRequest struct {
	ItemName *string `json:"item_name,omitempty" binding:"omitempty,notblank,max=255"`
	Quantity *int    `json:"quantity,omitempty" binding:"omitempty,gt=0,lte=2147483647"`
	Category *string `json:"category,omitempty" binding:"omitempty,notblank,max=100"`
	// Price is in INR paise (100 paise = 1 rupee).
	Price *int `json:"price,omitempty" binding:"omitempty,gte=0,lte=2147483647"`
}
