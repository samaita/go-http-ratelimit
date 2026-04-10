package ratelimit

import (
	"net/http"
	"time"
)

type resolvedLimit struct {
	rate    int
	window  time.Duration
	ruleKey string
}

func (rl *RateLimiter) resolveLimit(userKey string, r *http.Request) resolvedLimit {
	switch {
	case userKey == "" && rl.cfg.KeyFunc == nil:
		// Global mode
		return resolvedLimit{rl.cfg.Rate, rl.cfg.Window, "global"}
	case userKey == "":
		// Per-key mode but KeyFunc returned "": fall back to defaults
		return resolvedLimit{rl.cfg.DefaultRate, rl.cfg.DefaultWindow, "global"}
	default:
		// Per-key mode: find matching rule
		rule := findRule(rl.cfg.Rules, r)
		if rule != nil {
			return resolvedLimit{rule.Rate, rule.Window, rule.Key}
		}
		return resolvedLimit{rl.cfg.DefaultRate, rl.cfg.DefaultWindow, "default"}
	}
}
