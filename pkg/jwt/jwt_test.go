package jwt

import (
	"crypto/sha256"
	"encoding/base64"
	"testing"
	"time"

	"github.com/GowthamMuddusetty/kirana-connect/internal/config"
	gojwt "github.com/golang-jwt/jwt/v5"
)

const testJWTSecret = "test-secret-key-at-least-32-bytes-long!"

func setTestConfig(t *testing.T, secret, expiry string) {
	t.Helper()
	prev := config.Config
	config.Config.JWTSecret = secret
	config.Config.JWTAccessExpiry = expiry
	t.Cleanup(func() {
		config.Config = prev
	})
}

func signTestToken(t *testing.T, method gojwt.SigningMethod, claims gojwt.MapClaims, secret []byte) string {
	t.Helper()
	tok := gojwt.NewWithClaims(method, claims)
	var (
		signed string
		err    error
	)
	if method == gojwt.SigningMethodNone {
		signed, err = tok.SignedString(gojwt.UnsafeAllowNoneSignatureType)
	} else {
		signed, err = tok.SignedString(secret)
	}
	if err != nil {
		t.Fatalf("failed to sign test token: %v", err)
	}
	return signed
}

func TestGenerateAndValidateAccessToken_Success(t *testing.T) {
	setTestConfig(t, testJWTSecret, "15m")

	tokenStr, err := GenerateAccessToken("user-1", "user@example.com", "session-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	claims, err := ValidateAccessToken(tokenStr)
	if err != nil {
		t.Fatalf("expected valid token, got %v", err)
	}
	if claims["user_id"] != "user-1" || claims["session_id"] != "session-1" || claims["email"] != "user@example.com" {
		t.Fatalf("unexpected identity claims: %v", claims)
	}
	if claims["type"] != "access" {
		t.Fatalf("expected type=access, got %v", claims["type"])
	}
	if _, ok := claims["exp"]; !ok {
		t.Fatalf("expected exp claim")
	}
	if _, ok := claims["iat"]; !ok {
		t.Fatalf("expected iat claim")
	}
}

func TestGenerateAccessToken_InvalidDuration(t *testing.T) {
	setTestConfig(t, testJWTSecret, "not-a-duration")

	if _, err := GenerateAccessToken("user-1", "user@example.com", "session-1"); err == nil {
		t.Fatalf("expected error for invalid duration")
	}
}

func TestValidateAccessToken_RejectsInvalidTokens(t *testing.T) {
	setTestConfig(t, testJWTSecret, "15m")
	now := time.Now()
	secret := []byte(testJWTSecret)

	tests := []struct {
		name  string
		token string
	}{
		{
			name:  "empty token",
			token: "",
		},
		{
			name:  "malformed token",
			token: "not.a.jwt",
		},
		{
			name: "wrong secret",
			token: signTestToken(t, gojwt.SigningMethodHS256, gojwt.MapClaims{
				"user_id": "user-1", "session_id": "s-1", "email": "a@example.com",
				"type": "access", "iat": now.Unix(), "exp": now.Add(time.Minute).Unix(),
			}, []byte("different-secret-key-at-least-32-bytes!")),
		},
		{
			name: "wrong algorithm HS384",
			token: signTestToken(t, gojwt.SigningMethodHS384, gojwt.MapClaims{
				"user_id": "user-1", "session_id": "s-1", "email": "a@example.com",
				"type": "access", "iat": now.Unix(), "exp": now.Add(time.Minute).Unix(),
			}, secret),
		},
		{
			name: "wrong algorithm HS512",
			token: signTestToken(t, gojwt.SigningMethodHS512, gojwt.MapClaims{
				"user_id": "user-1", "session_id": "s-1", "email": "a@example.com",
				"type": "access", "iat": now.Unix(), "exp": now.Add(time.Minute).Unix(),
			}, secret),
		},
		{
			name: "algorithm none",
			token: signTestToken(t, gojwt.SigningMethodNone, gojwt.MapClaims{
				"user_id": "user-1", "session_id": "s-1", "email": "a@example.com",
				"type": "access", "iat": now.Unix(), "exp": now.Add(time.Minute).Unix(),
			}, nil),
		},
		{
			name: "missing exp",
			token: signTestToken(t, gojwt.SigningMethodHS256, gojwt.MapClaims{
				"user_id": "user-1", "session_id": "s-1", "email": "a@example.com",
				"type": "access", "iat": now.Unix(),
			}, secret),
		},
		{
			name: "expired token",
			token: signTestToken(t, gojwt.SigningMethodHS256, gojwt.MapClaims{
				"user_id": "user-1", "session_id": "s-1", "email": "a@example.com",
				"type": "access", "iat": now.Add(-10 * time.Minute).Unix(), "exp": now.Add(-time.Second).Unix(),
			}, secret),
		},
		{
			name: "future iat",
			token: signTestToken(t, gojwt.SigningMethodHS256, gojwt.MapClaims{
				"user_id": "user-1", "session_id": "s-1", "email": "a@example.com",
				"type": "access", "iat": now.Add(5 * time.Minute).Unix(), "exp": now.Add(10 * time.Minute).Unix(),
			}, secret),
		},
		{
			name: "wrong type refresh",
			token: signTestToken(t, gojwt.SigningMethodHS256, gojwt.MapClaims{
				"user_id": "user-1", "session_id": "s-1", "email": "a@example.com",
				"type": "refresh", "iat": now.Unix(), "exp": now.Add(time.Minute).Unix(),
			}, secret),
		},
		{
			name: "missing type",
			token: signTestToken(t, gojwt.SigningMethodHS256, gojwt.MapClaims{
				"user_id": "user-1", "session_id": "s-1", "email": "a@example.com",
				"iat": now.Unix(), "exp": now.Add(time.Minute).Unix(),
			}, secret),
		},
		{
			name: "non-string type",
			token: signTestToken(t, gojwt.SigningMethodHS256, gojwt.MapClaims{
				"user_id": "user-1", "session_id": "s-1", "email": "a@example.com",
				"type": 123, "iat": now.Unix(), "exp": now.Add(time.Minute).Unix(),
			}, secret),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ValidateAccessToken(tc.token); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestGenerateRefreshToken(t *testing.T) {
	t1, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t2, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if t1 == t2 {
		t.Fatalf("expected unique refresh tokens")
	}

	raw, err := base64.RawURLEncoding.DecodeString(t1)
	if err != nil {
		t.Fatalf("expected valid RawURLEncoding, got %v", err)
	}
	if len(raw) != 32 {
		t.Fatalf("expected 32 decoded bytes, got %d", len(raw))
	}
}

func TestHashRefreshToken(t *testing.T) {
	h1 := HashRefreshToken("token-a")
	h2 := HashRefreshToken("token-a")
	h3 := HashRefreshToken("token-b")

	if h1 != h2 {
		t.Fatalf("expected deterministic hash")
	}
	if h1 == h3 {
		t.Fatalf("expected different hashes for different tokens")
	}
	if h1 != sha256.Sum256([]byte("token-a")) {
		t.Fatalf("expected SHA-256 digest")
	}
}
