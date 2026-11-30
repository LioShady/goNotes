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
		t.Fatalf("Get: %v, note=%v", err, got)
	}

	// до удаления теги есть в индексах
	for _, tag := range note.Tags {
		n, _ := cache.redis.SCard(ctx, nc.tagKey(tag.Name)).Result()
		if n != 1 {
			t.Fatalf("index for tag %q missing before delete", tag.Name)
		}
	}

	if err := nc.Delete(ctx, note); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	if _, err := nc.Get(ctx, note.ID); err != domain.ErrNoteNotFound {
		t.Fatalf("expected ErrNoteNotFound, got %v", err)
	}

	for _, tag := range note.Tags {
		n, _ := cache.redis.SCard(ctx, nc.tagKey(tag.Name)).Result()
		if n != 0 {
			t.Fatalf("index for tag %q not cleaned after delete (got %d)", tag.Name, n)
		}
	}
}
