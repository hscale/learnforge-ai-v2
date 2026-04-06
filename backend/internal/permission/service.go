package permission

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AllPermissions defines all available permission keys with human-readable labels and categories.
var AllPermissions = []PermissionDef{
	// Module management
	{Key: "module.install", Label: "Install modules", Category: "Modules"},
	{Key: "module.uninstall", Label: "Uninstall modules", Category: "Modules"},
	{Key: "module.deactivate", Label: "Deactivate/reactivate modules", Category: "Modules"},
	{Key: "module.create_ai", Label: "Create modules with AI", Category: "Modules"},

	// Schema management
	{Key: "schema.create_object", Label: "Create objects", Category: "Schema"},
	{Key: "schema.modify_object", Label: "Modify objects", Category: "Schema"},
	{Key: "schema.delete_object", Label: "Delete objects", Category: "Schema"},
	{Key: "schema.create_field", Label: "Create fields", Category: "Schema"},

	// Record operations
	{Key: "record.create", Label: "Create records", Category: "Records"},
	{Key: "record.update", Label: "Update records", Category: "Records"},
	{Key: "record.delete", Label: "Delete records", Category: "Records"},
	{Key: "record.view", Label: "View records", Category: "Records"},

	// Settings
	{Key: "settings.manage", Label: "Manage workspace settings", Category: "Settings"},

	// Members
	{Key: "members.invite", Label: "Invite members", Category: "Members"},
	{Key: "members.remove", Label: "Remove members", Category: "Members"},
	{Key: "members.change_role", Label: "Change member roles", Category: "Members"},
	{Key: "workspace.update", Label: "Update workspace info", Category: "Members"},

	// Navigation & i18n
	{Key: "navigation.manage", Label: "Manage navigation", Category: "Customization"},
	{Key: "i18n.manage", Label: "Manage languages & translations", Category: "Customization"},

	// Workflows & AI
	{Key: "workflow.manage", Label: "Create & edit workflows", Category: "Automation"},
	{Key: "ai.chat", Label: "Use AI chatbot", Category: "Automation"},
}

// AllRoles defines available roles.
var AllRoles = []string{"admin", "editor", "member", "viewer"}

// PermissionDef describes an available permission.
type PermissionDef struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Category string `json:"category"`
}

// RolePermission is a stored permission entry.
type RolePermission struct {
	Role       string `json:"role"`
	Permission string `json:"permission"`
	Allowed    bool   `json:"allowed"`
}

// Service manages role permissions.
type Service struct {
	pool  *pgxpool.Pool
	cache sync.Map // workspace_id -> map[role:permission]bool
}

// NewService creates a permission service.
func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

// Check returns whether the given role has the specified permission in the workspace.
// Owner role always has all permissions.
func (s *Service) Check(ctx context.Context, wsID uuid.UUID, role, permission string) (bool, error) {
	if role == "owner" || role == "super_admin" || role == "" {
		return true, nil
	}

	// Check cache first
	cacheKey := wsID.String()
	if cached, ok := s.cache.Load(cacheKey); ok {
		perms := cached.(map[string]bool)
		key := role + ":" + permission
		if allowed, exists := perms[key]; exists {
			return allowed, nil
		}
	}

	// Query DB
	var allowed bool
	err := s.pool.QueryRow(ctx,
		`SELECT allowed FROM metadata.role_permission WHERE workspace_id = $1 AND role = $2 AND permission = $3`,
		wsID, role, permission).Scan(&allowed)
	if err != nil {
		// Permission not configured — fall back to defaults
		return s.defaultPermission(role, permission), nil
	}
	return allowed, nil
}

// Require checks a permission and returns an error if denied.
func (s *Service) Require(ctx context.Context, wsID uuid.UUID, role, permission string) error {
	allowed, err := s.Check(ctx, wsID, role, permission)
	if err != nil {
		return fmt.Errorf("check permission: %w", err)
	}
	if !allowed {
		return fmt.Errorf("permission denied: role '%s' cannot perform '%s'", role, permission)
	}
	return nil
}

// ListForWorkspace returns all role permissions for a workspace.
func (s *Service) ListForWorkspace(ctx context.Context, wsID uuid.UUID) ([]RolePermission, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT role, permission, allowed FROM metadata.role_permission WHERE workspace_id = $1 ORDER BY role, permission`,
		wsID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var perms []RolePermission
	for rows.Next() {
		var p RolePermission
		if err := rows.Scan(&p.Role, &p.Permission, &p.Allowed); err != nil {
			continue
		}
		perms = append(perms, p)
	}
	return perms, nil
}

// Update sets a permission for a role in a workspace.
func (s *Service) Update(ctx context.Context, wsID uuid.UUID, role, permission string, allowed bool) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO metadata.role_permission (workspace_id, role, permission, allowed, updated_at)
		VALUES ($1, $2, $3, $4, now())
		ON CONFLICT (workspace_id, role, permission) DO UPDATE SET allowed = $4, updated_at = now()`,
		wsID, role, permission, allowed)
	if err != nil {
		return err
	}
	// Invalidate cache
	s.cache.Delete(wsID.String())
	return nil
}

// SeedDefaults ensures all permissions exist for a workspace (called on startup).
func (s *Service) SeedDefaults(ctx context.Context, wsID uuid.UUID) error {
	for _, role := range AllRoles {
		for _, perm := range AllPermissions {
			allowed := s.defaultPermission(role, perm.Key)
			s.pool.Exec(ctx, `
				INSERT INTO metadata.role_permission (workspace_id, role, permission, allowed)
				VALUES ($1, $2, $3, $4)
				ON CONFLICT (workspace_id, role, permission) DO NOTHING`,
				wsID, role, perm.Key, allowed)
		}
	}

	// Also seed module-contributed permissions from permission_definition table
	rows, err := s.pool.Query(ctx,
		`SELECT key FROM metadata.permission_definition WHERE workspace_id = $1 AND is_active = true`, wsID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var key string
			if err := rows.Scan(&key); err != nil {
				continue
			}
			for _, role := range AllRoles {
				allowed := role == "admin" // admin gets all module permissions by default
				s.pool.Exec(ctx, `
					INSERT INTO metadata.role_permission (workspace_id, role, permission, allowed)
					VALUES ($1, $2, $3, $4)
					ON CONFLICT (workspace_id, role, permission) DO NOTHING`,
					wsID, role, key, allowed)
			}
		}
	}

	return nil
}

// defaultPermission returns the default permission for a role.
func (s *Service) defaultPermission(role, permission string) bool {
	switch role {
	case "admin":
		return true
	case "editor":
		switch permission {
		case "record.create", "record.update", "record.view", "workflow.manage", "ai.chat":
			return true
		}
		return false
	case "member":
		switch permission {
		case "record.create", "record.update", "record.view", "ai.chat":
			return true
		}
		return false
	case "viewer":
		return permission == "record.view"
	}
	return false
}
