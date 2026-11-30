package jwt

import (
    "crypto/rand"
    "crypto/sha256"
    "encoding/base64"
)

func GenerateRefreshToken() (string, error) {
    token := make([]byte, 32)

    if _, err := rand.Read(token); err != nil {
        return "", err
    }

    return base64.RawURLEncoding.EncodeToString(token), nil
}

func HashRefreshToken(token string) [32]byte {
    return sha256.Sum256([]byte(token))
}