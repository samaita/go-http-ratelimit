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
	if cfg.KeyFunc != nil && len(cfg.Rules) == 0 && cfg.DefaultWindow <= 0 {
		panic("ratelimit: DefaultWindow must be > 0 when using KeyFunc without Rules")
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
		var (
			userKey string
			rate    int
			window  time.Duration
			ruleKey string
		)

		if rl.cfg.KeyFunc != nil {
			userKey = rl.cfg.KeyFunc(r)
		}

		if userKey == "" {
			// Global mode
			rate = rl.cfg.Rate
			window = rl.cfg.Window
			ruleKey = "global"
		} else {
			// Per-key mode: find matching rule
			rule := findRule(rl.cfg.Rules, r)
			if rule != nil {
				rate = rule.Rate
				window = rule.Window
				ruleKey = rule.Key
			} else {
				rate = rl.cfg.DefaultRate
				window = rl.cfg.DefaultWindow
				ruleKey = "default"
			}
		}

		compositeKey := fmt.Sprintf("%s:%s", userKey, ruleKey)

		count, err := rl.cfg.Store.Increment(compositeKey, window)
		if err != nil {
			log.Printf("ratelimit: store error for key %q: %v — allowing request", compositeKey, err)
			next.ServeHTTP(w, r)
			return
		}

		remaining := int64(rate) - count
		if remaining < 0 {
			remaining = 0
		}

		// We need the window reset time. For simplicity we approximate it as now+window
		// since the store manages the actual expiry. The MemoryStore sets expiresAt on
		// first increment; we can only approximate here without exposing internal state.
		resetAt := time.Now().Add(window).Unix()

		setHeaders(w, rate, int(remaining), resetAt)

		if rate <= 0 || count > int64(rate) {
			rl.cfg.ErrorHandler(w, r)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func setHeaders(w http.ResponseWriter, limit, remaining int, reset int64) {
	w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limit))
	w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
	w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(reset, 10))
}

func defaultErrorHandler(w http.ResponseWriter, _ *http.Request) {
	http.Error(w, "429 Too Many Requests", http.StatusTooManyRequests)
}
