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
// Uses a pipeline to INCR, conditionally set PEXPIRE NX, and fetch PTTL.
func (s *Store) Increment(key string, window time.Duration) (int64, time.Time, error) {
	ctx := context.Background()

	var incrCmd *goredis.IntCmd
	var pttlCmd *goredis.DurationCmd

	_, err := s.client.Pipelined(ctx, func(pipe goredis.Pipeliner) error {
		incrCmd = pipe.Incr(ctx, key)
		pipe.ExpireNX(ctx, key, window)
		pttlCmd = pipe.PTTL(ctx, key)
		return nil
	})
	if err != nil {
		return 0, time.Time{}, err
	}

	count := incrCmd.Val()
	ttl := pttlCmd.Val()
	if ttl <= 0 {
		return count, time.Now().Add(window), nil
	}
	return count, time.Now().Add(ttl), nil
}

// Reset deletes the key from Redis.
func (s *Store) Reset(key string) error {
	return s.client.Del(context.Background(), key).Err()
}
