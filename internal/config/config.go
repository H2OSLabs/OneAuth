package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds application level configuration loaded from environment variables.
type Config struct {
	// Server endpoints
	APIAddr string
	WebAddr string

	// Kratos
	KratosPublicURL string
	KratosAdminURL  string

	// Hydra
	HydraAdminURL          string
	HydraPublicURL         string
	HydraAdminToken        string
	HydraAdminClientID     string
	HydraAdminClientSecret string
	HydraAdminScope        string

	// WeChat integrations
	WeChat     *WeChatConfig
	WeChatMini *WeChatMiniConfig

	// Native OAuth helper
	NativeOAuth *NativeOAuthConfig

	// Token introspection proxy
	TokenIntrospection *TokenIntrospectionConfig

	// Proxy (used by embedded web server)
	APIProxyURL    string
	KratosProxyURL string

	// SMS delivery
	SMS *SMSConfig

	// Kratos courier shared secret for /api/kratos/courier
	KratosCourierAPIKey string

	// OneAuth database (for audit logs etc.)
	DatabaseDSN string

	// Audit log retention
	AuditRetentionDays int

	// Account lockout
	AccountLockoutThreshold int
	AccountLockoutDuration  time.Duration

	// OIDC provider dynamic configuration
	ProviderKEK        string // base64-encoded 32-byte key
	KratosTemplatePath string // path to kratos.yml.tmpl
	KratosConfigPath   string // path Kratos reads from (renderer's output)
}

// SMSConfig contains SMS provider settings.
type SMSConfig struct {
	Provider         string
	CodeLength       int
	CodeExpiration   int
	RateLimitPerHour int

	Aliyun *AliyunConfig
}

// AliyunConfig describes Aliyun SMS credentials.
type AliyunConfig struct {
	AccessKeyID     string
	AccessKeySecret string
	SignName        string
	TemplateCode    string
	Endpoint        string
}

// WeChatConfig configures the official account / QR login integration.
type WeChatConfig struct {
	AppID       string
	AppSecret   string
	RedirectURL string
}

// WeChatMiniConfig configures the WeChat mini-program AppID/secret pair.
type WeChatMiniConfig struct {
	AppID     string
	AppSecret string
}

// NativeOAuthConfig configures the helper endpoints that proxy OAuth2 for mini apps.
type NativeOAuthConfig struct {
	ClientID       string
	RedirectURI    string
	Scope          string
	RememberFor    int
	CLIClientID    string // CLI 工具专用 Client ID（已统一为 onesystem-cli）
	HydraPublicURL string // 可选：Native OAuth 专用的 Hydra 公网 URL（HTTPS），为空则使用全局 HydraPublicURL
}

// TokenIntrospectionConfig toggles the `/oauth/token/verify` endpoint.
type TokenIntrospectionConfig struct {
	Enabled bool
}

// Load initializes Config from env vars.
func Load() *Config {
	cfg := &Config{
		APIAddr: getEnv("API_ADDR", ":8080"),
		WebAddr: getEnv("WEB_ADDR", ":80"),

		KratosPublicURL: getEnv("KRATOS_PUBLIC_URL", "http://kratos:4433"),
		KratosAdminURL:  getEnv("KRATOS_ADMIN_URL", "http://kratos:4434"),

		HydraAdminURL:          getEnv("HYDRA_ADMIN_URL", "http://hydra:4445"),
		HydraPublicURL:         getEnv("HYDRA_PUBLIC_URL", "http://hydra:4444"),
		HydraAdminToken:        getEnv("HYDRA_ADMIN_TOKEN", ""),
		HydraAdminClientID:     getEnv("HYDRA_ADMIN_CLIENT_ID", ""),
		HydraAdminClientSecret: getEnv("HYDRA_ADMIN_CLIENT_SECRET", ""),
		HydraAdminScope:        getEnv("HYDRA_ADMIN_SCOPE", "hydra.admin"),

		WeChat: &WeChatConfig{
			AppID:       getEnv("WECHAT_APP_ID", ""),
			AppSecret:   getEnv("WECHAT_APP_SECRET", ""),
			RedirectURL: getEnv("WECHAT_REDIRECT_URL", "http://localhost:8080/wechat/callback"),
		},
		WeChatMini: &WeChatMiniConfig{
			AppID:     getEnv("WECHAT_MINI_APP_ID", ""),
			AppSecret: getEnv("WECHAT_MINI_APP_SECRET", ""),
		},
		NativeOAuth: &NativeOAuthConfig{
			ClientID:       getEnv("NATIVE_OAUTH_CLIENT_ID", "synnovator-wechat-app"),
			RedirectURI:    getEnv("NATIVE_OAUTH_REDIRECT_URI", "http://localhost:8081/oauth/native/callback"),
			Scope:          getEnv("NATIVE_OAUTH_SCOPE", "openid profile offline"),
			RememberFor:    getEnvInt("NATIVE_OAUTH_REMEMBER_FOR", 3600),
			CLIClientID:    getEnv("NATIVE_OAUTH_CLI_CLIENT_ID", "onesystem-cli"),
			HydraPublicURL: getEnv("NATIVE_OAUTH_HYDRA_URL", ""),
		},
		TokenIntrospection: &TokenIntrospectionConfig{
			Enabled: getEnvBool("TOKEN_INTROSPECTION_ENABLED", true),
		},

		APIProxyURL:    getEnv("API_PROXY_URL", "http://localhost:8080"),
		KratosProxyURL: getEnv("KRATOS_PROXY_URL", "http://localhost:4433"),

		SMS: &SMSConfig{
			Provider:         getEnv("SMS_PROVIDER", "aliyun"),
			CodeLength:       getEnvInt("SMS_CODE_LENGTH", 6),
			CodeExpiration:   getEnvInt("SMS_CODE_EXPIRATION", 300),
			RateLimitPerHour: getEnvInt("SMS_RATE_LIMIT_PER_HOUR", 10),
			Aliyun: &AliyunConfig{
				AccessKeyID:     getEnvWithFallback("SMS_ACCESS_KEY_ID", "ALIYUN_ACCESS_KEY_ID", ""),
				AccessKeySecret: getEnvWithFallback("SMS_ACCESS_KEY_SECRET", "ALIYUN_ACCESS_KEY_SECRET", ""),
				SignName:        getEnvWithFallback("SMS_SIGN_NAME", "ALIYUN_SMS_SIGN_NAME", ""),
				TemplateCode:    getEnvWithFallback("SMS_TEMPLATE_CODE", "ALIYUN_SMS_TEMPLATE_CODE", ""),
				Endpoint:        getEnv("ALIYUN_SMS_ENDPOINT", "dysmsapi.aliyuncs.com"),
			},
		},
		KratosCourierAPIKey: strings.TrimSpace(os.Getenv("KRATOS_COURIER_API_KEY")),

		DatabaseDSN:        getEnv("ONEAUTH_DSN", ""),
		AuditRetentionDays: getEnvInt("AUDIT_RETENTION_DAYS", 180),

		AccountLockoutThreshold: getEnvInt("ACCOUNT_LOCKOUT_THRESHOLD", 5),
		AccountLockoutDuration:  parseDuration(getEnv("ACCOUNT_LOCKOUT_DURATION", "15m"), 15*time.Minute),

		ProviderKEK:        getEnv("ONEAUTH_PROVIDER_KEK", ""),
		KratosTemplatePath: getEnv("ONEAUTH_KRATOS_TEMPLATE_PATH", "kratos/kratos.local.yml.tmpl"),
		KratosConfigPath:   getEnv("ONEAUTH_KRATOS_CONFIG_PATH", "kratos/kratos.local.yml"),
	}
	return cfg
}

