package dto

type CreateUserRequest struct {
	Name     string `json:"name" binding:"required,notblank,max=100"`
	Email    string `json:"email" binding:"required,email,max=255"`
	Phone    string `json:"phone" binding:"required,notblank,max=15"`
	Password string `json:"password" binding:"required,min=8,maxbytes"`
}

type UpdateUserRequest struct {
	Name  *string `json:"name,omitempty" binding:"omitempty,notblank,max=100"`
	Email *string `json:"email,omitempty" binding:"omitempty,email,max=255"`
	Phone *string `json:"phone,omitempty" binding:"omitempty,notblank,max=15"`
}

type UserProfileResponse struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}
