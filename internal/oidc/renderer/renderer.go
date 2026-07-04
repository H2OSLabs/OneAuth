// Package renderer renders the OIDC providers section of kratos.yml from DB state.
//
// Native providers are rendered by walking their FieldSpec definitions in the
// registry; custom providers delegate the YAML-fragment generation to their
// CustomAdapter. The renderer reads a template containing the literal placeholder
// line "# ONEAUTH:OIDC_PROVIDERS" and replaces it with the indented fragment.
package renderer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"one-auth/internal/oidc/crypto"
	"one-auth/internal/oidc/providers"
	"one-auth/internal/oidc/registry"
)

const PlaceholderLine = "# ONEAUTH:OIDC_PROVIDERS"

type ConfigRenderer interface {
	Render(ctx context.Context) error
}

type ProviderLister interface {
	List(ctx context.Context) ([]providers.Provider, error)
}

type KratosRendererConfig struct {
	TemplatePath string
	OutputPath   string
	Repo         ProviderLister
	KEK          *crypto.KEK
}

type KratosRenderer struct {
	cfg KratosRendererConfig
}

func NewKratosRenderer(cfg KratosRendererConfig) *KratosRenderer {
	return &KratosRenderer{cfg: cfg}
}

func (r *KratosRenderer) Render(ctx context.Context) error {
	tmplBytes, err := os.ReadFile(r.cfg.TemplatePath)
	if err != nil {
		return fmt.Errorf("read template %q: %w", r.cfg.TemplatePath, err)
	}
	rows, err := r.cfg.Repo.List(ctx)
	if err != nil {
		return fmt.Errorf("list providers: %w", err)
	}

	var fragments []string
	for _, p := range rows {
		if !p.Enabled {
			continue
		}
		tm, ok := registry.Get(p.Type)
		if !ok {
			log.Printf("[oidc-renderer] skipping provider %q: unknown type %q", p.ID, p.Type)
			continue
		}
		decryptedCfg, err := decryptConfigJSON(p.ConfigJSON, r.cfg.KEK)
		if err != nil {
			log.Printf("[oidc-renderer] skipping %q: decrypt failed: %v", p.ID, err)
			continue
		}
		regProv := registry.Provider{
			ID: p.ID, Type: p.Type, Label: p.Label, ClientID: p.ClientID,
			ConfigJSON: decryptedCfg, Enabled: p.Enabled,
		}

		var frag string
		switch tm.Group {
		case registry.GroupNative:
			frag, err = renderNative(p, tm, decryptedCfg)
		case registry.GroupCustom:
			frag, err = tm.Adapter.RenderKratosConfig(regProv)
		default:
			err = fmt.Errorf("unknown group %q for type %q", tm.Group, p.Type)
		}
		if err != nil {
			log.Printf("[oidc-renderer] skipping %q: render error: %v", p.ID, err)
			continue
		}
		fragments = append(fragments, frag)
	}

	combined := combineFragments(fragments)
	out := substitutePlaceholder(string(tmplBytes), combined)
	return atomicWrite(r.cfg.OutputPath, []byte(out))
}

// renderNative builds the YAML fragment for a native-Kratos provider from its
// TypeMeta + decrypted config_json. Universal fields (id, provider, client_id,
// client_secret, mapper_url) come from columns; the rest from config_json.
func renderNative(p providers.Provider, tm registry.TypeMeta, cfg map[string]any) (string, error) {
	entry := map[string]any{
		"id":         p.ID,
		"provider":   tm.Type,
		"client_id":  p.ClientID,
		"mapper_url": "file://./" + tm.DefaultMapper,
	}
	for _, f := range tm.Fields {
		// client_id is a first-class column (set above); never read from config_json
		// to avoid dual-storage drift.
		if f.Name == "client_id" {
			continue
		}
		v, ok := cfg[f.Name]
		if !ok {
			continue
		}
		// scopes special-cases space-separated string → YAML list
		if f.Name == "scopes" {
			if s, isStr := v.(string); isStr && s != "" {
				entry["scope"] = strings.Fields(s)
			}
			continue
		}
		entry[f.Name] = v
	}
	body, err := yaml.Marshal([]map[string]any{entry})
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func combineFragments(fragments []string) string {
	if len(fragments) == 0 {
		return "[]\n"
	}
	var b strings.Builder
	for _, f := range fragments {
		b.WriteString(strings.TrimRight(f, "\n"))
		b.WriteString("\n")
	}
	return b.String()
}

func decryptConfigJSON(raw []byte, kek *crypto.KEK) (map[string]any, error) {
	if len(raw) == 0 {
		return map[string]any{}, nil
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("config_json parse: %w", err)
	}
	for k, v := range m {
		if s, ok := v.(string); ok && crypto.IsEncrypted(s) {
			plain, err := kek.DecryptString(s)
			if err != nil {
				return nil, fmt.Errorf("decrypt field %q: %w", k, err)
			}
			m[k] = plain
		}
	}
	return m, nil
}

func substitutePlaceholder(template, fragment string) string {
	lines := strings.Split(template, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) != PlaceholderLine {
			continue
		}
		indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
		var indented []string
		for _, fl := range strings.Split(strings.TrimRight(fragment, "\n"), "\n") {
			if fl == "" {
				indented = append(indented, "")
			} else {
				indented = append(indented, indent+fl)
			}
		}
		lines[i] = strings.Join(indented, "\n")
		break
	}
	return strings.Join(lines, "\n")
}

func atomicWrite(path string, content []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".tmp.*")
	if err != nil {
		return fmt.Errorf("create temp: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(content); err != nil {
		tmp.Close()
		return fmt.Errorf("write temp: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("fsync temp: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp: %w", err)
	}
	if _, err := os.Stat(path); err == nil {
		if err := os.Remove(path); err != nil {
			return fmt.Errorf("remove existing output: %w", err)
		}
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("rename %s -> %s: %w", tmpName, path, err)
	}
	// os.CreateTemp creates 0600 — too restrictive when the file must be read
	// by another container (kratos) running as a different uid. Open it up to
	// world-readable; this file contains decrypted client_secret values and
	// must already live on a host path with appropriate filesystem-level
	// access control.
	if err := os.Chmod(path, 0o644); err != nil {
		return fmt.Errorf("chmod %s: %w", path, err)
	}
	cleanup = false
	return nil
}
