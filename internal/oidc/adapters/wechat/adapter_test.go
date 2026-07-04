package wechat

import (
	"strings"
	"testing"

	"one-auth/internal/oidc/registry"
)

func TestAdapter_RegisteredAsCustom(t *testing.T) {
	tm, ok := registry.Get("wechat")
	if !ok {
		t.Fatal("wechat not registered")
	}
	if tm.Group != registry.GroupCustom {
		t.Fatalf("expected wechat in custom group, got %q", tm.Group)
	}
	if tm.Adapter == nil {
		t.Fatal("expected non-nil adapter")
	}
}

func TestAdapter_RenderKratosConfig_UsesHydraIssuer(t *testing.T) {
	tm, _ := registry.Get("wechat")
	frag, err := tm.Adapter.RenderKratosConfig(registry.Provider{
		ID: "wechat", Type: "wechat", ClientID: "wx-app-id",
		ConfigJSON: map[string]any{"client_secret": "wx-secret", "redirect_url": "http://example/cb"},
	})
	if err != nil {
		t.Fatalf("RenderKratosConfig: %v", err)
	}
	if !strings.Contains(frag, "provider: generic") {
		t.Fatalf("expected provider: generic, got: %s", frag)
	}
	if !strings.Contains(frag, "issuer_url: http://hydra:4444") {
		t.Fatalf("expected hydra issuer URL, got: %s", frag)
	}
	if !strings.Contains(frag, "client_id: wx-app-id") {
		t.Fatalf("expected client_id, got: %s", frag)
	}
}

func TestAdapter_FieldSpecs(t *testing.T) {
	tm, _ := registry.Get("wechat")
	if len(tm.Fields) < 2 {
		t.Fatalf("expected wechat to declare ≥2 fields, got %d", len(tm.Fields))
	}
	hasSecret := false
	for _, f := range tm.Fields {
		if f.Name == "client_secret" && f.Sensitive {
			hasSecret = true
		}
	}
	if !hasSecret {
		t.Fatal("expected wechat to declare a Sensitive client_secret field")
	}
}
