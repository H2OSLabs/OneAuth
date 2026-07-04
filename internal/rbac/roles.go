package rbac

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

// RoleDefinition describes a named role with permissions.
type RoleDefinition struct {
	Key         string   `json:"key,omitempty"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

// RolesConfig is the structure of config/roles.json.
type RolesConfig struct {
	Roles map[string]RoleDefinition `json:"roles"`
}

// RoleRegistry loads and serves role definitions.
type RoleRegistry struct {
	mu     sync.RWMutex
	config RolesConfig
}

// NewRoleRegistry creates a registry and loads roles from the given JSON file.
func NewRoleRegistry(path string) (*RoleRegistry, error) {
	r := &RoleRegistry{}
	if err := r.Load(path); err != nil {
		return nil, err
	}
	return r, nil
}

// Load reads or reloads role definitions from a JSON file.
func (r *RoleRegistry) Load(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read roles config: %w", err)
	}

	var cfg RolesConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("failed to parse roles config: %w", err)
	}

	r.mu.Lock()
	r.config = cfg
	r.mu.Unlock()

	return nil
}

// GetPermissions returns the union of all permissions for the given role names.
func (r *RoleRegistry) GetPermissions(roleNames []string) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	seen := make(map[string]bool)
	var perms []string

	for _, name := range roleNames {
		role, ok := r.config.Roles[name]
		if !ok {
			continue
		}
		for _, p := range role.Permissions {
			if !seen[p] {
				seen[p] = true
				perms = append(perms, p)
			}
		}
	}
	return perms
}

// ListRoles returns all defined roles.
func (r *RoleRegistry) ListRoles() []RoleDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()

	roles := make([]RoleDefinition, 0, len(r.config.Roles))
	for key, role := range r.config.Roles {
		rd := role
		rd.Key = key
		if rd.Name == "" {
			rd.Name = key
		}
		roles = append(roles, rd)
	}
	return roles
}

// HasPermission checks if the given permission set includes the required permission.
// Supports wildcard "*" which matches everything.
func HasPermission(permissions []string, required string) bool {
	for _, p := range permissions {
		if p == "*" || p == required {
			return true
		}
	}
	return false
}
