package config

import (
	"encoding/base64"
	"os"
	"testing"
)

func TestNew_Success(t *testing.T) {
	secret := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	t.Setenv("DB_NAME", "db")
	t.Setenv("DB_PASSWORD", "pass")
	t.Setenv("DB_HOST", "host")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_USER", "user")
	t.Setenv("REDIS_PORT", "6379")
	t.Setenv("REDIS_HOST", "redis-host")
	t.Setenv("REDIS_PASSWORD", "123")
	t.Setenv("REDIS_DB", "0")
	t.Setenv("JWT_SECRET_B64", secret)
	t.Setenv("PEPPER_SECRET_B64", secret)
	t.Setenv("RABBIT_URL", "amqp://")
	t.Setenv("RABBIT_EXCHANGE", "ex")
	t.Setenv("GRPC_PORT", "50051")

	cfg, err := New()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.GRPCPort != "50051" {
		t.Errorf("GRPCPort = %s", cfg.GRPCPort)
	}
	if len(cfg.JWTSECRET) != 32 {
		t.Errorf("JWTSECRET length = %d", len(cfg.JWTSECRET))
	}
}

func TestNew_MissingVar(t *testing.T) {
	os.Clearenv()
	_, err := New()
	if err == nil {
		t.Fatal("expected error")
	}
}
