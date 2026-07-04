package rbac

// PermissionChecker abstracts permission checks.
// Current implementation uses local JSON roles.
// Future: can be swapped with Ory Keto client (see ONEAUTH_ENHANCEMENT_PLAN.md §0.6).
type PermissionChecker interface {
	// Check returns true if the subject has the specified permission.
	// resource is optional (ignored by LocalChecker, used by future KetoChecker).
	Check(subject string, permission string, resource string) bool

	// ListPermissions returns all permissions for the given subject (based on their roles).
	ListPermissions(subject string, roles []string) []string
}
