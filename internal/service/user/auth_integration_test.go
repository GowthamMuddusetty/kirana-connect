//go:build integration

package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/config"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/infra"
	"github.com/GowthamMuddusetty/kirana-connect/internal/middleware"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
	refreshtokenrepo "github.com/GowthamMuddusetty/kirana-connect/internal/repo/refresh_token"
	sessionrepo "github.com/GowthamMuddusetty/kirana-connect/internal/repo/session"
	userrepo "github.com/GowthamMuddusetty/kirana-connect/internal/repo/user"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/jwt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type integrationEnv struct {
	db          *sql.DB
	userRepo    *userrepo.UserRepository
	sessionRepo *sessionrepo.SessionRepository
	refreshRepo *refreshtokenrepo.RefreshTokenRepository
	svc         *UserService
	router      *gin.Engine
}

func setupIntegrationEnv(t *testing.T) *integrationEnv {
	t.Helper()
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		t.Skip("TEST_DB_DSN is not set; skipping PostgreSQL integration test")
	}

	db, err := sql.Open("pgx", dsn)
	require.NoError(t, err)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	t.Cleanup(func() { _ = db.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	require.NoError(t, db.PingContext(ctx))

	prevCfg := config.Config
	t.Cleanup(func() { config.Config = prevCfg })
	config.Config.JWTSecret = "integration-test-jwt-secret-32-bytes!"
	config.Config.JWTAccessExpiry = "15m"
	config.Config.JWTRefreshExpiry = "168h"
	config.Config.SessionAbsoluteExpiry = "720h"

	gin.SetMode(gin.TestMode)
	uRepo := &userrepo.UserRepository{DB: db}
	sRepo := sessionrepo.NewRepository(db)
	rRepo := refreshtokenrepo.NewRepository(db)
	svc := NewUserService(uRepo, rRepo, sRepo, infra.NewTransactionManager(db))

	r := gin.New()
	r.GET("/protected", middleware.AuthMiddleware(uRepo, sRepo), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"user_id": c.GetString("user_id")})
	})

	return &integrationEnv{
		db:          db,
		userRepo:    uRepo,
		sessionRepo: sRepo,
		refreshRepo: rRepo,
		svc:         svc,
		router:      r,
	}
}

func (e *integrationEnv) createTestUser(t *testing.T, password string) models.User {
	t.Helper()
	ctx := context.Background()
	suffix := uuid.NewString()[:8]
	email := fmt.Sprintf("auth-it-%s@example.com", suffix)
	phone := fmt.Sprintf("9%09d", time.Now().UnixNano()%1_000_000_000)

	var user models.User
	err := e.svc.txManager.WithinTransaction(ctx, func(tx *sql.Tx) error {
		var err error
		user, err = e.userRepo.Insert(ctx, dto.CreateUserRequest{
			Name:     "Auth IT User",
			Email:    email,
			Phone:    phone,
			Password: password,
		}, tx)
		return err
	})
	require.NoError(t, err)

	t.Cleanup(func() {
		_, _ = e.db.ExecContext(context.Background(), `DELETE FROM refresh_tokens WHERE user_id = $1`, user.ID)
		_, _ = e.db.ExecContext(context.Background(), `DELETE FROM sessions WHERE user_id = $1`, user.ID)
		_, _ = e.db.ExecContext(context.Background(), `DELETE FROM users WHERE id = $1`, user.ID)
	})
	return user
}

func (e *integrationEnv) callProtected(accessToken string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	w := httptest.NewRecorder()
	e.router.ServeHTTP(w, req)
	return w
}

