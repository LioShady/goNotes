//go:build integration

package api_test

import (
	"context"
	"net"
	"testing"
	"time"

	authv1 "goNotes/gen/proto/auth/v1"
	"goNotes/services/jwt-auth/internal/api"
	"goNotes/services/jwt-auth/internal/auth"
	"goNotes/services/jwt-auth/internal/hasher"
	"goNotes/services/jwt-auth/internal/inmem"
	"goNotes/services/jwt-auth/internal/storage"
	"goNotes/tests/testutil"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"
)

func TestAuthFlow_RegisterLoginRefreshLogout(t *testing.T) {
	inf := testutil.LoadInfra(t)
	inf.ResetTables(t, inf.AuthDBURL, "users")
	inf.FlushRedis(t)

	logger := testutil.NewLogger(t)

	store, err := storage.New(inf.AuthDBURL, testutil.AuthMigrations(t), hasher.New(4), logger)
	if err != nil {
		t.Fatalf("storage.New: %v", err)
	}
	t.Cleanup(store.Close)

	cache := inmem.New(inf.RedisAddr, inf.RedisPass, 0, logger)
	t.Cleanup(cache.Close)
	refreshStore := inmem.NewAuthSessionStore(cache, "it")

	pepper := []byte("0123456789abcdef0123456789abcdef")
	jwtMgr := auth.NewJWTManager(pepper, 15*time.Minute)
	svc, err := auth.NewService(store, refreshStore, jwtMgr, nil, auth.Config{
		AccessTTL: 15 * time.Minute, RefreshTTL: time.Hour, RefreshPepper: pepper,
	})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	lis := bufconn.Listen(1024 * 1024)
	gsrv := grpc.NewServer()
	authv1.RegisterAuthServiceServer(gsrv, api.NewGRPCServer(svc, logger))
	go func() { _ = gsrv.Serve(lis) }()
	t.Cleanup(gsrv.Stop)

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("grpc.NewClient: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	client := authv1.NewAuthServiceClient(conn)
	ctx := t.Context()

	// 1. Register
	reg, err := client.Register(ctx, &authv1.RegisterRequest{
		Login: "alice", Name: "Alice", Password: "secret",
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if reg.AccessToken == "" || reg.RefreshToken == "" {
		t.Fatal("empty tokens after register")
	}

	// 2. Повторная регистрация -> AlreadyExists
	_, err = client.Register(ctx, &authv1.RegisterRequest{
		Login: "alice", Name: "Alice2", Password: "secret",
	})
	if err == nil {
		t.Fatal("expected AlreadyExists on duplicate register")
	}

	// 3. Login неверный пароль -> Unauthenticated
	_, err = client.Login(ctx, &authv1.LoginRequest{Login: "alice", Password: "wrong"})
	if err == nil {
		t.Fatal("expected Unauthenticated on bad password")
	}

	// 4. Login ок
	login, err := client.Login(ctx, &authv1.LoginRequest{Login: "alice", Password: "secret"})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	// 5. Refresh
	ref, err := client.Refresh(ctx, &authv1.RefreshRequest{RefreshToken: login.RefreshToken})
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if ref.AccessToken == "" {
		t.Fatal("empty access token after refresh")
	}

	// 6. Повторный refresh старого -> reuse detected
	_, err = client.Refresh(ctx, &authv1.RefreshRequest{RefreshToken: login.RefreshToken})
	if err == nil {
		t.Fatal("expected reuse error")
	}

	// 7. Logout актуального
	if _, err := client.Logout(ctx, &authv1.LogoutRequest{RefreshToken: ref.RefreshToken}); err != nil {
		t.Fatalf("Logout: %v", err)
	}

	// 8. Refresh после logout -> Unauthenticated
	_, err = client.Refresh(ctx, &authv1.RefreshRequest{RefreshToken: ref.RefreshToken})
	if err == nil {
		t.Fatal("expected revoked error after logout")
	}

	// 9. Me с валидным access-токеном
	meCtx := metadata.AppendToOutgoingContext(ctx, "x-authorization", "Bearer "+ref.AccessToken)
	me, err := client.Me(meCtx, &authv1.MeRequest{})
	if err != nil {
		t.Fatalf("Me: %v", err)
	}
	if me.UserId == 0 {
		t.Fatal("empty user id from Me")
	}
}
