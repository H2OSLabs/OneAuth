package ratelimit

import (
	"encoding/json"
	"os"
	"time"
)

// Config holds rate limiting configuration.
type Config struct {
	Enabled bool   `json:"enabled"`
	Rules   []Rule `json:"rules"`
}

// Rule defines a single rate limiting rule.
type Rule struct {
	Name        string `json:"name"`
	Pattern     string `json:"pattern"`
	Method      string `json:"method"`
	Key         string `json:"key"`   // ip, session, client_id, ip+phone
	Limit       int    `json:"limit"`
	Window      string `json:"window"` // "1m", "1h", etc.
	Description string `json:"description"`
}

// WindowDuration parses the window string into a time.Duration.
func (r *Rule) WindowDuration() time.Duration {
	d, err := time.ParseDuration(r.Window)
	if err != nil {
		return time.Minute // default
	}
	return d
}

// LoadConfig loads rate limiting configuration from a JSON file.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultConfig(), nil
		}
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// DefaultConfig returns a sensible default rate limiting configuration.
func DefaultConfig() *Config {
	return &Config{
		Enabled: true,
		Rules: []Rule{
			{
				Name:    "login",
				Pattern: "/self-service/login",
				Method:  "POST",
				Key:     "ip",
				Limit:   20,
				Window:  "1m",
			},
			{
				Name:    "registration",
				Pattern: "/self-service/registration",
				Method:  "POST",
				Key:     "ip",
				Limit:   5,
				Window:  "1m",
			},
			{
				Name:    "sms_recovery",
				Pattern: "/api/recovery/phone/",
				Method:  "POST",
				Key:     "ip",
				Limit:   5,
				Window:  "1h",
			},
			{
				Name:    "token_verify",
				Pattern: "/oauth/token/verify",
				Method:  "*",
				Key:     "ip",
				Limit:   200,
				Window:  "1m",
			},
			{
				Name:    "admin_api",
				Pattern: "/admin/api/",
				Method:  "*",
				Key:     "ip",
				Limit:   120,
				Window:  "1m",
			},
			{
				Name:    "global",
				Pattern: "/",
				Method:  "*",
				Key:     "ip",
				Limit:   600,
				Window:  "1m",
			},
		},
	}
}
