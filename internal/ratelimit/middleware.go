package ratelimit

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"sync/atomic"
)

// Middleware provides HTTP rate limiting middleware.
type Middleware struct {
	limiter *SlidingWindowLimiter
	config  atomic.Value // *Config
}

// NewMiddleware creates a new rate limiting middleware.
func NewMiddleware(cfg *Config) *Middleware {
	m := &Middleware{
		limiter: NewLimiter(),
	}
	m.config.Store(cfg)
	return m
}

// UpdateConfig hot-reloads the rate limiting configuration.
func (m *Middleware) UpdateConfig(cfg *Config) {
	m.config.Store(cfg)
	log.Println("[RateLimit] Configuration updated")
}

// Handler wraps an http.Handler with rate limiting.
func (m *Middleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg := m.config.Load().(*Config)
		if !cfg.Enabled {
			next.ServeHTTP(w, r)
			return
		}

		// Find matching rule (first match wins, rules are ordered by specificity)
		for _, rule := range cfg.Rules {
			if !matchRule(rule, r) {
				continue
			}

			key := extractKey(rule.Key, r)
			if key == "" {
				break // can't extract key, skip rate limiting
			}
			key = rule.Name + ":" + key

			if !m.limiter.Allow(key, rule.Limit, rule.WindowDuration()) {
				log.Printf("[RateLimit] Triggered: rule=%s key=%s limit=%d/%s",
					rule.Name, key, rule.Limit, rule.Window)

				w.Header().Set("Retry-After", "30")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				json.NewEncoder(w).Encode(map[string]interface{}{
					"error":       "rate_limit_exceeded",
					"message":     "Too many requests, please try again later",
					"retry_after": 30,
				})
				return
			}

			// Only apply the first matching rule (most specific)
			break
		}

		next.ServeHTTP(w, r)
	})
}

func matchRule(rule Rule, r *http.Request) bool {
	// Check method
	if rule.Method != "*" && !strings.EqualFold(rule.Method, r.Method) {
		return false
	}

	// Check path pattern (prefix match)
	return strings.HasPrefix(r.URL.Path, rule.Pattern)
}

func extractKey(keyType string, r *http.Request) string {
	switch keyType {
	case "ip":
		return extractIP(r)
	case "session":
		if c, err := r.Cookie("ory_kratos_session"); err == nil {
			return c.Value[:min(16, len(c.Value))] // truncate for key size
		}
		return extractIP(r) // fallback to IP
	case "client_id":
		if cid := r.FormValue("client_id"); cid != "" {
			return cid
		}
		return extractIP(r)
	case "ip+phone":
		ip := extractIP(r)
		// Phone might be in the request body, but we can't read it here
		// without buffering. Use IP only as approximation.
		return ip
	default:
		return extractIP(r)
	}
}

func extractIP(r *http.Request) string {
	// Check X-Forwarded-For
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		parts := strings.SplitN(fwd, ",", 2)
		return strings.TrimSpace(parts[0])
	}
	// Check X-Real-IP
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	// Fallback to RemoteAddr
	ip, _, _ := strings.Cut(r.RemoteAddr, ":")
	return ip
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
