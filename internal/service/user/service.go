package service

import (
	"database/sql"
	"fmt"

	"github.com/GowthamMuddusetty/grocery_shop/internal/dto"
	userrepo "github.com/GowthamMuddusetty/grocery_shop/internal/repo/user"
	"github.com/GowthamMuddusetty/grocery_shop/pkg/logger"
	"github.com/GowthamMuddusetty/grocery_shop/pkg/utils"
)

type UserService struct {
	UserRepo userrepo.RepositoryInterface
}

func (s *UserService) CreateUser(payload dto.CreateUserRequest, tx *sql.Tx) utils.HTTPResponse {
	newUser, err := s.UserRepo.Insert(payload, tx)
	if err != nil {
		logger.Logger.Errorf("failed to create user: %v", err)
		return utils.HTTPResponse{Msg: err.Error(), Status: 500, Data: nil, TotalCount: 0}
	}
	return utils.HTTPResponse{Msg: "user created successfully", Status: 201, Data: newUser, TotalCount: 1}
}

func (s *UserService) GetAllUsers(tx *sql.Tx) utils.HTTPResponse {
	users, err := s.UserRepo.GetAll(tx)
	if err != nil {
		logger.Logger.Errorf("failed to get users: %v", err)
		return utils.HTTPResponse{Msg: err.Error(), Status: 500, Data: nil, TotalCount: 0}
	}
	return utils.HTTPResponse{Msg: "users list", Status: 200, Data: users, TotalCount: int64(len(users))}
}

func (s *UserService) GetUserById(userID string, tx *sql.Tx) utils.HTTPResponse {
	user, err := s.UserRepo.GetById(userID, tx)
	if err != nil {
		logger.Logger.Errorf("failed to get user: %v", err)
		return utils.HTTPResponse{Msg: err.Error(), Status: 500, Data: nil, TotalCount: 0}
	}
	return utils.HTTPResponse{Msg: "user", Status: 200, Data: user, TotalCount: 1}
}

func (s *UserService) UpdateUser(userID string, payload dto.UpdateUserRequest, tx *sql.Tx) utils.HTTPResponse {
	err := s.UserRepo.UpdateUser(userID, payload, tx)
	if err != nil {
		logger.Logger.Errorf("failed to update user: %v", err)
		return utils.HTTPResponse{Msg: err.Error(), Status: 500, Data: nil, TotalCount: 0}
	}
	return utils.HTTPResponse{Msg: fmt.Sprintf("user updated successfully for ID: %s", userID), Status: 200, Data: nil, TotalCount: 1}
}

func (s *UserService) DeleteUser(userID string, tx *sql.Tx) utils.HTTPResponse {
	err := s.UserRepo.DeleteUser(userID, tx)
	if err != nil {
		logger.Logger.Errorf("failed to delete user: %v", err)
		return utils.HTTPResponse{Msg: err.Error(), Status: 500, Data: nil, TotalCount: 0}
	}
	return utils.HTTPResponse{Msg: fmt.Sprintf("user deleted successfully for ID: %s", userID), Status: 200, Data: nil, TotalCount: 0}
}
