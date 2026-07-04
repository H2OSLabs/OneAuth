package rbac

import (
	"os"
	"path/filepath"
	"testing"
)

const testRolesJSON = `{
	"roles": {
		"super_admin": {
			"name": "Super Admin",
			"description": "Full access",
			"permissions": ["*"]
		},
		"user_admin": {
			"name": "User Admin",
			"description": "Manage users",
			"permissions": ["user:read", "user:write", "user:delete"]
		},
		"auditor": {
			"name": "Auditor",
			"description": "Read-only audit",
			"permissions": ["user:read", "audit:read"]
		}
	}
}`

func setupTestRoles(t *testing.T) (*RoleRegistry, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "roles.json")
	if err := os.WriteFile(path, []byte(testRolesJSON), 0644); err != nil {
		t.Fatal(err)
	}
	r, err := NewRoleRegistry(path)
	if err != nil {
		t.Fatal(err)
	}
	return r, path
}

func TestNewRoleRegistry(t *testing.T) {
	r, _ := setupTestRoles(t)

	roles := r.ListRoles()
	if len(roles) != 3 {
		t.Fatalf("expected 3 roles, got %d", len(roles))
	}
}

func TestNewRoleRegistry_MissingFile(t *testing.T) {
	_, err := NewRoleRegistry("/nonexistent/roles.json")
	if err == nil {
		t.Fatal("should error on missing file")
	}
}

func TestNewRoleRegistry_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	os.WriteFile(path, []byte("{bad json"), 0644)

	_, err := NewRoleRegistry(path)
	if err == nil {
		t.Fatal("should error on invalid JSON")
	}
}

func TestGetPermissions_SingleRole(t *testing.T) {
	r, _ := setupTestRoles(t)

	perms := r.GetPermissions([]string{"user_admin"})
	expected := map[string]bool{"user:read": true, "user:write": true, "user:delete": true}

	if len(perms) != len(expected) {
		t.Fatalf("expected %d perms, got %d: %v", len(expected), len(perms), perms)
	}
	for _, p := range perms {
		if !expected[p] {
			t.Errorf("unexpected permission: %s", p)
		}
	}
}

func TestGetPermissions_MultipleRoles_Dedup(t *testing.T) {
	r, _ := setupTestRoles(t)

	// user_admin and auditor both have user:read
	perms := r.GetPermissions([]string{"user_admin", "auditor"})

	// Should be: user:read, user:write, user:delete, audit:read (4 unique)
	seen := make(map[string]int)
	for _, p := range perms {
		seen[p]++
	}

	if seen["user:read"] != 1 {
		t.Error("user:read should appear exactly once (dedup)")
	}
	if _, ok := seen["audit:read"]; !ok {
		t.Error("audit:read should be included from auditor role")
	}
	if len(perms) != 4 {
		t.Fatalf("expected 4 unique perms, got %d: %v", len(perms), perms)
	}
}

func TestGetPermissions_SuperAdmin(t *testing.T) {
	r, _ := setupTestRoles(t)

	perms := r.GetPermissions([]string{"super_admin"})
	if len(perms) != 1 || perms[0] != "*" {
		t.Fatalf("super_admin should have ['*'], got %v", perms)
	}
}

func TestGetPermissions_UnknownRole(t *testing.T) {
	r, _ := setupTestRoles(t)

	perms := r.GetPermissions([]string{"nonexistent"})
	if len(perms) != 0 {
		t.Fatalf("unknown role should return empty perms, got %v", perms)
	}
}

func TestGetPermissions_EmptyRoles(t *testing.T) {
	r, _ := setupTestRoles(t)

	perms := r.GetPermissions(nil)
	if len(perms) != 0 {
		t.Fatalf("nil roles should return empty perms, got %v", perms)
	}
}

func TestHasPermission_Exact(t *testing.T) {
	perms := []string{"user:read", "user:write"}

	if !HasPermission(perms, "user:read") {
		t.Error("should have user:read")
	}
	if HasPermission(perms, "user:delete") {
		t.Error("should not have user:delete")
	}
}

func TestHasPermission_Wildcard(t *testing.T) {
	perms := []string{"*"}

	if !HasPermission(perms, "user:read") {
		t.Error("wildcard should match user:read")
	}
	if !HasPermission(perms, "anything:here") {
		t.Error("wildcard should match anything")
	}
}

func TestHasPermission_Empty(t *testing.T) {
	if HasPermission(nil, "user:read") {
		t.Error("nil perms should not match")
	}
	if HasPermission([]string{}, "user:read") {
		t.Error("empty perms should not match")
	}
}

func TestListRoles(t *testing.T) {
	r, _ := setupTestRoles(t)

	roles := r.ListRoles()
	names := make(map[string]bool)
	for _, role := range roles {
		names[role.Name] = true
	}

	for _, expected := range []string{"Super Admin", "User Admin", "Auditor"} {
		if !names[expected] {
			t.Errorf("expected role %q in list", expected)
		}
	}
}

func TestRoleRegistry_Reload(t *testing.T) {
	r, path := setupTestRoles(t)

	// Initially 3 roles
	if len(r.ListRoles()) != 3 {
		t.Fatal("expected 3 roles initially")
	}

	// Update file with only 1 role
	newJSON := `{"roles": {"minimal": {"name": "Minimal", "description": "test", "permissions": ["test:read"]}}}`
	os.WriteFile(path, []byte(newJSON), 0644)

	if err := r.Load(path); err != nil {
		t.Fatal(err)
	}

	if len(r.ListRoles()) != 1 {
		t.Fatalf("expected 1 role after reload, got %d", len(r.ListRoles()))
	}
}
