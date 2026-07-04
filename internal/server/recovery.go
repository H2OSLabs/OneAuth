package server

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"

	"one-auth/internal/sms"
)

// PhoneRecoveryInitRequest 发起手机号密码恢复请求
type PhoneRecoveryInitRequest struct {
	Phone string `json:"phone"`
}

// PhoneRecoveryInitResponse 发起手机号密码恢复响应
type PhoneRecoveryInitResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// PhoneRecoveryVerifyRequest 验证手机号密码恢复请求
type PhoneRecoveryVerifyRequest struct {
	Phone       string `json:"phone"`
	Code        string `json:"code"`
	NewPassword string `json:"new_password"`
}

// PhoneRecoveryVerifyResponse 验证手机号密码恢复响应
type PhoneRecoveryVerifyResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// mockResponseWriter 用于模拟 HTTP 响应
type mockResponseWriter struct {
	header     http.Header
	body       bytes.Buffer
	statusCode int
}

func (m *mockResponseWriter) Header() http.Header {
	return m.header
}

func (m *mockResponseWriter) Write(b []byte) (int, error) {
	return m.body.Write(b)
}

func (m *mockResponseWriter) WriteHeader(statusCode int) {
	m.statusCode = statusCode
}

// handlePhoneRecoveryInit 处理手机号密码恢复初始化请求
// POST /api/recovery/phone/init
// 内部调用 SMS 发送器，不直接暴露 SMS API 给前端
func (s *APIServer) handlePhoneRecoveryInit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req PhoneRecoveryInitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Failed to decode request: %v", err)
		respondJSON(w, http.StatusBadRequest, PhoneRecoveryInitResponse{
			Success: false,
			Message: "Invalid request format",
		})
		return
	}

	// 验证手机号
	if req.Phone == "" {
		respondJSON(w, http.StatusBadRequest, PhoneRecoveryInitResponse{
			Success: false,
			Message: "Phone number is required",
		})
		return
	}

	log.Printf("📱 Phone recovery init for: %s", req.Phone)

	// 1. 验证用户存在
	ctx := r.Context()
	identity, err := s.kratosClient.FindIdentityByPhone(ctx, req.Phone)
	if err != nil {
		log.Printf("Failed to find identity: %v", err)
		respondJSON(w, http.StatusInternalServerError, PhoneRecoveryInitResponse{
			Success: false,
			Message: "Failed to find user",
		})
		return
	}

	if identity == nil {
		// 出于安全考虑，不要透露用户不存在的信息
		// 假装发送成功，但实际上不发送
		log.Printf("⚠️ User not found for phone: %s (returning success for security)", req.Phone)
		respondJSON(w, http.StatusOK, PhoneRecoveryInitResponse{
			Success: true,
			Message: "Verification code sent successfully",
		})
		return
	}

	log.Printf("✅ Found identity: %s", identity.ID)

	// 2. 通过内部 HTTP handler 发送验证码（不暴露原始 SMS API）
	// 使用模拟请求来调用现有的 SMS handler
	sendReq := sms.SendCodeRequest{
		Phone:   req.Phone,
		Purpose: "recovery",
	}
	bodyBytes, _ := json.Marshal(sendReq)
	mockReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, "/internal/sms/send", bytes.NewBuffer(bodyBytes))
	mockResp := &mockResponseWriter{
		header:     make(http.Header),
		statusCode: 200,
	}

	// 调用 SMS handler（内部调用，不经过网络）
	s.smsHandler.HandleSendCode(mockResp, mockReq)

	if mockResp.statusCode != http.StatusOK {
		var errResp sms.SendCodeResponse
		json.Unmarshal(mockResp.body.Bytes(), &errResp)
		log.Printf("Failed to send SMS: %s", errResp.Message)
		respondJSON(w, http.StatusInternalServerError, PhoneRecoveryInitResponse{
			Success: false,
			Message: errResp.Message,
		})
		return
	}

	log.Printf("✅ SMS verification code sent to %s", req.Phone)
	respondJSON(w, http.StatusOK, PhoneRecoveryInitResponse{
		Success: true,
		Message: "Verification code sent successfully",
	})
}

// handlePhoneRecoveryVerify 处理手机号密码恢复验证请求
// POST /api/recovery/phone/verify
// 验证短信验证码并通过 Kratos Admin API 重置密码
func (s *APIServer) handlePhoneRecoveryVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req PhoneRecoveryVerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Failed to decode request: %v", err)
		respondJSON(w, http.StatusBadRequest, PhoneRecoveryVerifyResponse{
			Success: false,
			Message: "Invalid request format",
		})
		return
	}

	// 验证参数
	if req.Phone == "" || req.Code == "" || req.NewPassword == "" {
		respondJSON(w, http.StatusBadRequest, PhoneRecoveryVerifyResponse{
			Success: false,
			Message: "Phone, code, and new password are required",
		})
		return
	}

	log.Printf("📱 Phone recovery verify for: %s", req.Phone)

	ctx := r.Context()

	// 1. 验证短信验证码（内部调用）
	valid, err := s.smsHandler.VerifyCodeWithContext(ctx, req.Phone, "recovery", req.Code)
	if err != nil {
		log.Printf("Failed to verify code: %v", err)
		respondJSON(w, http.StatusBadRequest, PhoneRecoveryVerifyResponse{
			Success: false,
			Message: "Invalid verification code",
		})
		return
	}

	if !valid {
		respondJSON(w, http.StatusBadRequest, PhoneRecoveryVerifyResponse{
			Success: false,
			Message: "Invalid verification code",
		})
		return
	}

	log.Printf("✅ Verification code verified for %s", req.Phone)

	// 2. 查找用户
	identity, err := s.kratosClient.FindIdentityByPhone(ctx, req.Phone)
	if err != nil {
		log.Printf("Failed to find identity: %v", err)
		respondJSON(w, http.StatusInternalServerError, PhoneRecoveryVerifyResponse{
			Success: false,
			Message: "Failed to find user",
		})
		return
	}

	if identity == nil {
		respondJSON(w, http.StatusBadRequest, PhoneRecoveryVerifyResponse{
			Success: false,
			Message: "User not found",
		})
		return
	}

	log.Printf("✅ Found identity: %s", identity.ID)

	// 3. 使用 Kratos Admin API 重置密码
	if err := s.kratosClient.SetIdentityPassword(ctx, identity.ID, req.NewPassword); err != nil {
		log.Printf("Failed to set password: %v", err)
		respondJSON(w, http.StatusInternalServerError, PhoneRecoveryVerifyResponse{
			Success: false,
			Message: "Failed to reset password",
		})
		return
	}

	log.Printf("✅ Password reset successfully for identity: %s", identity.ID)
	respondJSON(w, http.StatusOK, PhoneRecoveryVerifyResponse{
		Success: true,
		Message: "Password reset successfully",
	})
}
