package ratelimit

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"
)

// Config configures a RateLimiter.
type Config struct {
	// Global mode: Rate + Window (used when KeyFunc is nil or returns "").
	Rate   int
	Window time.Duration

	// Per-key mode.
	KeyFunc       func(*http.Request) string
	Rules         []Rule
	DefaultRate   int
	DefaultWindow time.Duration

	// ErrorHandler is called when rate limit is exceeded.
	// Defaults to a 429 response with a plain-text body.
	ErrorHandler func(http.ResponseWriter, *http.Request)

	// Store is the counter backend. Defaults to MemoryStore.
	Store Store
}

// RateLimiter is the middleware handler.
type RateLimiter struct {
	cfg Config
}

// New creates a RateLimiter from cfg.
// Panics if Window <= 0 (in global mode) or DefaultWindow <= 0 (in per-key mode without Rules).
func New(cfg Config) *RateLimiter {
	if cfg.KeyFunc == nil && cfg.Window <= 0 {
		panic("ratelimit: Window must be > 0")
	}
	if cfg.KeyFunc != nil && cfg.DefaultWindow <= 0 {
		panic("ratelimit: DefaultWindow must be > 0 when using KeyFunc")
	}
	for i, rule := range cfg.Rules {
		if rule.Window <= 0 {
			panic(fmt.Sprintf("ratelimit: Rules[%d].Window must be > 0", i))
		}
	}

	if cfg.Store == nil {
		cfg.Store = NewMemoryStore()
	}
	if cfg.ErrorHandler == nil {
		cfg.ErrorHandler = defaultErrorHandler
	}
	return &RateLimiter{cfg: cfg}
}

// Middleware wraps next with rate limiting.
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var userKey string
		if rl.cfg.KeyFunc != nil {
			userKey = rl.cfg.KeyFunc(r)
		}

		limit := rl.resolveLimit(userKey, r)

		compositeKey := "global"
		if userKey != "" {
			compositeKey = fmt.Sprintf("%s:%s", userKey, limit.ruleKey)
		}

		count, resetAt, err := rl.cfg.Store.Increment(compositeKey, limit.window)
		if err != nil {
			log.Printf("ratelimit: store error for key %q: %v — allowing request", compositeKey, err)
			next.ServeHTTP(w, r)
			return
		}

		remaining := int64(limit.rate) - count
		if remaining < 0 {
			remaining = 0
		}

		setHeaders(w, limit.rate, int(remaining), resetAt.Unix())

		if limit.rate <= 0 || count > int64(limit.rate) {
			rl.cfg.ErrorHandler(w, r)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func setHeaders(w http.ResponseWriter, max, remaining int, reset int64) {
	w.Header().Set("X-RateLimit-Limit", strconv.Itoa(max))
	w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
	w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(reset, 10))
}

func defaultErrorHandler(w http.ResponseWriter, _ *http.Request) {
	http.Error(w, "429 Too Many Requests", http.StatusTooManyRequests)
}
