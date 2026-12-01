package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/config"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/infra"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
	refreshtokenrepo "github.com/GowthamMuddusetty/kirana-connect/internal/repo/refresh_token"
	sessionrepo "github.com/GowthamMuddusetty/kirana-connect/internal/repo/session"
	userrepo "github.com/GowthamMuddusetty/kirana-connect/internal/repo/user"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/jwt"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/logger"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/utils"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const internalServerErrorMessage = "internal server error"

type UserService struct {
	UserRepo         userrepo.RepositoryInterface
	refreshTokenRepo refreshtokenrepo.RefreshTokenRepositoryInterface
	sessionRepo      sessionrepo.SessionRepositoryInterface
	txManager        *infra.TransactionManager
}

func NewUserService(
	repo userrepo.RepositoryInterface,
	refreshTokenRepo refreshtokenrepo.RefreshTokenRepositoryInterface,
	sessionRepo sessionrepo.SessionRepositoryInterface,
	txManager *infra.TransactionManager,
) *UserService {
	return &UserService{
		UserRepo:         repo,
		refreshTokenRepo: refreshTokenRepo,
		sessionRepo:      sessionRepo,
		txManager:        txManager,
	}
}

func (s *UserService) Login(ctx context.Context, payload dto.LoginRequest) utils.HTTPResponse {
	user, err := s.UserRepo.GetByEmail(ctx, payload.Email)
	if err != nil {
		logger.Logger.Errorf("failed to get user: %v", err)
		return utils.HTTPResponse{
			Status: http.StatusUnauthorized,
			Msg:    "invalid email or password",
		}
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(payload.Password),
	); err != nil {
		logger.Logger.Errorf("invalid password for user: %s", payload.Email)
		return utils.HTTPResponse{
			Status: http.StatusUnauthorized,
			Msg:    "invalid email or password",
		}
	}

	if user.Status != models.UserStatusActive {
		return utils.HTTPResponse{
			Status: http.StatusForbidden,
			Msg:    "Your account is inactive",
		}
	}

	sessionID := uuid.NewString()

	accessToken, err := jwt.GenerateAccessToken(user.ID, user.Email, sessionID)
	if err != nil {
		return utils.HTTPResponse{
			Status: http.StatusInternalServerError,
			Msg:    internalServerErrorMessage,
		}
	}

	refreshToken, err := jwt.GenerateRefreshToken()
	if err != nil {
		return utils.HTTPResponse{
			Status: http.StatusInternalServerError,
			Msg:    internalServerErrorMessage,
		}
	}

	expiry, err := time.ParseDuration(config.Config.JWTRefreshExpiry)
	if err != nil || expiry <= 0 {
		return utils.HTTPResponse{
			Status: http.StatusInternalServerError,
			Msg:    internalServerErrorMessage,
		}
	}

	sessionExpiry, err := time.ParseDuration(config.Config.SessionAbsoluteExpiry)
	if err != nil || sessionExpiry <= 0 {
		return utils.HTTPResponse{
			Status: http.StatusInternalServerError,
			Msg:    internalServerErrorMessage,
		}
	}

	sessionExpiresAt := time.Now().Add(sessionExpiry)

	err = s.txManager.WithinTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.sessionRepo.Create(ctx, tx, models.Session{
			ID:        sessionID,
			UserID:    user.ID,
			ExpiresAt: sessionExpiresAt,
		}); err != nil {
			return err
		}

		return s.refreshTokenRepo.CreateWithTx(ctx, tx, models.RefreshToken{
			UserID:    user.ID,
			SessionID: sessionID,
			TokenHash: jwt.HashRefreshToken(refreshToken),
			// Suppose the session has only 2 days remaining. Instead of giving the new refresh token another 7 days,
			// we give it only 2 days.
			ExpiresAt: minTime(time.Now().Add(expiry), sessionExpiresAt),
		})
	})
	if err != nil {
		logger.Logger.Errorf("failed to create login session: %v", err)

		return utils.HTTPResponse{
			Status: http.StatusInternalServerError,
			Msg:    internalServerErrorMessage,
		}
	}

	return utils.HTTPResponse{
		Status: http.StatusOK,
		Msg:    "login successful",
		Data: dto.LoginResponse{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
		},
	}
}

func (s *UserService) Register(ctx context.Context, req dto.CreateUserRequest) error {
	return s.txManager.WithinTransaction(ctx, func(tx *sql.Tx) error {
		_, err := s.UserRepo.Insert(req, tx)
		return err
	})
}

