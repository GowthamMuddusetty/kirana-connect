package user

import (
	"context"
	"database/sql"
	"errors"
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
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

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

// Match the registration bcrypt cost on missing accounts without creating a user.
const dummyLoginHash = "$2a$10$L1Q.qtuSquNOVP9Phm.6zOynFEFjQZn44Eg0UVkrxxgdJY/QPpQUq"

func (s *UserService) Login(ctx context.Context, payload dto.LoginRequest) (dto.LoginResponse, error) {
	user, err := s.UserRepo.GetByEmail(ctx, payload.Email)
	if err != nil {
		if errors.Is(err, apperrors.ErrUserNotFound) {
			_ = bcrypt.CompareHashAndPassword([]byte(dummyLoginHash), []byte(payload.Password))
			return dto.LoginResponse{}, apperrors.ErrInvalidCredentials
		}
		return dto.LoginResponse{}, err
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(payload.Password),
	); err != nil {
		return dto.LoginResponse{}, apperrors.ErrInvalidCredentials
	}

	if user.Status != models.UserStatusActive {
		return dto.LoginResponse{}, apperrors.ErrAccountInactive
	}

	sessionID := uuid.NewString()

	accessToken, err := jwt.GenerateAccessToken(user.ID, user.Email, sessionID)
	if err != nil {
		return dto.LoginResponse{}, err
	}

	refreshToken, err := jwt.GenerateRefreshToken()
	if err != nil {
		return dto.LoginResponse{}, err
	}

	expiry, err := time.ParseDuration(config.Config.JWTRefreshExpiry)
	if err != nil || expiry <= 0 {
		return dto.LoginResponse{}, errors.New("invalid refresh token expiry")
	}

	sessionExpiry, err := time.ParseDuration(config.Config.SessionAbsoluteExpiry)
	if err != nil || sessionExpiry <= 0 {
		return dto.LoginResponse{}, errors.New("invalid session absolute expiry")
	}

	sessionExpiresAt := time.Now().Add(sessionExpiry)
	refreshExpiresAt := minTime(time.Now().Add(expiry), sessionExpiresAt)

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
			ExpiresAt: refreshExpiresAt,
		})
	})
	if err != nil {
		return dto.LoginResponse{}, err
	}

	return dto.LoginResponse{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		RefreshExpiresAt: refreshExpiresAt,
	}, nil
}

func (s *UserService) Register(ctx context.Context, req dto.CreateUserRequest) error {
	return s.txManager.WithinTransaction(ctx, func(tx *sql.Tx) error {
		_, err := s.UserRepo.Insert(ctx, req, tx)
		return err
	})
}

func (s *UserService) GetAllUsers(ctx context.Context) ([]models.User, error) {
	return s.UserRepo.GetAll(ctx)
}

func (s *UserService) GetUserById(ctx context.Context, userID string) (dto.UserProfileResponse, error) {
	user, err := s.UserRepo.GetById(ctx, userID)
	if err != nil {
		return dto.UserProfileResponse{}, err
	}

	return dto.UserProfileResponse{
		Name:  user.Name,
		Email: user.Email,
		Phone: user.Phone,
	}, nil
}

func (s *UserService) UpdateUser(ctx context.Context, userID string, payload dto.UpdateUserRequest) error {
	return s.txManager.WithinTransaction(ctx, func(tx *sql.Tx) error {
		return s.UserRepo.UpdateUser(ctx, userID, payload, tx)
	})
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

	var refreshExpiresAt time.Time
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

		refreshExpiresAt = minTime(time.Now().Add(expiry), session.ExpiresAt)
		return s.refreshTokenRepo.CreateWithTx(ctx, tx, models.RefreshToken{
			UserID:    user.ID,
			SessionID: token.SessionID,
			TokenHash: jwt.HashRefreshToken(refreshToken),
			// Suppose the session has only 2 days remaining. Instead of giving the new refresh token another 7 days,
			// we give it only 2 days.
			ExpiresAt: refreshExpiresAt,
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
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		RefreshExpiresAt: refreshExpiresAt,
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
