package config

import (
	"os"
	"testing"
	"time"
)

func TestNew_Success(t *testing.T) {
	envs := map[string]string{
		"DB_NAME": "notes_db", "DB_PASSWORD": "pass", "DB_HOST": "localhost", "DB_PORT": "5432", "DB_USER": "user",
		"REDIS_PORT": "6379", "REDIS_HOST": "localhost", "REDIS_PASSWORD": "123", "REDIS_DB": "0",
		"RABBIT_URL": "amqp://guest:guest@localhost:5672/", "RABBIT_EXCHANGE": "ex", "RABBIT_QUEUE": "q",
		"RABBIT_DLQ": "dlq", "RABBIT_DLX": "dlx", "RABBIT_PREFETCH": "10",
		"GRPC_PORT": "50051", "NOTE_CACHE_TTL": "5m",
	}
	for k, v := range envs {
		t.Setenv(k, v)
	}

	cfg, err := New()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.DBNAME != "notes_db" || cfg.DBPORT != "5432" {
		t.Errorf("db config parsing failed")
	}
	if cfg.RDB != 0 || cfg.RabbitPrefetch != 10 {
		t.Errorf("int config parsing failed")
	}
	if cfg.NoteCacheTTL != 5*time.Minute {
		t.Errorf("duration parsing failed, got %v", cfg.NoteCacheTTL)
	}
}

func TestNew_MissingVar(t *testing.T) {
	// Очищаем окружение
	os.Clearenv()

	_, err := New()
	if err == nil {
		t.Fatal("expected error due to missing env vars")
	}
}

func TestNew_InvalidDuration(t *testing.T) {
	envs := map[string]string{
		"DB_NAME": "n", "DB_PASSWORD": "p", "DB_HOST": "h", "DB_PORT": "p", "DB_USER": "u",
		"REDIS_PORT": "p", "REDIS_HOST": "h", "REDIS_PASSWORD": "p", "REDIS_DB": "0",
		"RABBIT_URL": "u", "RABBIT_EXCHANGE": "e", "RABBIT_QUEUE": "q",
		"RABBIT_DLQ": "d", "RABBIT_DLX": "d", "RABBIT_PREFETCH": "1",
		"GRPC_PORT": "50051", "NOTE_CACHE_TTL": "invalid-duration",
	}
	for k, v := range envs {
		t.Setenv(k, v)
	}

	if _, err := New(); err == nil {
		t.Fatal("expected duration parse error")
	}
}
