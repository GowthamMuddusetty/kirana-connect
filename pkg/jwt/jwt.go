package jwt

import (
	"fmt"
	"time"

	"github.com/GowthamMuddusetty/kirana-connect/internal/config"
	jwt "github.com/golang-jwt/jwt/v5"
)

func GenerateAccessToken(userID, email, sessionID string) (string, error) {
	expiry, err := time.ParseDuration(config.Config.JWTAccessExpiry)
	if err != nil {
		return "", err
	}

	claims := jwt.MapClaims{
		"user_id":    userID,
		"session_id": sessionID,
		"email":      email,
		"type":       "access",
		"exp":        time.Now().Add(expiry).Unix(),
		"iat":        time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(config.Config.JWTSecret))
}

// Production best practice: Never trust a token without validating its signature, expiry and intended purpose.
func ValidateAccessToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString,
		func(token *jwt.Token) (interface{}, error) {
			return []byte(config.Config.JWTSecret), nil
		},
		jwt.WithValidMethods([]string{"HS256"}), // Accepts only the HS256 signing algorithm.
		jwt.WithExpirationRequired(),            // Ensures the token contains an expiry time and has not expired.
		jwt.WithIssuedAt(),                      // Checks that the token was not issued in the future, if iat is present.
	)

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	// Ensures we accept only access tokens.
	if claims["type"] != "access" {
		return nil, fmt.Errorf("invalid token type")
	}

	return claims, nil
}
