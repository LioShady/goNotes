package domain

import "time"

type UserID int
type SessionID string

type ClientMeta struct {
	UserAgent string
	IP        string
}

type SessionStatus string

const (
	SessionActive  SessionStatus = "active"
	SessionRevoked SessionStatus = "revoked"
	SessionExpired SessionStatus = "expired"
)

type AuthSession struct {
	ID        SessionID
	UserID    UserID
	UserLogin string
	Status    SessionStatus
	CreatedAt time.Time
	ExpiresAt time.Time
	RevokedAt *time.Time
}

type RotateResult string

const (
	RotateOK       RotateResult = "ok"
	RotateNotFound RotateResult = "not_found"
	RotateExpired  RotateResult = "expired"
	RotateReused   RotateResult = "reused"
	RotateInvalid  RotateResult = "invalid"
	RotateRevoked  RotateResult = "revoked"
)

type AccessClaims struct {
	UserID    UserID
	SessionID SessionID
	Login     string
	JTI       string
	Roles     []string
	IssuedAt  time.Time
	NotBefore time.Time
	ExpiresAt time.Time
}
