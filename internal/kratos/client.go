package kratos

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/nyaruka/phonenumbers"
)

// Client Kratos Admin API 客户端
type Client struct {
	adminURL   string
	publicURL  string
	httpClient *http.Client
}

// NewClient 创建 Kratos 客户端
func NewClient(adminURL, publicURL string) *Client {
	return &Client{
		adminURL:  adminURL,
		publicURL: publicURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetOrCreateIdentity 获取或创建身份
// 通过手机号查询，如果不存在则创建
func (c *Client) GetOrCreateIdentity(ctx context.Context, phone string) (*Identity, error) {
	// 标准化电话号码（确保符合 E.164 格式）
	normalizedPhone := normalizePhoneNumber(phone)
	log.Printf("🔍 Searching for identity with phone: %s", normalizedPhone)

	// 1. 尝试通过 credentials_identifier 查询（最准确）
	identities, err := c.ListIdentities(ctx, &ListIdentitiesParams{
		CredentialsIdentifier: normalizedPhone,
		PerPage:               1,
	})
	log.Printf("🔍 Query by credentials_identifier: GET /admin/identities?credentials_identifier=%s&per_page=1", normalizedPhone)
	if err != nil {
		log.Printf("⚠️ Query error: %v", err)
	} else if len(identities) > 0 {
		log.Printf("✅ Found existing identity by credentials: %s (traits: %+v)", identities[0].ID, identities[0].Traits)
		return &identities[0], nil
	} else {
		log.Printf("ℹ️ No identity found by credentials_identifier")
	}

	// 2. 备用查询：通过 traits.phone 查询（处理不完整的身份记录）
	// 当用户创建失败但数据库已有记录时，credentials 可能未正确创建
	identitiesByPhone, err := c.searchIdentitiesByPhone(ctx, normalizedPhone)
	if err != nil {
		log.Printf("⚠️ Backup query error: %v", err)
	} else if len(identitiesByPhone) > 0 {
		log.Printf("⚠️ Found identity by traits.phone (possibly incomplete): %s", identitiesByPhone[0].ID)
		// 发现不完整的身份记录，删除后重新创建
		log.Printf("🗑️ Deleting incomplete identity: %s", identitiesByPhone[0].ID)
		if err := c.DeleteIdentity(ctx, identitiesByPhone[0].ID); err != nil {
			log.Printf("❌ Failed to delete incomplete identity: %v", err)
		} else {
			log.Printf("✅ Deleted incomplete identity, will create new one")
		}
	} else {
		log.Printf("ℹ️ No identity found by traits.phone either, will create new one")
	}

	// 2. 用户不存在，创建新用户
	// 使用手机号创建用户（不需要临时邮箱）
	phoneDigits := strings.ReplaceAll(normalizedPhone, "+", "")
	username := phoneDigits
	if len(username) > 20 {
		username = username[len(username)-20:] // 截取最后20位
	}

	req := &CreateIdentityRequest{
		SchemaID: "default",
		Traits: map[string]interface{}{
			"phone":    normalizedPhone,
			"username": username,
		},
		State: "active",
		// 不要在创建时提供 VerifiableAddresses，让 Kratos 根据 traits 自动生成
	}

	log.Printf("📝 Creating identity with traits: %+v", req.Traits)
	identity, err := c.CreateIdentity(ctx, req)
	if err != nil {
		log.Printf("❌ Create identity error: %v", err)
		// 如果是冲突错误，说明用户已存在（可能是并发创建或之前创建失败留下的残留）
		if strings.Contains(err.Error(), "conflict") || strings.Contains(err.Error(), "already exists") {
			log.Printf("🔄 Conflict detected, retrying queries...")

			// 先通过 credentials_identifier 查询
			log.Printf("🔍 Retry query 1: by credentials_identifier")
			identities, err = c.ListIdentities(ctx, &ListIdentitiesParams{
				CredentialsIdentifier: normalizedPhone,
				PerPage:               1,
			})
			if err != nil {
				log.Printf("❌ Retry query error: %v", err)
				return nil, fmt.Errorf("failed to query after conflict: %w", err)
			}
			log.Printf("🔍 Retry query returned %d identities", len(identities))
			if len(identities) > 0 {
				log.Printf("✅ Found identity after retry: %s (traits: %+v)", identities[0].ID, identities[0].Traits)
				return &identities[0], nil
			}

			// 再通过 traits.phone 查询（可能是不完整的身份）
			log.Printf("🔍 Retry query 2: by traits.phone")
			identitiesByPhone, err := c.searchIdentitiesByPhone(ctx, normalizedPhone)
			if err != nil {
				log.Printf("❌ Backup retry query error: %v", err)
			} else if len(identitiesByPhone) > 0 {
				log.Printf("⚠️ Found incomplete identity: %s", identitiesByPhone[0].ID)
				// 删除不完整的身份，返回错误让用户重试
				log.Printf("🗑️ Attempting to delete incomplete identity: %s", identitiesByPhone[0].ID)
				if err := c.DeleteIdentity(ctx, identitiesByPhone[0].ID); err != nil {
					log.Printf("❌ Failed to delete incomplete identity: %v", err)
					return nil, fmt.Errorf("found incomplete identity but failed to delete it, please contact administrator")
				}
				log.Printf("✅ Deleted incomplete identity, please try again")
				return nil, fmt.Errorf("检测到不完整的账户记录已清理，请重新操作")
			}

			// 完全找不到，这是严重错误
			log.Printf("❌ No identity found after retry for phone: %s", normalizedPhone)
			return nil, fmt.Errorf("账户冲突但无法找到，请联系管理员")
		}
		return nil, err
	}

	log.Printf("✅ Created new identity: %s", identity.ID)
	return identity, nil
}

// FindIdentityByPhone 只查找用户，不创建
func (c *Client) FindIdentityByPhone(ctx context.Context, phone string) (*Identity, error) {
	normalizedPhone := normalizePhoneNumber(phone)
	log.Printf("🔍 Finding identity by phone: %s", normalizedPhone)

	// 1. 通过 credentials_identifier 查询
	identities, err := c.ListIdentities(ctx, &ListIdentitiesParams{
		CredentialsIdentifier: normalizedPhone,
		PerPage:               1,
	})
	if err != nil {
		log.Printf("⚠️ Query error: %v", err)
		return nil, err
	}

	if len(identities) > 0 {
		log.Printf("✅ Found identity: %s", identities[0].ID)
		return &identities[0], nil
	}

	// 2. 备用查询：通过 traits.phone 查询
	identitiesByPhone, err := c.searchIdentitiesByPhone(ctx, normalizedPhone)
	if err != nil {
		log.Printf("⚠️ Backup query error: %v", err)
		return nil, err
	}

	if len(identitiesByPhone) > 0 {
		log.Printf("✅ Found identity by traits: %s", identitiesByPhone[0].ID)
		return &identitiesByPhone[0], nil
	}

	log.Printf("ℹ️ No identity found for phone: %s", normalizedPhone)
	return nil, nil // 返回 nil 表示未找到，但不是错误
}

// DefaultPhoneRegion 默认手机号区域（中国）
const DefaultPhoneRegion = "CN"

// IsLikelyPhone 判断 identifier 是否像手机号
// 使用 libphonenumber 语义解析，而非简单正则
func IsLikelyPhone(identifier string) bool {
	if identifier == "" || strings.Contains(identifier, "@") {
		return false
	}
	num, err := phonenumbers.Parse(identifier, DefaultPhoneRegion)
	if err != nil {
		return false
	}
	return phonenumbers.IsPossibleNumber(num)
}

// NormalizePhoneNumber 标准化电话号码为 E.164 格式（国际通用）
// 支持: "13800138000" / "+8613800138000" / "008613800138000" / "+1 650-253-0000"
// 默认区域: CN（中国），无 + 前缀的号码按中国号码解析
func NormalizePhoneNumber(phone string) string {
	return NormalizePhoneNumberWithRegion(phone, DefaultPhoneRegion)
}

// NormalizePhoneNumberWithRegion 使用指定默认区域标准化电话号码
func NormalizePhoneNumberWithRegion(phone, defaultRegion string) string {
	if phone == "" {
		return phone
	}
	phone = strings.TrimSpace(phone)

	num, err := phonenumbers.Parse(phone, defaultRegion)
	if err == nil && phonenumbers.IsValidNumber(num) {
		return phonenumbers.Format(num, phonenumbers.E164)
	}

	// fallback: 基础拼接兼容旧行为
	cleaned := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(phone)
	if strings.HasPrefix(cleaned, "+") {
		return cleaned
	}
	cleaned = strings.TrimLeft(cleaned, "0")
	return "+86" + cleaned
}

// ValidatePhoneNumber 验证号码是否有效
func ValidatePhoneNumber(phone string) bool {
	return ValidatePhoneNumberWithRegion(phone, DefaultPhoneRegion)
}

// ValidatePhoneNumberWithRegion 使用指定区域验证号码
func ValidatePhoneNumberWithRegion(phone, defaultRegion string) bool {
	if phone == "" {
		return false
	}
	num, err := phonenumbers.Parse(phone, defaultRegion)
	if err != nil {
		return false
	}
	return phonenumbers.IsValidNumber(num)
}

// normalizePhoneNumber 内部使用
func normalizePhoneNumber(phone string) string {
	return NormalizePhoneNumber(phone)
}

// CreateIdentity 创建身份
func (c *Client) CreateIdentity(ctx context.Context, req *CreateIdentityRequest) (*Identity, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	log.Printf("🔧 Kratos CreateIdentity request body: %s", string(body))

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		fmt.Sprintf("%s/admin/identities", c.adminURL),
		bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	log.Printf("🔧 Kratos response status: %d", resp.StatusCode)

	if resp.StatusCode != http.StatusCreated {
		// 读取错误响应体用于调试
		bodyBytes, _ := io.ReadAll(resp.Body)
		log.Printf("🔧 Kratos error response: %s", string(bodyBytes))
		// 重新创建 reader 供 parseError 使用
		resp.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		return nil, c.parseError(resp)
	}

	var identity Identity
	if err := json.NewDecoder(resp.Body).Decode(&identity); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &identity, nil
}

// ListIdentities 列出身份
func (c *Client) ListIdentities(ctx context.Context, params *ListIdentitiesParams) ([]Identity, error) {
	reqURL := fmt.Sprintf("%s/admin/identities", c.adminURL)

	// 添加查询参数
	if params != nil {
		first := true
		if params.CredentialsIdentifier != "" {
			// 必须 URL 编码，否则 + 号会被解析为空格
			reqURL += fmt.Sprintf("?credentials_identifier=%s", url.QueryEscape(params.CredentialsIdentifier))
			first = false
		}
		if params.PerPage > 0 {
			sep := "?"
			if !first {
				sep = "&"
			}
			reqURL += fmt.Sprintf("%spage_size=%d", sep, params.PerPage)
			first = false
		}
		if params.Page > 0 {
			sep := "?"
			if !first {
				sep = "&"
			}
			reqURL += fmt.Sprintf("%spage_token=%d", sep, params.Page)
		}
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, c.parseError(resp)
	}

	var identities []Identity
	if err := json.NewDecoder(resp.Body).Decode(&identities); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return identities, nil
}

// GetIdentity 获取身份
func (c *Client) GetIdentity(ctx context.Context, identityID string) (*Identity, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet,
		fmt.Sprintf("%s/admin/identities/%s", c.adminURL, identityID),
		nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, c.parseError(resp)
	}

	var identity Identity
	if err := json.NewDecoder(resp.Body).Decode(&identity); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &identity, nil
}

// UpdateIdentity 更新身份信息
func (c *Client) UpdateIdentity(ctx context.Context, identityID string, req *UpdateIdentityRequest) (*Identity, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPut,
		fmt.Sprintf("%s/admin/identities/%s", c.adminURL, identityID),
		bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// 读取错误信息方便调试
		bodyBytes, _ := io.ReadAll(resp.Body)
		log.Printf("🔧 Kratos update identity error response: %s", string(bodyBytes))
		resp.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		return nil, c.parseError(resp)
	}

	var identity Identity
	if err := json.NewDecoder(resp.Body).Decode(&identity); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &identity, nil
}

