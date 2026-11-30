package inmem

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	redis  *redis.Client
	logger *log.Logger
}

func New(address string, password string, db int, logger *log.Logger) *Cache {
	c := redis.NewClient(&redis.Options{
		Addr:        address,
		Password:    password,
		DB:          db,
		DialTimeout: 10 * time.Second,
	})
	return &Cache{redis: c, logger: logger}
}

func (c *Cache) Check(ctx context.Context) error {
	err := c.redis.Ping(ctx).Err()
	if err != nil {
		return fmt.Errorf("redis ping failed: %w", err)
	}
	return nil
}

func (c *Cache) Close() {
	err := c.redis.Close()
	if err != nil {
		c.logger.Printf("redis close failed: %v", err)
	} else {
		c.logger.Printf("redis close success")
	}
}

func (c *Cache) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) {
	c.redis.Set(ctx, key, value, expiration)
}

func (c *Cache) Get(ctx context.Context, key string) (interface{}, error) {
	val, err := c.redis.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}
	return val, nil
}
