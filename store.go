package ratelimit

import "time"

// Store is the interface for a rate limit counter backend.
type Store interface {
	// Increment increments the counter for key within window.
	// Returns the current count after increment.
	Increment(key string, window time.Duration) (count int64, err error)
	// Reset resets the counter for key.
	Reset(key string) error
}
