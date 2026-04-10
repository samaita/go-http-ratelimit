package redis

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// Store implements ratelimit.Store using Redis INCR + EXPIRE.
type Store struct {
	client *goredis.Client
}

// New creates a Store wrapping the provided *redis.Client.
func New(client *goredis.Client) *Store {
	return &Store{client: client}
}

// Increment increments the key counter in Redis within the given window.
// Uses INCR; sets EXPIRE only on the first increment to avoid resetting the window.
func (s *Store) Increment(key string, window time.Duration) (int64, error) {
	ctx := context.Background()

	count, err := s.client.Incr(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	// Set expiry only on first increment so the window isn't reset on every hit.
	if count == 1 {
		if err := s.client.Expire(ctx, key, window).Err(); err != nil {
			return count, err
		}
	}
	return count, nil
}

// Reset deletes the key from Redis.
func (s *Store) Reset(key string) error {
	return s.client.Del(context.Background(), key).Err()
}
