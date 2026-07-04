package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"one-auth/internal/audit"
	"one-auth/internal/kratos"
	"one-auth/internal/oidc/crypto"
	"one-auth/internal/oidc/providers"
	"one-auth/internal/oidc/registry"
	"one-auth/internal/ratelimit"
	"one-auth/internal/rbac"
)

// adminContextKey is used to store admin identity info in request context.
type adminContextKey struct{}

// adminContext holds the authenticated admin identity for audit logging.
type adminContext struct {
	IdentityID string
	Email      string
	IPAddress  string
	UserAgent  string
}

func getAdminContext(ctx context.Context) *adminContext {
	if v, ok := ctx.Value(adminContextKey{}).(*adminContext); ok {
		return v
	}
	return nil
}

// extractAdminEmail extracts email from identity traits.
func extractAdminEmail(identity *kratos.Identity) string {
	if identity == nil || identity.Traits == nil {
		return ""
	}
	if email, ok := identity.Traits["email"].(string); ok {
		return email
	}
	if username, ok := identity.Traits["username"].(string); ok {
		return username
	}
	return ""
}

// ---------- Admin Authentication Middleware ----------

// adminAuthMiddleware 验证请求者身份：
// 1. 通过 Kratos session (cookie) 验证用户已登录
// 2. 检查 metadata_admin 中有 is_superadmin 或 roles 字段
// 可选传入 requiredPerm，不传则只要求有任意管理员角色。
func (s *APIServer) adminAuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return s.adminRequirePermission("")(next)
}

// adminRequirePermission 返回一个中间件，要求管理员拥有指定权限。
// 空字符串表示只需要管理员身份（任意角色）。
func (s *APIServer) adminRequirePermission(requiredPerm string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			// CORS preflight
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}

			// 1. 从 cookie 获取 Kratos session
			sessionCookie, err := r.Cookie("ory_kratos_session")
			if err != nil {
				respondJSON(w, http.StatusUnauthorized, map[string]interface{}{
					"error": "not authenticated",
				})
				return
			}

			clientIP, _, _ := strings.Cut(r.RemoteAddr, ":")
			session, err := s.kratosClient.GetSessionFromToken(r.Context(), sessionCookie.Value, r.Header, clientIP)
			if err != nil {
				log.Printf("[Admin] Session validation failed: %v", err)
				respondJSON(w, http.StatusUnauthorized, map[string]interface{}{
					"error": "invalid session",
				})
				return
			}

			if session.Identity == nil {
				respondJSON(w, http.StatusUnauthorized, map[string]interface{}{
					"error": "no identity in session",
				})
				return
			}

			// 2. 通过 Admin API 获取完整 identity
			fullIdentity, err := s.kratosClient.GetIdentity(r.Context(), session.Identity.ID)
			if err != nil {
				log.Printf("[Admin] Failed to get full identity %s: %v", session.Identity.ID, err)
				respondJSON(w, http.StatusInternalServerError, map[string]interface{}{
					"error": "failed to verify admin status",
				})
				return
			}

			// 3. 检查权限：superadmin 拥有全部权限，否则检查 roles
			roles := extractRoles(fullIdentity.MetadataAdmin)
			isSA := isSuperAdmin(fullIdentity.MetadataAdmin)

			if !isSA && len(roles) == 0 {
				log.Printf("[Admin] Access denied for identity %s: no admin roles", session.Identity.ID)
				respondJSON(w, http.StatusForbidden, map[string]interface{}{
					"error": "insufficient permissions",
				})
				return
			}

			// 4. 如果需要特定权限，检查角色权限
			if requiredPerm != "" && !isSA {
				var permissions []string
				if s.roleRegistry != nil {
					permissions = s.roleRegistry.GetPermissions(roles)
				}
				if !rbac.HasPermission(permissions, requiredPerm) {
					log.Printf("[Admin] Permission denied for %s: requires %s, has roles %v", session.Identity.ID, requiredPerm, roles)
					respondJSON(w, http.StatusForbidden, map[string]interface{}{
						"error": "insufficient permissions",
					})
					return
				}
			}

			log.Printf("[Admin] Authenticated admin: %s (roles=%v)", session.Identity.ID, roles)

			// Store admin context
			clientIP, _, _ = strings.Cut(r.RemoteAddr, ":")
			if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
				clientIP = strings.TrimSpace(strings.SplitN(fwd, ",", 2)[0])
			}
			actx := &adminContext{
				IdentityID: session.Identity.ID,
				Email:      extractAdminEmail(fullIdentity),
				IPAddress:  clientIP,
				UserAgent:  r.Header.Get("User-Agent"),
			}
			ctx := context.WithValue(r.Context(), adminContextKey{}, actx)
			next.ServeHTTP(w, r.WithContext(ctx))
		}
	}
}

// extractRoles reads the roles array from metadata_admin.
func extractRoles(metadataAdmin map[string]interface{}) []string {
	if metadataAdmin == nil {
		return nil
	}

	// superadmin 隐含 super_admin 角色
	if isSuperAdmin(metadataAdmin) {
		return []string{"super_admin"}
	}

	rolesRaw, ok := metadataAdmin["roles"]
	if !ok {
		return nil
	}

	rolesArr, ok := rolesRaw.([]interface{})
	if !ok {
		return nil
	}

	var roles []string
	for _, v := range rolesArr {
		if s, ok := v.(string); ok {
			roles = append(roles, s)
		}
	}
	return roles
}

// auditLog is a helper to log admin actions.
func (s *APIServer) auditLog(r *http.Request, action, resource, resourceID string, detail map[string]interface{}) {
	if s.auditLogger == nil {
		return
	}
	actx := getAdminContext(r.Context())
	if actx == nil {
		return
	}
	s.auditLogger.Log(audit.Entry{
		ActorID:    actx.IdentityID,
		ActorEmail: actx.Email,
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		Detail:     detail,
		IPAddress:  actx.IPAddress,
		UserAgent:  actx.UserAgent,
	})
}

// maskSecret returns "****" + the last 4 chars of the input, or "****" if shorter than 4.
func maskSecret(s string) string {
	if len(s) <= 4 {
		return "****"
	}
	return "****" + s[len(s)-4:]
}

func isSuperAdmin(metadataAdmin map[string]interface{}) bool {
	if metadataAdmin == nil {
		return false
	}
	v, ok := metadataAdmin["is_superadmin"]
	if !ok {
		return false
	}
	b, ok := v.(bool)
	return ok && b
}

// ---------- Identity (User) Management Handlers ----------

// handleAdminListIdentities GET /admin/api/identities?page_size=20&page_token=...&credentials_identifier=...
func (s *APIServer) handleAdminListIdentities(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	// 将前端的 credentials_identifier 参数转换为 Kratos 原生的模糊搜索参数
	query := r.URL.Query()
	if search := strings.TrimSpace(query.Get("credentials_identifier")); search != "" {
		query.Del("credentials_identifier")
		query.Set("preview_credentials_identifier_similar", search)
	}

	kratosURL := fmt.Sprintf("%s/admin/identities?%s",
		strings.TrimSuffix(s.config.KratosAdminURL, "/"),
		query.Encode())

	resp, err := s.proxyKratosAdmin(r, http.MethodGet, kratosURL, nil)
	if err != nil {
		log.Printf("[Admin] List identities error: %v", err)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "kratos request failed"})
		return
	}
	defer resp.Body.Close()

	// 透传 Kratos 分页 headers
	for _, h := range []string{"Link", "X-Total-Count"} {
		if v := resp.Header.Get(h); v != "" {
			w.Header().Set(h, v)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

// handleAdminGetIdentity GET /admin/api/identities/{id}
func (s *APIServer) handleAdminGetIdentity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	id := extractPathParam(r.URL.Path, "/admin/api/identities/")
	if id == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "missing identity id"})
		return
	}

	kratosURL := fmt.Sprintf("%s/admin/identities/%s?include_credential=password",
		strings.TrimSuffix(s.config.KratosAdminURL, "/"), url.PathEscape(id))

	resp, err := s.proxyKratosAdmin(r, http.MethodGet, kratosURL, nil)
	if err != nil {
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "kratos request failed"})
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

