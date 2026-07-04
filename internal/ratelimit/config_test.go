package ratelimit

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRule_WindowDuration(t *testing.T) {
	tests := []struct {
		window   string
		expected time.Duration
	}{
		{"1m", time.Minute},
		{"1h", time.Hour},
		{"30s", 30 * time.Second},
		{"500ms", 500 * time.Millisecond},
		{"invalid", time.Minute}, // fallback
		{"", time.Minute},        // fallback
	}

	for _, tc := range tests {
		r := Rule{Window: tc.window}
		got := r.WindowDuration()
		if got != tc.expected {
			t.Errorf("WindowDuration(%q) = %v, want %v", tc.window, got, tc.expected)
		}
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if !cfg.Enabled {
		t.Fatal("default config should be enabled")
	}
	if len(cfg.Rules) == 0 {
		t.Fatal("default config should have rules")
	}

	// Check that login rule exists
	found := false
	for _, r := range cfg.Rules {
		if r.Name == "login" {
			found = true
			if r.Limit <= 0 {
				t.Error("login rule limit should be positive")
			}
			break
		}
	}
	if !found {
		t.Error("default config should include a 'login' rule")
	}
}

func TestLoadConfig_ValidFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ratelimit.json")

	content := `{
		"enabled": false,
		"rules": [
			{"name": "test", "pattern": "/test", "method": "GET", "key": "ip", "limit": 10, "window": "1m"}
		]
	}`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Enabled {
		t.Error("config should have enabled=false")
	}
	if len(cfg.Rules) != 1 {
		t.Fatalf("expected 1 rule, got %d", len(cfg.Rules))
	}
	if cfg.Rules[0].Name != "test" {
		t.Errorf("expected rule name 'test', got %q", cfg.Rules[0].Name)
	}
}

func TestLoadConfig_MissingFile(t *testing.T) {
	cfg, err := LoadConfig("/nonexistent/ratelimit.json")
	if err != nil {
		t.Fatal("missing file should not error, should return defaults")
	}
	if !cfg.Enabled {
		t.Error("default config should be enabled")
	}
}

func TestLoadConfig_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	os.WriteFile(path, []byte("{invalid"), 0644)

	_, err := LoadConfig(path)
	if err == nil {
		t.Fatal("invalid JSON should return error")
	}
}