func (s *UserService) GetAllUsers(ctx context.Context) utils.HTTPResponse {
	users, err := s.UserRepo.GetAll(ctx)
	if err != nil {
		logger.Logger.Errorf("failed to get users: %v", err)
		return utils.HTTPResponse{
			Msg:        internalServerErrorMessage,
			Status:     http.StatusInternalServerError,
			Data:       nil,
			TotalCount: 0,
		}
	}

	return utils.HTTPResponse{
		Msg:        "users list",
		Status:     http.StatusOK,
		Data:       users,
		TotalCount: int64(len(users)),
	}
}

func (s *UserService) GetUserById(ctx context.Context, userID string) utils.HTTPResponse {
	user, err := s.UserRepo.GetById(ctx, userID)
	if err != nil {
		if errors.Is(err, apperrors.ErrUserNotFound) {
			return utils.HTTPResponse{
				Msg:        apperrors.ErrUserNotFound.Error(),
				Status:     http.StatusNotFound,
				Data:       nil,
				TotalCount: 0,
			}
		}

		logger.Logger.Errorf("failed to get user: %v", err)
		return utils.HTTPResponse{
			Msg:        internalServerErrorMessage,
			Status:     http.StatusInternalServerError,
			Data:       nil,
			TotalCount: 0,
		}
	}

	return utils.HTTPResponse{
		Msg:    "user profile fetched successfully",
		Status: http.StatusOK,
		Data: dto.UserProfileResponse{
			Name:  user.Name,
			Email: user.Email,
			Phone: user.Phone,
		},
		TotalCount: 1,
	}
}

func (s *UserService) UpdateUser(userID string, payload dto.UpdateUserRequest, tx *sql.Tx) utils.HTTPResponse {
	err := s.UserRepo.UpdateUser(userID, payload, tx)
	if err != nil {
		logger.Logger.Errorf("failed to update user: %v", err)
		return utils.HTTPResponse{
			Msg:        internalServerErrorMessage,
			Status:     http.StatusInternalServerError,
			Data:       nil,
			TotalCount: 0,
		}
	}

	return utils.HTTPResponse{
		Msg:        fmt.Sprintf("user updated successfully for ID: %s", userID),
		Status:     http.StatusOK,
		Data:       nil,
		TotalCount: 1,
	}
}

func (s *UserService) DeleteUser(userID string, tx *sql.Tx) utils.HTTPResponse {
	err := s.UserRepo.DeleteUser(userID, tx)
	if err != nil {
		logger.Logger.Errorf("failed to delete user: %v", err)
		return utils.HTTPResponse{
			Msg:        internalServerErrorMessage,
			Status:     http.StatusInternalServerError,
			Data:       nil,
			TotalCount: 0,
		}
	}

	return utils.HTTPResponse{
		Msg:        fmt.Sprintf("user deleted successfully for ID: %s", userID),
		Status:     http.StatusOK,
		Data:       nil,
		TotalCount: 0,
	}
}

