package dto

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateUserNormalization(t *testing.T) {
	req := CreateUserRequest{
		Name:     "  Alice  ",
		Email:    "  ALICE@EXAMPLE.COM  ",
		Phone:    "  1234567890  ",
		Password: "  password123  ",
	}

	req.Normalize()

	assert.Equal(t, "Alice", req.Name)
	assert.Equal(t, "alice@example.com", req.Email)
	assert.Equal(t, "1234567890", req.Phone)
	assert.Equal(t, "  password123  ", req.Password)
}

func TestLoginNormalization(t *testing.T) {
	req := LoginRequest{
		Email:    "  ALICE@EXAMPLE.COM  ",
		Password: "  password123  ",
	}

	req.Normalize()

	assert.Equal(t, "alice@example.com", req.Email)
	assert.Equal(t, "  password123  ", req.Password)
}

func TestUpdateUserNormalization(t *testing.T) {
	name := "  Alice  "
	email := "  ALICE@EXAMPLE.COM  "

	req := UpdateUserRequest{
		Name:  &name,
		Email: &email,
	}

	req.Normalize()

	assert.Equal(t, "Alice", *req.Name)
	assert.Equal(t, "alice@example.com", *req.Email)
	assert.Nil(t, req.Phone)
}

func TestCreateGroceryNormalization(t *testing.T) {
	req := CreateGroceryRequest{
		ItemName: "  Milk  ",
		Category: "  Dairy  ",
		Quantity: 2,
		Price:    60,
	}

	req.Normalize()

	assert.Equal(t, "Milk", req.ItemName)
	assert.Equal(t, "Dairy", req.Category)
	assert.Equal(t, 2, req.Quantity)
	assert.Equal(t, 60, req.Price)
}

func TestUpdateGroceryNormalization(t *testing.T) {
	name := "  Milk  "
	category := "  Dairy  "

	req := UpdateGroceryRequest{
		ItemName: &name,
		Category: &category,
	}

	req.Normalize()

	assert.Equal(t, "Milk", *req.ItemName)
	assert.Equal(t, "Dairy", *req.Category)
	assert.Nil(t, req.Quantity)
	assert.Nil(t, req.Price)
}

func TestUpdatePhoneNormalization(t *testing.T) {
	phone := "  1234567890  "
	req := UpdateUserRequest{Phone: &phone}

	req.Normalize()

	assert.Equal(t, "1234567890", *req.Phone)
	assert.Nil(t, req.Name)
	assert.Nil(t, req.Email)
}
