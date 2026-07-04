package sms

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"sync"
	"time"
)

// codeEntry 验证码缓存条目
type codeEntry struct {
	code      string
	expiresAt time.Time
}

// rateLimitEntry 频率限制条目
type rateLimitEntry struct {
	count     int
	expiresAt time.Time
}

// memoryCache 内存缓存
type memoryCache struct {
	codes      map[string]*codeEntry
	rateLimits map[string]*rateLimitEntry
	mu         sync.RWMutex
}

// newMemoryCache 创建内存缓存
func newMemoryCache() *memoryCache {
	cache := &memoryCache{
		codes:      make(map[string]*codeEntry),
		rateLimits: make(map[string]*rateLimitEntry),
	}

	// 启动清理 goroutine
	go cache.cleanupExpired()

	return cache
}

// cleanupExpired 清理过期条目
func (c *memoryCache) cleanupExpired() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		now := time.Now()

		// 清理过期验证码
		for key, entry := range c.codes {
			if now.After(entry.expiresAt) {
				delete(c.codes, key)
			}
		}

		// 清理过期频率限制
		for key, entry := range c.rateLimits {
			if now.After(entry.expiresAt) {
				delete(c.rateLimits, key)
			}
		}

		c.mu.Unlock()
	}
}

// Sender SMS 发送器，包含验证码生成、缓存和发送逻辑
type Sender struct {
	provider   Provider
	cache      *memoryCache
	codeLength int
	expiration time.Duration
	rateLimit  int // 每小时发送限制
}

// NewSender 创建 SMS 发送器
func NewSender(provider Provider, config *Config) *Sender {
	codeLength := 6
	if config.CodeLength > 0 {
		codeLength = config.CodeLength
	}

	expiration := 300 * time.Second
	if config.CodeExpiration > 0 {
		expiration = time.Duration(config.CodeExpiration) * time.Second
	}

	rateLimit := 10
	if config.RateLimitPerHour > 0 {
		rateLimit = config.RateLimitPerHour
	}

	return &Sender{
		provider:   provider,
		cache:      newMemoryCache(),
		codeLength: codeLength,
		expiration: expiration,
		rateLimit:  rateLimit,
	}
}

// SendVerificationCode 发送验证码
func (s *Sender) SendVerificationCode(ctx context.Context, phone, purpose string) error {
	// 检查发送频率限制
	if err := s.checkRateLimit(ctx, phone); err != nil {
		return err
	}

	// 生成验证码
	code, err := s.generateCode()
	if err != nil {
		return fmt.Errorf("failed to generate code: %w", err)
	}

	// 发送短信
	if err := s.provider.SendCode(ctx, phone, code); err != nil {
		return fmt.Errorf("failed to send sms: %w", err)
	}

	// 保存到缓存
	if err := s.saveCode(ctx, phone, purpose, code); err != nil {
		return fmt.Errorf("failed to save code: %w", err)
	}

	// 记录发送次数
	if err := s.incrementSendCount(ctx, phone); err != nil {
		// 非致命错误，记录但不返回
		fmt.Printf("Warning: failed to increment send count: %v\n", err)
	}

	return nil
}

// SendSpecificCode 发送指定的验证码（用于 Kratos Courier 集成）
// 与 SendVerificationCode 不同，这个方法使用外部提供的验证码（如 Kratos 生成的）
func (s *Sender) SendSpecificCode(ctx context.Context, phone, purpose, code string) error {
	// 检查发送频率限制
	if err := s.checkRateLimit(ctx, phone); err != nil {
		return err
	}

	// 发送短信（使用提供的验证码）
	if err := s.provider.SendCode(ctx, phone, code); err != nil {
		return fmt.Errorf("failed to send sms: %w", err)
	}

	// 注意：不保存到缓存，因为验证由 Kratos 负责
	// 但仍然记录发送次数以防止滥用
	if err := s.incrementSendCount(ctx, phone); err != nil {
		fmt.Printf("Warning: failed to increment send count: %v\n", err)
	}

	return nil
}

// VerifyCode 验证验证码
func (s *Sender) VerifyCode(ctx context.Context, phone, purpose, code string) (bool, error) {
	key := s.codeKey(phone, purpose)

	s.cache.mu.RLock()
	entry, exists := s.cache.codes[key]
	s.cache.mu.RUnlock()

	// 验证码不存在或已过期
	if !exists {
		return false, ErrCodeExpired
	}

	if time.Now().After(entry.expiresAt) {
		s.cache.mu.Lock()
		delete(s.cache.codes, key)
		s.cache.mu.Unlock()
		return false, ErrCodeExpired
	}

	// 验证码不匹配
	if entry.code != code {
		return false, ErrInvalidCode
	}

	// 验证成功，删除验证码
	s.cache.mu.Lock()
	delete(s.cache.codes, key)
	s.cache.mu.Unlock()

	return true, nil
}

// generateCode 生成随机验证码
func (s *Sender) generateCode() (string, error) {
	max := big.NewInt(0)
	for i := 0; i < s.codeLength; i++ {
		max = max.Mul(max, big.NewInt(10))
		if i == 0 {
			max = big.NewInt(10)
		}
	}

	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}

	format := fmt.Sprintf("%%0%dd", s.codeLength)
	return fmt.Sprintf(format, n.Int64()), nil
}

// saveCode 保存验证码到缓存
func (s *Sender) saveCode(ctx context.Context, phone, purpose, code string) error {
	key := s.codeKey(phone, purpose)

	s.cache.mu.Lock()
	s.cache.codes[key] = &codeEntry{
		code:      code,
		expiresAt: time.Now().Add(s.expiration),
	}
	s.cache.mu.Unlock()

	return nil
}

// checkRateLimit 检查发送频率限制
func (s *Sender) checkRateLimit(ctx context.Context, phone string) error {
	key := s.rateLimitKey(phone)

	s.cache.mu.RLock()
	entry, exists := s.cache.rateLimits[key]
	s.cache.mu.RUnlock()

	if !exists {
		return nil // 未发送过，允许发送
	}

	// 检查是否过期
	if time.Now().After(entry.expiresAt) {
		s.cache.mu.Lock()
		delete(s.cache.rateLimits, key)
		s.cache.mu.Unlock()
		return nil
	}

	if entry.count >= s.rateLimit {
		return fmt.Errorf("rate limit exceeded: %d SMS per hour", s.rateLimit)
	}

	return nil
}

// incrementSendCount 增加发送计数
func (s *Sender) incrementSendCount(ctx context.Context, phone string) error {
	key := s.rateLimitKey(phone)

	s.cache.mu.Lock()
	defer s.cache.mu.Unlock()

	entry, exists := s.cache.rateLimits[key]
	if !exists {
		s.cache.rateLimits[key] = &rateLimitEntry{
			count:     1,
			expiresAt: time.Now().Add(time.Hour),
		}
	} else if time.Now().After(entry.expiresAt) {
		// 过期，重置计数
		s.cache.rateLimits[key] = &rateLimitEntry{
			count:     1,
			expiresAt: time.Now().Add(time.Hour),
		}
	} else {
		entry.count++
	}

	return nil
}

// codeKey 生成验证码缓存键
func (s *Sender) codeKey(phone, purpose string) string {
	return fmt.Sprintf("sms:code:%s:%s", purpose, phone)
}

// rateLimitKey 生成频率限制键
func (s *Sender) rateLimitKey(phone string) string {
	return fmt.Sprintf("sms:ratelimit:%s", phone)
}