func TestIntegration_LoginRotationReuseAndImmediateInvalidation(t *testing.T) {
	env := setupIntegrationEnv(t)
	ctx := context.Background()
	u := env.createTestUser(t, "ValidPass123!")

	// Login -> creates session + hashed refresh token
	tok1, err := env.svc.Login(ctx, dto.LoginRequest{Email: u.Email, Password: "ValidPass123!"})
	require.NoError(t, err)

	hash1 := jwt.HashRefreshToken(tok1.RefreshToken)
	rec1, err := env.refreshRepo.GetByHash(ctx, hash1)
	require.NoError(t, err)
	assert.Equal(t, u.ID, rec1.UserID)
	assert.Nil(t, rec1.RevokedAt)

	sessBefore, err := env.sessionRepo.GetByID(ctx, rec1.SessionID)
	require.NoError(t, err)

	// Access token works on protected endpoint
	assert.Equal(t, http.StatusOK, env.callProtected(tok1.AccessToken).Code)

	// Rotate R1 -> R2
	tok2, err := env.svc.Refresh(ctx, dto.RefreshTokenRequest{RefreshToken: tok1.RefreshToken})
	require.NoError(t, err)
	require.NotEqual(t, tok1.RefreshToken, tok2.RefreshToken)

	rec1After, err := env.refreshRepo.GetByHash(ctx, hash1)
	require.NoError(t, err)
	require.NotNil(t, rec1After.RevokedAt)
	require.NotNil(t, rec1After.RevocationReason)
	assert.Equal(t, models.RevocationReasonRotation, *rec1After.RevocationReason)

	sessAfter, err := env.sessionRepo.GetByID(ctx, rec1.SessionID)
	require.NoError(t, err)
	assert.True(t, sessBefore.ExpiresAt.Equal(sessAfter.ExpiresAt), "session expiry must not change on rotation")

	// Replay R1 -> triggers compromise of session and R2
	_, err = env.svc.Refresh(ctx, dto.RefreshTokenRequest{RefreshToken: tok1.RefreshToken})
	assert.ErrorIs(t, err, apperrors.ErrInvalidRefreshToken)

	sessCompromised, err := env.sessionRepo.GetByID(ctx, rec1.SessionID)
	require.NoError(t, err)
	require.NotNil(t, sessCompromised.RevokedAt)
	require.NotNil(t, sessCompromised.RevocationReason)
	assert.Equal(t, models.SessionRevocationReasonCompromised, *sessCompromised.RevocationReason)

	rec2After, err := env.refreshRepo.GetByHash(ctx, jwt.HashRefreshToken(tok2.RefreshToken))
	require.NoError(t, err)
	require.NotNil(t, rec2After.RevokedAt)
	require.NotNil(t, rec2After.RevocationReason)
	assert.Equal(t, models.RevocationReasonCompromised, *rec2After.RevocationReason)

	// Immediate invalidation for new protected requests (both access tokens share the revoked session)
	assert.Equal(t, http.StatusUnauthorized, env.callProtected(tok1.AccessToken).Code)
	assert.Equal(t, http.StatusUnauthorized, env.callProtected(tok2.AccessToken).Code)

	// R2 can no longer refresh
	_, err = env.svc.Refresh(ctx, dto.RefreshTokenRequest{RefreshToken: tok2.RefreshToken})
	assert.ErrorIs(t, err, apperrors.ErrInvalidRefreshToken)
}

func TestIntegration_SessionIsolationAndRepeatedLogout(t *testing.T) {
	env := setupIntegrationEnv(t)
	ctx := context.Background()
	u := env.createTestUser(t, "ValidPass123!")

	s1, err := env.svc.Login(ctx, dto.LoginRequest{Email: u.Email, Password: "ValidPass123!"})
	require.NoError(t, err)
	s2, err := env.svc.Login(ctx, dto.LoginRequest{Email: u.Email, Password: "ValidPass123!"})
	require.NoError(t, err)

	// Repeated logout on session 1 is idempotent
	require.NoError(t, env.svc.Logout(ctx, dto.LogoutRequest{RefreshToken: s1.RefreshToken}))
	require.NoError(t, env.svc.Logout(ctx, dto.LogoutRequest{RefreshToken: s1.RefreshToken}))

	// Session 1 is immediately invalid
	assert.Equal(t, http.StatusUnauthorized, env.callProtected(s1.AccessToken).Code)
	_, err = env.svc.Refresh(ctx, dto.RefreshTokenRequest{RefreshToken: s1.RefreshToken})
	assert.ErrorIs(t, err, apperrors.ErrInvalidRefreshToken)

	// Session 2 remains unaffected and can still rotate
	assert.Equal(t, http.StatusOK, env.callProtected(s2.AccessToken).Code)
	s2Next, err := env.svc.Refresh(ctx, dto.RefreshTokenRequest{RefreshToken: s2.RefreshToken})
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, env.callProtected(s2Next.AccessToken).Code)
}

