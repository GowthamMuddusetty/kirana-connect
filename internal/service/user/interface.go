package user

import (
	"context"

	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
)

type UserServiceInterface interface {
	Login(ctx context.Context, payload dto.LoginRequest) (dto.LoginResponse, error)
	Register(ctx context.Context, req dto.CreateUserRequest) error
	GetAllUsers(ctx context.Context) ([]models.User, error)
	GetUserById(ctx context.Context, userID string) (dto.UserProfileResponse, error)
	UpdateUser(ctx context.Context, userID string, payload dto.UpdateUserRequest) error
	Refresh(ctx context.Context, req dto.RefreshTokenRequest) (dto.LoginResponse, error)
	Logout(ctx context.Context, req dto.LogoutRequest) error
}
