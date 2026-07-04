package rbac

import (
	"testing"
)

func TestLocalChecker_ListPermissions(t *testing.T) {
	r, _ := setupTestRoles(t)
	checker := NewLocalChecker(r)

	perms := checker.ListPermissions("any-subject", []string{"user_admin"})
	if len(perms) != 3 {
		t.Fatalf("expected 3 permissions, got %d: %v", len(perms), perms)
	}
}

func TestLocalChecker_ListPermissions_EmptyRoles(t *testing.T) {
	r, _ := setupTestRoles(t)
	checker := NewLocalChecker(r)

	perms := checker.ListPermissions("any-subject", nil)
	if len(perms) != 0 {
		t.Fatalf("expected 0 permissions for nil roles, got %d", len(perms))
	}
}

func TestLocalChecker_Check_ReturnsFalse(t *testing.T) {
	r, _ := setupTestRoles(t)
	checker := NewLocalChecker(r)

	// LocalChecker.Check always returns false (roles are passed externally)
	if checker.Check("subject", "user:read", "") {
		t.Error("LocalChecker.Check should return false (placeholder)")
	}
}
