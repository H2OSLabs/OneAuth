package ratelimit

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMiddleware_Disabled(t *testing.T) {
	cfg := &Config{Enabled: false}
	m := NewMiddleware(cfg)

	handler := m.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/anything", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 when disabled, got %d", rr.Code)
	}
}

func TestMiddleware_AllowsUnderLimit(t *testing.T) {
	cfg := &Config{
		Enabled: true,
		Rules: []Rule{
			{Name: "test", Pattern: "/api/", Method: "*", Key: "ip", Limit: 5, Window: "1m"},
		},
	}
	m := NewMiddleware(cfg)

	handler := m.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for i := 0; i < 5; i++ {
		req := httptest.NewRequest("GET", "/api/test", nil)
		req.RemoteAddr = "192.168.1.1:12345"
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("request %d should be allowed, got %d", i+1, rr.Code)
		}
	}
}

func TestMiddleware_RejectsOverLimit(t *testing.T) {
	cfg := &Config{
		Enabled: true,
		Rules: []Rule{
			{Name: "test", Pattern: "/api/", Method: "*", Key: "ip", Limit: 3, Window: "1m"},
		},
	}
	m := NewMiddleware(cfg)

	handler := m.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Use up the limit
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest("GET", "/api/test", nil)
		req.RemoteAddr = "10.0.0.1:12345"
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
	}

	// This should be rejected
	req := httptest.NewRequest("GET", "/api/test", nil)
	req.RemoteAddr = "10.0.0.1:12345"
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", rr.Code)
	}

	// Check response body
	var body map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&body)
	if body["error"] != "rate_limit_exceeded" {
		t.Errorf("expected error 'rate_limit_exceeded', got %v", body["error"])
	}

	// Check Retry-After header
	if rr.Header().Get("Retry-After") == "" {
		t.Error("missing Retry-After header")
	}
}

func TestMiddleware_MethodFiltering(t *testing.T) {
	cfg := &Config{
		Enabled: true,
		Rules: []Rule{
			{Name: "post-only", Pattern: "/login", Method: "POST", Key: "ip", Limit: 1, Window: "1m"},
		},
	}
	m := NewMiddleware(cfg)

	handler := m.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// POST should be rate limited
	req := httptest.NewRequest("POST", "/login", nil)
	req.RemoteAddr = "1.2.3.4:1234"
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatal("first POST should pass")
	}

	req = httptest.NewRequest("POST", "/login", nil)
	req.RemoteAddr = "1.2.3.4:1234"
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusTooManyRequests {
		t.Fatal("second POST should be rate limited")
	}

	// GET should not be affected (method doesn't match)
	req = httptest.NewRequest("GET", "/login", nil)
	req.RemoteAddr = "1.2.3.4:1234"
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("GET should not be limited by POST-only rule, got %d", rr.Code)
	}
}

func TestMiddleware_NoMatchingRule(t *testing.T) {
	cfg := &Config{
		Enabled: true,
		Rules: []Rule{
			{Name: "api", Pattern: "/api/", Method: "*", Key: "ip", Limit: 1, Window: "1m"},
		},
	}
	m := NewMiddleware(cfg)

	handler := m.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// /health doesn't match /api/ prefix
	for i := 0; i < 10; i++ {
		req := httptest.NewRequest("GET", "/health", nil)
		req.RemoteAddr = "5.5.5.5:1234"
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("request %d to /health should pass (no matching rule), got %d", i+1, rr.Code)
		}
	}
}

func TestMiddleware_XForwardedFor(t *testing.T) {
	cfg := &Config{
		Enabled: true,
		Rules: []Rule{
			{Name: "test", Pattern: "/", Method: "*", Key: "ip", Limit: 2, Window: "1m"},
		},
	}
	m := NewMiddleware(cfg)

	handler := m.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Two different IPs via X-Forwarded-For should have independent limits
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("X-Forwarded-For", "10.0.0.1")
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("IP 10.0.0.1 request %d should pass", i+1)
		}
	}

	// Different IP should still be allowed
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Forwarded-For", "10.0.0.2")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatal("IP 10.0.0.2 should pass (different key)")
	}
}

func TestMiddleware_UpdateConfig(t *testing.T) {
	cfg := &Config{
		Enabled: true,
		Rules: []Rule{
			{Name: "test", Pattern: "/", Method: "*", Key: "ip", Limit: 1, Window: "1m"},
		},
	}
	m := NewMiddleware(cfg)

	handler := m.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Use up the limit
	req := httptest.NewRequest("GET", "/x", nil)
	req.RemoteAddr = "9.9.9.9:1234"
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	// Now disabled via hot reload
	m.UpdateConfig(&Config{Enabled: false})

	req = httptest.NewRequest("GET", "/x", nil)
	req.RemoteAddr = "9.9.9.9:1234"
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatal("should pass after disabling rate limiting")
	}
}