// handleAdminUpdateIdentity PUT /admin/api/identities/{id}
func (s *APIServer) handleAdminUpdateIdentity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	id := extractPathParam(r.URL.Path, "/admin/api/identities/")
	if id == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "missing identity id"})
		return
	}

	// 更新前快照，用于审计 diff
	var oldTraits map[string]interface{}
	var oldMetaAdmin map[string]interface{}
	if oldIdentity, err := s.kratosClient.GetIdentity(r.Context(), id); err == nil {
		oldTraits = oldIdentity.Traits
		oldMetaAdmin = oldIdentity.MetadataAdmin
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "invalid body"})
		return
	}

	kratosURL := fmt.Sprintf("%s/admin/identities/%s",
		strings.TrimSuffix(s.config.KratosAdminURL, "/"), url.PathEscape(id))

	resp, err := s.proxyKratosAdmin(r, http.MethodPut, kratosURL, body)
	if err != nil {
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "kratos request failed"})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		var payload struct {
			Traits        map[string]interface{} `json:"traits"`
			MetadataAdmin map[string]interface{} `json:"metadata_admin"`
		}
		auditDetail := map[string]interface{}{}
		if json.Unmarshal(body, &payload) == nil {
			// 对比 traits 变更
			if payload.Traits != nil {
				changes := map[string]interface{}{}
				for k, newVal := range payload.Traits {
					oldVal, existed := oldTraits[k]
					if !existed || fmt.Sprintf("%v", oldVal) != fmt.Sprintf("%v", newVal) {
						changes[k] = map[string]interface{}{"old": oldVal, "new": newVal}
					}
				}
				for k, oldVal := range oldTraits {
					if _, exists := payload.Traits[k]; !exists {
						changes[k] = map[string]interface{}{"old": oldVal, "new": nil}
					}
				}
				if len(changes) > 0 {
					auditDetail["traits_changes"] = changes
				}
			}
			// 对比 metadata_admin 变更（角色等）
			if payload.MetadataAdmin != nil {
				changes := map[string]interface{}{}
				for k, newVal := range payload.MetadataAdmin {
					oldVal := oldMetaAdmin[k]
					if fmt.Sprintf("%v", oldVal) != fmt.Sprintf("%v", newVal) {
						changes[k] = map[string]interface{}{"old": oldVal, "new": newVal}
					}
				}
				for k, oldVal := range oldMetaAdmin {
					if _, exists := payload.MetadataAdmin[k]; !exists {
						changes[k] = map[string]interface{}{"old": oldVal, "new": nil}
					}
				}
				if len(changes) > 0 {
					auditDetail["metadata_changes"] = changes
				}
			}
		}
		s.auditLog(r, audit.ActionUserUpdate, "user", id, auditDetail)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

