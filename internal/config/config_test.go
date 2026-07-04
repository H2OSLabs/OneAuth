package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetEnv_Default(t *testing.T) {
	// Unset env var should return default
	os.Unsetenv("TEST_ONEAUTH_NONEXISTENT")
	got := getEnv("TEST_ONEAUTH_NONEXISTENT", "default_value")
	if got != "default_value" {
		t.Errorf("expected 'default_value', got %q", got)
	}
}

func TestGetEnv_Set(t *testing.T) {
	os.Setenv("TEST_ONEAUTH_SET", "custom")
	defer os.Unsetenv("TEST_ONEAUTH_SET")

	got := getEnv("TEST_ONEAUTH_SET", "default")
	if got != "custom" {
		t.Errorf("expected 'custom', got %q", got)
	}
}

func TestGetEnvInt_Default(t *testing.T) {
	os.Unsetenv("TEST_ONEAUTH_INT_NONE")
	got := getEnvInt("TEST_ONEAUTH_INT_NONE", 42)
	if got != 42 {
		t.Errorf("expected 42, got %d", got)
	}
}

func TestGetEnvInt_Valid(t *testing.T) {
	os.Setenv("TEST_ONEAUTH_INT", "100")
	defer os.Unsetenv("TEST_ONEAUTH_INT")

	got := getEnvInt("TEST_ONEAUTH_INT", 0)
	if got != 100 {
		t.Errorf("expected 100, got %d", got)
	}
}

func TestGetEnvInt_Invalid(t *testing.T) {
	os.Setenv("TEST_ONEAUTH_INT_BAD", "not_a_number")
	defer os.Unsetenv("TEST_ONEAUTH_INT_BAD")

	got := getEnvInt("TEST_ONEAUTH_INT_BAD", 55)
	if got != 55 {
		t.Errorf("expected default 55 for invalid int, got %d", got)
	}
}

func TestGetEnvBool(t *testing.T) {
	tests := []struct {
		value    string
		expected bool
	}{
		{"true", true},
		{"TRUE", true},
		{"1", true},
		{"yes", true},
		{"y", true},
		{"on", true},
		{"false", false},
		{"FALSE", false},
		{"0", false},
		{"no", false},
		{"n", false},
		{"off", false},
	}

	for _, tc := range tests {
		os.Setenv("TEST_ONEAUTH_BOOL", tc.value)
		got := getEnvBool("TEST_ONEAUTH_BOOL", !tc.expected)
		if got != tc.expected {
			t.Errorf("getEnvBool(%q) = %v, want %v", tc.value, got, tc.expected)
		}
	}
	os.Unsetenv("TEST_ONEAUTH_BOOL")
}

func TestGetEnvBool_Invalid(t *testing.T) {
	os.Setenv("TEST_ONEAUTH_BOOL_BAD", "maybe")
	defer os.Unsetenv("TEST_ONEAUTH_BOOL_BAD")

	got := getEnvBool("TEST_ONEAUTH_BOOL_BAD", true)
	if got != true {
		t.Error("invalid bool string should return default")
	}
}

func TestGetEnvBool_Unset(t *testing.T) {
	os.Unsetenv("TEST_ONEAUTH_BOOL_UNSET")
	got := getEnvBool("TEST_ONEAUTH_BOOL_UNSET", true)
	if got != true {
		t.Error("unset env should return default")
	}
}

func TestGetEnvWithFallback(t *testing.T) {
	// Primary set
	os.Setenv("TEST_PRIMARY", "primary_val")
	defer os.Unsetenv("TEST_PRIMARY")
	got := getEnvWithFallback("TEST_PRIMARY", "TEST_FALLBACK", "default")
	if got != "primary_val" {
		t.Errorf("expected 'primary_val', got %q", got)
	}

	// Primary unset, fallback set
	os.Unsetenv("TEST_PRIMARY")
	os.Setenv("TEST_FALLBACK", "fallback_val")
	defer os.Unsetenv("TEST_FALLBACK")
	got = getEnvWithFallback("TEST_PRIMARY", "TEST_FALLBACK", "default")
	if got != "fallback_val" {
		t.Errorf("expected 'fallback_val', got %q", got)
	}

	// Both unset
	os.Unsetenv("TEST_FALLBACK")
	got = getEnvWithFallback("TEST_PRIMARY", "TEST_FALLBACK", "default")
	if got != "default" {
		t.Errorf("expected 'default', got %q", got)
	}
}

func TestLoadClientUIConfig_MissingFile(t *testing.T) {
	cfg, err := LoadClientUIConfig("/nonexistent/ui-config.json")
	if err != nil {
		t.Fatal("missing file should return empty config, not error")
	}
	if len(cfg) != 0 {
		t.Errorf("expected empty config for missing file, got %d entries", len(cfg))
	}
}

func TestLoadClientUIConfig_ValidFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ui-config.json")
	content := `{
		"default": {
			"theme": "light",
			"ui": {"title": "Test", "logo_url": "", "theme_color": "#000"},
			"features": {"login_methods": ["password"], "enable_social": false}
		}
	}`
	os.WriteFile(path, []byte(content), 0644)

	cfg, err := LoadClientUIConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg) != 1 {
		t.Fatalf("expected 1 client config, got %d", len(cfg))
	}
	if cfg["default"].Theme != "light" {
		t.Errorf("expected theme 'light', got %q", cfg["default"].Theme)
	}
}

func TestLoadClientUIConfig_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	os.WriteFile(path, []byte("{bad"), 0644)

	_, err := LoadClientUIConfig(path)
	if err == nil {
		t.Fatal("invalid JSON should return error")
	}
}

func TestValidate_AliyunMissing(t *testing.T) {
	cfg := &Config{
		SMS: &SMSConfig{
			Provider: "aliyun",
			Aliyun:   &AliyunConfig{},
		},
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("should fail with missing Aliyun credentials")
	}
}

func TestValidate_NonAliyun(t *testing.T) {
	cfg := &Config{
		SMS: &SMSConfig{
			Provider: "none",
			Aliyun:   &AliyunConfig{},
		},
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("non-aliyun provider should pass validation, got: %v", err)
	}
}
