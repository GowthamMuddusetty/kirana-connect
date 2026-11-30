package user

import (
	"context"
	"database/sql"

	"github.com/GowthamMuddusetty/grocery_shop/internal/dto"
	"github.com/GowthamMuddusetty/grocery_shop/pkg/utils"
)

type UserServiceInterface interface {
	Login(ctx context.Context, payload dto.LoginRequest) utils.HTTPResponse
	Register(ctx context.Context, req dto.CreateUserRequest) error
	GetAllUsers(ctx context.Context) utils.HTTPResponse
	GetUserById(ctx context.Context, userID string) utils.HTTPResponse
	UpdateUser(userID string, payload dto.UpdateUserRequest, tx *sql.Tx) utils.HTTPResponse
	DeleteUser(userID string, tx *sql.Tx) utils.HTTPResponse
	Refresh(ctx context.Context, req dto.RefreshTokenRequest) (dto.LoginResponse, error)
	Logout(ctx context.Context, req dto.LogoutRequest) error
}
