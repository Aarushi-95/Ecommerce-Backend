package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Gateway is the cache interface every service depends on.
// Using an interface (not a concrete type) keeps services testable.
type Gateway interface {
	Get(ctx context.Context, key string, dest interface{}) error
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) (bool, error)
	FlushPattern(ctx context.Context, pattern string) error
}

// ErrCacheMiss is returned when a key is not found in the cache.
var ErrCacheMiss = fmt.Errorf("cache miss")

// RedisGateway

// RedisGateway implements Gateway using go-redis.
type RedisGateway struct {
	client *redis.Client
}

// NewRedisGateway creates a new RedisGateway and verifies connectivity.
func NewRedisGateway(addr, password string, db int) (*RedisGateway, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           db,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("cache: redis ping: %w", err)
	}

	return &RedisGateway{client: client}, nil
}

func (g *RedisGateway) Get(ctx context.Context, key string, dest interface{}) error {
	raw, err := g.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return ErrCacheMiss
		}
		return fmt.Errorf("cache: get %s: %w", key, err)
	}
	return json.Unmarshal(raw, dest)
}

func (g *RedisGateway) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("cache: marshal %s: %w", key, err)
	}
	return g.client.Set(ctx, key, raw, ttl).Err()
}

func (g *RedisGateway) Delete(ctx context.Context, key string) error {
	return g.client.Del(ctx, key).Err()
}

func (g *RedisGateway) Exists(ctx context.Context, key string) (bool, error) {
	n, err := g.client.Exists(ctx, key).Result()
	return n > 0, err
}

func (g *RedisGateway) FlushPattern(ctx context.Context, pattern string) error {
	keys, err := g.client.Keys(ctx, pattern).Result()
	if err != nil {
		return err
	}
	if len(keys) == 0 {
		return nil
	}
	return g.client.Del(ctx, keys...).Err()
}

// NoopGateway — useful in tests or when Redis is not available

// NoopGateway is a no-op cache that always returns cache miss.
type NoopGateway struct{}

func (n *NoopGateway) Get(_ context.Context, _ string, _ interface{}) error { return ErrCacheMiss }
func (n *NoopGateway) Set(_ context.Context, _ string, _ interface{}, _ time.Duration) error {
	return nil
}
func (n *NoopGateway) Delete(_ context.Context, _ string) error         { return nil }
func (n *NoopGateway) Exists(_ context.Context, _ string) (bool, error) { return false, nil }
func (n *NoopGateway) FlushPattern(_ context.Context, _ string) error   { return nil }
