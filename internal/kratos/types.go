package kratos

import (
	"time"
)

// Identity Kratos 身份
type Identity struct {
	ID                  string                 `json:"id"`
	SchemaID            string                 `json:"schema_id"`
	SchemaURL           string                 `json:"schema_url"`
	State               string                 `json:"state"`
	StateChangedAt      time.Time              `json:"state_changed_at"`
	Traits              map[string]interface{} `json:"traits"`
	VerifiableAddresses []VerifiableAddress    `json:"verifiable_addresses,omitempty"`
	RecoveryAddresses   []RecoveryAddress      `json:"recovery_addresses,omitempty"`
	MetadataPublic      map[string]interface{} `json:"metadata_public,omitempty"`
	MetadataAdmin       map[string]interface{} `json:"metadata_admin,omitempty"`
	CreatedAt           time.Time              `json:"created_at"`
	UpdatedAt           time.Time              `json:"updated_at"`
}

// VerifiableAddress 可验证地址
type VerifiableAddress struct {
	ID        string    `json:"id"`
	Value     string    `json:"value"`
	Verified  bool      `json:"verified"`
	Via       string    `json:"via"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RecoveryAddress 恢复地址
type RecoveryAddress struct {
	ID        string    `json:"id"`
	Value     string    `json:"value"`
	Via       string    `json:"via"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Session Kratos 会话
// Kratos v1.3: 创建会话时返回 session_token 字段
type Session struct {
	ID                    string                 `json:"id"`
	Active                bool                   `json:"active"`
	ExpiresAt             time.Time              `json:"expires_at"`
	AuthenticatedAt       time.Time              `json:"authenticated_at"`
	IssuedAt              time.Time              `json:"issued_at"`
	Identity              *Identity              `json:"identity"`
	AuthenticationMethods []AuthenticationMethod `json:"authentication_methods,omitempty"`
	AMR                   []string               `json:"amr,omitempty"` // Authentication Methods References
	AAL                   string                 `json:"aal,omitempty"` // Authentication Assurance Level (aal1, aal2)
	Devices               []Device               `json:"devices,omitempty"`
	SessionToken          string                 `json:"session_token,omitempty"` // v1.3: 创建会话时返回
	Tokenized             string                 `json:"tokenized,omitempty"`     // Token 化后的会话标识
}

// AuthenticationMethod 认证方法
type AuthenticationMethod struct {
	Method      string                 `json:"method"`
	AAL         string                 `json:"aal"`
	CompletedAt time.Time              `json:"completed_at"`
	Provider    string                 `json:"provider,omitempty"`
	Context     map[string]interface{} `json:"context,omitempty"`
}

// Device 设备信息
type Device struct {
	ID        string    `json:"id"`
	IPAddress string    `json:"ip_address,omitempty"`
	UserAgent string    `json:"user_agent,omitempty"`
	Location  string    `json:"location,omitempty"`
	SeenAt    time.Time `json:"seen_at,omitempty"`
}

// CreateIdentityRequest 创建身份请求
type CreateIdentityRequest struct {
	SchemaID            string                 `json:"schema_id"`
	Traits              map[string]interface{} `json:"traits"`
	State               string                 `json:"state,omitempty"`
	VerifiableAddresses []VerifiableAddress    `json:"verifiable_addresses,omitempty"`
	RecoveryAddresses   []RecoveryAddress      `json:"recovery_addresses,omitempty"`
	MetadataPublic      map[string]interface{} `json:"metadata_public,omitempty"`
	Credentials         *IdentityCredentials   `json:"credentials,omitempty"`
}

// UpdateIdentityRequest 更新身份请求
type UpdateIdentityRequest struct {
	SchemaID       string                 `json:"schema_id"`
	State          string                 `json:"state,omitempty"`
	Traits         map[string]interface{} `json:"traits"`
	MetadataPublic map[string]interface{} `json:"metadata_public,omitempty"`
	MetadataAdmin  map[string]interface{} `json:"metadata_admin,omitempty"`
	Credentials    *IdentityCredentials   `json:"credentials,omitempty"`
}

// IdentityCredentials 身份凭证
type IdentityCredentials struct {
	Password *PasswordCredentials `json:"password,omitempty"`
}

// PasswordCredentials 密码凭证
type PasswordCredentials struct {
	Config *PasswordConfig `json:"config"`
}

// PasswordConfig 密码配置
type PasswordConfig struct {
	HashedPassword string `json:"hashed_password,omitempty"`
	Password       string `json:"password,omitempty"`
}

// CreateSessionRequest 创建会话请求
// Kratos v1.3: POST /admin/identities/{id}/sessions/token
// identity_id 在 URL 路径中，请求体必须包含 expires_at
type CreateSessionRequest struct {
	ExpiresAt  time.Time `json:"expires_at"`            // 必填：会话过期时间
	TokenizeAs string    `json:"tokenize_as,omitempty"` // 可选：token 格式，默认 "ory_session_aaaaaaaa"
}

// ListIdentitiesParams 列出身份参数
type ListIdentitiesParams struct {
	Page                  int    `json:"page,omitempty"`
	PerPage               int    `json:"per_page,omitempty"`
	CredentialsIdentifier string `json:"credentials_identifier,omitempty"` // 用于搜索
}

// ErrorResponse Kratos 错误响应
type ErrorResponse struct {
	Error *ErrorDetail `json:"error"`
}

// ErrorDetail 错误详情
type ErrorDetail struct {
	Code    int    `json:"code"`
	Status  string `json:"status"`
	Reason  string `json:"reason"`
	Message string `json:"message"`
}
