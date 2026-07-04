package renderer

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"one-auth/internal/oidc/crypto"
	"one-auth/internal/oidc/providers"
	"one-auth/internal/oidc/registry"
)

const placeholderLine = "# ONEAUTH:OIDC_PROVIDERS"

func writeTemplate(t *testing.T, dir string) string {
	t.Helper()
	tmpl := "selfservice:\n  methods:\n    oidc:\n      enabled: true\n      config:\n        providers:\n        " + placeholderLine + "\n"
	p := filepath.Join(dir, "kratos.yml.tmpl")
	if err := os.WriteFile(p, []byte(tmpl), 0o644); err != nil {
		t.Fatalf("write template: %v", err)
	}
	return p
}

// stubRepo implements ProviderLister against an in-memory slice.
type stubRepo struct{ list []providers.Provider }

func (s *stubRepo) List(ctx context.Context) ([]providers.Provider, error) {
	return s.list, nil
}

func newKEK(t *testing.T) *crypto.KEK {
	t.Helper()
	rawKey := make([]byte, 32)
	for i := range rawKey {
		rawKey[i] = byte(i)
	}
	k, err := crypto.NewKEK(base64.StdEncoding.EncodeToString(rawKey))
	if err != nil {
		t.Fatalf("NewKEK: %v", err)
	}
	return k
}

// stubAdapter implements registry.CustomAdapter for testing the custom dispatch path.
type stubAdapter struct{ typeStr, fragment string }

func (s *stubAdapter) Type() string { return s.typeStr }
func (s *stubAdapter) RenderKratosConfig(p registry.Provider) (string, error) {
	return s.fragment, nil
}
func (s *stubAdapter) SyncHydraClient(ctx context.Context, h registry.HydraAdminClient, p registry.Provider) error {
	return nil
}
func (s *stubAdapter) RegisterRoutes(mux *http.ServeMux, deps registry.Deps) {}

func TestRender_SubstitutesPlaceholderWithEnabledProviders(t *testing.T) {
	dir := t.TempDir()
	tmpl := writeTemplate(t, dir)
	out := filepath.Join(dir, "kratos.yml")

	k := newKEK(t)
	encSecret, _ := k.EncryptString("real-secret")
	cfg, _ := json.Marshal(map[string]any{
		"client_secret": encSecret,
		"scopes":        "email profile",
	})

	r := NewKratosRenderer(KratosRendererConfig{
		TemplatePath: tmpl,
		OutputPath:   out,
		Repo: &stubRepo{list: []providers.Provider{
			{ID: "google", Type: "google", ClientID: "google-cid", ConfigJSON: cfg, Enabled: true},
			{ID: "github", Type: "github", ClientID: "github-cid", ConfigJSON: cfg, Enabled: false},
		}},
		KEK: k,
	})
	if err := r.Render(context.Background()); err != nil {
		t.Fatalf("Render: %v", err)
	}
	body, _ := os.ReadFile(out)
	s := string(body)

	if strings.Contains(s, placeholderLine) {
		t.Fatal("placeholder line should have been replaced")
	}
	if !strings.Contains(s, "id: google") {
		t.Fatal("expected google provider in output")
	}
	if strings.Contains(s, "id: github") {
		t.Fatal("disabled github provider must be omitted")
	}
}

func TestRender_EmptyDBLeavesEmptyProvidersList(t *testing.T) {
	dir := t.TempDir()
	tmpl := writeTemplate(t, dir)
	out := filepath.Join(dir, "kratos.yml")

	r := NewKratosRenderer(KratosRendererConfig{
		TemplatePath: tmpl,
		OutputPath:   out,
		Repo:         &stubRepo{list: nil},
		KEK:          newKEK(t),
	})
	if err := r.Render(context.Background()); err != nil {
		t.Fatalf("Render: %v", err)
	}
	body, _ := os.ReadFile(out)
	if strings.Contains(string(body), placeholderLine) {
		t.Fatal("placeholder must be replaced even when no providers exist")
	}
	if strings.Contains(string(body), "id: ") {
		t.Fatal("expected no provider entries when DB is empty")
	}
	// Must emit empty-array literal so `providers:` has a valid array value
	// (parsing as null would cause Kratos to reject the config).
	if !strings.Contains(string(body), "[]") {
		t.Fatalf("expected empty-array literal '[]' in output, got:\n%s", body)
	}
}