// handleAdminDeleteIdentity DELETE /admin/api/identities/{id}
func (s *APIServer) handleAdminDeleteIdentity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	id := extractPathParam(r.URL.Path, "/admin/api/identities/")
	if id == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "missing identity id"})
		return
	}

	// 禁止删除自己
	if actx := getAdminContext(r.Context()); actx != nil && actx.IdentityID == id {
		respondJSON(w, http.StatusForbidden, map[string]interface{}{"error": "cannot delete your own account"})
		return
	}

	// 删除前快照用户信息，用于审计
	var auditDetail map[string]interface{}
	if identity, err := s.kratosClient.GetIdentity(r.Context(), id); err == nil {
		auditDetail = map[string]interface{}{
			"traits": identity.Traits,
			"state":  identity.State,
		}
	}

	kratosURL := fmt.Sprintf("%s/admin/identities/%s",
		strings.TrimSuffix(s.config.KratosAdminURL, "/"), url.PathEscape(id))

	resp, err := s.proxyKratosAdmin(r, http.MethodDelete, kratosURL, nil)
	if err != nil {
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "kratos request failed"})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		s.auditLog(r, audit.ActionUserDelete, "user", id, auditDetail)
		respondJSON(w, http.StatusOK, map[string]interface{}{"message": "identity deleted"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

// handleAdminBlockIdentity PATCH /admin/api/identities/{id}/state
// Body: {"state": "active"} or {"state": "inactive"}
func (s *APIServer) handleAdminBlockIdentity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	// path: /admin/api/identities/{id}/state
	path := strings.TrimPrefix(r.URL.Path, "/admin/api/identities/")
	parts := strings.SplitN(path, "/", 2)
	if len(parts) < 2 || parts[0] == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "missing identity id"})
		return
	}
	id := parts[0]

	// 读取请求体中的 state
	var req struct {
		State string `json:"state"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || (req.State != "active" && req.State != "inactive") {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "state must be 'active' or 'inactive'"})
		return
	}

	// 先获取当前 identity
	identity, err := s.kratosClient.GetIdentity(r.Context(), id)
	if err != nil {
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "failed to get identity"})
		return
	}

	// 更新 state
	updateReq := map[string]interface{}{
		"schema_id":       identity.SchemaID,
		"state":           req.State,
		"traits":          identity.Traits,
		"metadata_public": identity.MetadataPublic,
		"metadata_admin":  identity.MetadataAdmin,
	}
	body, _ := json.Marshal(updateReq)

	kratosURL := fmt.Sprintf("%s/admin/identities/%s",
		strings.TrimSuffix(s.config.KratosAdminURL, "/"), url.PathEscape(id))

	resp, err := s.proxyKratosAdmin(r, http.MethodPut, kratosURL, body)
	if err != nil {
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "kratos request failed"})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		action := audit.ActionUserBlock
		if req.State == "active" {
			action = audit.ActionUserUnblock
		}
		s.auditLog(r, action, "user", id, map[string]interface{}{"state": req.State})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

// handleAdminVerifyAddress POST /admin/api/identities/{id}/verify
// Body: {"address": "user@example.com"}
// Admin 直接标记邮箱/手机已验证
func (s *APIServer) handleAdminVerifyAddress(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/admin/api/identities/")
	parts := strings.SplitN(path, "/", 2)
	if len(parts) < 2 || parts[0] == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "missing identity id"})
		return
	}
	id := parts[0]

	var req struct {
		Address string `json:"address"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Address == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "address is required"})
		return
	}

	// 获取当前 identity
	identity, err := s.kratosClient.GetIdentity(r.Context(), id)
	if err != nil {
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "failed to get identity"})
		return
	}

	// 更新 verifiable_addresses 中对应地址的状态
	found := false
	for i, addr := range identity.VerifiableAddresses {
		if addr.Value == req.Address {
			identity.VerifiableAddresses[i].Verified = true
			identity.VerifiableAddresses[i].Status = "completed"
			found = true
			break
		}
	}
	if !found {
		respondJSON(w, http.StatusNotFound, map[string]interface{}{"error": "address not found in identity"})
		return
	}

	// 通过 Kratos Admin API 更新 identity
	updatePayload := map[string]interface{}{
		"schema_id":            identity.SchemaID,
		"state":                identity.State,
		"traits":               identity.Traits,
		"metadata_public":      identity.MetadataPublic,
		"metadata_admin":       identity.MetadataAdmin,
		"verifiable_addresses": identity.VerifiableAddresses,
	}
	payloadBytes, _ := json.Marshal(updatePayload)

	kratosURL := fmt.Sprintf("%s/admin/identities/%s",
		strings.TrimSuffix(s.config.KratosAdminURL, "/"), url.PathEscape(id))
	resp, err := s.proxyKratosAdmin(r, http.MethodPut, kratosURL, payloadBytes)
	if err != nil {
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "kratos request failed"})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		s.auditLog(r, audit.ActionUserUpdate, "user", id, map[string]interface{}{
			"verify_address": req.Address,
		})
		respondJSON(w, http.StatusOK, map[string]interface{}{"message": "address verified"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

// handleAdminSendVerification POST /admin/api/verification
// Body: {"address": "user@example.com"}
// 触发 Kratos Verification Flow，发送验证邮件/短信
func (s *APIServer) handleAdminSendVerification(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	var req struct {
		Address string `json:"address"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Address == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "address is required"})
		return
	}

	// Step 1: 创建 verification flow
	flowURL := fmt.Sprintf("%s/self-service/verification/api",
		strings.TrimSuffix(s.config.KratosPublicURL, "/"))
	flowResp, err := s.httpClient.Get(flowURL)
	if err != nil {
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "failed to create verification flow"})
		return
	}
	defer flowResp.Body.Close()

	var flow struct {
		ID string `json:"id"`
	}
	flowBody, _ := io.ReadAll(flowResp.Body)
	if err := json.Unmarshal(flowBody, &flow); err != nil || flow.ID == "" {
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "invalid verification flow response"})
		return
	}

	// Step 2: 提交验证请求
	submitURL := fmt.Sprintf("%s/self-service/verification?flow=%s",
		strings.TrimSuffix(s.config.KratosPublicURL, "/"), flow.ID)
	submitPayload, _ := json.Marshal(map[string]string{
		"method": "code",
		"email":  req.Address,
	})
	submitResp, err := s.httpClient.Post(submitURL, "application/json", bytes.NewReader(submitPayload))
	if err != nil {
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "failed to submit verification"})
		return
	}
	defer submitResp.Body.Close()

	if submitResp.StatusCode >= 200 && submitResp.StatusCode < 300 || submitResp.StatusCode == 422 {
		// 422 表示 flow 已进入下一步（等待 code），也算成功
		respondJSON(w, http.StatusOK, map[string]interface{}{"message": "verification email sent"})
		return
	}

	respBody, _ := io.ReadAll(submitResp.Body)
	respondJSON(w, http.StatusBadGateway, map[string]interface{}{
		"error":  "verification request failed",
		"detail": string(respBody),
	})
}

// handleAdminListSessions GET /admin/api/identities/{id}/sessions
func (s *APIServer) handleAdminListSessions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/admin/api/identities/")
	parts := strings.SplitN(path, "/", 2)
	if len(parts) < 2 || parts[0] == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "missing identity id"})
		return
	}
	id := parts[0]

	kratosURL := fmt.Sprintf("%s/admin/identities/%s/sessions?%s",
		strings.TrimSuffix(s.config.KratosAdminURL, "/"), url.PathEscape(id), r.URL.RawQuery)

	resp, err := s.proxyKratosAdmin(r, http.MethodGet, kratosURL, nil)
	if err != nil {
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "kratos request failed"})
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

// ---------- OAuth2 Client Management Handlers ----------

// handleAdminListClients GET /admin/api/clients?limit=20&offset=0
func (s *APIServer) handleAdminListClients(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	hydraURL := fmt.Sprintf("%s/admin/clients?%s",
		strings.TrimSuffix(s.config.HydraAdminURL, "/"), r.URL.RawQuery)

	resp, err := s.proxyHydraAdmin(r, http.MethodGet, hydraURL, nil)
	if err != nil {
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "hydra request failed"})
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

// handleAdminGetClient GET /admin/api/clients/{id}
func (s *APIServer) handleAdminGetClient(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	id := extractPathParam(r.URL.Path, "/admin/api/clients/")
	if id == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "missing client id"})
		return
	}

	hydraURL := fmt.Sprintf("%s/admin/clients/%s",
		strings.TrimSuffix(s.config.HydraAdminURL, "/"), url.PathEscape(id))

	resp, err := s.proxyHydraAdmin(r, http.MethodGet, hydraURL, nil)
	if err != nil {
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "hydra request failed"})
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

// handleAdminCreateClient POST /admin/api/clients
func (s *APIServer) handleAdminCreateClient(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "invalid body"})
		return
	}

	// 校验 scope 字段中的值是否全部已注册
	var clientPayload map[string]interface{}
	if err := json.Unmarshal(body, &clientPayload); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "invalid JSON body"})
		return
	}
	if scopeStr, ok := clientPayload["scope"].(string); ok {
		if err := validateClientScopes(scopeStr); err != nil {
			respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
			return
		}
	}

	hydraURL := fmt.Sprintf("%s/admin/clients",
		strings.TrimSuffix(s.config.HydraAdminURL, "/"))

	resp, err := s.proxyHydraAdmin(r, http.MethodPost, hydraURL, body)
	if err != nil {
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "hydra request failed"})
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		// 优先从 Hydra 响应中取 client_id（自动生成时请求体中没有）
		clientID, _ := clientPayload["client_id"].(string)
		if clientID == "" {
			var respPayload map[string]interface{}
			if json.Unmarshal(respBody, &respPayload) == nil {
				clientID, _ = respPayload["client_id"].(string)
			}
		}
		s.auditLog(r, audit.ActionClientCreate, "client", clientID, map[string]interface{}{
			"client_name":   clientPayload["client_name"],
			"scope":         clientPayload["scope"],
			"grant_types":   clientPayload["grant_types"],
			"redirect_uris": clientPayload["redirect_uris"],
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	w.Write(respBody)
}

// handleAdminUpdateClient PUT /admin/api/clients/{id}
func (s *APIServer) handleAdminUpdateClient(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	id := extractPathParam(r.URL.Path, "/admin/api/clients/")
	if id == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "missing client id"})
		return
	}

	// 更新前快照 client，用于审计 diff
	var oldClient map[string]interface{}
	oldClientURL := fmt.Sprintf("%s/admin/clients/%s",
		strings.TrimSuffix(s.config.HydraAdminURL, "/"), url.PathEscape(id))
	if oldResp, err := s.proxyHydraAdmin(r, http.MethodGet, oldClientURL, nil); err == nil {
		defer oldResp.Body.Close()
		if oldResp.StatusCode == http.StatusOK {
			oldBody, _ := io.ReadAll(oldResp.Body)
			json.Unmarshal(oldBody, &oldClient)
		}
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "invalid body"})
		return
	}

	// 校验 scope 字段中的值是否全部已注册
	var clientPayload map[string]interface{}
	if err := json.Unmarshal(body, &clientPayload); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "invalid JSON body"})
		return
	}
	if scopeStr, ok := clientPayload["scope"].(string); ok {
		if err := validateClientScopes(scopeStr); err != nil {
			respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
			return
		}
	}

	hydraURL := fmt.Sprintf("%s/admin/clients/%s",
		strings.TrimSuffix(s.config.HydraAdminURL, "/"), url.PathEscape(id))

	resp, err := s.proxyHydraAdmin(r, http.MethodPut, hydraURL, body)
	if err != nil {
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "hydra request failed"})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		auditDetail := map[string]interface{}{}
		// 对比关键字段变更
		auditFields := []string{"client_name", "scope", "grant_types", "redirect_uris", "token_endpoint_auth_method"}
		changes := map[string]interface{}{}
		for _, field := range auditFields {
			oldVal := oldClient[field]
			newVal := clientPayload[field]
			if fmt.Sprintf("%v", oldVal) != fmt.Sprintf("%v", newVal) {
				changes[field] = map[string]interface{}{"old": oldVal, "new": newVal}
			}
		}
		if len(changes) > 0 {
			auditDetail["changes"] = changes
		}
		s.auditLog(r, audit.ActionClientUpdate, "client", id, auditDetail)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

// handleAdminDeleteClient DELETE /admin/api/clients/{id}
func (s *APIServer) handleAdminDeleteClient(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	id := extractPathParam(r.URL.Path, "/admin/api/clients/")
	if id == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "missing client id"})
		return
	}

	// 删除前快照 client 信息，用于审计
	var auditDetail map[string]interface{}
	snapshotURL := fmt.Sprintf("%s/admin/clients/%s",
		strings.TrimSuffix(s.config.HydraAdminURL, "/"), url.PathEscape(id))
	if snapResp, err := s.proxyHydraAdmin(r, http.MethodGet, snapshotURL, nil); err == nil {
		defer snapResp.Body.Close()
		if snapResp.StatusCode == http.StatusOK {
			var client map[string]interface{}
			snapBody, _ := io.ReadAll(snapResp.Body)
			if json.Unmarshal(snapBody, &client) == nil {
				auditDetail = map[string]interface{}{
					"client_name":   client["client_name"],
					"scope":         client["scope"],
					"grant_types":   client["grant_types"],
					"redirect_uris": client["redirect_uris"],
				}
			}
		}
	}

	hydraURL := fmt.Sprintf("%s/admin/clients/%s",
		strings.TrimSuffix(s.config.HydraAdminURL, "/"), url.PathEscape(id))

	resp, err := s.proxyHydraAdmin(r, http.MethodDelete, hydraURL, nil)
	if err != nil {
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "hydra request failed"})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent || resp.StatusCode == http.StatusOK {
		s.auditLog(r, audit.ActionClientDelete, "client", id, auditDetail)
		respondJSON(w, http.StatusOK, map[string]interface{}{"message": "client deleted"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

// handleAdminMe GET /admin/api/me — 返回当前管理员信息（含角色和权限）
func (s *APIServer) handleAdminMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	sessionCookie, err := r.Cookie("ory_kratos_session")
	if err != nil {
		respondJSON(w, http.StatusUnauthorized, map[string]interface{}{"error": "not authenticated"})
		return
	}

	clientIP, _, _ := strings.Cut(r.RemoteAddr, ":")
	session, err := s.kratosClient.GetSessionFromToken(r.Context(), sessionCookie.Value, r.Header, clientIP)
	if err != nil {
		respondJSON(w, http.StatusUnauthorized, map[string]interface{}{"error": "invalid session"})
		return
	}

	// Get full identity for roles
	fullIdentity, err := s.kratosClient.GetIdentity(r.Context(), session.Identity.ID)
	roles := []string{"super_admin"}
	permissions := []string{"*"}
	if err == nil {
		roles = extractRoles(fullIdentity.MetadataAdmin)
		if s.roleRegistry != nil {
			permissions = s.roleRegistry.GetPermissions(roles)
		}
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"identity_id": session.Identity.ID,
		"traits":      session.Identity.Traits,
		"is_admin":    true,
		"roles":       roles,
		"permissions": permissions,
	})
}

// handleAdminListRoles GET /admin/api/roles — 返回所有角色定义
func (s *APIServer) handleAdminListRoles(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	if s.roleRegistry == nil {
		respondJSON(w, http.StatusOK, []interface{}{})
		return
	}

	respondJSON(w, http.StatusOK, s.roleRegistry.ListRoles())
}

// handleAdminStats GET /admin/api/stats — 返回系统统计信息
func (s *APIServer) handleAdminStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	// 获取用户总数：一次请求，优先 X-Total-Count，否则用返回数组长度
	base := strings.TrimSuffix(s.config.KratosAdminURL, "/")
	userCount := 0
	userCountExact := true
	kratosURL := fmt.Sprintf("%s/admin/identities?page_size=500", base)
	resp, err := s.proxyKratosAdmin(r, http.MethodGet, kratosURL, nil)
	if err == nil {
		defer resp.Body.Close()
		if tc := resp.Header.Get("X-Total-Count"); tc != "" {
			fmt.Sscanf(tc, "%d", &userCount)
		}
		if userCount == 0 {
			var identities []interface{}
			if json.NewDecoder(resp.Body).Decode(&identities) == nil {
				userCount = len(identities)
				if userCount >= 500 {
					userCountExact = false // 满页，实际可能更多
				}
			}
		}
	}

	// 获取 OAuth2 客户端
	hydraURL := fmt.Sprintf("%s/admin/clients",
		strings.TrimSuffix(s.config.HydraAdminURL, "/"))

	resp2, err := s.proxyHydraAdmin(r, http.MethodGet, hydraURL, nil)
	clientCount := 0
	if err == nil {
		defer resp2.Body.Close()
		var clients []interface{}
		if json.NewDecoder(resp2.Body).Decode(&clients) == nil {
			clientCount = len(clients)
		}
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"total_users":       userCount,
		"total_users_exact": userCountExact,
		"total_clients":     clientCount,
	})
}

// ---------- Scope Management Handlers ----------

// ScopeDefinition 表示一个 scope 条目
type ScopeDefinition struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Builtin     bool   `json:"builtin"`
}

const scopesFilePath = "config/scopes.json"

var scopesMu sync.RWMutex

func loadScopes() ([]ScopeDefinition, error) {
	scopesMu.RLock()
	defer scopesMu.RUnlock()

	data, err := os.ReadFile(scopesFilePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []ScopeDefinition{}, nil
		}
		return nil, err
	}
	var scopes []ScopeDefinition
	if err := json.Unmarshal(data, &scopes); err != nil {
		return nil, err
	}
	return scopes, nil
}

func saveScopes(scopes []ScopeDefinition) error {
	scopesMu.Lock()
	defer scopesMu.Unlock()

	data, err := json.MarshalIndent(scopes, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(scopesFilePath, data, 0644)
}

// handleAdminListScopes GET /admin/api/scopes
func (s *APIServer) handleAdminListScopes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	scopes, err := loadScopes()
	if err != nil {
		log.Printf("[Admin] Failed to load scopes: %v", err)
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "failed to load scopes"})
		return
	}

	respondJSON(w, http.StatusOK, scopes)
}

// handleAdminCreateScope POST /admin/api/scopes
func (s *APIServer) handleAdminCreateScope(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	var req ScopeDefinition
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "invalid body"})
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "name is required"})
		return
	}

	scopes, err := loadScopes()
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "failed to load scopes"})
		return
	}

	// 检查重名
	for _, s := range scopes {
		if s.Name == req.Name {
			respondJSON(w, http.StatusConflict, map[string]interface{}{"error": "scope already exists"})
			return
		}
	}

	scopes = append(scopes, req)
	if err := saveScopes(scopes); err != nil {
		log.Printf("[Admin] Failed to save scopes: %v", err)
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "failed to save scopes"})
		return
	}

	s.auditLog(r, audit.ActionScopeCreate, "scope", req.Name, map[string]interface{}{"description": req.Description})
	respondJSON(w, http.StatusCreated, req)
}

// handleAdminUpdateScope PUT /admin/api/scopes/{name}
func (s *APIServer) handleAdminUpdateScope(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	name := extractPathParam(r.URL.Path, "/admin/api/scopes/")
	if name == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "missing scope name"})
		return
	}

	var req ScopeDefinition
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "invalid body"})
		return
	}

	scopes, err := loadScopes()
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "failed to load scopes"})
		return
	}

	found := false
	var oldDescription string
	for i, sc := range scopes {
		if sc.Name == name {
			oldDescription = sc.Description
			scopes[i].Description = req.Description
			// builtin 标记不允许通过 API 修改
			found = true
			break
		}
	}

	if !found {
		respondJSON(w, http.StatusNotFound, map[string]interface{}{"error": "scope not found"})
		return
	}

	if err := saveScopes(scopes); err != nil {
		log.Printf("[Admin] Failed to save scopes: %v", err)
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "failed to save scopes"})
		return
	}

	auditDetail := map[string]interface{}{}
	if oldDescription != req.Description {
		auditDetail["changes"] = map[string]interface{}{
			"description": map[string]interface{}{"old": oldDescription, "new": req.Description},
		}
	}
	s.auditLog(r, audit.ActionScopeUpdate, "scope", name, auditDetail)
	respondJSON(w, http.StatusOK, map[string]interface{}{"message": "scope updated"})
}

// handleAdminDeleteScope DELETE /admin/api/scopes/{name}
func (s *APIServer) handleAdminDeleteScope(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	name := extractPathParam(r.URL.Path, "/admin/api/scopes/")
	if name == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "missing scope name"})
		return
	}

	scopes, err := loadScopes()
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "failed to load scopes"})
		return
	}

	newScopes := make([]ScopeDefinition, 0, len(scopes))
	found := false
	var deletedScope ScopeDefinition
	for _, sc := range scopes {
		if sc.Name == name {
			if sc.Builtin {
				respondJSON(w, http.StatusForbidden, map[string]interface{}{"error": "cannot delete builtin scope"})
				return
			}
			deletedScope = sc
			found = true
			continue
		}
		newScopes = append(newScopes, sc)
	}

	if !found {
		respondJSON(w, http.StatusNotFound, map[string]interface{}{"error": "scope not found"})
		return
	}

	if err := saveScopes(newScopes); err != nil {
		log.Printf("[Admin] Failed to save scopes: %v", err)
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "failed to save scopes"})
		return
	}

	s.auditLog(r, audit.ActionScopeDelete, "scope", name, map[string]interface{}{
		"description": deletedScope.Description,
	})
	respondJSON(w, http.StatusOK, map[string]interface{}{"message": "scope deleted"})
}

// ---------- Audit Log Handlers ----------

// handleAdminListAuditLogs GET /admin/api/audit-logs?page=1&per_page=20&action=...&resource=...
func (s *APIServer) handleAdminListAuditLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	perPage, _ := strconv.Atoi(q.Get("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter := audit.Filter{
		Page:       page,
		PerPage:    perPage,
		StartDate:  q.Get("start_date"),
		EndDate:    q.Get("end_date"),
		ActorID:    q.Get("actor_id"),
		Action:     q.Get("action"),
		Resource:   q.Get("resource"),
		ResourceID: q.Get("resource_id"),
	}

	// CSV 导出时放宽 per_page 限制
	if q.Get("format") == "csv" && perPage > 100 {
		filter.PerPage = perPage
	}

	logs, total, err := s.auditLogger.Query(filter)
	if err != nil {
		log.Printf("[Admin] Failed to query audit logs: %v", err)
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "failed to query audit logs"})
		return
	}

	// CSV 导出
	if q.Get("format") == "csv" {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", "attachment; filename=audit-logs.csv")
		// BOM for Excel
		w.Write([]byte{0xEF, 0xBB, 0xBF})
		w.Write([]byte("ID,Timestamp,Actor ID,Actor Email,Action,Resource,Resource ID,IP Address,User Agent,Detail\n"))
		for _, l := range logs {
			detailStr := ""
			if l.Detail != nil {
				if b, err := json.Marshal(l.Detail); err == nil {
					detailStr = string(b)
				}
			}
			// CSV 转义：双引号内的双引号用两个双引号
			escapeCsv := func(s string) string {
				return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
			}
			fmt.Fprintf(w, "%d,%s,%s,%s,%s,%s,%s,%s,%s,%s\n",
				l.ID, l.Timestamp.Format("2006-01-02 15:04:05"),
				escapeCsv(l.ActorID), escapeCsv(l.ActorEmail),
				escapeCsv(l.Action), escapeCsv(l.Resource), escapeCsv(l.ResourceID),
				escapeCsv(l.IPAddress), escapeCsv(l.UserAgent), escapeCsv(detailStr),
			)
		}
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"logs":     logs,
		"total":    total,
		"page":     page,
		"per_page": perPage,
	})
}

// ---------- Account Lockout Handlers ----------

// handleAdminListLockedAccounts GET /admin/api/lockout — 列出所有被锁定的账号
func (s *APIServer) handleAdminListLockedAccounts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	if s.lockoutManager == nil {
		respondJSON(w, http.StatusOK, []interface{}{})
		return
	}

	respondJSON(w, http.StatusOK, s.lockoutManager.ListLocked())
}

// handleAdminGetLockoutStatus GET /admin/api/lockout/{identifier} — 查询账号锁定状态
func (s *APIServer) handleAdminGetLockoutStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	identifier := extractPathParam(r.URL.Path, "/admin/api/lockout/")
	if identifier == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "missing identifier"})
		return
	}

	if s.lockoutManager == nil {
		respondJSON(w, http.StatusOK, map[string]interface{}{"identifier": identifier, "locked": false, "failures": 0})
		return
	}

	respondJSON(w, http.StatusOK, s.lockoutManager.GetStatus(identifier))
}

// handleAdminUnlockAccount DELETE /admin/api/lockout/{identifier} — 手动解锁账号
func (s *APIServer) handleAdminUnlockAccount(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	identifier := extractPathParam(r.URL.Path, "/admin/api/lockout/")
	if identifier == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "missing identifier"})
		return
	}

	if s.lockoutManager != nil {
		s.lockoutManager.Unlock(identifier)
		s.auditLog(r, "lockout.unlock", "account", identifier, nil)
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{"message": "account unlocked", "identifier": identifier})
}

// ---------- Rate Limit Config Handlers ----------

// handleAdminGetRateLimitConfig GET /admin/api/ratelimit
func (s *APIServer) handleAdminGetRateLimitConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	cfg, err := ratelimit.LoadConfig("config/ratelimit.json")
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	respondJSON(w, http.StatusOK, cfg)
}

// handleAdminUpdateRateLimitConfig PUT /admin/api/ratelimit
func (s *APIServer) handleAdminUpdateRateLimitConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	var cfg ratelimit.Config
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "invalid JSON: " + err.Error()})
		return
	}

	data, err := json.MarshalIndent(&cfg, "", "  ")
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	if err := os.WriteFile("config/ratelimit.json", data, 0644); err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "failed to save: " + err.Error()})
		return
	}

	s.auditLog(r, "config.update", "ratelimit", "ratelimit.json", map[string]interface{}{"rules_count": len(cfg.Rules)})
	respondJSON(w, http.StatusOK, map[string]interface{}{"message": "saved", "rules_count": len(cfg.Rules)})
}

// ---------- System Config Handler ----------

// handleAdminSystemConfig GET /admin/api/system/config
func (s *APIServer) handleAdminSystemConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	// Lockout status
	lockoutEnabled := s.config.AccountLockoutThreshold > 0

	// RateLimit
	rlCfg, _ := ratelimit.LoadConfig("config/ratelimit.json")
	rlEnabled := false
	rlRulesCount := 0
	if rlCfg != nil {
		rlEnabled = rlCfg.Enabled
		rlRulesCount = len(rlCfg.Rules)
	}

	// RBAC
	rbacEnabled := s.roleRegistry != nil
	rbacRolesCount := 0
	if s.roleRegistry != nil {
		rbacRolesCount = len(s.roleRegistry.ListRoles())
	}

	// Audit
	auditEnabled := s.config.DatabaseDSN != ""

	// Config files
	type fileStatus struct {
		Name         string  `json:"name"`
		Path         string  `json:"path"`
		Loaded       bool    `json:"loaded"`
		LastModified *string `json:"last_modified,omitempty"`
		Error        *string `json:"error,omitempty"`
	}

	configFiles := []fileStatus{
		checkConfigFile("Rate Limit Rules", "config/ratelimit.json"),
		checkConfigFile("Roles", "config/roles.json"),
		checkConfigFile("UI Config", "config/ui-config.json"),
		checkConfigFile("Scopes", "config/scopes.json"),
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"lockout": map[string]interface{}{
			"enabled":   lockoutEnabled,
			"threshold": s.config.AccountLockoutThreshold,
			"duration":  s.config.AccountLockoutDuration.String(),
		},
		"ratelimit": map[string]interface{}{
			"enabled":     rlEnabled,
			"rules_count": rlRulesCount,
		},
		"rbac": map[string]interface{}{
			"enabled":     rbacEnabled,
			"roles_count": rbacRolesCount,
		},
		"audit": map[string]interface{}{
			"enabled":        auditEnabled,
			"dsn_configured": auditEnabled,
		},
		"config_files": configFiles,
	})
}

func checkConfigFile(name, path string) struct {
	Name         string  `json:"name"`
	Path         string  `json:"path"`
	Loaded       bool    `json:"loaded"`
	LastModified *string `json:"last_modified,omitempty"`
	Error        *string `json:"error,omitempty"`
} {
	result := struct {
		Name         string  `json:"name"`
		Path         string  `json:"path"`
		Loaded       bool    `json:"loaded"`
		LastModified *string `json:"last_modified,omitempty"`
		Error        *string `json:"error,omitempty"`
	}{Name: name, Path: path}

	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			errMsg := "file not found"
			result.Error = &errMsg
		} else {
			errMsg := err.Error()
			result.Error = &errMsg
		}
		return result
	}

	result.Loaded = true
	modTime := info.ModTime().Format(time.RFC3339)
	result.LastModified = &modTime
	return result
}

// ---------- Scope Validation for Clients ----------

// validateClientScopes 校验客户端请求的 scope 是否全部在系统已定义的 scope 列表中
func validateClientScopes(scopeStr string) error {
	if strings.TrimSpace(scopeStr) == "" {
		return nil // scope 为空时不校验（Hydra 会使用默认值）
	}
	scopes, err := loadScopes()
	if err != nil {
		return fmt.Errorf("failed to load scope definitions: %w", err)
	}
	validNames := make(map[string]bool, len(scopes))
	for _, s := range scopes {
		validNames[s.Name] = true
	}
	var invalid []string
	for _, name := range strings.Fields(scopeStr) {
		if !validNames[name] {
			invalid = append(invalid, name)
		}
	}
	if len(invalid) > 0 {
		return fmt.Errorf("unknown scopes: %s", strings.Join(invalid, ", "))
	}
	return nil
}

// ---------- Helper Functions ----------

func (s *APIServer) proxyKratosAdmin(r *http.Request, method, targetURL string, body []byte) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(r.Context(), method, targetURL, bodyReader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	return s.httpClient.Do(req)
}

func (s *APIServer) proxyHydraAdmin(r *http.Request, method, targetURL string, body []byte) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(r.Context(), method, targetURL, bodyReader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	// 使用 Hydra admin 认证
	if s.hydraAdminAuth != nil {
		if authHeader, err := s.hydraAdminAuth.AuthorizationHeader(r.Context()); err == nil && authHeader != "" {
			req.Header.Set("Authorization", authHeader)
		}
	}

	return s.httpClient.Do(req)
}

// extractPathParam 从 URL path 中提取参数
// 例如: extractPathParam("/admin/api/identities/abc-123", "/admin/api/identities/") => "abc-123"
// 也处理子路径: extractPathParam("/admin/api/identities/abc-123/sessions", "/admin/api/identities/") => "abc-123"
func extractPathParam(path, prefix string) string {
	rest := strings.TrimPrefix(path, prefix)
	// 取第一段（到下一个 / 或末尾）
	if idx := strings.Index(rest, "/"); idx != -1 {
		return rest[:idx]
	}
	return rest
}

// registerAdminRoutes 注册所有管理后台路由
func (s *APIServer) registerAdminRoutes(mux *http.ServeMux) {
	admin := s.adminAuthMiddleware

	// Dashboard
	mux.HandleFunc("/admin/api/me", admin(s.handleAdminMe))
	mux.HandleFunc("/admin/api/stats", admin(s.handleAdminStats))

	// Identity (User) Management
	mux.HandleFunc("/admin/api/identities", admin(s.handleAdminListIdentities))
	mux.HandleFunc("/admin/api/identities/", admin(func(w http.ResponseWriter, r *http.Request) {
		// 路由分发: /admin/api/identities/{id}[/sessions|/state]
		path := strings.TrimPrefix(r.URL.Path, "/admin/api/identities/")
		parts := strings.SplitN(path, "/", 2)

		if len(parts) == 2 {
			switch parts[1] {
			case "sessions":
				s.handleAdminListSessions(w, r)
				return
			case "state":
				s.handleAdminBlockIdentity(w, r)
				return
			case "verify":
				s.handleAdminVerifyAddress(w, r)
				return
			}
		}

		// 默认: 单个 identity 操作
		switch r.Method {
		case http.MethodGet:
			s.handleAdminGetIdentity(w, r)
		case http.MethodPut:
			s.handleAdminUpdateIdentity(w, r)
		case http.MethodDelete:
			s.handleAdminDeleteIdentity(w, r)
		default:
			respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		}
	}))

	// OAuth2 Client Management
	mux.HandleFunc("/admin/api/clients", admin(s.handleAdminListClients))
	mux.HandleFunc("/admin/api/clients/", admin(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			s.handleAdminGetClient(w, r)
		case http.MethodPut:
			s.handleAdminUpdateClient(w, r)
		case http.MethodDelete:
			s.handleAdminDeleteClient(w, r)
		default:
			respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		}
	}))
	mux.HandleFunc("/admin/api/clients/create", admin(s.handleAdminCreateClient))

	// Roles
	mux.HandleFunc("/admin/api/roles", admin(s.handleAdminListRoles))

	// Verification
	mux.HandleFunc("/admin/api/verification", admin(s.handleAdminSendVerification))

	// Account Lockout
	mux.HandleFunc("/admin/api/lockout", admin(s.handleAdminListLockedAccounts))
	mux.HandleFunc("/admin/api/lockout/", admin(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			s.handleAdminGetLockoutStatus(w, r)
		case http.MethodDelete:
			s.handleAdminUnlockAccount(w, r)
		default:
			respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		}
	}))

	// Rate Limiting Config
	mux.HandleFunc("/admin/api/ratelimit", admin(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			s.handleAdminGetRateLimitConfig(w, r)
		case http.MethodPut:
			s.handleAdminUpdateRateLimitConfig(w, r)
		default:
			respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		}
	}))

	// System Config Status
	mux.HandleFunc("/admin/api/system/config", admin(s.handleAdminSystemConfig))

	// OIDC providers
	mux.HandleFunc("/admin/api/providers", admin(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			s.handleAdminListProviders(w, r)
		case http.MethodPost:
			s.handleAdminCreateProvider(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}))
	// /types MUST be registered before /providers/ so the longer pattern wins.
	mux.HandleFunc("/admin/api/providers/types", admin(s.handleAdminListProviderTypes))
	mux.HandleFunc("/admin/api/providers/", admin(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/toggle") {
			if r.Method != http.MethodPatch {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			s.handleAdminToggleProvider(w, r)
			return
		}
		switch r.Method {
		case http.MethodPut:
			s.handleAdminUpdateProvider(w, r)
		case http.MethodDelete:
			s.handleAdminDeleteProvider(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	// Audit Logs
	mux.HandleFunc("/admin/api/audit-logs", admin(s.handleAdminListAuditLogs))

	// Scope Management
	mux.HandleFunc("/admin/api/scopes", admin(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			s.handleAdminListScopes(w, r)
		case http.MethodPost:
			s.handleAdminCreateScope(w, r)
		default:
			respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		}
	}))
	mux.HandleFunc("/admin/api/scopes/", admin(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPut:
			s.handleAdminUpdateScope(w, r)
		case http.MethodDelete:
			s.handleAdminDeleteScope(w, r)
		default:
			respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		}
	}))

	log.Println("🔒 Admin Management API:")
	log.Println("   GET  /admin/api/me              -> 当前管理员信息")
	log.Println("   GET  /admin/api/stats            -> 系统统计")
	log.Println("   GET  /admin/api/identities       -> 用户列表")
	log.Println("   GET  /admin/api/identities/{id}  -> 用户详情")
	log.Println("   PUT  /admin/api/identities/{id}  -> 更新用户")
	log.Println("   DELETE /admin/api/identities/{id} -> 删除用户")
	log.Println("   PATCH /admin/api/identities/{id}/state -> 启用/禁用用户")
	log.Println("   GET  /admin/api/identities/{id}/sessions -> 用户会话")
	log.Println("   GET  /admin/api/clients          -> OAuth2客户端列表")
	log.Println("   GET  /admin/api/clients/{id}     -> 客户端详情")
	log.Println("   POST /admin/api/clients/create   -> 创建客户端")
	log.Println("   PUT  /admin/api/clients/{id}     -> 更新客户端")
	log.Println("   DELETE /admin/api/clients/{id}   -> 删除客户端")
	log.Println("   GET  /admin/api/roles             -> 角色列表")
	log.Println("   GET  /admin/api/audit-logs        -> 审计日志")
	log.Println("   GET  /admin/api/scopes           -> Scope 列表")
	log.Println("   POST /admin/api/scopes           -> 创建 Scope")
	log.Println("   PUT  /admin/api/scopes/{name}    -> 更新 Scope")
	log.Println("   DELETE /admin/api/scopes/{name}  -> 删除 Scope")
}

// ---------- OIDC Provider handlers ----------

func (s *APIServer) handleAdminListProviders(w http.ResponseWriter, r *http.Request) {
	if s.providerRepo == nil {
		respondJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "oidc provider management not configured"})
		return
	}
	rows, err := s.providerRepo.List(r.Context())
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, p := range rows {
		entry := map[string]any{
			"id":         p.ID,
			"type":       p.Type,
			"label":      p.Label,
			"client_id":  p.ClientID,
			"enabled":    p.Enabled,
			"updated_at": p.UpdatedAt.Format(time.RFC3339),
			"updated_by": p.UpdatedBy,
		}
		var cfg map[string]any
		if err := json.Unmarshal(p.ConfigJSON, &cfg); err == nil {
			masked, decryptOK := maskAndDecryptConfig(cfg, p.Type, s.providerKEK)
			entry["config"] = masked
			entry["decryption_ok"] = decryptOK
		} else {
			entry["config"] = map[string]any{}
			entry["decryption_ok"] = false
		}
		out = append(out, entry)
	}
	respondJSON(w, http.StatusOK, map[string]any{"providers": out})
}

// maskAndDecryptConfig walks cfg: for each Sensitive field per FieldSpec, replaces
// the value with masked form. Returns (masked-config, decryption-ok). decryption-ok
// is false if any Sensitive ENC: field failed to decrypt.
func maskAndDecryptConfig(cfg map[string]any, providerType string, kek *crypto.KEK) (map[string]any, bool) {
	tm, ok := registry.Get(providerType)
	out := map[string]any{}
	allOK := true
	if !ok {
		return cfg, true // unknown type — pass through unchanged
	}
	sensitive := map[string]bool{}
	for _, f := range tm.Fields {
		sensitive[f.Name] = f.Sensitive
	}
	for k, v := range cfg {
		if !sensitive[k] {
			out[k] = v
			continue
		}
		s, isStr := v.(string)
		if !isStr || !crypto.IsEncrypted(s) {
			out[k] = "****"
			continue
		}
		plain, err := kek.DecryptString(s)
		if err != nil {
			allOK = false
			out[k] = "****"
			continue
		}
		out[k] = maskSecret(plain)
	}
	return out, allOK
}

type providerUpdateReq struct {
	Label    string         `json:"label"`
	ClientID string         `json:"client_id"`
	Config   map[string]any `json:"config"`
}

func (s *APIServer) handleAdminUpdateProvider(w http.ResponseWriter, r *http.Request) {
	if s.providerRepo == nil {
		respondJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "oidc provider management not configured"})
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/admin/api/providers/")
	id = strings.TrimSuffix(id, "/")
	if id == "" {
		respondJSON(w, http.StatusBadRequest, map[string]any{"error": "id required"})
		return
	}
	existing, err := s.providerRepo.Get(r.Context(), id)
	if errors.Is(err, providers.ErrNotFound) {
		respondJSON(w, http.StatusNotFound, map[string]any{"error": "provider not found"})
		return
	}
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	tm, ok := registry.Get(existing.Type)
	if !ok {
		respondJSON(w, http.StatusInternalServerError, map[string]any{"error": "stored provider type not in registry: " + existing.Type})
		return
	}

	var req providerUpdateReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
		return
	}
	if req.Config == nil {
		req.Config = map[string]any{}
	}

	// Merge: start from existing config, override only fields present and non-empty in req.
	var existingCfg map[string]any
	_ = json.Unmarshal(existing.ConfigJSON, &existingCfg)
	merged := map[string]any{}
	for k, v := range existingCfg {
		merged[k] = v
	}
	secretChanged := false
	for _, f := range tm.Fields {
		v, present := req.Config[f.Name]
		if !present {
			continue
		}
		s, _ := v.(string)
		if s == "" && f.Sensitive {
			// Empty sensitive field on update = "do not modify" (M1 contract).
			continue
		}
		merged[f.Name] = v
		if f.Sensitive {
			secretChanged = true
		}
	}
	delete(merged, "client_id")
	if err := validateAndEncrypt(merged, tm.Fields, s.providerKEK); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	cfgBytes, _ := json.Marshal(merged)

	clientID := req.ClientID
	if clientID == "" {
		clientID = existing.ClientID
	}
	label := req.Label
	if label == "" {
		label = existing.Label
	}

	actx := getAdminContext(r.Context())
	updatedBy := ""
	if actx != nil {
		updatedBy = actx.IdentityID
	}

	if err := s.providerRepo.Upsert(r.Context(), providers.Provider{
		ID: id, Type: existing.Type, Label: label, ClientID: clientID,
		ConfigJSON: cfgBytes, Enabled: existing.Enabled, UpdatedBy: updatedBy,
	}); err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	if err := s.providerRenderer.Render(r.Context()); err != nil {
		_ = s.providerRepo.Upsert(r.Context(), existing)
		respondJSON(w, http.StatusInternalServerError, map[string]any{"error": "render failed: " + err.Error()})
		return
	}
	auditDetail := map[string]any{"id": id, "client_id": clientID}
	s.auditLog(r, audit.ActionProviderUpdate, "oidc_provider", id, auditDetail)
	if secretChanged {
		s.auditLog(r, audit.ActionProviderSecretSet, "oidc_provider", id, map[string]any{"id": id})
	}
	respondJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *APIServer) handleAdminToggleProvider(w http.ResponseWriter, r *http.Request) {
	if s.providerRepo == nil {
		respondJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "oidc provider management not configured"})
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/admin/api/providers/")
	id := strings.TrimSuffix(path, "/toggle")
	existing, err := s.providerRepo.Get(r.Context(), id)
	if errors.Is(err, providers.ErrNotFound) {
		respondJSON(w, http.StatusNotFound, map[string]any{"error": "provider not found"})
		return
	}
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	actx := getAdminContext(r.Context())
	updatedBy := ""
	if actx != nil {
		updatedBy = actx.IdentityID
	}
	newEnabled := !existing.Enabled
	if err := s.providerRepo.SetEnabled(r.Context(), id, newEnabled, updatedBy); err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	if err := s.providerRenderer.Render(r.Context()); err != nil {
		_ = s.providerRepo.SetEnabled(r.Context(), id, existing.Enabled, updatedBy)
		respondJSON(w, http.StatusInternalServerError, map[string]any{"error": "render failed: " + err.Error()})
		return
	}
	s.auditLog(r, audit.ActionProviderToggle, "oidc_provider", id, map[string]any{"provider_id": id, "enabled": newEnabled})
	respondJSON(w, http.StatusOK, map[string]any{"ok": true, "enabled": newEnabled})
}

func (s *APIServer) handleAdminListProviderTypes(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, registry.List())
}

type providerCreateReq struct {
	ID       string         `json:"id"`
	Type     string         `json:"type"`
	Label    string         `json:"label"`
	ClientID string         `json:"client_id"`
	Config   map[string]any `json:"config"`
}

var idValidator = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}[a-z0-9]$`)

func (s *APIServer) handleAdminCreateProvider(w http.ResponseWriter, r *http.Request) {
	if s.providerRepo == nil {
		respondJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "oidc provider management not configured"})
		return
	}
	var req providerCreateReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
		return
	}
	req.ID = strings.TrimSpace(req.ID)
	if !idValidator.MatchString(req.ID) {
		respondJSON(w, http.StatusBadRequest, map[string]any{
			"error": "id must match ^[a-z][a-z0-9-]{0,62}[a-z0-9]$ (DNS-label style, 2-64 chars)",
		})
		return
	}
	tm, ok := registry.Get(req.Type)
	if !ok {
		respondJSON(w, http.StatusBadRequest, map[string]any{"error": "unknown provider type: " + req.Type})
		return
	}
	if req.ClientID == "" {
		respondJSON(w, http.StatusBadRequest, map[string]any{"error": "client_id required"})
		return
	}
	// Validate config against FieldSpec; encrypt sensitive fields in place.
	if req.Config == nil {
		req.Config = map[string]any{}
	}
	// client_id is a first-class column, not a config field. Strip from config_json
	// to avoid dual-storage drift (per M2 final review).
	delete(req.Config, "client_id")
	if err := validateAndEncrypt(req.Config, tm.Fields, s.providerKEK); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	cfgBytes, _ := json.Marshal(req.Config)

	// Conflict check.
	if _, err := s.providerRepo.Get(r.Context(), req.ID); err == nil {
		respondJSON(w, http.StatusConflict, map[string]any{"error": "provider id already exists: " + req.ID})
		return
	} else if !errors.Is(err, providers.ErrNotFound) {
		respondJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	actx := getAdminContext(r.Context())
	updatedBy := ""
	if actx != nil {
		updatedBy = actx.IdentityID
	}

	if err := s.providerRepo.Upsert(r.Context(), providers.Provider{
		ID: req.ID, Type: req.Type, Label: req.Label, ClientID: req.ClientID,
		ConfigJSON: cfgBytes, Enabled: true, UpdatedBy: updatedBy,
	}); err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	// Custom adapters need Hydra client provisioning at create time.
	hydraSyncWarning := ""
	if tm.Group == registry.GroupCustom && tm.Adapter != nil {
		regProv := registry.Provider{
			ID: req.ID, Type: req.Type, Label: req.Label, ClientID: req.ClientID,
			ConfigJSON: decryptConfigForAdapter(req.Config, s.providerKEK), Enabled: true,
		}
		hydraClient := &adminHydraClientWrapper{server: s}
		if err := tm.Adapter.SyncHydraClient(r.Context(), hydraClient, regProv); err != nil {
			log.Printf("[oidc] adapter %q SyncHydraClient failed: %v", req.Type, err)
			hydraSyncWarning = "Hydra client sync failed: " + err.Error()
		}
	}

	if err := s.providerRenderer.Render(r.Context()); err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]any{"error": "render failed: " + err.Error()})
		return
	}

	s.auditLog(r, audit.ActionProviderCreate, "oidc_provider", req.ID, map[string]any{
		"id": req.ID, "type": req.Type, "label": req.Label,
	})

	resp := map[string]any{"ok": true}
	if hydraSyncWarning != "" {
		resp["hydra_sync_warning"] = hydraSyncWarning
	}
	respondJSON(w, http.StatusCreated, resp)
}

