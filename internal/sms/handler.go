package sms

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
)

// Handler SMS API HTTP 处理器
type Handler struct {
	sender *Sender
}

// NewHandler 创建 SMS 处理器
func NewHandler(sender *Sender) *Handler {
	return &Handler{
		sender: sender,
	}
}

// SendCodeRequest 发送验证码请求
type SendCodeRequest struct {
	Phone   string `json:"phone"`
	Purpose string `json:"purpose"` // login, register, reset_password
}

// SendCodeResponse 发送验证码响应
type SendCodeResponse struct {
	Message string `json:"message"`
	Success bool   `json:"success"`
}

// VerifyCodeRequest 验证验证码请求
type VerifyCodeRequest struct {
	Phone   string `json:"phone"`
	Code    string `json:"code"`
	Purpose string `json:"purpose"`
}

// VerifyCodeResponse 验证验证码响应
type VerifyCodeResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// HandleSendCode 处理发送验证码请求
func (h *Handler) HandleSendCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req SendCodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Failed to decode request: %v", err)
		respondJSON(w, http.StatusBadRequest, SendCodeResponse{
			Success: false,
			Message: "Invalid request format",
		})
		return
	}

	// 验证手机号
	if req.Phone == "" {
		respondJSON(w, http.StatusBadRequest, SendCodeResponse{
			Success: false,
			Message: "Phone number is required",
		})
		return
	}

	// 默认目的
	if req.Purpose == "" {
		req.Purpose = "login"
	}

	// 发送验证码
	ctx := r.Context()
	if err := h.sender.SendVerificationCode(ctx, req.Phone, req.Purpose); err != nil {
		log.Printf("Failed to send verification code: %v", err)
		respondJSON(w, http.StatusInternalServerError, SendCodeResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	log.Printf("Verification code sent to %s", req.Phone)
	respondJSON(w, http.StatusOK, SendCodeResponse{
		Success: true,
		Message: "Verification code sent successfully",
	})
}

// HandleVerifyCode 处理验证验证码请求
func (h *Handler) HandleVerifyCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req VerifyCodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Failed to decode request: %v", err)
		respondJSON(w, http.StatusBadRequest, VerifyCodeResponse{
			Success: false,
			Message: "Invalid request format",
		})
		return
	}

	// 验证参数
	if req.Phone == "" || req.Code == "" {
		respondJSON(w, http.StatusBadRequest, VerifyCodeResponse{
			Success: false,
			Message: "Phone and code are required",
		})
		return
	}

	// 默认目的
	if req.Purpose == "" {
		req.Purpose = "login"
	}

	// 验证验证码
	ctx := r.Context()
	valid, err := h.sender.VerifyCode(ctx, req.Phone, req.Purpose, req.Code)
	if err != nil {
		log.Printf("Failed to verify code: %v", err)
		respondJSON(w, http.StatusBadRequest, VerifyCodeResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	if !valid {
		respondJSON(w, http.StatusBadRequest, VerifyCodeResponse{
			Success: false,
			Message: "Invalid verification code",
		})
		return
	}

	log.Printf("Verification code verified for %s", req.Phone)
	respondJSON(w, http.StatusOK, VerifyCodeResponse{
		Success: true,
		Message: "Verification successful",
	})
}

// VerifyCodeWithContext 验证验证码（提供给外部调用）
func (h *Handler) VerifyCodeWithContext(ctx context.Context, phone, purpose, code string) (bool, error) {
	if h.sender == nil {
		return false, ErrProviderNotConfigured
	}
	return h.sender.VerifyCode(ctx, phone, purpose, code)
}

// SendSpecificCode 发送指定的验证码（用于 Kratos Courier 集成）
func (h *Handler) SendSpecificCode(ctx context.Context, phone, purpose, code string) error {
	if h.sender == nil {
		return ErrProviderNotConfigured
	}
	return h.sender.SendSpecificCode(ctx, phone, purpose, code)
}

// respondJSON 返回 JSON 响应
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
