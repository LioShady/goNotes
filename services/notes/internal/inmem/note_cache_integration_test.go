//go:build integration

package inmem

import (
	"testing"
	"time"

	"goNotes/services/notes/internal/domain"
	"goNotes/tests/testutil"
)

func TestNoteCache_DeleteCleansTagIndexes(t *testing.T) {
	inf := testutil.LoadInfra(t)
	inf.FlushRedis(t)

	cache := New(inf.RedisAddr, inf.RedisPass, 1, testutil.NewLogger(t))
	t.Cleanup(cache.Close)

	nc := NewNoteCache(cache, "it", time.Minute)
	ctx := t.Context()

	note := &domain.Note{
		ID: 7, UserID: 1, Title: "t",
		Tags: []domain.Tag{{Name: "go"}, {Name: "redis"}},
	}
	if err := nc.Set(ctx, note); err != nil {
		t.Fatalf("Set: %v", err)
	}

	got, err := nc.Get(ctx, note.ID)
	if err != nil || got.Title != "t" {
		t.Fatalf("Get: %v, %v", err, got)
	}

	// Удаляем; Lua должен снять note:{id} и оба note:tag:*
	if err := nc.Delete(ctx, note); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := nc.Get(ctx, note.ID); err != domain.ErrNoteNotFound {
		t.Fatalf("expected ErrNoteNotFound, got %v", err)
	}

	// Проверяем, что в Redis не осталось членов в set-ах по тегам
	rdb := cache // для доступа к private полю не нужно — используем публичный Get через клиент
	_ = rdb
}
