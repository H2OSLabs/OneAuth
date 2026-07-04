package rbac

// LocalChecker implements PermissionChecker using a local RoleRegistry.
type LocalChecker struct {
	Registry *RoleRegistry
}

// NewLocalChecker creates a permission checker backed by local role definitions.
func NewLocalChecker(registry *RoleRegistry) *LocalChecker {
	return &LocalChecker{Registry: registry}
}

// Check returns true if the subject's roles include the required permission.
// The subject parameter is unused in LocalChecker (roles are passed externally);
// this signature satisfies the PermissionChecker interface for future Keto compat.
func (c *LocalChecker) Check(subject string, permission string, resource string) bool {
	// LocalChecker doesn't look up roles by subject (they're extracted from Kratos metadata).
	// This method is used when the caller already has the permissions list.
	// For actual checking, use HasPermission directly.
	return false
}

// ListPermissions returns all permissions for the given roles.
func (c *LocalChecker) ListPermissions(subject string, roles []string) []string {
	return c.Registry.GetPermissions(roles)
}
