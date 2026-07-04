// Package wechat is the OneAuth-side OIDC adapter for WeChat (微信网页登录).
//
// WeChat is not a standard OIDC provider — Kratos cannot talk to WeChat directly.
// This adapter:
//   - Registers itself as a Custom-group entry in the OIDC registry
//   - Renders the Kratos provider entry as `provider: generic, issuer_url: <hydra>`
//     so Kratos talks to Hydra (which speaks standard OIDC)
//   - Implements the WeChat OAuth dance in handlers.go, then accepts the Hydra
//     login on behalf of the user, completing the standard-looking OIDC flow
//   - Idempotently provisions the matching Hydra OAuth2 client
package wechat

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"one-auth/internal/oidc/registry"
)

// Adapter implements registry.CustomAdapter for WeChat.
type Adapter struct {
	hydraIssuerURL string
}

func init() {
	registry.Register(registry.TypeMeta{
		Type:          "wechat",
		DisplayName:   "微信 (WeChat)",
		DisplayNameEN: "WeChat",
		Group:         registry.GroupCustom,
		KratosVersion: "n/a (custom adapter)",
		LastSyncedAt:  "2026-05-09",
		DefaultMapper: "kratos/mappers/oidc.wechat.jsonnet",
		Adapter:       &Adapter{},
		Fields: []registry.FieldSpec{
			{Name: "client_id", Label: "App ID", LabelEN: "App ID", Type: "string", Required: true,
				Help: "微信开放平台网站应用 AppID", HelpEN: "WeChat Open Platform Website App AppID"},
			{Name: "client_secret", Label: "App Secret", LabelEN: "App Secret", Type: "secret", Required: true, Sensitive: true},
			{Name: "redirect_url", Label: "回调 URL", LabelEN: "Redirect URL", Type: "url", Required: true,
				Default: "http://localhost:8080/wechat/callback",
				Help: "需与微信开放平台后台配置一致",
				HelpEN: "Must match the URL configured in WeChat Open Platform"},
		},
	})
}

func (*Adapter) Type() string { return "wechat" }

func (a *Adapter) RenderKratosConfig(p registry.Provider) (string, error) {
	issuer := a.hydraIssuerURL
	if issuer == "" {
		issuer = "http://hydra:4444" // safe fallback for tests/local
	}
	// Use Sprintf instead of yaml.Marshal so the formatting stays consistent
	// with the renderer's combineFragments output (single dash list item, 2-space indent).
	return fmt.Sprintf(`- id: %s
  provider: generic
  issuer_url: %s
  client_id: %s
  client_secret: %s
  mapper_url: file://./kratos/mappers/oidc.wechat.jsonnet
  scope:
    - openid
    - profile
`, p.ID, issuer, p.ClientID, getStr(p.ConfigJSON, "client_secret")), nil
}

func (*Adapter) SyncHydraClient(ctx context.Context, h registry.HydraAdminClient, p registry.Provider) error {
	// Idempotent upsert. Body matches scripts/create-hydra-wechat-client.sh.
	body := []byte(fmt.Sprintf(`{
  "client_id": %q,
  "client_secret": %q,
  "grant_types": ["authorization_code", "refresh_token"],
  "response_types": ["code"],
  "redirect_uris": [%q],
  "scope": "openid profile",
  "token_endpoint_auth_method": "client_secret_post"
}`, p.ClientID, getStr(p.ConfigJSON, "client_secret"), getStr(p.ConfigJSON, "redirect_url")))
	if err := h.UpsertOAuthClient(ctx, body); err != nil {
		return fmt.Errorf("upsert hydra client for wechat: %w", err)
	}
	return nil
}

// RegisterRoutes wires WeChat's OAuth handlers onto the shared mux.
// deps is package-level (handlers.go); set once at registration time.
func (a *Adapter) RegisterRoutes(mux *http.ServeMux, d registry.Deps) {
	a.hydraIssuerURL = d.HydraIssuerURL
	if a.hydraIssuerURL == "" {
		a.hydraIssuerURL = "http://hydra:4444" // fallback for tests/local
	}
	deps = handlerDeps{
		hydraAdminURL:       d.HydraAdminURL,
		httpClient:          &http.Client{Timeout: 10 * time.Second},
		executeAdminRequest: d.ExecuteAdminRequest,
		getProvider:         d.GetProvider,
	}
	mux.HandleFunc("/wechat/auth", handleWeChatAuth)
	mux.HandleFunc("/wechat/callback", handleWeChatCallback)
}

func getStr(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}