// SetIdentityPassword 为身份设置或更新密码
func (c *Client) SetIdentityPassword(ctx context.Context, identityID string, password string) error {
	if strings.TrimSpace(password) == "" {
		return fmt.Errorf("password cannot be empty")
	}

	identity, err := c.GetIdentity(ctx, identityID)
	if err != nil {
		return fmt.Errorf("failed to fetch identity: %w", err)
	}

	req := &UpdateIdentityRequest{
		SchemaID:       identity.SchemaID,
		State:          identity.State,
		Traits:         identity.Traits,
		MetadataPublic: identity.MetadataPublic,
		MetadataAdmin:  identity.MetadataAdmin,
		Credentials: &IdentityCredentials{
			Password: &PasswordCredentials{
				Config: &PasswordConfig{Password: password},
			},
		},
	}

	if _, err := c.UpdateIdentity(ctx, identityID, req); err != nil {
		return fmt.Errorf("failed to update identity password: %w", err)
	}

	return nil
}

// DeleteIdentity 删除身份
func (c *Client) DeleteIdentity(ctx context.Context, identityID string) error {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodDelete,
		fmt.Sprintf("%s/admin/identities/%s", c.adminURL, identityID),
		nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		return c.parseError(resp)
	}

	return nil
}

// searchIdentitiesByPhone 通过 traits.phone 搜索身份（备用查询）
// 用于查找可能没有正确创建 credentials 的不完整身份（如微信登录创建的用户）
// 使用多种方法确保能找到用户
func (c *Client) searchIdentitiesByPhone(ctx context.Context, phone string) ([]Identity, error) {
	// 方法1: 使用 previewable_identifier 参数（Kratos v1.1+ 支持）
	// 这会搜索 identity schema 中标记为 "identifier" 的字段
	queryURL := fmt.Sprintf("%s/admin/identities?previewable_identifier=%s&page_size=10",
		c.adminURL, url.QueryEscape(phone))

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, queryURL, nil)
	if err != nil {
		log.Printf("⚠️ Failed to create previewable_identifier request: %v", err)
	} else {
		resp, err := c.httpClient.Do(httpReq)
		if err != nil {
			log.Printf("⚠️ previewable_identifier request failed: %v", err)
		} else {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				var identities []Identity
				if err := json.NewDecoder(resp.Body).Decode(&identities); err != nil {
					log.Printf("⚠️ Failed to decode previewable_identifier response: %v", err)
				} else if len(identities) > 0 {
					log.Printf("✅ searchIdentitiesByPhone (previewable_identifier) found %d identities with phone %s", len(identities), phone)
					return identities, nil
				}
			} else {
				log.Printf("⚠️ previewable_identifier query returned status %d", resp.StatusCode)
			}
		}
	}

	// 方法2: 尝试不同的手机号格式进行 credentials_identifier 查询
	phoneVariants := []string{}
	// 如果是 +86 开头，也尝试不带 +86 的格式
	if strings.HasPrefix(phone, "+86") {
		phoneVariants = append(phoneVariants, strings.TrimPrefix(phone, "+86"))
	}
	// 如果不是 + 开头，也尝试带 +86 的格式
	if !strings.HasPrefix(phone, "+") {
		phoneVariants = append(phoneVariants, "+86"+phone)
	}

	for _, variant := range phoneVariants {
		log.Printf("🔍 Trying phone variant: %s", variant)
		identities, err := c.ListIdentities(ctx, &ListIdentitiesParams{
			CredentialsIdentifier: variant,
			PerPage:               1,
		})
		if err != nil {
			log.Printf("⚠️ Variant query error: %v", err)
			continue
		}
		if len(identities) > 0 {
			log.Printf("✅ Found identity with phone variant %s: %s", variant, identities[0].ID)
			return identities, nil
		}
	}

	// 方法3: 使用分页遍历查询（最后手段，适用于所有 Kratos 版本）
	// 每次获取 250 个用户，最多查询 10000 个用户
	log.Printf("🔍 Falling back to paginated search for phone %s", phone)
	pageSize := 250
	maxPages := 40 // 250 * 40 = 10000 用户

	for page := 0; page < maxPages; page++ {
		identities, err := c.ListIdentities(ctx, &ListIdentitiesParams{
			PerPage: pageSize,
			Page:    page,
		})
		if err != nil {
			log.Printf("⚠️ Paginated query error at page %d: %v", page, err)
			break
		}
		if len(identities) == 0 {
			break // 没有更多用户了
		}

		for _, identity := range identities {
			if phoneValue, ok := identity.Traits["phone"].(string); ok && phoneValue == phone {
				log.Printf("✅ Found identity by paginated search: %s (page %d)", identity.ID, page)
				return []Identity{identity}, nil
			}
		}

		if len(identities) < pageSize {
			break // 最后一页
		}
	}

	log.Printf("🔍 searchIdentitiesByPhone found 0 identities with phone %s (tried all methods)", phone)
	return nil, nil
}

