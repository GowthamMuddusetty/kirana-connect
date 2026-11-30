package models

import "time"

const (
	SessionRevocationReasonLogout      = "logout"
	SessionRevocationReasonCompromised = "compromised"
	SessionRevocationReasonAdmin       = "admin"
)

type Session struct {
	ID               string
	UserID           string
	RevokedAt        *time.Time
	RevocationReason *string
	CreatedAt        time.Time
}
