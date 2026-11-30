//go:build integration

package inmem

import (
	"testing"
	"time"

	"goNotes/services/jwt-auth/internal/domain"
	"goNotes/tests/testutil"
)

func TestAuthSessionStore_RotationLifecycle(t *testing.T) {
	inf := testutil.LoadInfra(t)
	inf.FlushRedis(t)

	cache := New(inf.RedisAddr, inf.RedisPass, 0, testutil.NewLogger(t))
	t.Cleanup(cache.Close)
	store := NewAuthSessionStore(cache, "it")
	ctx := t.Context()

	// 1. Создание
	if err := store.CreateSession(ctx, &domain.AuthSession{
		ID: "sess-1", UserID: 100, ExpiresAt: time.Now().Add(time.Hour),
	}, "digest-1"); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	// 2. Успешная ротация
	sess, res, err := store.RotateRefresh(ctx, "digest-1", "digest-2",
		time.Now(), time.Now().Add(time.Hour))
	if err != nil || res != domain.RotateOK {
		t.Fatalf("RotateRefresh: err=%v, res=%v", err, res)
	}
	if sess.UserID != 100 || sess.ID != "sess-1" {
		t.Fatalf("unexpected session: %+v", sess)
	}

	// 3. Повтор старого -> reused
	_, res, _ = store.RotateRefresh(ctx, "digest-1", "digest-3",
		time.Now(), time.Now().Add(time.Hour))
	if res != domain.RotateReused {
		t.Fatalf("expected RotateReused, got %v", res)
	}

	// 4. Revoke актуального
	if err := store.RevokeRefresh(ctx, "digest-2"); err != nil {
		t.Fatalf("RevokeRefresh: %v", err)
	}
	got, err := store.GetByRefreshDigest(ctx, "digest-2")
	if err != nil {
		t.Fatalf("GetByRefreshDigest: %v", err)
	}
	if got.Status != domain.SessionRevoked {
		t.Fatalf("expected revoked, got %v", got.Status)
	}

	// 5. Ротация revoked -> revoked
	_, res, _ = store.RotateRefresh(ctx, "digest-2", "digest-4",
		time.Now(), time.Now().Add(time.Hour))
	if res != domain.RotateRevoked {
		t.Fatalf("expected RotateRevoked, got %v", res)
	}

	// 6. Несуществующий -> not_found
	_, res, _ = store.RotateRefresh(ctx, "missing", "d", time.Now(), time.Now().Add(time.Hour))
	if res != domain.RotateNotFound {
		t.Fatalf("expected RotateNotFound, got %v", res)
	}
}

func TestAuthSessionStore_ExpiredRotation(t *testing.T) {
	inf := testutil.LoadInfra(t)
	inf.FlushRedis(t)

	cache := New(inf.RedisAddr, inf.RedisPass, 0, testutil.NewLogger(t))
	t.Cleanup(cache.Close)
	store := NewAuthSessionStore(cache, "it")
	ctx := t.Context()

	// Создаём сессию с истечением «в прошлом»
	_ = store.CreateSession(ctx, &domain.AuthSession{
		ID: "s", UserID: 1, ExpiresAt: time.Now().Add(50 * time.Millisecond),
	}, "d")
	time.Sleep(100 * time.Millisecond)

	_, res, _ := store.RotateRefresh(ctx, "d", "d2",
		time.Now(), time.Now().Add(time.Hour))
	if res != domain.RotateExpired {
		t.Fatalf("expected RotateExpired, got %v", res)
	}
}
