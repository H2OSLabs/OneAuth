package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"gopkg.in/yaml.v3"

	"one-auth/internal/oidc/crypto"
)

// SeedSource describes one provider's seed data and its origin (for logging).
type SeedSource struct {
	ClientID     string
	ClientSecret string
	Source       string // "yaml" | "env_override" | "wechat_legacy_env"
}

// ExtractFromYAML reads an existing kratos.yml file and pulls plaintext credentials
// for any provider whose values are not the literal "OVERRIDDEN-BY-ENV" placeholder.
// Returns a map keyed by provider id. Missing file returns an empty map (no error).
func ExtractFromYAML(path string) (map[string]SeedSource, error) {
	out := map[string]SeedSource{}
	body, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return out, nil
		}
		return nil, err
	}
	var doc struct {
		Selfservice struct {
			Methods struct {
				OIDC struct {
					Config struct {
						Providers []struct {
							ID           string `yaml:"id"`
							ClientID     string `yaml:"client_id"`
							ClientSecret string `yaml:"client_secret"`
						} `yaml:"providers"`
					} `yaml:"config"`
				} `yaml:"oidc"`
			} `yaml:"methods"`
		} `yaml:"selfservice"`
	}
	if err := yaml.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("parse kratos yaml: %w", err)
	}
	for _, p := range doc.Selfservice.Methods.OIDC.Config.Providers {
		if !IsKnownID(p.ID) {
			continue
		}
		if p.ClientID == "" || p.ClientID == "OVERRIDDEN-BY-ENV" || p.ClientSecret == "" || p.ClientSecret == "OVERRIDDEN-BY-ENV" {
			continue
		}
		out[p.ID] = SeedSource{ClientID: p.ClientID, ClientSecret: p.ClientSecret, Source: "yaml"}
	}
	return out, nil
}

// DiscoverSeedSources walks the priority chain and returns at most one SeedSource per
// known provider id: YAML → ONEAUTH_SEED_* env → wechat-only legacy env.
func DiscoverSeedSources(yamlPath string) map[string]SeedSource {
	out := map[string]SeedSource{}

	// 1. YAML
	if y, err := ExtractFromYAML(yamlPath); err == nil {
		for k, v := range y {
			out[k] = v
		}
	} else {
		log.Printf("[oidc-seed] yaml extract failed (%s): %v", yamlPath, err)
	}

	// 2. ONEAUTH_SEED_* env
	for _, id := range KnownIDs {
		if _, ok := out[id]; ok {
			continue
		}
		cid := os.Getenv("ONEAUTH_SEED_" + strings.ToUpper(id) + "_CLIENT_ID")
		csec := os.Getenv("ONEAUTH_SEED_" + strings.ToUpper(id) + "_CLIENT_SECRET")
		if cid != "" && csec != "" {
			out[id] = SeedSource{ClientID: cid, ClientSecret: csec, Source: "env_override"}
		}
	}

	// 3. WeChat-only legacy env
	if _, ok := out["wechat"]; !ok {
		cid := os.Getenv("WECHAT_APP_ID")
		csec := os.Getenv("WECHAT_APP_SECRET")
		if cid != "" && csec != "" {
			out["wechat"] = SeedSource{ClientID: cid, ClientSecret: csec, Source: "wechat_legacy_env"}
		}
	}

	return out
}

// SeedIfEmpty inserts encrypted seed rows into the provided Repo when it has zero rows.
// On any non-empty starting state, returns immediately. Safe to call on every startup.
func SeedIfEmpty(ctx context.Context, repo *Repo, kek *crypto.KEK, yamlPath string) error {
	n, err := repo.Count(ctx)
	if err != nil {
		return fmt.Errorf("count providers: %w", err)
	}
	if n > 0 {
		return nil
	}
	sources := DiscoverSeedSources(yamlPath)
	if len(sources) == 0 {
		log.Printf("[oidc-seed] no seed sources found; admin must populate providers via UI")
		return nil
	}
	var done []string
	for id, s := range sources {
		encSec, err := kek.EncryptString(s.ClientSecret)
		if err != nil {
			return fmt.Errorf("encrypt %s: %w", id, err)
		}
		cfg := map[string]any{
			"client_secret": encSec,
		}
		// Provider-specific extras: wechat needs redirect_url; rest just scopes.
		if id == "wechat" {
			cfg["redirect_url"] = "http://localhost:8080/wechat/callback"
		}
		cfgBytes, _ := json.Marshal(cfg)
		if err := repo.Upsert(ctx, Provider{
			ID:         id,
			Type:       id, // M1 seed sources are google/github/wechat: id == type
			ClientID:   s.ClientID,
			ConfigJSON: cfgBytes,
			Enabled:    true,
			UpdatedBy:  "system:bootstrap-seed",
		}); err != nil {
			return fmt.Errorf("seed %s: %w", id, err)
		}
		log.Printf("[oidc-seed] seeded provider %q from %s", id, s.Source)
		done = append(done, id+"="+s.Source)
	}
	log.Printf("[oidc-seed] oidc providers seeded (%s); future changes via admin UI; env/yaml values now inert", strings.Join(done, ", "))
	return nil
}
