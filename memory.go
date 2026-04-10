package ratelimit

import (
	"sync"
	"time"
)

type entry struct {
	count     int64
	expiresAt time.Time
}

// MemoryStore is an in-memory Store backed by a mutex-protected map.
type MemoryStore struct {
	mu      sync.Mutex
	entries map[string]*entry
	stopCh  chan struct{}
}

// NewMemoryStore creates a MemoryStore and starts a background cleanup goroutine.
func NewMemoryStore() *MemoryStore {
	ms := &MemoryStore{
		entries: make(map[string]*entry),
		stopCh:  make(chan struct{}),
	}
	go ms.cleanup()
	return ms
}

// Increment increments the counter for key within window.
func (ms *MemoryStore) Increment(key string, window time.Duration) (int64, time.Time, error) {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	now := time.Now()
	e, ok := ms.entries[key]
	if !ok || now.After(e.expiresAt) {
		e = &entry{
			count:     1,
			expiresAt: now.Add(window),
		}
		ms.entries[key] = e
		return 1, e.expiresAt, nil
	}
	e.count++
	return e.count, e.expiresAt, nil
}

// Reset removes the counter for key.
func (ms *MemoryStore) Reset(key string) error {
	ms.mu.Lock()
	delete(ms.entries, key)
	ms.mu.Unlock()
	return nil
}

// Stop halts the background cleanup goroutine.
func (ms *MemoryStore) Stop() {
	close(ms.stopCh)
}

func (ms *MemoryStore) cleanup() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			now := time.Now()
			ms.mu.Lock()
			for k, e := range ms.entries {
				if now.After(e.expiresAt) {
					delete(ms.entries, k)
				}
			}
			ms.mu.Unlock()
		case <-ms.stopCh:
			return
		}
	}
}