func TestIntegration_InactiveAccountRejected(t *testing.T) {
	env := setupIntegrationEnv(t)
	ctx := context.Background()
	u := env.createTestUser(t, "ValidPass123!")

	tok, err := env.svc.Login(ctx, dto.LoginRequest{Email: u.Email, Password: "ValidPass123!"})
	require.NoError(t, err)

	_, err = env.db.ExecContext(ctx, `UPDATE users SET status = 'inactive' WHERE id = $1`, u.ID)
	require.NoError(t, err)

	assert.Equal(t, http.StatusForbidden, env.callProtected(tok.AccessToken).Code)

	_, err = env.svc.Refresh(ctx, dto.RefreshTokenRequest{RefreshToken: tok.RefreshToken})
	assert.ErrorIs(t, err, apperrors.ErrInvalidRefreshToken)

	_, err = env.svc.Login(ctx, dto.LoginRequest{Email: u.Email, Password: "ValidPass123!"})
	assert.ErrorIs(t, err, apperrors.ErrAccountInactive)
}

func TestIntegration_CompositeOwnerFKInvariant(t *testing.T) {
	env := setupIntegrationEnv(t)
	ctx := context.Background()
	userA := env.createTestUser(t, "ValidPass123!")
	userB := env.createTestUser(t, "ValidPass123!")

	tokA, err := env.svc.Login(ctx, dto.LoginRequest{Email: userA.Email, Password: "ValidPass123!"})
	require.NoError(t, err)
	recA, err := env.refreshRepo.GetByHash(ctx, jwt.HashRefreshToken(tokA.RefreshToken))
	require.NoError(t, err)

	badHash := jwt.HashRefreshToken("wrong-owner-" + uuid.NewString())
	_, err = env.db.ExecContext(ctx,
		`INSERT INTO refresh_tokens (user_id, session_id, token_hash, expires_at)
		 VALUES ($1, $2, $3, $4)`,
		userB.ID, recA.SessionID, badHash[:], time.Now().Add(time.Hour),
	)
	require.Error(t, err)
	var pgErr *pgconn.PgError
	require.True(t, errors.As(err, &pgErr), "expected pgconn.PgError, got %T: %v", err, err)
	assert.Equal(t, "23503", pgErr.Code, "expected foreign key violation for mismatched session/user owner")
}

