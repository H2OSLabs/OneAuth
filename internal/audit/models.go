package audit

import "time"

// Entry represents a single audit log entry to be written.
type Entry struct {
	ActorID    string                 `json:"actor_id"`
	ActorEmail string                 `json:"actor_email"`
	Action     string                 `json:"action"`
	Resource   string                 `json:"resource"`
	ResourceID string                 `json:"resource_id"`
	Detail     map[string]interface{} `json:"detail,omitempty"`
	IPAddress  string                 `json:"ip_address"`
	UserAgent  string                 `json:"user_agent"`
}

// Log represents an audit log record read from the database.
type Log struct {
	ID        int64                  `json:"id"`
	Timestamp time.Time              `json:"timestamp"`
	ActorID   string                 `json:"actor_id"`
	ActorEmail string                `json:"actor_email"`
	Action    string                 `json:"action"`
	Resource  string                 `json:"resource"`
	ResourceID string               `json:"resource_id"`
	Detail    map[string]interface{} `json:"detail,omitempty"`
	IPAddress string                 `json:"ip_address"`
	UserAgent string                 `json:"user_agent"`
}

// Filter defines query parameters for listing audit logs.
type Filter struct {
	Page       int    `json:"page"`
	PerPage    int    `json:"per_page"`
	StartDate  string `json:"start_date,omitempty"`
	EndDate    string `json:"end_date,omitempty"`
	ActorID    string `json:"actor_id,omitempty"`
	Action     string `json:"action,omitempty"`
	Resource   string `json:"resource,omitempty"`
	ResourceID string `json:"resource_id,omitempty"`
}

// Known actions
const (
	ActionUserUpdate  = "user.update"
	ActionUserDelete  = "user.delete"
	ActionUserBlock   = "user.block"
	ActionUserUnblock = "user.unblock"

	ActionClientCreate = "client.create"
	ActionClientUpdate = "client.update"
	ActionClientDelete = "client.delete"

	ActionScopeCreate = "scope.create"
	ActionScopeUpdate = "scope.update"
	ActionScopeDelete = "scope.delete"

	ActionProviderUpdate    = "provider.update"
	ActionProviderToggle    = "provider.toggle"
	ActionProviderSecretSet = "provider.secret_set"
	ActionProviderCreate    = "provider.create"
	ActionProviderDelete    = "provider.delete"

	ActionAdminLogin = "admin.login"
)
