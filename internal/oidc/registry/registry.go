// Package registry holds the compile-time set of supported OIDC provider types.
//
// Two groups exist:
//   - Native: thin metadata + FieldSpec; Kratos handles the OAuth flow directly
//     using the provider type string (e.g. "google", "github", "microsoft").
//   - Custom: the OneAuth side implements the OAuth flow itself via a CustomAdapter
//     (currently only "wechat" — see internal/oidc/adapters/wechat).
//
// Adding a new native provider: create internal/oidc/registry/native_<type>.go
// with an init() calling Register(TypeMeta{...}). Adding a new custom provider:
// create internal/oidc/adapters/<type>/ implementing CustomAdapter and registering
// itself the same way.
package registry

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"sync"
)

// Group enum.
const (
	GroupNative = "native"
	GroupCustom = "custom"
)

// FieldSpec describes one configuration field shown in the admin UI form
// and stored in oidc_providers.config_json.
type FieldSpec struct {
	Name       string   `json:"name"`
	Label      string   `json:"label"`
	LabelEN    string   `json:"label_en"`
	Type       string   `json:"type"` // "string" | "secret" | "url" | "textarea" | "select"
	Required   bool     `json:"required"`
	Sensitive  bool     `json:"sensitive"` // true → KEK-encrypted, masked in API responses
	Default    any      `json:"default,omitempty"`
	Help       string   `json:"help,omitempty"`
	HelpEN     string   `json:"help_en,omitempty"`
	Options    []string `json:"options,omitempty"`
	Validation string   `json:"validation,omitempty"`
}

// CustomAdapter is implemented by the small set of providers we bridge ourselves.
type CustomAdapter interface {
	Type() string
	RenderKratosConfig(p Provider) (yamlFragment string, err error)
	SyncHydraClient(ctx context.Context, hydraAdmin HydraAdminClient, p Provider) error
	RegisterRoutes(mux *http.ServeMux, deps Deps)
}

// Provider mirrors providers.Provider but is duplicated here to avoid an import
// cycle (registry is a leaf package; providers imports registry to validate types).
type Provider struct {
	ID         string
	Type       string
	Label      string
	ClientID   string
	ConfigJSON map[string]any // already decrypted: ENC: prefixes resolved
	Enabled    bool
}

// HydraAdminClient is the slim interface CustomAdapter.SyncHydraClient calls.
type HydraAdminClient interface {
	UpsertOAuthClient(ctx context.Context, body []byte) error
}

// Deps are passed to CustomAdapter.RegisterRoutes for handler dependency injection.
type Deps struct {
	HydraAdmin     HydraAdminClient
	HydraIssuerURL string
	HydraAdminURL  string
	// ExecuteAdminRequest executes an HTTP request against the Hydra Admin API,
	// attaching any necessary authorization headers (token or client-credentials).
	ExecuteAdminRequest func(ctx context.Context, req *http.Request) (*http.Response, error)
	GetProvider         func(id string) (clientID, clientSecret, redirectURL string, ok bool)
}

// TypeMeta is one entry in the registry.
type TypeMeta struct {
	Type           string        `json:"type"`
	DisplayName    string        `json:"display_name"`
	DisplayNameEN  string        `json:"display_name_en"`
	Group          string        `json:"group"` // GroupNative | GroupCustom
	KratosVersion  string        `json:"kratos_version,omitempty"`
	LastSyncedAt   string        `json:"last_synced_at,omitempty"`
	Fields         []FieldSpec   `json:"fields"`
	DefaultMapper  string        `json:"default_mapper"`
	Adapter        CustomAdapter `json:"-"`
}

// Listing groups the registered TypeMeta into native and custom slices, each
// sorted alphabetically by Type. Suitable for direct JSON marshaling to the
// /admin/api/providers/types endpoint.
type Listing struct {
	Native []TypeMeta `json:"native"`
	Custom []TypeMeta `json:"custom"`
}

var (
	mu       sync.RWMutex
	registry = map[string]TypeMeta{}
)

// Register adds tm to the registry. Panics if Type is already registered or if
// required invariants are violated. Intended to be called only from init() functions.
func Register(tm TypeMeta) {
	if tm.Type == "" {
		panic("registry.Register: Type must be non-empty")
	}
	if tm.Group != GroupNative && tm.Group != GroupCustom {
		panic(fmt.Sprintf("registry.Register: Group must be %q or %q, got %q", GroupNative, GroupCustom, tm.Group))
	}
	if tm.Group == GroupCustom && tm.Adapter == nil {
		panic(fmt.Sprintf("registry.Register: %s is custom but Adapter is nil", tm.Type))
	}
	if len(tm.Fields) == 0 {
		panic(fmt.Sprintf("registry.Register: %s has no fields", tm.Type))
	}
	mu.Lock()
	defer mu.Unlock()
	if _, exists := registry[tm.Type]; exists {
		panic(fmt.Sprintf("registry.Register: type %q already registered", tm.Type))
	}
	registry[tm.Type] = tm
}

// Get returns the TypeMeta for the given type and whether it was found.
func Get(t string) (TypeMeta, bool) {
	mu.RLock()
	defer mu.RUnlock()
	tm, ok := registry[t]
	return tm, ok
}

// List returns all registered TypeMetas split by group, sorted by Type.
func List() Listing {
	mu.RLock()
	defer mu.RUnlock()
	var l Listing
	for _, tm := range registry {
		switch tm.Group {
		case GroupNative:
			l.Native = append(l.Native, tm)
		case GroupCustom:
			l.Custom = append(l.Custom, tm)
		}
	}
	sort.Slice(l.Native, func(i, j int) bool { return l.Native[i].Type < l.Native[j].Type })
	sort.Slice(l.Custom, func(i, j int) bool { return l.Custom[i].Type < l.Custom[j].Type })
	return l
}