// validateAndEncrypt walks the config map: ensures required fields are present,
// regex-validates if specified, and encrypts Sensitive fields in place
// (replacing plaintext with "ENC:<base64>"). Modifies the map.
//
// client_id is excluded: it is a first-class column on oidc_providers, never
// stored in config_json (per M2 final review). Callers validate ClientID
// separately. Matches the analogous skip in renderer.renderNative.
func validateAndEncrypt(cfg map[string]any, fields []registry.FieldSpec, kek *crypto.KEK) error {
	for _, f := range fields {
		if f.Name == "client_id" {
			continue
		}
		v, ok := cfg[f.Name]
		if !ok || v == "" || v == nil {
			if f.Required {
				return fmt.Errorf("field %q is required", f.Name)
			}
			continue
		}
		s, isStr := v.(string)
		if !isStr {
			return fmt.Errorf("field %q must be string", f.Name)
		}
		if f.Validation != "" {
			re, err := regexp.Compile(f.Validation)
			if err != nil {
				return fmt.Errorf("internal: bad validation regex on %q: %w", f.Name, err)
			}
			if !re.MatchString(s) {
				return fmt.Errorf("field %q failed validation %s", f.Name, f.Validation)
			}
		}
		if f.Sensitive {
			if crypto.IsEncrypted(s) {
				continue // already encrypted (e.g. forwarded from a GET)
			}
			enc, err := kek.EncryptString(s)
			if err != nil {
				return fmt.Errorf("encrypt %q: %w", f.Name, err)
			}
			cfg[f.Name] = enc
		}
	}
	return nil
}

