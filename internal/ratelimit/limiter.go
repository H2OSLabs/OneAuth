package ratelimit

import (
	"sync"
	"time"
)

// SlidingWindowLimiter implements a sliding window rate limiter.
type SlidingWindowLimiter struct {
	windows sync.Map // key → *window
}

type window struct {
	mu     sync.Mutex
	events []int64 // unix nano timestamps
}

// NewLimiter creates a new sliding window rate limiter.
// It starts a background goroutine to clean up expired entries.
func NewLimiter() *SlidingWindowLimiter {
	l := &SlidingWindowLimiter{}
	go l.cleanupLoop()
	return l
}

// Allow checks if a request is allowed under the given limit and window duration.
// Returns true if allowed, false if rate limited.
func (l *SlidingWindowLimiter) Allow(key string, limit int, windowDur time.Duration) bool {
	now := time.Now().UnixNano()
	cutoff := now - windowDur.Nanoseconds()

	val, _ := l.windows.LoadOrStore(key, &window{})
	w := val.(*window)

	w.mu.Lock()
	defer w.mu.Unlock()

	// Remove expired events
	valid := w.events[:0]
	for _, ts := range w.events {
		if ts > cutoff {
			valid = append(valid, ts)
		}
	}
	w.events = valid

	if len(w.events) >= limit {
		return false
	}

	w.events = append(w.events, now)
	return true
}

// Count returns the current count for a key within the window.
func (l *SlidingWindowLimiter) Count(key string, windowDur time.Duration) int {
	now := time.Now().UnixNano()
	cutoff := now - windowDur.Nanoseconds()

	val, ok := l.windows.Load(key)
	if !ok {
		return 0
	}
	w := val.(*window)

	w.mu.Lock()
	defer w.mu.Unlock()

	count := 0
	for _, ts := range w.events {
		if ts > cutoff {
			count++
		}
	}
	return count
}

// cleanupLoop periodically removes expired entries to prevent memory leaks.
func (l *SlidingWindowLimiter) cleanupLoop() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		now := time.Now().UnixNano()
		// Use a generous cutoff of 10 minutes for cleanup
		cutoff := now - (10 * time.Minute).Nanoseconds()

		l.windows.Range(func(key, val interface{}) bool {
			w := val.(*window)
			w.mu.Lock()
			// Remove events older than 10 minutes
			valid := w.events[:0]
			for _, ts := range w.events {
				if ts > cutoff {
					valid = append(valid, ts)
				}
			}
			w.events = valid
			empty := len(w.events) == 0
			w.mu.Unlock()

			// Remove empty windows
			if empty {
				l.windows.Delete(key)
			}
			return true
		})
	}
}
