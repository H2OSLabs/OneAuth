package providers

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"one-auth/internal/oidc/crypto"
)

const exampleKratos = `
selfservice:
  methods:
    oidc:
      enabled: true
      config:
        providers:
          - id: google
            provider: google
            client_id: google-cid
            client_secret: google-secret
          - id: github
            provider: github
            client_id: OVERRIDDEN-BY-ENV
            client_secret: OVERRIDDEN-BY-ENV
          - id: wechat
            provider: generic
            client_id: wechat-cid
            client_secret: wechat-secret
`

func TestExtractFromYAML_PicksUpRealValues_SkipsPlaceholder(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "kratos.yml")
	if err := os.WriteFile(p, []byte(exampleKratos), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	got, err := ExtractFromYAML(p)
	if err != nil {
		t.Fatalf("ExtractFromYAML: %v", err)
	}
	if got["google"].ClientID != "google-cid" || got["google"].ClientSecret != "google-secret" {
		t.Fatalf("google not extracted: %+v", got["google"])
	}
	if _, ok := got["github"]; ok {
		t.Fatal("github with OVERRIDDEN-BY-ENV must be skipped")
	}
	if got["wechat"].ClientID != "wechat-cid" {
		t.Fatalf("wechat not extracted: %+v", got["wechat"])
	}
}

func TestSeedSource_PriorityYAMLOverrideEnv(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "kratos.yml")
	_ = os.WriteFile(p, []byte(exampleKratos), 0o644)

	t.Setenv("ONEAUTH_SEED_GOOGLE_CLIENT_ID", "google-from-env")
	t.Setenv("ONEAUTH_SEED_GOOGLE_CLIENT_SECRET", "secret-from-env")

	src := DiscoverSeedSources(p)
	g, ok := src["google"]
	if !ok || g.ClientID != "google-cid" || g.Source != "yaml" {
		t.Fatalf("expected google from yaml, got %+v", g)
	}
}

func TestSeedSource_EnvFillsGapsLeftByYAML(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "kratos.yml")
	_ = os.WriteFile(p, []byte(exampleKratos), 0o644)

	t.Setenv("ONEAUTH_SEED_GITHUB_CLIENT_ID", "gh-cid")
	t.Setenv("ONEAUTH_SEED_GITHUB_CLIENT_SECRET", "gh-secret")

	src := DiscoverSeedSources(p)
	g := src["github"]
	if g.ClientID != "gh-cid" || g.Source != "env_override" {
		t.Fatalf("expected github from env_override, got %+v", g)
	}
}

func TestSeedSource_WeChatLegacyEnv(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "missing.yml") // file does not exist

	t.Setenv("WECHAT_APP_ID", "wx-legacy-id")
	t.Setenv("WECHAT_APP_SECRET", "wx-legacy-secret")

	src := DiscoverSeedSources(p)
	w := src["wechat"]
	if w.ClientID != "wx-legacy-id" || w.Source != "wechat_legacy_env" {
		t.Fatalf("expected wechat from wechat_legacy_env, got %+v", w)
	}
}

func TestSeedIfEmpty_PopulatesConfigJSON(t *testing.T) {
	db := testDB(t)
	defer db.Close()
	r := NewRepo(db)
	k := newTestKEK(t)

	dir := t.TempDir()
	yamlPath := filepath.Join(dir, "kratos.yml")
	if err := os.WriteFile(yamlPath, []byte(exampleKratos), 0o644); err != nil {
		t.Fatalf("write yaml: %v", err)
	}

	if err := SeedIfEmpty(context.Background(), r, k, yamlPath); err != nil {
		t.Fatalf("SeedIfEmpty: %v", err)
	}

	all, _ := r.List(context.Background())
	if len(all) != 2 {
		t.Fatalf("expected 2 providers seeded (google + wechat — github is OVERRIDDEN-BY-ENV), got %d", len(all))
	}
	for _, p := range all {
		if p.Type != p.ID {
			t.Errorf("expected type==id for seeded row %q, got type=%q", p.ID, p.Type)
		}
		var cfg map[string]any
		_ = json.Unmarshal(p.ConfigJSON, &cfg)
		sec, ok := cfg["client_secret"].(string)
		if !ok || !strings.HasPrefix(sec, "ENC:") {
			t.Errorf("provider %q: expected ENC:-prefixed client_secret in config_json, got %v", p.ID, cfg["client_secret"])
		}
	}
}

func newTestKEK(t *testing.T) *crypto.KEK {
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
