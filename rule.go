package ratelimit

import (
	"net/http"
	"strings"
	"time"
)

// Rule defines rate limiting for requests matching a method + path pattern.
type Rule struct {
	Key    string        // format: "METHOD /path" — supports :param and * wildcards
	Rate   int
	Window time.Duration
}

// matchScore represents how specifically a rule matched.
// Higher score = more specific.
type matchScore int

const (
	noMatch         matchScore = 0
	wildcardMatch   matchScore = 1
	paramMatch      matchScore = 2
	exactMatch      matchScore = 3
)

// matchRule returns the match score for the rule against method and path.
func matchRule(rule Rule, method, path string) matchScore {
	parts := strings.SplitN(rule.Key, " ", 2)
	if len(parts) != 2 {
		return noMatch
	}
	ruleMethod, rulePath := parts[0], parts[1]

	methodScore := matchSegment(ruleMethod, method)
	if methodScore == noMatch {
		return noMatch
	}

	pathScore := matchPath(rulePath, path)
	if pathScore == noMatch {
		return noMatch
	}

	// Return minimum specificity of method and path matching
	if methodScore < pathScore {
		return methodScore
	}
	return pathScore
}

func matchSegment(pattern, value string) matchScore {
	if pattern == "*" {
		return wildcardMatch
	}
	if pattern == value {
		return exactMatch
	}
	return noMatch
}

func matchPath(pattern, path string) matchScore {
	patternSegs := strings.Split(strings.Trim(pattern, "/"), "/")
	pathSegs := strings.Split(strings.Trim(path, "/"), "/")

	// Trailing wildcard: pattern ends with *, matches any sub-path
	if len(patternSegs) > 0 && patternSegs[len(patternSegs)-1] == "*" {
		prefix := patternSegs[:len(patternSegs)-1]
		if len(pathSegs) < len(prefix) {
			return noMatch
		}
		score := exactMatch
		for i, seg := range prefix {
			s := matchSegment(seg, pathSegs[i])
			if s == noMatch {
				return noMatch
			}
			if s < score {
				score = s
			}
		}
		return wildcardMatch
	}

	if len(patternSegs) != len(pathSegs) {
		return noMatch
	}

	score := exactMatch
	hasParam := false
	for i, seg := range patternSegs {
		if seg == "*" {
			if score > wildcardMatch {
				score = wildcardMatch
			}
		} else if strings.HasPrefix(seg, ":") {
			hasParam = true
			if score > paramMatch {
				score = paramMatch
			}
		} else if seg != pathSegs[i] {
			return noMatch
		}
	}

	if score == exactMatch && !hasParam {
		return exactMatch
	}
	return score
}

// findRule returns the best-matching Rule for the request. Returns nil if no match.
func findRule(rules []Rule, r *http.Request) *Rule {
	best := noMatch
	var bestRule *Rule
	for i := range rules {
		score := matchRule(rules[i], r.Method, r.URL.Path)
		if score > best {
			best = score
			bestRule = &rules[i]
		}
	}
	return bestRule
}
