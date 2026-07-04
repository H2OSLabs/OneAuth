package sms

import (
	"context"
	"fmt"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	dysmsapi "github.com/alibabacloud-go/dysmsapi-20170525/v3/client"
	"github.com/alibabacloud-go/tea/tea"
)

// AliyunConfig 阿里云短信配置
type AliyunConfig struct {
	AccessKeyID     string
	AccessKeySecret string
	SignName        string
	TemplateCode    string
	Endpoint        string
}

// AliyunSMS 阿里云短信服务实现
type AliyunSMS struct {
	client       *dysmsapi.Client
	signName     string
	templateCode string
}

// NewAliyunSMS 创建阿里云短信服务
func NewAliyunSMS(config *AliyunConfig) (*AliyunSMS, error) {
	if config == nil {
		return nil, fmt.Errorf("aliyun config is required")
	}

	endpoint := config.Endpoint
	if endpoint == "" {
		endpoint = "dysmsapi.aliyuncs.com"
	}

	apiConfig := &openapi.Config{
		AccessKeyId:     tea.String(config.AccessKeyID),
		AccessKeySecret: tea.String(config.AccessKeySecret),
		Endpoint:        tea.String(endpoint),
	}

	client, err := dysmsapi.NewClient(apiConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create aliyun sms client: %w", err)
	}

	return &AliyunSMS{
		client:       client,
		signName:     config.SignName,
		templateCode: config.TemplateCode,
	}, nil
}

// SendCode 发送验证码
func (s *AliyunSMS) SendCode(ctx context.Context, phone, code string) error {
	request := &dysmsapi.SendSmsRequest{
		PhoneNumbers:  tea.String(phone),
		SignName:      tea.String(s.signName),
		TemplateCode:  tea.String(s.templateCode),
		TemplateParam: tea.String(fmt.Sprintf(`{"code":"%s"}`, code)),
	}

	response, err := s.client.SendSms(request)
	if err != nil {
		return fmt.Errorf("failed to send sms: %w", err)
	}

	// 检查响应状态
	if response.Body.Code == nil || *response.Body.Code != "OK" {
		message := "unknown error"
		if response.Body.Message != nil {
			message = *response.Body.Message
		}
		return fmt.Errorf("aliyun sms error: %s", message)
	}

	return nil
}

// ValidateCode 验证验证码（阿里云不支持服务端验证，由应用层处理）
func (s *AliyunSMS) ValidateCode(ctx context.Context, phone, code string) (bool, error) {
	// 阿里云短信服务不提供验证功能
	// 验证逻辑应该在应用层通过缓存实现
	return false, fmt.Errorf("not implemented: use cache-based validation")
}