func (s *APIServer) handleAdminDeleteProvider(w http.ResponseWriter, r *http.Request) {
	if s.providerRepo == nil {
		respondJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "oidc provider management not configured"})
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/admin/api/providers/")
	id = strings.TrimSuffix(id, "/")
	if id == "" {
		respondJSON(w, http.StatusBadRequest, map[string]any{"error": "id required"})
		return
	}
	existing, err := s.providerRepo.Get(r.Context(), id)
	if errors.Is(err, providers.ErrNotFound) {
		respondJSON(w, http.StatusNotFound, map[string]any{"error": "provider not found"})
		return
	}
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	if err := s.providerRepo.Delete(r.Context(), id); err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	if err := s.providerRenderer.Render(r.Context()); err != nil {
		_ = s.providerRepo.Upsert(r.Context(), existing) // best-effort rollback
		respondJSON(w, http.StatusInternalServerError, map[string]any{"error": "render failed: " + err.Error()})
		return
	}
	s.auditLog(r, audit.ActionProviderDelete, "oidc_provider", id, map[string]any{"id": id, "type": existing.Type})
	respondJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// adminHydraClientWrapper adapts the APIServer's existing Hydra admin auth
// chain to the registry.HydraAdminClient interface used by custom adapters.
type adminHydraClientWrapper struct {
	server *APIServer
}

