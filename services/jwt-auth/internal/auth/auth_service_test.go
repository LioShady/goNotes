package auth

import (
	"context"
	"goNotes/services/jwt-auth/internal/domain"
	"testing"
	"time"
)

type mockRefreshStore struct {
	createSessionFn func(ctx context.Context, session *domain.AuthSession, refreshDigest string) error
	rotateFn        func(ctx context.Context, oldDigest, newDigest string, now, refreshExp time.Time) (domain.AuthSession, domain.RotateResult, error)
	revokeFn        func(ctx context.Context, digest string) error
}

func (m *mockRefreshStore) CreateSession(ctx context.Context, s *domain.AuthSession, d string) error {
	if m.createSessionFn != nil {
		return m.createSessionFn(ctx, s, d)
	}
	return nil
}
func (m *mockRefreshStore) GetByRefreshDigest(ctx context.Context, d string) (domain.AuthSession, error) {
	return domain.AuthSession{}, nil
}
func (m *mockRefreshStore) RotateRefresh(ctx context.Context, o, n string, now, exp time.Time) (domain.AuthSession, domain.RotateResult, error) {
	if m.rotateFn != nil {
		return m.rotateFn(ctx, o, n, now, exp)
	}
	return domain.AuthSession{}, domain.RotateOK, nil
}
func (m *mockRefreshStore) RevokeRefresh(ctx context.Context, d string) error {
	if m.revokeFn != nil {
		return m.revokeFn(ctx, d)
	}
	return nil
}

func TestRotateError(t *testing.T) {
	tests := []struct {
		res  domain.RotateResult
		want error
	}{
		{domain.RotateNotFound, domain.ErrInvalidToken},
		{domain.RotateExpired, domain.ErrSessionExpired},
		{domain.RotateReused, domain.ErrTokenReuse},
		{domain.RotateRevoked, domain.ErrSessionRevoked},
		{domain.RotateInvalid, domain.ErrInvalidToken},
	}
	for _, tt := range tests {
		if got := rotateError(tt.res); got != tt.want {
			t.Errorf("rotateError(%v) = %v, want %v", tt.res, got, tt.want)
		}
	}
}

func TestService_Refresh(t *testing.T) {
	pepper := []byte("0123456789abcdef0123456789abcdef")
	jwtMgr := NewJWTManager(pepper, 15*time.Minute)

	// Успешный кейс
	store := &mockRefreshStore{
		rotateFn: func(ctx context.Context, o, n string, now, exp time.Time) (domain.AuthSession, domain.RotateResult, error) {
			return domain.AuthSession{ID: "sess-2", UserID: 1, UserLogin: "alice"}, domain.RotateOK, nil
		},
	}
	srv := &Service{
		refreshStore:  store,
		jwt:           jwtMgr,
		refreshTTL:    time.Hour,
		accessTTL:     15 * time.Minute,
		refreshPepper: pepper,
	}

	res, err := srv.Refresh(context.Background(), "old-refresh-token")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.AccessToken == "" || res.RefreshToken == "" {
		t.Error("tokens should not be empty")
	}

	// Ошибка ротации (reused)
	store.rotateFn = func(ctx context.Context, o, n string, now, exp time.Time) (domain.AuthSession, domain.RotateResult, error) {
		return domain.AuthSession{}, domain.RotateReused, nil
	}
	if _, err := srv.Refresh(context.Background(), "old"); err != domain.ErrTokenReuse {
		t.Errorf("expected ErrTokenReuse, got %v", err)
	}
}

func TestService_Logout(t *testing.T) {
	pepper := []byte("0123456789abcdef0123456789abcdef")
	revoked := false
	store := &mockRefreshStore{
		revokeFn: func(ctx context.Context, d string) error {
			revoked = true
			return nil
		},
	}
	srv := &Service{refreshStore: store, refreshPepper: pepper}

	err := srv.Logout(context.Background(), "some-token")
	if err != nil {
		t.Fatal(err)
	}
	if !revoked {
		t.Error("expected RevokeRefresh to be called")
	}
}

func TestService_Authenticate_MissingToken(t *testing.T) {
	srv := &Service{}
	_, err := srv.Authenticate(context.Background(), "")
	if err != domain.ErrMissingToken {
		t.Errorf("expected ErrMissingToken, got %v", err)
	}
}
