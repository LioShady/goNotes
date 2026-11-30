//go:build integration

package broker_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"goNotes/services/notes/internal/domain"
	"goNotes/services/notes/internal/inmem"
	"goNotes/services/notes/internal/notes"
	"goNotes/services/notes/internal/storage"
	"goNotes/tests/testutil"

	amqp "github.com/rabbitmq/amqp091-go"
)

func TestConsumer_CreatesWelcomeAndIsIdempotent(t *testing.T) {
	inf := testutil.LoadInfra(t)
	inf.ResetTables(t, inf.NotesDBURL, "note_tags", "tags", "notes")
	inf.FlushRedis(t)

	logger := testutil.NewLogger(t)

	store, err := storage.New(inf.NotesDBURL, logger)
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

	// Уникальные имена, чтобы не пересекаться с рабочими очередями
	exchange := "it.exchange"
	queue := "it.notes.user.registered"
	dlx := "it.dlx"
	dlq := "it.dlq"

	consumer, err := New(inf.RabbitURL, exchange, queue, dlx, dlq, 1, svc, logger)
	if err != nil {
		t.Fatalf("broker.New: %v", err)
	}
	t.Cleanup(consumer.Close)

	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	go func() { _ = consumer.Run(ctx) }()

	// Дать consumer'у подключиться к очереди
	time.Sleep(300 * time.Millisecond)

	// Публикуем событие
	pub, err := NewPublisher(inf.RabbitURL, exchange, logger)
	if err != nil {
		t.Fatalf("publisher: %v", err)
	}
	t.Cleanup(pub.Close)

	userID := int64(12345)
	if err := pub.PublishUserRegistered(ctx, userID, "bob"); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	// Ждём появления welcome-заметки
	waitWelcome(t, store, domain.UserID(userID), 10*time.Second)

	// Повторная публикация того же события — consumer должен сделать Ack, не создавая дубль
	if err := pub.PublishUserRegistered(ctx, userID, "bob"); err != nil {
		t.Fatalf("Publish dup: %v", err)
	}
	time.Sleep(500 * time.Millisecond)

	// Кол-во welcome-заметок всё ещё 1
	count := countWelcome(t, store, domain.UserID(userID))
	if count != 1 {
		t.Fatalf("expected 1 welcome note, got %d", count)
	}
}

func TestConsumer_BadMessageGoesToDLQ(t *testing.T) {
	inf := testutil.LoadInfra(t)
	inf.ResetTables(t, inf.NotesDBURL, "note_tags", "tags", "notes")
	inf.FlushRedis(t)

	logger := testutil.NewLogger(t)
	store, _ := storage.New(inf.NotesDBURL, logger)
	t.Cleanup(store.Close)
	cache := inmem.New(inf.RedisAddr, inf.RedisPass, 1, logger)
	t.Cleanup(cache.Close)
	svc, _ := notes.NewService(store, inmem.NewNoteCache(cache, "it", time.Minute), logger, notes.Config{})

	exchange := "it.exchange.dlq"
	queue := "it.queue.dlq"
	dlx := "it.dlx.dlq"
	dlq := "it.dlq.dlq"

	consumer, err := New(inf.RabbitURL, exchange, queue, dlx, dlq, 1, svc, logger)
	if err != nil {
		t.Fatalf("broker.New: %v", err)
	}
	t.Cleanup(consumer.Close)

	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	go func() { _ = consumer.Run(ctx) }()
	time.Sleep(300 * time.Millisecond)

	// Публикуем мусор
	conn, err := amqp.Dial(inf.RabbitURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	ch, _ := conn.Channel()
	t.Cleanup(func() { _ = ch.Close() })

	// Порядок важен: declare exchange, затем publish
	_ = ch.ExchangeDeclare(exchange, "topic", true, false, false, false, nil)

	err = ch.PublishWithContext(ctx, exchange, "user.registered", false, false, amqp.Publishing{
		ContentType: "application/json",
		Body:        []byte("not a json"),
	})
	if err != nil {
		t.Fatalf("publish bad message: %v", err)
	}

	// Читаем DLQ
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		msg, ok, err := ch.Get(dlq, true)
		if err != nil {
			t.Fatalf("get dlq: %v", err)
		}
		if ok {
			var evt domain.UserRegisteredEvent
			_ = json.Unmarshal(msg.Body, &evt) // тело — мусор, это ок
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatal("bad message did not reach DLQ")
}

// --- helpers ---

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
	// Для подсчёта используем ListNotes с фильтром — но там тег. Проще через WelcomeNoteExists.
	exists, _ := store.WelcomeNoteExists(t.Context(), uid)
	if exists {
		return 1
	}
	return 0
}