func TestRender_DecryptionFailureSkipsProviderButContinues(t *testing.T) {
	dir := t.TempDir()
	tmpl := writeTemplate(t, dir)
	out := filepath.Join(dir, "kratos.yml")

	k := newKEK(t)
	encSecret, _ := k.EncryptString("good")
	goodCfg, _ := json.Marshal(map[string]any{
		"client_secret": encSecret,
	})
	badCfg, _ := json.Marshal(map[string]any{
		"client_secret": "ENC:invalidbase64==",
	})

	r := NewKratosRenderer(KratosRendererConfig{
		TemplatePath: tmpl,
		OutputPath:   out,
		Repo: &stubRepo{list: []providers.Provider{
			{ID: "google", Type: "google", ClientID: "g", ConfigJSON: goodCfg, Enabled: true},
			{ID: "github", Type: "github", ClientID: "h", ConfigJSON: badCfg, Enabled: true},
		}},
		KEK: k,
	})
	if err := r.Render(context.Background()); err != nil {
		t.Fatalf("Render must not fail when one provider has decryption error: %v", err)
	}
	body, _ := os.ReadFile(out)
	s := string(body)
	if !strings.Contains(s, "id: google") || strings.Contains(s, "id: github") {
		t.Fatalf("expected only google in output, got: %s", s)
	}
}

func TestRender_NativeViaRegistry(t *testing.T) {
	dir := t.TempDir()
	tmpl := writeTemplate(t, dir)
	out := filepath.Join(dir, "kratos.yml")

	k := newKEK(t)
	encSecret, _ := k.EncryptString("real-secret")
	cfg, _ := json.Marshal(map[string]any{
		"client_secret": encSecret,
		"scopes":        "email profile",
	})

	r := NewKratosRenderer(KratosRendererConfig{
		TemplatePath: tmpl,
		OutputPath:   out,
		Repo: &stubRepo{list: []providers.Provider{
			{ID: "google", Type: "google", ClientID: "google-cid", ConfigJSON: cfg, Enabled: true},
		}},
		KEK: k,
	})
	if err := r.Render(context.Background()); err != nil {
		t.Fatalf("Render: %v", err)
	}
	body, _ := os.ReadFile(out)
	s := string(body)
	if !strings.Contains(s, "id: google") || !strings.Contains(s, "provider: google") {
		t.Fatalf("expected google entry in output, got:\n%s", s)
	}
	if !strings.Contains(s, "client_secret: real-secret") {
		t.Fatalf("expected decrypted client_secret in output, got:\n%s", s)
	}
}

func TestRender_CustomViaAdapter(t *testing.T) {
	dir := t.TempDir()
	tmpl := writeTemplate(t, dir)
	out := filepath.Join(dir, "kratos.yml")

	// Register a one-shot stub custom adapter for this test.
	registry.Register(registry.TypeMeta{
		Type: "_test_custom", Group: registry.GroupCustom, KratosVersion: "test",
		Fields:  []registry.FieldSpec{{Name: "client_id", Type: "string", Required: true}},
		Adapter: &stubAdapter{typeStr: "_test_custom", fragment: "- id: stub\n  provider: stub\n"},
	})

	cfg, _ := json.Marshal(map[string]any{})
	k := newKEK(t)
	r := NewKratosRenderer(KratosRendererConfig{
		TemplatePath: tmpl,
		OutputPath:   out,
		Repo: &stubRepo{list: []providers.Provider{
			{ID: "stub-1", Type: "_test_custom", ClientID: "x", ConfigJSON: cfg, Enabled: true},
		}},
		KEK: k,
	})
	if err := r.Render(context.Background()); err != nil {
		t.Fatalf("Render: %v", err)
	}
	body, _ := os.ReadFile(out)
	if !strings.Contains(string(body), "id: stub") {
		t.Fatalf("expected adapter-supplied fragment, got:\n%s", body)
	}
}