func (s *UserService) Refresh(
	ctx context.Context,
	req dto.RefreshTokenRequest,
) (dto.LoginResponse, error) {
	// 1. Hash the received refresh token to look it up.
	tokenHash := jwt.HashRefreshToken(req.RefreshToken)

	token, err := s.refreshTokenRepo.GetByHash(ctx, tokenHash)
	if errors.Is(err, sql.ErrNoRows) {
		return dto.LoginResponse{}, apperrors.ErrInvalidRefreshToken
	}

	if err != nil {
		return dto.LoginResponse{}, err
	}

	// 2. If an already rotated token is used again, treat it as suspicious activity.
	// Revoke all refresh tokens belonging to that session
	if token.RevokedAt != nil {
		if err := s.revokeSessionOnReuse(ctx, token); err != nil {
			return dto.LoginResponse{}, err
		}

		return dto.LoginResponse{}, apperrors.ErrInvalidRefreshToken
	}

	// if token is expired, return an error
	if !token.ExpiresAt.After(time.Now()) {
		return dto.LoginResponse{}, apperrors.ErrInvalidRefreshToken
	}

	// 3. Find the user and check that the account is active.
	user, err := s.UserRepo.GetById(ctx, token.UserID)
	if err != nil {
		return dto.LoginResponse{}, err
	}

	if user.Status != models.UserStatusActive {
		return dto.LoginResponse{}, apperrors.ErrInvalidRefreshToken
	}

	// 4. Generate a new access token and refresh token.
	accessToken, err := jwt.GenerateAccessToken(user.ID, user.Email, token.SessionID)
	if err != nil {
		return dto.LoginResponse{}, err
	}

	refreshToken, err := jwt.GenerateRefreshToken()
	if err != nil {
		return dto.LoginResponse{}, err
	}

	// 5. Read and validate the refresh token expiry duration.
	expiry, err := time.ParseDuration(config.Config.JWTRefreshExpiry)
	if err != nil || expiry <= 0 {
		return dto.LoginResponse{}, errors.New("invalid refresh token expiry")
	}

	// 6. In one transaction, revoke the old token and save the new one.
	err = s.txManager.WithinTransaction(ctx, func(tx *sql.Tx) error {
		// Lock the session to prevent concurrent modifications.
		session, err := s.sessionRepo.GetByIDForUpdate(
			ctx, tx, token.SessionID,
		)
		if err != nil {
			return err
		}

		// Reject revoked sessions or mismatched session owners.
		if session.RevokedAt != nil || session.UserID != token.UserID {
			return apperrors.ErrInvalidRefreshToken
		}

		// Reject sessions that have reached their maximum lifetime.
		if !session.ExpiresAt.After(time.Now()) {
			return apperrors.ErrInvalidRefreshToken
		}

		revoked, err := s.refreshTokenRepo.RevokeForRotation(ctx, tx, tokenHash)
		if err != nil {
			return err
		}

		if !revoked {
			return apperrors.ErrInvalidRefreshToken
		}

		return s.refreshTokenRepo.CreateWithTx(ctx, tx, models.RefreshToken{
			UserID:    user.ID,
			SessionID: token.SessionID,
			TokenHash: jwt.HashRefreshToken(refreshToken),
			// Suppose the session has only 2 days remaining. Instead of giving the new refresh token another 7 days,
			// we give it only 2 days.
			ExpiresAt: minTime(time.Now().Add(expiry), session.ExpiresAt),
		})
	})

	if err != nil {
		if errors.Is(err, apperrors.ErrInvalidRefreshToken) {
			latestToken, lookupErr := s.refreshTokenRepo.GetByHash(ctx, tokenHash)
			if lookupErr != nil {
				return dto.LoginResponse{}, lookupErr
			}

			if revokeErr := s.revokeSessionOnReuse(ctx, latestToken); revokeErr != nil {
				return dto.LoginResponse{}, revokeErr
			}
		}

		return dto.LoginResponse{}, err
	}

	return dto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *UserService) Logout(
	ctx context.Context,
	req dto.LogoutRequest,
) error {
	tokenHash := jwt.HashRefreshToken(req.RefreshToken)

	token, err := s.refreshTokenRepo.GetByHash(ctx, tokenHash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}

	return s.txManager.WithinTransaction(ctx, func(tx *sql.Tx) error {
		// Lock the session to prevent concurrent token rotation.
		_, err := s.sessionRepo.GetByIDForUpdate(
			ctx, tx, token.SessionID,
		)
		if err != nil {
			return err
		}

		// Revoke the login session.
		if err := s.sessionRepo.Revoke(
			ctx, tx, token.SessionID,
			models.SessionRevocationReasonLogout,
		); err != nil {
			return err
		}

		// Revoke all remaining refresh tokens in this session.
		return s.refreshTokenRepo.RevokeSessionWithTx(
			ctx, tx, token.SessionID,
			models.RevocationReasonLogout,
		)
	})
}

func (s *UserService) revokeSessionOnReuse(ctx context.Context, token models.RefreshToken) error {
	if token.RevokedAt == nil ||
		token.RevocationReason == nil ||
		*token.RevocationReason != models.RevocationReasonRotation {
		return nil
	}

	return s.txManager.WithinTransaction(ctx, func(tx *sql.Tx) error {
		// Lock the session to prevent concurrent token rotation.
		_, err := s.sessionRepo.GetByIDForUpdate(ctx, tx, token.SessionID)
		if err != nil {
			return err
		}

		// Revoke the entire session.
		if err := s.sessionRepo.Revoke(
			ctx, tx, token.SessionID,
			models.SessionRevocationReasonCompromised,
		); err != nil {
			return err
		}

		// Revoke all remaining active refresh tokens.
		return s.refreshTokenRepo.RevokeSessionWithTx(
			ctx, tx, token.SessionID,
			models.RevocationReasonCompromised,
		)
	})
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
