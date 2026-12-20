package dto

import "strings"

func (req *CreateUserRequest) Normalize() {
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Phone = strings.TrimSpace(req.Phone)
}

func (req *LoginRequest) Normalize() {
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
}

func (req *UpdateUserRequest) Normalize() {
	if req.Name != nil {
		*req.Name = strings.TrimSpace(*req.Name)
	}

	if req.Email != nil {
		*req.Email = strings.ToLower(strings.TrimSpace(*req.Email))
	}

	if req.Phone != nil {
		*req.Phone = strings.TrimSpace(*req.Phone)
	}
}

func (req *CreateGroceryRequest) Normalize() {
	req.ItemName = strings.TrimSpace(req.ItemName)
	req.Category = strings.TrimSpace(req.Category)
}

func (req *UpdateGroceryRequest) Normalize() {
	if req.ItemName != nil {
		*req.ItemName = strings.TrimSpace(*req.ItemName)
	}

	if req.Category != nil {
		*req.Category = strings.TrimSpace(*req.Category)
	}
}
