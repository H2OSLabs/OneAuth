package ratelimit

import (
	"sync"
	"testing"
	"time"
)

func TestLimiter_Allow_UnderLimit(t *testing.T) {
	l := &SlidingWindowLimiter{}

	for i := 0; i < 5; i++ {
		if !l.Allow("test-key", 5, time.Minute) {
			t.Fatalf("request %d should be allowed (limit=5)", i+1)
		}
	}
}

func TestLimiter_Allow_ExactLimit(t *testing.T) {
	l := &SlidingWindowLimiter{}

	// Fill up to the limit
	for i := 0; i < 10; i++ {
		l.Allow("exact", 10, time.Minute)
	}

	// Next one should be denied
	if l.Allow("exact", 10, time.Minute) {
		t.Fatal("request at limit should be denied")
	}
}

func TestLimiter_Allow_DifferentKeys(t *testing.T) {
	l := &SlidingWindowLimiter{}

	// Fill key-a
	for i := 0; i < 3; i++ {
		l.Allow("key-a", 3, time.Minute)
	}
	if l.Allow("key-a", 3, time.Minute) {
		t.Fatal("key-a should be rate limited")
	}

	// key-b should still be allowed
	if !l.Allow("key-b", 3, time.Minute) {
		t.Fatal("key-b should be allowed (independent key)")
	}
}

func TestLimiter_Allow_WindowExpiration(t *testing.T) {
	l := &SlidingWindowLimiter{}

	window := 50 * time.Millisecond

	// Fill to limit
	for i := 0; i < 3; i++ {
		l.Allow("expire", 3, window)
	}
	if l.Allow("expire", 3, window) {
		t.Fatal("should be rate limited")
	}

	// Wait for window to expire
	time.Sleep(60 * time.Millisecond)

	// Should be allowed again
	if !l.Allow("expire", 3, window) {
		t.Fatal("should be allowed after window expiration")
	}
}

func TestLimiter_Count(t *testing.T) {
	l := &SlidingWindowLimiter{}

	l.Allow("count-key", 10, time.Minute)
	l.Allow("count-key", 10, time.Minute)
	l.Allow("count-key", 10, time.Minute)

	count := l.Count("count-key", time.Minute)
	if count != 3 {
		t.Fatalf("expected count=3, got %d", count)
	}
}

func TestLimiter_Count_NonExistentKey(t *testing.T) {
	l := &SlidingWindowLimiter{}

	count := l.Count("nonexistent", time.Minute)
	if count != 0 {
		t.Fatalf("expected count=0 for nonexistent key, got %d", count)
	}
}

func TestLimiter_ConcurrentAccess(t *testing.T) {
	l := &SlidingWindowLimiter{}
	limit := 100
	window := time.Second

	var wg sync.WaitGroup
	allowed := int64(0)
	denied := int64(0)
	var mu sync.Mutex

	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if l.Allow("concurrent", limit, window) {
				mu.Lock()
				allowed++
				mu.Unlock()
			} else {
				mu.Lock()
				denied++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	if allowed > int64(limit) {
		t.Fatalf("allowed %d requests, exceeds limit %d", allowed, limit)
	}
	if allowed+denied != 200 {
		t.Fatalf("total requests mismatch: allowed=%d denied=%d", allowed, denied)
	}
}
