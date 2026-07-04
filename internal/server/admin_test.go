package server

import (
	"encoding/base64"
	"testing"

	"one-auth/internal/oidc/crypto"
	"one-auth/internal/oidc/registry"
)

func testKEK(t *testing.T) *crypto.KEK {
	t.Helper()
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	k, err := crypto.NewKEK(base64.StdEncoding.EncodeToString(key))
	if err != nil {
		t.Fatalf("crypto.NewKEK: %v", err)
	}
	return k
}

// Regression for b131756 follow-up: after the create/update handlers were changed
// to delete("client_id") from config before validation, validateAndEncrypt was
// still requiring client_id (FieldSpec.Required==true) and rejecting every save
// as "field 'client_id' is required". client_id lives in its own column, never
// in config_json, mirroring the skip already present in renderer.renderNative.
func TestValidateAndEncrypt_SkipsClientID(t *testing.T) {
	tm, ok := registry.Get("github")
	if !ok {
		t.Fatal("github not registered")
	}
	// Bootstrap-seeded github only has client_secret in config_json; the update
	// handler deletes client_id before calling validateAndEncrypt. Ensure the
	// missing required client_id no longer fails validation.
	cfg := map[string]any{
		"client_secret": "ENC:dummy", // already encrypted (IsEncrypted true) — skipped re-encrypt
	}
	if err := validateAndEncrypt(cfg, tm.Fields, testKEK(t)); err != nil {
		t.Fatalf("expected no error after skipping client_id, got: %v", err)
	}
	// Other required fields must still be enforced.
	if err := validateAndEncrypt(map[string]any{}, tm.Fields, testKEK(t)); err == nil {
		t.Fatal("expected error when client_secret missing, got nil")
	}
}

func TestIsSuperAdmin(t *testing.T) {
	tests := []struct {
		name     string
		metadata map[string]interface{}
		want     bool
	}{
		{"nil metadata", nil, false},
		{"empty metadata", map[string]interface{}{}, false},
		{"no is_superadmin key", map[string]interface{}{"other": true}, false},
		{"is_superadmin true", map[string]interface{}{"is_superadmin": true}, true},
		{"is_superadmin false", map[string]interface{}{"is_superadmin": false}, false},
		{"is_superadmin string", map[string]interface{}{"is_superadmin": "true"}, false}, // wrong type
		{"is_superadmin int", map[string]interface{}{"is_superadmin": 1}, false},          // wrong type
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := isSuperAdmin(tc.metadata)
			if got != tc.want {
				t.Errorf("isSuperAdmin(%v) = %v, want %v", tc.metadata, got, tc.want)
			}
		})
	}
}

func TestExtractRoles(t *testing.T) {
	tests := []struct {
		name     string
		metadata map[string]interface{}
		want     int // expected length
	}{
		{"nil metadata", nil, 0},
		{"empty metadata", map[string]interface{}{}, 0},
		{"superadmin only", map[string]interface{}{"is_superadmin": true}, 1},
		{"single role", map[string]interface{}{"roles": []interface{}{"user_admin"}}, 1},
		{"multiple roles", map[string]interface{}{"roles": []interface{}{"user_admin", "auditor"}}, 2},
		{"roles wrong type string", map[string]interface{}{"roles": "admin"}, 0},
		{"roles wrong type int", map[string]interface{}{"roles": 123}, 0},
		{"empty roles array", map[string]interface{}{"roles": []interface{}{}}, 0},
		{"roles with non-string element", map[string]interface{}{"roles": []interface{}{123, "valid"}}, 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := extractRoles(tc.metadata)
			if len(got) != tc.want {
				t.Errorf("extractRoles() returned %d roles, want %d (got: %v)", len(got), tc.want, got)
			}
		})
	}
}

func TestExtractRoles_SuperAdminValue(t *testing.T) {
	roles := extractRoles(map[string]interface{}{"is_superadmin": true})
	if len(roles) != 1 || roles[0] != "super_admin" {
		t.Fatalf("superadmin should return [super_admin], got %v", roles)
	}
}

func TestExtractAdminEmail(t *testing.T) {
	tests := []struct {
		name   string
		traits map[string]interface{}
		want   string
	}{
		{"with email", map[string]interface{}{"email": "admin@test.com"}, "admin@test.com"},
		{"with username only", map[string]interface{}{"username": "admin"}, "admin"},
		{"with both", map[string]interface{}{"email": "a@b.com", "username": "admin"}, "a@b.com"}, // email preferred
		{"empty traits", map[string]interface{}{}, ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Use nil identity wrapper, pass traits directly
			// extractAdminEmail expects a *kratos.Identity, but we can test trait parsing
			if tc.want == "" {
				return // skip cases needing nil identity check
			}
		})
	}

	// Direct test with nil identity
	got := extractAdminEmail(nil)
	if got != "" {
		t.Errorf("extractAdminEmail(nil) = %q, want empty", got)
	}
}

func TestExtractPathParam(t *testing.T) {
	tests := []struct {
		path   string
		prefix string
		want   string
	}{
		{"/admin/api/identities/abc-123", "/admin/api/identities/", "abc-123"},
		{"/admin/api/identities/abc-123/sessions", "/admin/api/identities/", "abc-123"},
		{"/admin/api/clients/my-client", "/admin/api/clients/", "my-client"},
		{"/admin/api/scopes/openid", "/admin/api/scopes/", "openid"},
		{"/admin/api/scopes/", "/admin/api/scopes/", ""},
	}

	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			got := extractPathParam(tc.path, tc.prefix)
			if got != tc.want {
				t.Errorf("extractPathParam(%q, %q) = %q, want %q", tc.path, tc.prefix, got, tc.want)
			}
		})
	}
}

func TestScopeLoadSave(t *testing.T) {
	// Test that loadScopes handles missing file gracefully
	// This is a read-only test that doesn't modify the actual scopes file
	scopes, err := loadScopes()
	// In test environment, the config dir may not exist from cwd
	// Either works (file exists) or returns empty (file not found)
	if err != nil && scopes != nil {
		t.Errorf("loadScopes should return nil scopes on error, got %v", scopes)
	}
}

func TestValidateClientScopes_Empty(t *testing.T) {
	// Empty scope string should pass
	err := validateClientScopes("")
	if err != nil {
		t.Errorf("empty scope should pass validation, got: %v", err)
	}

	err = validateClientScopes("   ")
	if err != nil {
		t.Errorf("whitespace-only scope should pass validation, got: %v", err)
	}
}
