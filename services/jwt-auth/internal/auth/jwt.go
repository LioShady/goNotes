package auth

import (
	"fmt"
	"goNotes/services/jwt-auth/internal/hasher"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"goNotes/services/jwt-auth/internal/domain"
)

type JWTManager struct {
	secret []byte
	ttl    time.Duration
}

func NewJWTManager(secret []byte, accessTTL time.Duration) *JWTManager {
	if accessTTL == 0 {
		accessTTL = 15 * time.Minute
	}
	return &JWTManager{
		secret: secret,
		ttl:    accessTTL,
	}
}

func (m *JWTManager) NewJTI() (string, error) {
	return hasher.GenerateOpaqueToken(24)
}

func (m *JWTManager) Issue(input domain.AccessClaims) (string, time.Time, error) {
	now := time.Now().UTC()
	if input.IssuedAt.IsZero() {
		input.IssuedAt = now
	}
	if input.NotBefore.IsZero() {
		input.NotBefore = input.IssuedAt
	}
	if input.ExpiresAt.IsZero() {
		input.ExpiresAt = input.IssuedAt.Add(m.ttl)
	}
	if input.JTI == "" {
		jti, err := m.NewJTI()
		if err != nil {
			return "", time.Time{}, err
		}
		input.JTI = jti
	}

	claims := accessJWTClaims{
		SessionID: string(input.SessionID),
		Roles:     input.Roles,
		Login:     input.Login,
		// registered claims
		Subject:   strconv.FormatInt(int64(input.UserID), 10),
		ExpiresAt: jwt.NewNumericDate(input.ExpiresAt),
		NotBefore: jwt.NewNumericDate(input.NotBefore),
		IssuedAt:  jwt.NewNumericDate(input.IssuedAt),
		ID:        input.JTI,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign access token: %w", err)
	}

	return signed, input.ExpiresAt, nil
}

func (m *JWTManager) ParseAndValidate(raw string) (domain.AccessClaims, error) {
	claims := &accessJWTClaims{}
	options := []jwt.ParserOption{
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithLeeway(5 * time.Second),
	}

	token, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (interface{}, error) {
		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected signing method: %s", token.Method.Alg())
		}
		return m.secret, nil
	}, options...)
	if err != nil {
		return domain.AccessClaims{}, domain.ErrUnauthorized
	}
	if !token.Valid {
		return domain.AccessClaims{}, domain.ErrUnauthorized
	}
	if claims.Subject == "" || claims.SessionID == "" || claims.ID == "" {
		return domain.AccessClaims{}, domain.ErrInvalidToken
	}
	if claims.ExpiresAt == nil || claims.IssuedAt == nil || claims.NotBefore == nil {
		return domain.AccessClaims{}, domain.ErrInvalidToken
	}

	userID, err := strconv.Atoi(claims.Subject)
	if err != nil {
		return domain.AccessClaims{}, domain.ErrInvalidToken
	}
	return domain.AccessClaims{
		UserID:    domain.UserID(userID),
		SessionID: domain.SessionID(claims.SessionID),
		Login:     claims.Login,
		JTI:       claims.ID,
		Roles:     claims.Roles,
		IssuedAt:  claims.IssuedAt.Time,
		NotBefore: claims.NotBefore.Time,
		ExpiresAt: claims.ExpiresAt.Time,
	}, nil
}

type accessJWTClaims struct {
	SessionID string   `json:"sid"`
	Roles     []string `json:"roles,omitempty"`
	Login     string   `json:"login"`
	jwt.RegisteredClaims
}
