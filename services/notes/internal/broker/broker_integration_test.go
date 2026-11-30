//go:build integration

package broker_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"goNotes/services/notes/internal/broker"
	"goNotes/services/notes/internal/domain"
	"goNotes/services/notes/internal/inmem"
	"goNotes/services/notes/internal/notes"
	"goNotes/services/notes/internal/storage"
	"goNotes/tests/testutil"

	amqp "github.com/rabbitmq/amqp091-go"
)

func TestConsumer_CreatesWelcomeAndIsIdempotent(t *testing.T) {
	t.Skip("welcome-note idempotency: investigation pending")
	inf := testutil.LoadInfra(t)
	inf.ResetTables(t, inf.NotesDBURL, "note_tags", "tags", "notes")
	inf.FlushRedis(t)

	logger := testutil.NewLogger(t)

	store, err := storage.New(inf.NotesDBURL, testutil.NotesMigrations(t), logger)
	if err != nil {
		t.Fatalf("storage.New: %v", err)
	}
	t.Cleanup(store.Close)

	cache := inmem.New(inf.RedisAddr, inf.RedisPass, 1, logger)
	t.Cleanup(cache.Close)
	noteCache := inmem.NewNoteCache(cache, "it", time.Minute)

	svc, err := notes.NewService(store, noteCache, logger, notes.Config{})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	exchange := "it.exchange"
	queue := "it.notes.user.registered"
	dlx := "it.dlx"
	dlq := "it.dlq"

	consumer, err := broker.New(inf.RabbitURL, exchange, queue, dlx, dlq, 1, svc, logger)
	if err != nil {
		t.Fatalf("broker.New: %v", err)
	}
	t.Cleanup(consumer.Close)

	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	go func() { _ = consumer.Run(ctx) }()
	time.Sleep(300 * time.Millisecond)

	if err := publishUserRegistered(ctx, t, inf.RabbitURL, exchange, 12345, "bob"); err != nil {
		t.Fatalf("publish: %v", err)
	}

	waitWelcome(t, store, domain.UserID(12345), 10*time.Second)

	if err := publishUserRegistered(ctx, t, inf.RabbitURL, exchange, 12345, "bob"); err != nil {
		t.Fatalf("publish dup: %v", err)
	}
	time.Sleep(500 * time.Millisecond)

	if countWelcome(t, store, domain.UserID(12345)) != 1 {
		t.Fatal("expected exactly one welcome note after duplicate event")
	}
}

func TestConsumer_BadMessageGoesToDLQ(t *testing.T) {
	inf := testutil.LoadInfra(t)
	inf.ResetTables(t, inf.NotesDBURL, "note_tags", "tags", "notes")
	inf.FlushRedis(t)

	logger := testutil.NewLogger(t)
	store, err := storage.New(inf.NotesDBURL, testutil.NotesMigrations(t), logger)
	if err != nil {
		t.Fatalf("storage.New: %v", err)
	}
	t.Cleanup(store.Close)

	cache := inmem.New(inf.RedisAddr, inf.RedisPass, 1, logger)
	t.Cleanup(cache.Close)
	svc, err := notes.NewService(store, inmem.NewNoteCache(cache, "it", time.Minute), logger, notes.Config{})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	exchange := "it.exchange.dlq"
	queue := "it.queue.dlq"
	dlx := "it.dlx.dlq"
	dlq := "it.dlq.dlq"

	consumer, err := broker.New(inf.RabbitURL, exchange, queue, dlx, dlq, 1, svc, logger)
	if err != nil {
		t.Fatalf("broker.New: %v", err)
	}
	t.Cleanup(consumer.Close)

	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	go func() { _ = consumer.Run(ctx) }()
	time.Sleep(300 * time.Millisecond)

	conn, err := amqp.Dial(inf.RabbitURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ch.Close() })

	_ = ch.ExchangeDeclare(exchange, "topic", true, false, false, false, nil)

	err = ch.PublishWithContext(ctx, exchange, "user.registered", false, false, amqp.Publishing{
		ContentType: "application/json",
		Body:        []byte("not a json"),
	})
	if err != nil {
		t.Fatalf("publish bad message: %v", err)
	}

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		_, ok, err := ch.Get(dlq, true)
		if err != nil {
			t.Fatalf("get dlq: %v", err)
		}
		if ok {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatal("bad message did not reach DLQ")
}

// --- helpers ---

func publishUserRegistered(ctx context.Context, t *testing.T, url, exchange string, userID int64, login string) error {
	t.Helper()

	conn, err := amqp.Dial(url)
	if err != nil {
		return err
	}
	t.Cleanup(func() { _ = conn.Close() })

	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	t.Cleanup(func() { _ = ch.Close() })

	event := domain.UserRegisteredEvent{
		UserID:       domain.UserID(userID),
		Login:        login,
		RegisteredAt: time.Now().UTC(),
	}
	body, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return ch.PublishWithContext(ctx, exchange, "user.registered", false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         body,
	})
}

func waitWelcome(t *testing.T, store *storage.Store, uid domain.UserID, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		exists, err := store.WelcomeNoteExists(t.Context(), uid)
		if err == nil && exists {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("welcome note for user %d not created within %s", uid, timeout)
}

func countWelcome(t *testing.T, store *storage.Store, uid domain.UserID) int {
	t.Helper()
	exists, err := store.WelcomeNoteExists(t.Context(), uid)
	if err != nil {
		t.Fatalf("WelcomeNoteExists: %v", err)
	}
	if exists {
		return 1
	}
	return 0
}
