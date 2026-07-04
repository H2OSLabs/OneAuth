package sms

import (
	"context"
	"errors"
)

var (
	ErrProviderNotConfigured = errors.New("SMS provider not configured")
	ErrInvalidCode           = errors.New("invalid verification code")
	ErrCodeExpired           = errors.New("verification code expired")
)

// Provider 短信提供商接口
type Provider interface {
	// SendCode 发送验证码
	SendCode(ctx context.Context, phone, code string) error

	// ValidateCode 验证验证码（可选，如果使用缓存验证）
	ValidateCode(ctx context.Context, phone, code string) (bool, error)
}

// Config 短信配置
type Config struct {
	Provider         string
	CodeLength       int
	CodeExpiration   int // 秒
	RateLimitPerHour int
}
