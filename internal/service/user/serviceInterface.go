package user

import (
	"context"
	"database/sql"

	"github.com/GowthamMuddusetty/grocery_shop/internal/dto"
	"github.com/GowthamMuddusetty/grocery_shop/pkg/utils"
)

type UserServiceInterface interface {
	Login(payload dto.LoginRequest, tx *sql.Tx) utils.HTTPResponse
	CreateUser(payload dto.CreateUserRequest, tx *sql.Tx) utils.HTTPResponse
	GetAllUsers(ctx context.Context) utils.HTTPResponse
	GetUserById(ctx context.Context, userID string) utils.HTTPResponse
	UpdateUser(userID string, payload dto.UpdateUserRequest, tx *sql.Tx) utils.HTTPResponse
	DeleteUser(userID string, tx *sql.Tx) utils.HTTPResponse
}