func (a *adminHydraClientWrapper) UpsertOAuthClient(ctx context.Context, body []byte) error {
	// Decode body to extract client_id (needed for PUT path); falling back to POST
	// if no client_id is present.
	var probe struct {
		ClientID string `json:"client_id"`
	}
	_ = json.Unmarshal(body, &probe)

	method := http.MethodPost
	reqURL := a.server.config.HydraAdminURL + "/admin/clients"
	if probe.ClientID != "" {
		// PUT is upsert in Hydra Admin API.
		method = http.MethodPut
		reqURL = a.server.config.HydraAdminURL + "/admin/clients/" + probe.ClientID
	}
	req, err := http.NewRequestWithContext(ctx, method, reqURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.server.executeHydraAdminRequest(ctx, req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("hydra admin returned %d: %s", resp.StatusCode, string(respBody))
	}
	return nil
}

// decryptConfigForAdapter returns a config map with sensitive fields decrypted,
// suitable for passing to a CustomAdapter that needs plaintext (e.g. SyncHydraClient
// uploading client_secret to Hydra).
func decryptConfigForAdapter(cfg map[string]any, kek *crypto.KEK) map[string]any {
	out := map[string]any{}
	for k, v := range cfg {
		if s, ok := v.(string); ok && crypto.IsEncrypted(s) {
			if plain, err := kek.DecryptString(s); err == nil {
				out[k] = plain
				continue
			}
		}
		out[k] = v
	}
	return out
}