func TestIntegration_RefreshExpiryCapAndExpiredTokenNoCompromise(t *testing.T) {
	env := setupIntegrationEnv(t)
	ctx := context.Background()
	u := env.createTestUser(t, "ValidPass123!")

	tok, err := env.svc.Login(ctx, dto.LoginRequest{Email: u.Email, Password: "ValidPass123!"})
	require.NoError(t, err)
	rec, err := env.refreshRepo.GetByHash(ctx, jwt.HashRefreshToken(tok.RefreshToken))
	require.NoError(t, err)

	shortSessionExpiry := time.Now().Add(10 * time.Minute).UTC().Truncate(time.Microsecond)
	_, err = env.db.ExecContext(ctx, `UPDATE sessions SET expires_at = $1 WHERE id = $2`, shortSessionExpiry, rec.SessionID)
	require.NoError(t, err)

	rotated, err := env.svc.Refresh(ctx, dto.RefreshTokenRequest{RefreshToken: tok.RefreshToken})
	require.NoError(t, err)

	recNew, err := env.refreshRepo.GetByHash(ctx, jwt.HashRefreshToken(rotated.RefreshToken))
	require.NoError(t, err)
	assert.False(t, recNew.ExpiresAt.After(shortSessionExpiry), "refresh token expiry must be capped at session expiry")

	// Expire the replacement token directly and confirm no compromise marker
	_, err = env.db.ExecContext(ctx,
		`UPDATE refresh_tokens SET created_at = NOW() - INTERVAL '2 hours', expires_at = NOW() - INTERVAL '1 hour'
		 WHERE id = $1`, recNew.ID)
	require.NoError(t, err)

	_, err = env.svc.Refresh(ctx, dto.RefreshTokenRequest{RefreshToken: rotated.RefreshToken})
	assert.ErrorIs(t, err, apperrors.ErrInvalidRefreshToken)

	sess, err := env.sessionRepo.GetByID(ctx, rec.SessionID)
	require.NoError(t, err)
	assert.Nil(t, sess.RevokedAt, "expired token must not mark session as compromised")
}

func TestIntegration_RefreshRollbackAndRecovery(t *testing.T) {
	env := setupIntegrationEnv(t)
	ctx := context.Background()
	u := env.createTestUser(t, "ValidPass123!")

	tok, err := env.svc.Login(ctx, dto.LoginRequest{Email: u.Email, Password: "ValidPass123!"})
	require.NoError(t, err)
	hash := jwt.HashRefreshToken(tok.RefreshToken)
	rec, err := env.refreshRepo.GetByHash(ctx, hash)
	require.NoError(t, err)

	suffix := uuid.NewString()[:8]
	fnName := "fail_refresh_insert_" + suffix
	trigName := "trg_fail_refresh_insert_" + suffix

	_, err = env.db.ExecContext(ctx, fmt.Sprintf(`
		CREATE OR REPLACE FUNCTION %s() RETURNS trigger AS $$
		BEGIN
			RAISE EXCEPTION 'simulated refresh insert failure';
		END;
		$$ LANGUAGE plpgsql;
		CREATE TRIGGER %s
		BEFORE INSERT ON refresh_tokens
		FOR EACH ROW
		WHEN (NEW.session_id = '%s')
		EXECUTE FUNCTION %s();
	`, fnName, trigName, rec.SessionID, fnName))
	require.NoError(t, err)

	dropTrigger := func() {
		_, _ = env.db.ExecContext(context.Background(), fmt.Sprintf(`DROP TRIGGER IF EXISTS %s ON refresh_tokens`, trigName))
		_, _ = env.db.ExecContext(context.Background(), fmt.Sprintf(`DROP FUNCTION IF EXISTS %s()`, fnName))
	}
	t.Cleanup(dropTrigger)

	// Refresh fails on replacement insert -> must roll back revocation of old token
	_, err = env.svc.Refresh(ctx, dto.RefreshTokenRequest{RefreshToken: tok.RefreshToken})
	require.Error(t, err)

	recAfterFail, err := env.refreshRepo.GetByHash(ctx, hash)
	require.NoError(t, err)
	assert.Nil(t, recAfterFail.RevokedAt, "old token revocation must roll back when replacement insert fails")

	// Remove trigger -> retry succeeds
	dropTrigger()
	tokAfterRecovery, err := env.svc.Refresh(ctx, dto.RefreshTokenRequest{RefreshToken: tok.RefreshToken})
	require.NoError(t, err)
	assert.NotEmpty(t, tokAfterRecovery.RefreshToken)
}

