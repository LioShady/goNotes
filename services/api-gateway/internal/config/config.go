package config

import (
	"encoding/base64"
	"fmt"
	"os"
)

type Config struct {
	HTTPPort  string
	AuthAddr  string
	NotesAddr string
	JWTSecret []byte
}

func New() (*Config, error) {

	JWTSECRET, err := getEnvBase64("JWT_SECRET_B64")
	if err != nil {
		return nil, err
	}

	return &Config{
		HTTPPort:  getEnv("HTTP_PORT", "8080"),
		AuthAddr:  getEnv("AUTH_GRPC_ADDR", "localhost:9090"),
		NotesAddr: getEnv("NOTES_GRPC_ADDR", "localhost:9091"),
		JWTSecret: JWTSECRET,
	}, nil
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}

func getEnvBase64(key string) ([]byte, error) {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		secret, err := base64.StdEncoding.DecodeString(value)
		if err != nil {
			return nil, fmt.Errorf("decode %s: %w", key, err)
		}

		if len(secret) < 32 {
			return nil, fmt.Errorf("%s must be at least 32 bytes", key)
		}
		return secret, nil
	}
	return nil, fmt.Errorf("%s is required", key)
}
