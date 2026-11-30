package config

import (
	"encoding/base64"
	"testing"
)

func TestNew_Success(t *testing.T) {
	secret := make([]byte, 32)
	for i := range secret {
		secret[i] = byte(i)
	}
	t.Setenv("JWT_SECRET_B64", base64.StdEncoding.EncodeToString(secret))
	t.Setenv("HTTP_PORT", "9999")
	t.Setenv("AUTH_GRPC_ADDR", "auth:9090")
	t.Setenv("NOTES_GRPC_ADDR", "notes:9091")

	cfg, err := New()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.HTTPPort != "9999" {
		t.Errorf("HTTPPort = %q, want 9999", cfg.HTTPPort)
	}
	if cfg.AuthAddr != "auth:9090" {
		t.Errorf("AuthAddr = %q", cfg.AuthAddr)
	}
	if cfg.NotesAddr != "notes:9091" {
		t.Errorf("NotesAddr = %q", cfg.NotesAddr)
	}
	if string(cfg.JWTSecret) != string(secret) {
		t.Errorf("JWTSecret mismatch")
	}
}

func TestNew_Defaults(t *testing.T) {
	secret := make([]byte, 32)
	t.Setenv("JWT_SECRET_B64", base64.StdEncoding.EncodeToString(secret))
	t.Setenv("HTTP_PORT", "")
	t.Setenv("AUTH_GRPC_ADDR", "")
	t.Setenv("NOTES_GRPC_ADDR", "")

	cfg, err := New()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.HTTPPort != "8080" {
		t.Errorf("HTTPPort = %q, want 8080", cfg.HTTPPort)
	}
	if cfg.AuthAddr != "localhost:9090" {
		t.Errorf("AuthAddr = %q", cfg.AuthAddr)
	}
	if cfg.NotesAddr != "localhost:9091" {
		t.Errorf("NotesAddr = %q", cfg.NotesAddr)
	}
}

func TestNew_MissingSecret(t *testing.T) {
	t.Setenv("JWT_SECRET_B64", "")
	if _, err := New(); err == nil {
		t.Fatal("expected error for missing secret")
	}
}

func TestNew_InvalidBase64(t *testing.T) {
	t.Setenv("JWT_SECRET_B64", "not-base64!!!")
	if _, err := New(); err == nil {
		t.Fatal("expected error for invalid base64")
	}
}

func TestNew_ShortSecret(t *testing.T) {
	t.Setenv("JWT_SECRET_B64", base64.StdEncoding.EncodeToString([]byte("short")))
	if _, err := New(); err == nil {
		t.Fatal("expected error for short secret")
	}
}