// CreateSession 创建会话
// Kratos v1.3: POST /admin/identities/{id}/sessions
// 返回的 session 包含 session_token，可以用于设置 cookie
func (c *Client) CreateSession(ctx context.Context, identityID string) (*Session, error) {
	// Kratos v1.3 创建会话需要指定过期时间
	req := &CreateSessionRequest{
		ExpiresAt:  time.Now().Add(24 * time.Hour), // 24小时有效期
		TokenizeAs: "ory_session_aaaaaaaa",         // 使用标准 token 格式
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Kratos v1.3: POST /admin/identities/{id}/sessions
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		fmt.Sprintf("%s/admin/identities/%s/sessions", c.adminURL, identityID),
		bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	// Kratos v1.3 返回 201 Created 或 200 OK
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, c.parseError(resp)
	}

	var session Session
	if err := json.NewDecoder(resp.Body).Decode(&session); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &session, nil
}

// GetSessionFromToken 从 session token (cookie value) 获取 session 信息
// 用于从 cookie 值中提取 session ID
// headers: 原始请求头，用于传递 User-Agent
// clientIP: 客户端 IP，用于传递 X-Forwarded-For
func (c *Client) GetSessionFromToken(ctx context.Context, sessionToken string, headers http.Header, clientIP string) (*Session, error) {
	// 使用 Kratos Public API 的 /sessions/whoami 端点
	// 这个端点接受 cookie 值并返回完整的 session 信息
	// 使用显式配置的 publicURL，不再尝试从 adminURL 推导
	publicURL := c.publicURL
	if publicURL == "" {
		// Fallback (虽然不应该发生，如果 NewClient 被正确调用)
		publicURL = strings.Replace(c.adminURL, "/admin", "", 1)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet,
		fmt.Sprintf("%s/sessions/whoami", publicURL),
		nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// 设置 cookie header
	httpReq.Header.Set("Cookie", fmt.Sprintf("ory_kratos_session=%s", sessionToken))

	// 转发关键 header 以通过 Kratos 的安全检查 (Session Hijacking Protection)
	if headers != nil {
		if ua := headers.Get("User-Agent"); ua != "" {
			httpReq.Header.Set("User-Agent", ua)
		}

		// 关键修复: 正确处理 X-Forwarded-For
		// Kratos 需要看到与创建 Session 时一致的 IP 地址
		// 1. 如果原始请求有 XFF (通常是 Nginx/LB 设置的真实客户端 IP)，必须保留并透传
		// 2. 如果没有 XFF，才使用 connection 的 RemoteAddr (clientIP)

		originalXFF := headers.Get("X-Forwarded-For")
		var finalXFF string

		if originalXFF != "" {
			// 如果已有 XFF，追加当前 hop 的 IP (clientIP)
			// 但 Kratos 通常只检查最左边的 IP (真实客户端 IP)
			if clientIP != "" {
				finalXFF = fmt.Sprintf("%s, %s", originalXFF, clientIP)
			} else {
				finalXFF = originalXFF
			}
			log.Printf("🔍 [Kratos] Forwarding original XFF: %s (ClientIP: %s)", originalXFF, clientIP)
		} else if clientIP != "" {
			// 没有 XFF，直接使用连接 IP
			finalXFF = clientIP
			log.Printf("🔍 [Kratos] Setting XFF from RemoteAddr: %s", clientIP)
		}

		if finalXFF != "" {
			httpReq.Header.Set("X-Forwarded-For", finalXFF)
		}
	} else if clientIP != "" {
		httpReq.Header.Set("X-Forwarded-For", clientIP)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// 如果是 401，说明 session 无效或已过期
		if resp.StatusCode == http.StatusUnauthorized {
			return nil, fmt.Errorf("session invalid or expired")
		}
		return nil, c.parseError(resp)
	}

	var session Session
	if err := json.NewDecoder(resp.Body).Decode(&session); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	log.Printf("✅ Got session from token: ID=%s", session.ID)
	return &session, nil
}

// RevokeSession 撤销会话
// DELETE /admin/sessions/{id}
// sessionTokenOrID: 可以是 session ID (UUID) 或 session token (cookie value)
// headers: 原始请求头，用于传递 User-Agent 等信息
// clientIP: 客户端 IP
func (c *Client) RevokeSession(ctx context.Context, sessionTokenOrID string, headers http.Header, clientIP string) error {
	sessionID := sessionTokenOrID

	// 检查是否是 UUID 格式（session ID）
	isUUID := len(sessionTokenOrID) == 36 && strings.Count(sessionTokenOrID, "-") == 4

	log.Printf("🔍 [Kratos] RevokeSession called. Input length: %d, IsUUID: %v", len(sessionTokenOrID), isUUID)

	// 如果不是 UUID，说明是 cookie 值，需要先获取 session ID
	if !isUUID {
		log.Printf("🔍 [Kratos] Session token is not UUID format, extracting session ID from cookie value")
		// 传递 headers 和 clientIP 给 GetSessionFromToken
		session, err := c.GetSessionFromToken(ctx, sessionTokenOrID, headers, clientIP)
		if err != nil {
			// 如果获取失败，可能是 session 已经失效，不算错误
			if strings.Contains(err.Error(), "invalid or expired") {
				log.Printf("ℹ️ Session already invalid or expired")
				return nil
			}
			return fmt.Errorf("failed to get session from token: %w", err)
		}
		if session == nil {
			return fmt.Errorf("GetSessionFromToken returned nil session without error")
		}
		sessionID = session.ID
		log.Printf("✅ [Kratos] Extracted session ID: %s", sessionID)
	}

	// Kratos Admin API: DELETE /admin/sessions/{id}
	// 确认 URL 格式正确
	deleteURL := fmt.Sprintf("%s/admin/sessions/%s", c.adminURL, sessionID)
	log.Printf("🔥 [Kratos] Executing DELETE %s", deleteURL)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodDelete, deleteURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// 注意：Admin API 不需要 Cookie 或 Headers，因为它是基于 IP 白名单或无认证的
	// 不要转发 public headers，以免混淆 Kratos

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	log.Printf("🔥 [Kratos] DELETE API Response Status: %d", resp.StatusCode)

	// DELETE 成功返回 204 No Content 或 200 OK
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		// 如果返回 404，说明 session 已经不存在了，也算成功
		if resp.StatusCode == http.StatusNotFound {
			log.Printf("ℹ️ Session not found (already revoked or expired): %s", sessionID)
			return nil
		}
		// 读取并打印详细错误信息
		bodyBytes, _ := io.ReadAll(resp.Body)
		log.Printf("❌ [Kratos] DELETE API Error Body: %s", string(bodyBytes))
		// 恢复 body 以便 parseError 使用
		resp.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		return c.parseError(resp)
	}

	log.Printf("✅ Kratos session revoked: %s", sessionID)
	return nil
}

// parseError 解析错误响应
func (c *Client) parseError(resp *http.Response) error {
	body, _ := io.ReadAll(resp.Body)

	var errorResp ErrorResponse
	if err := json.Unmarshal(body, &errorResp); err != nil {
		return fmt.Errorf("kratos API error (status %d): %s", resp.StatusCode, string(body))
	}

	if errorResp.Error != nil {
		return fmt.Errorf("kratos API error: %s (reason: %s)",
			errorResp.Error.Message, errorResp.Error.Reason)
	}

	return fmt.Errorf("kratos API error (status %d)", resp.StatusCode)
}
