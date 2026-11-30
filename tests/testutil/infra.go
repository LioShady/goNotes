package testutil

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

// Infra отдаёт адреса и готовые соединения к поднятой инфраструктуре.
type Infra struct {
	NotesDBURL string
	AuthDBURL  string
	RedisAddr  string
	RedisPass  string
	RabbitURL  string
}

func LoadInfra(t *testing.T) *Infra {
	t.Helper()

	inf := &Infra{
		NotesDBURL: env("TEST_NOTES_DB_URL", "postgres://postgres:postgres@localhost:5433/goNotesNotes?sslmode=disable"),
		AuthDBURL:  env("TEST_AUTH_DB_URL", "postgres://postgres:postgres@localhost:5433/goNotesAuth?sslmode=disable"),
		RedisAddr:  env("TEST_REDIS_ADDR", "localhost:6380"),
		RedisPass:  env("TEST_REDIS_PASS", "redis"),
		RabbitURL:  env("TEST_RABBIT_URL", "amqp://guest:guest@localhost:5673/"),
	}

	waitFor(t, 30*time.Second, "notes DB", func() error {
		conn, err := pgx.Connect(t.Context(), inf.NotesDBURL)
		if err != nil {
			return err
		}
		defer conn.Close(t.Context())
		return conn.Ping(t.Context())
	})
	waitFor(t, 30*time.Second, "auth DB", func() error {
		conn, err := pgx.Connect(t.Context(), inf.AuthDBURL)
		if err != nil {
			return err
		}
		defer conn.Close(t.Context())
		return conn.Ping(t.Context())
	})
	waitFor(t, 30*time.Second, "redis", func() error {
		rdb := redis.NewClient(&redis.Options{Addr: inf.RedisAddr, Password: inf.RedisPass})
		defer rdb.Close()
		return rdb.Ping(t.Context()).Err()
	})

	return inf
}

// FlushRedis чистит Redis в DB 0..2, чтобы тесты не мешали друг другу.
func (i *Infra) FlushRedis(t *testing.T) {
	t.Helper()
	for db := 0; db <= 2; db++ {
		rdb := redis.NewClient(&redis.Options{Addr: i.RedisAddr, Password: i.RedisPass, DB: db})
		if err := rdb.FlushDB(t.Context()).Err(); err != nil {
			t.Fatalf("flush redis db %d: %v", db, err)
		}
		_ = rdb.Close()
	}
}

// ResetTables — TRUNCATE для таблиц конкретного сервиса.
func (i *Infra) ResetTables(t *testing.T, dbURL string, tables ...string) {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), dbURL)
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer conn.Close(t.Context())
	for _, tbl := range tables {
		if _, err := conn.Exec(t.Context(), "TRUNCATE "+tbl+" RESTART IDENTITY CASCADE"); err != nil {
			t.Fatalf("truncate %s: %v", tbl, err)
		}
	}
}

// NotesMigrations возвращает абсолютный путь к каталогу миграций notes-svc.
// Вычисляется через runtime.Caller, чтобы не зависеть от cwd при `go test ./...`.
func NotesMigrations(t *testing.T) string {
	t.Helper()
	return absPath(t, "services/notes/internal/storage/migrations")
}

// AuthMigrations возвращает абсолютный путь к каталогу миграций jwt-auth.
func AuthMigrations(t *testing.T) string {
	t.Helper()
	return absPath(t, "services/jwt-auth/internal/storage/migrations")
}

func absPath(t *testing.T, rel string) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatalf("cannot determine caller path")
	}
	// file — абсолютный путь к tests/testutil/infra.go
	root := filepath.Join(filepath.Dir(file), "..", "..")
	return filepath.Join(root, rel)
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func waitFor(t *testing.T, timeout time.Duration, name string, fn func() error) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		if lastErr = fn(); lastErr == nil {
			return
		}
		time.Sleep(300 * time.Millisecond)
	}
	t.Fatalf("%s not ready after %s: %v", name, timeout, lastErr)
}
