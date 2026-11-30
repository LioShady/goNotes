package inmem

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"goNotes/services/notes/internal/domain"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type NoteCache struct {
	cache         *Cache
	prefix        string
	ttl           time.Duration
	invalidate    *redis.Script
	invalidateTag *redis.Script
}

func NewNoteCache(cache *Cache, prefix string, ttl time.Duration) *NoteCache {
	if prefix == "" {
		prefix = "notes"
	}

	return &NoteCache{
		cache:         cache,
		prefix:        prefix,
		ttl:           ttl,
		invalidate:    redis.NewScript(invalidateScript),
		invalidateTag: redis.NewScript(invalidateAllTagsScript),
	}
}

func (c *NoteCache) Get(ctx context.Context, id domain.NoteID) (*domain.Note, error) {
	raw, err := c.cache.redis.Get(ctx, c.noteKey(id)).Result()
	if errors.Is(err, redis.Nil) {
		return nil, domain.ErrNoteNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get note from cache: %w", err)
	}

	note := &domain.Note{}
	if err := json.Unmarshal([]byte(raw), note); err != nil {
		return nil, fmt.Errorf("unmarshal cached note: %w", err)
	}

	return note, nil
}

func (c *NoteCache) Set(ctx context.Context, note *domain.Note) error {
	raw, err := json.Marshal(note)
	if err != nil {
		return fmt.Errorf("marshal note for cache: %w", err)
	}

	if err := c.cache.redis.Set(ctx, c.noteKey(note.ID), raw, c.ttl).Err(); err != nil {
		return fmt.Errorf("set note to cache: %w", err)
	}

	for _, tag := range note.Tags {
		if err := c.cache.redis.SAdd(ctx, c.tagKey(tag.Name), strconv.FormatInt(int64(note.ID), 10)).Err(); err != nil {
			return fmt.Errorf("index note by tag in cache: %w", err)
		}
	}

	return nil
}

func (c *NoteCache) Delete(ctx context.Context, note *domain.Note) error {
	tags := make([]string, 0, len(note.Tags))
	for _, tag := range note.Tags {
		tags = append(tags, tag.Name)
	}

	keys := []string{c.noteKey(note.ID)}
	args := []interface{}{
		c.tagPrefix(),
		fmt.Sprintf("%d", note.ID),
	}
	for _, tag := range tags {
		args = append(args, tag)
	}

	if err := c.invalidate.Run(ctx, c.cache.redis, keys, args...).Err(); err != nil {
		return fmt.Errorf("invalidate note cache: %w", err)
	}

	return nil
}

func (c *NoteCache) InvalidateTags(ctx context.Context, id domain.NoteID, oldTags []domain.Tag) error {
	if len(oldTags) == 0 {
		return nil
	}

	args := []interface{}{
		c.tagPrefix(),
		fmt.Sprintf("%d", id),
	}
	for _, tag := range oldTags {
		args = append(args, tag.Name)
	}

	if err := c.invalidateTag.Run(ctx, c.cache.redis, nil, args...).Err(); err != nil {
		return fmt.Errorf("invalidate note tag indexes: %w", err)
	}

	return nil
}

func (c *NoteCache) noteKey(id domain.NoteID) string {
	return fmt.Sprintf("%s:note:%d", c.prefix, id)
}

func (c *NoteCache) tagKey(name string) string {
	return c.tagPrefix() + name
}

func (c *NoteCache) tagPrefix() string {
	return c.prefix + ":tag:"
}
