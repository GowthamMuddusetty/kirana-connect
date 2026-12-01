package models

import "time"

const (
	RevocationReasonLogout      = "logout"
	RevocationReasonRotation    = "rotation"
	RevocationReasonCompromised = "compromised"
)

type RefreshToken struct {
	ID               string
	UserID           string
	SessionID        string   // Identifies a login session, such as one on a particular device.
	TokenHash        [32]byte // SHA-256 always generates a 32-byte hash.
	ExpiresAt        time.Time
	RevokedAt        *time.Time // this *time.Time Allows RevokedAt to be nil when the token has not been revoked.
	RevocationReason *string
	CreatedAt        time.Time
}
