package auth

import (
	"goNotes/services/jwt-auth/internal/domain"
	"testing"
	"time"
)

func TestJWTManager_IssueAndParse(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	mgr := NewJWTManager(secret, 15*time.Minute)

	claims := domain.AccessClaims{
		UserID:    42,
		SessionID: "sess-123",
		Login:     "alice",
		Roles:     []string{"user", "admin"},
	}

	tokenStr, exp, err := mgr.Issue(claims)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	if tokenStr == "" || exp.IsZero() {
		t.Fatal("expected non-empty token and exp")
	}

	// Успешный парсинг
	parsed, err := mgr.ParseAndValidate(tokenStr)
	if err != nil {
		t.Fatalf("ParseAndValidate() error = %v", err)
	}

	if parsed.UserID != claims.UserID {
		t.Errorf("UserID = %v, want %v", parsed.UserID, claims.UserID)
	}
	if parsed.SessionID != claims.SessionID {
		t.Errorf("SessionID = %v, want %v", parsed.SessionID, claims.SessionID)
	}
	if len(parsed.Roles) != 2 || parsed.Roles[1] != "admin" {
		t.Errorf("Roles mismatch: %v", parsed.Roles)
	}

	// Парсинг с неверным секретом
	wrongMgr := NewJWTManager([]byte("wrong-secret-wrong-secret-wrong!"), 15*time.Minute)
	if _, err := wrongMgr.ParseAndValidate(tokenStr); err == nil {
		t.Error("expected error for wrong secret")
	}

	// Парсинг мусора
	if _, err := mgr.ParseAndValidate("invalid.token.here"); err == nil {
		t.Error("expected error for invalid token string")
	}
}

func TestJWTManager_Expired(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	mgr := NewJWTManager(secret, -1*time.Minute) // токен уже истёк

	tokenStr, _, _ := mgr.Issue(domain.AccessClaims{UserID: 1, SessionID: "s"})
	if _, err := mgr.ParseAndValidate(tokenStr); err == nil {
		t.Error("expected error for expired token")
	}
}