// Validate checks critical configuration.
func (c *Config) Validate() error {
	if c.SMS.Provider == "aliyun" {
		if c.SMS.Aliyun.AccessKeyID == "" {
			return fmt.Errorf("SMS_ACCESS_KEY_ID or ALIYUN_ACCESS_KEY_ID is required")
		}
		if c.SMS.Aliyun.AccessKeySecret == "" {
			return fmt.Errorf("SMS_ACCESS_KEY_SECRET or ALIYUN_ACCESS_KEY_SECRET is required")
		}
		if c.SMS.Aliyun.SignName == "" {
			return fmt.Errorf("SMS_SIGN_NAME or ALIYUN_SMS_SIGN_NAME is required")
		}
		if c.SMS.Aliyun.TemplateCode == "" {
			return fmt.Errorf("SMS_TEMPLATE_CODE or ALIYUN_SMS_TEMPLATE_CODE is required")
		}
	}
	return nil
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func getEnvInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	intValue, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}

	return intValue
}

func getEnvWithFallback(primaryKey, fallbackKey, defaultValue string) string {
	value := os.Getenv(primaryKey)
	if value != "" {
		return strings.TrimSpace(value)
	}

	value = os.Getenv(fallbackKey)
	if value != "" {
		return strings.TrimSpace(value)
	}

	return defaultValue
}

func parseDuration(s string, defaultValue time.Duration) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		return defaultValue
	}
	return d
}

func getEnvBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	switch strings.ToLower(value) {
	case "1", "true", "yes", "y", "on":
		return true
	case "0", "false", "no", "n", "off":
		return false
	default:
		return defaultValue
	}
}

// ClientUIConfig defines the customization for a specific client
type ClientUIConfig struct {
	Theme    string       `json:"theme,omitempty"` // CSS theme name (e.g., "synnovator", "default")
	UI       UIAppearance `json:"ui"`
	Features UIFeatures   `json:"features"`
}

type UIAppearance struct {
	Title           string `json:"title"`
	LogoURL         string `json:"logo_url"`
	ThemeColor      string `json:"theme_color"`
	BackgroundImage string `json:"background_image,omitempty"`
}

type UIFeatures struct {
	LoginMethods  []string `json:"login_methods"`
	EnableSocial  bool     `json:"enable_social"`
	DefaultMethod string   `json:"default_method"`

	RegisterVerifyMethod    string `json:"register_verify_method"`
	RegisterConfirmPassword bool   `json:"register_confirm_password"`
	RegisterRequireUsername bool   `json:"register_require_username"`
	RegisterRequireName     bool   `json:"register_require_name"`

	ShowRegisterLink       bool `json:"show_register_link"`
	ShowForgotPasswordLink bool `json:"show_forgot_password_link"`
}

// LoadClientUIConfig loads the UI configuration from a JSON file
func LoadClientUIConfig(path string) (map[string]ClientUIConfig, error) {
	if path == "" {
		path = "config/ui-config.json"
	}

	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]ClientUIConfig{}, nil
		}
		return nil, err
	}
	defer file.Close()

	var config map[string]ClientUIConfig
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&config); err != nil {
		return nil, err
	}
	return config, nil
}