func TestIntegration_LockContention_FORUPDATEBarrier(t *testing.T) {
	env := setupIntegrationEnv(t)
	ctx := context.Background()
	u := env.createTestUser(t, "ValidPass123!")

	tok, err := env.svc.Login(ctx, dto.LoginRequest{Email: u.Email, Password: "ValidPass123!"})
	require.NoError(t, err)
	rec, err := env.refreshRepo.GetByHash(ctx, jwt.HashRefreshToken(tok.RefreshToken))
	require.NoError(t, err)

	// Hold FOR UPDATE lock in tx1
	tx1, err := env.db.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer func() { _ = tx1.Rollback() }()

	_, err = env.sessionRepo.GetByIDForUpdate(ctx, tx1, rec.SessionID)
	require.NoError(t, err)

	// Start competing Logout in goroutine; it must block on the session row lock
	started := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		close(started)
		done <- env.svc.Logout(ctx, dto.LogoutRequest{RefreshToken: tok.RefreshToken})
	}()

	<-started

	// Prove real PostgreSQL lock wait via pg_stat_activity (wait_event_type = 'Lock')
	var lockWaitObserved bool
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		var count int
		err := env.db.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM pg_stat_activity
			WHERE datname = current_database()
			  AND wait_event_type = 'Lock'
			  AND query LIKE '%sessions%'
			  AND state = 'active'
		`).Scan(&count)
		require.NoError(t, err)
		if count > 0 {
			lockWaitObserved = true
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	require.True(t, lockWaitObserved, "expected competing Logout to block on PostgreSQL FOR UPDATE row lock")

	// Confirm Logout has not finished while lock is held
	select {
	case err := <-done:
		t.Fatalf("Logout finished prematurely while FOR UPDATE lock was held: %v", err)
	default:
	}

	// Release lock -> Logout should finish promptly
	require.NoError(t, tx1.Commit())

	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(3 * time.Second):
		t.Fatalf("Logout did not complete after releasing FOR UPDATE lock")
	}

	sess, err := env.sessionRepo.GetByID(ctx, rec.SessionID)
	require.NoError(t, err)
	require.NotNil(t, sess.RevokedAt)
	assert.Equal(t, models.SessionRevocationReasonLogout, *sess.RevocationReason)
}

func TestIntegration_ConcurrentRefreshAndLogout(t *testing.T) {
	env := setupIntegrationEnv(t)
	ctx := context.Background()
	u := env.createTestUser(t, "ValidPass123!")

	tok, err := env.svc.Login(ctx, dto.LoginRequest{Email: u.Email, Password: "ValidPass123!"})
	require.NoError(t, err)
	rec, err := env.refreshRepo.GetByHash(ctx, jwt.HashRefreshToken(tok.RefreshToken))
	require.NoError(t, err)

	start := make(chan struct{})
	var wg sync.WaitGroup
	var refreshErr1, refreshErr2, logoutErr error

	wg.Add(3)
	go func() {
		defer wg.Done()
		<-start
		_, refreshErr1 = env.svc.Refresh(ctx, dto.RefreshTokenRequest{RefreshToken: tok.RefreshToken})
	}()
	go func() {
		defer wg.Done()
		<-start
		_, refreshErr2 = env.svc.Refresh(ctx, dto.RefreshTokenRequest{RefreshToken: tok.RefreshToken})
	}()
	go func() {
		defer wg.Done()
		<-start
		logoutErr = env.svc.Logout(ctx, dto.LogoutRequest{RefreshToken: tok.RefreshToken})
	}()

	close(start)
	wg.Wait()

	require.NoError(t, logoutErr)
	successes := 0
	if refreshErr1 == nil {
		successes++
	}
	if refreshErr2 == nil {
		successes++
	}
	assert.LessOrEqual(t, successes, 1, "at most one concurrent refresh of the same token may succeed")

	sess, err := env.sessionRepo.GetByID(ctx, rec.SessionID)
	require.NoError(t, err)
	require.NotNil(t, sess.RevokedAt, "session must be revoked after concurrent refresh/logout")
	assert.Contains(t, []string{
		models.SessionRevocationReasonLogout,
		models.SessionRevocationReasonCompromised,
	}, *sess.RevocationReason)
}
