package dto

import (
	"strings"
	"testing"

	"github.com/gin-gonic/gin/binding"
	"github.com/stretchr/testify/assert"
)

func TestRequestValidation(t *testing.T) {
	whitespace := " \t\n "
	empty := ""
	invalidEmail := "not-an-email"
	zero := 0
	negative := -1
	tooLarge := 2147483648
	tooLongName := strings.Repeat("a", 101)
	tooLongPhone := strings.Repeat("1", 16)

	tests := []struct {
		name    string
		request any
		valid   bool
	}{
		{
			name:    "valid user create",
			request: CreateUserRequest{Name: "Alice", Email: "alice@example.com", Phone: "1234567890", Password: "password123"},
			valid:   true,
		},
		{
			name:    "user create rejects whitespace name",
			request: CreateUserRequest{Name: whitespace, Email: "alice@example.com", Phone: "1234567890", Password: "password123"},
		},
		{
			name:    "user create rejects whitespace phone",
			request: CreateUserRequest{Name: "Alice", Email: "alice@example.com", Phone: whitespace, Password: "password123"},
		},
		{
			name:    "user create enforces database name length",
			request: CreateUserRequest{Name: tooLongName, Email: "alice@example.com", Phone: "1234567890", Password: "password123"},
		},
		{
			name:    "user create enforces database phone length",
			request: CreateUserRequest{Name: "Alice", Email: "alice@example.com", Phone: tooLongPhone, Password: "password123"},
		},
		{
			name:    "user update accepts omitted fields",
			request: UpdateUserRequest{},
			valid:   true,
		},
		{
			name:    "user update rejects whitespace name",
			request: UpdateUserRequest{Name: &whitespace},
		},
		{
			name:    "user update rejects invalid email",
			request: UpdateUserRequest{Email: &invalidEmail},
		},
		{
			name:    "user update rejects whitespace phone",
			request: UpdateUserRequest{Phone: &whitespace},
		},
		{
			name:    "valid grocery create",
			request: CreateGroceryRequest{ItemName: "Milk", Quantity: 1, Category: "Dairy", Price: 0},
			valid:   true,
		},
		{
			name:    "grocery create rejects whitespace item name",
			request: CreateGroceryRequest{ItemName: whitespace, Quantity: 1, Category: "Dairy"},
		},
		{
			name:    "grocery create rejects whitespace category",
			request: CreateGroceryRequest{ItemName: "Milk", Quantity: 1, Category: whitespace},
		},
		{
			name:    "grocery create rejects zero quantity",
			request: CreateGroceryRequest{ItemName: "Milk", Quantity: 0, Category: "Dairy"},
		},
		{
			name:    "grocery create rejects quantity above database integer range",
			request: CreateGroceryRequest{ItemName: "Milk", Quantity: tooLarge, Category: "Dairy"},
		},
		{
			name:    "grocery update accepts omitted fields",
			request: UpdateGroceryRequest{},
			valid:   true,
		},
		{
			name:    "grocery update rejects empty item name",
			request: UpdateGroceryRequest{ItemName: &empty},
		},
		{
			name:    "grocery update rejects whitespace category",
			request: UpdateGroceryRequest{Category: &whitespace},
		},
		{
			name:    "grocery update rejects zero quantity",
			request: UpdateGroceryRequest{Quantity: &zero},
		},
		{
			name:    "grocery update rejects negative price",
			request: UpdateGroceryRequest{Price: &negative},
		},
		{
			name:    "grocery update rejects price above database integer range",
			request: UpdateGroceryRequest{Price: &tooLarge},
		},
		{
			name:    "login rejects invalid email",
			request: LoginRequest{Email: invalidEmail, Password: "password123"},
		},
		{
			name:    "login accepts valid credentials",
			request: LoginRequest{Email: "alice@example.com", Password: "password123"},
			valid:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := binding.Validator.ValidateStruct(tt.request)
			if tt.valid {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

func TestPasswordByteLimit(t *testing.T) {
	for _, password := range []string{
		strings.Repeat("a", 72),
		strings.Repeat("é", 36),
	} {
		assert.NoError(t, binding.Validator.ValidateStruct(
			LoginRequest{Email: "alice@example.com", Password: password},
		))
	}

	for _, password := range []string{
		strings.Repeat("a", 73),
		strings.Repeat("é", 37),
	} {
		assert.Error(t, binding.Validator.ValidateStruct(
			LoginRequest{Email: "alice@example.com", Password: password},
		))
	}
}

func TestRegisterPasswordByteLimit(t *testing.T) {
	req := CreateUserRequest{
		Name:  "Alice",
		Email: "alice@example.com",
		Phone: "1234567890",
	}

	req.Password = strings.Repeat("a", 72)
	assert.NoError(t, binding.Validator.ValidateStruct(req))

	req.Password = strings.Repeat("a", 73)
	assert.Error(t, binding.Validator.ValidateStruct(req))

	req.Password = strings.Repeat("é", 37)
	assert.Error(t, binding.Validator.ValidateStruct(req))
}
