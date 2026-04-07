package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Service handles platform-level admin operations.
type Service struct {
	pool *pgxpool.Pool
}

// NewService creates a platform admin service.
func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

// ============================================================
// Stats (US1)
// ============================================================

type Stats struct {
	TotalWorkspaces int64  `json:"totalWorkspaces"`
	TotalUsers      int64  `json:"totalUsers"`
	ActiveUsers24h  int64  `json:"activeUsers24h"`
	TotalRecords    int64  `json:"totalRecords"`
	StorageUsedBytes int64 `json:"storageUsedBytes"`
	RecentSignups7d int64  `json:"recentSignups7d"`
}

func (s *Service) GetStats(ctx context.Context) (*Stats, error) {
	stats := &Stats{}

	// Total workspaces
	s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM core.workspace WHERE deleted_at IS NULL`).Scan(&stats.TotalWorkspaces)

	// Total users
	s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM core."user" WHERE deleted_at IS NULL`).Scan(&stats.TotalUsers)

	// Active users (24h) — users who had a token created recently
	s.pool.QueryRow(ctx, `SELECT COUNT(DISTINCT user_id) FROM core.app_token WHERE created_at > now() - interval '24 hours'`).Scan(&stats.ActiveUsers24h)

	// Total records across all workspace schemas
	s.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(n_live_tup), 0)
		FROM pg_stat_user_tables
		WHERE schemaname LIKE 'workspace_%'
	`).Scan(&stats.TotalRecords)

	// Storage (database size)
	s.pool.QueryRow(ctx, `SELECT pg_database_size(current_database())`).Scan(&stats.StorageUsedBytes)

	// Recent signups (7 days)
	s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM core."user" WHERE created_at > now() - interval '7 days' AND deleted_at IS NULL`).Scan(&stats.RecentSignups7d)

	return stats, nil
}

// ============================================================
// Workspace Management (US2)
// ============================================================

type WorkspaceListItem struct {
	ID          uuid.UUID `json:"id"`
	DisplayName string    `json:"displayName"`
	Subdomain   *string   `json:"subdomain"`
	Status      string    `json:"status"`
	OwnerEmail  string    `json:"ownerEmail"`
	MemberCount int       `json:"memberCount"`
	ModuleCount int       `json:"moduleCount"`
	CreatedAt   time.Time `json:"createdAt"`
}

type WorkspaceList struct {
	Workspaces []WorkspaceListItem `json:"workspaces"`
	Total      int                 `json:"total"`
	Page       int                 `json:"page"`
	Limit      int                 `json:"limit"`
}

func (s *Service) ListWorkspaces(ctx context.Context, page, limit int, search, status string) (*WorkspaceList, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	// Build WHERE clause
	conditions := []string{"w.deleted_at IS NULL"}
	args := []interface{}{}
	argIdx := 1

	if search != "" {
		conditions = append(conditions, fmt.Sprintf("(w.display_name ILIKE $%d OR w.subdomain ILIKE $%d)", argIdx, argIdx))
		args = append(args, "%"+search+"%")
		argIdx++
	}
	if status != "" {
		conditions = append(conditions, fmt.Sprintf("w.subscription_status = $%d", argIdx))
		args = append(args, status)
		argIdx++
	}

	where := strings.Join(conditions, " AND ")

	// Count
	var total int
	countQ := fmt.Sprintf(`SELECT COUNT(*) FROM core.workspace w WHERE %s`, where)
	s.pool.QueryRow(ctx, countQ, args...).Scan(&total)

	// List with owner email and counts
	query := fmt.Sprintf(`
		SELECT w.id, w.display_name, w.subdomain, w.subscription_status, w.created_at,
			COALESCE((SELECT u.email FROM core.user_workspace uw JOIN core."user" u ON u.id = uw.user_id
				WHERE uw.workspace_id = w.id AND uw.role = 'admin' AND uw.deleted_at IS NULL
				ORDER BY uw.created_at ASC LIMIT 1), '') AS owner_email,
			(SELECT COUNT(*) FROM core.user_workspace uw WHERE uw.workspace_id = w.id AND uw.deleted_at IS NULL) AS member_count,
			(SELECT COUNT(*) FROM metadata.module_installation mi WHERE mi.workspace_id = w.id) AS module_count
		FROM core.workspace w
		WHERE %s
		ORDER BY w.created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, argIdx, argIdx+1)
	args = append(args, limit, offset)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list workspaces: %w", err)
	}
	defer rows.Close()

	var items []WorkspaceListItem
	for rows.Next() {
		var item WorkspaceListItem
		if err := rows.Scan(&item.ID, &item.DisplayName, &item.Subdomain, &item.Status, &item.CreatedAt,
			&item.OwnerEmail, &item.MemberCount, &item.ModuleCount); err != nil {
			continue
		}
		items = append(items, item)
	}
	if items == nil {
		items = []WorkspaceListItem{}
	}

	return &WorkspaceList{Workspaces: items, Total: total, Page: page, Limit: limit}, nil
}

type WorkspaceDetail struct {
	ID              uuid.UUID      `json:"id"`
	DisplayName     string         `json:"displayName"`
	Subdomain       *string        `json:"subdomain"`
	Status          string         `json:"status"`
	Logo            *string        `json:"logo"`
	Timezone        string         `json:"timezone"`
	DefaultCurrency string         `json:"defaultCurrency"`
	CreatedAt       time.Time      `json:"createdAt"`
	Owner           *WorkspaceOwner `json:"owner"`
	MemberCount     int            `json:"memberCount"`
	Modules         []string       `json:"modules"`
	StorageUsedBytes int64         `json:"storageUsedBytes"`
}

type WorkspaceOwner struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	FirstName *string   `json:"firstName"`
	LastName  *string   `json:"lastName"`
}

func (s *Service) GetWorkspace(ctx context.Context, id uuid.UUID) (*WorkspaceDetail, error) {
	detail := &WorkspaceDetail{}
	err := s.pool.QueryRow(ctx, `
		SELECT id, display_name, subdomain, subscription_status, logo, timezone, default_currency, created_at
		FROM core.workspace WHERE id = $1 AND deleted_at IS NULL
	`, id).Scan(&detail.ID, &detail.DisplayName, &detail.Subdomain, &detail.Status, &detail.Logo,
		&detail.Timezone, &detail.DefaultCurrency, &detail.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("workspace not found")
	}

	// Owner (first admin)
	owner := &WorkspaceOwner{}
	err = s.pool.QueryRow(ctx, `
		SELECT u.id, u.email, u.first_name, u.last_name
		FROM core.user_workspace uw JOIN core."user" u ON u.id = uw.user_id
		WHERE uw.workspace_id = $1 AND uw.role = 'admin' AND uw.deleted_at IS NULL
		ORDER BY uw.created_at ASC LIMIT 1
	`, id).Scan(&owner.ID, &owner.Email, &owner.FirstName, &owner.LastName)
	if err == nil {
		detail.Owner = owner
	}

	// Member count
	s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM core.user_workspace WHERE workspace_id = $1 AND deleted_at IS NULL`, id).Scan(&detail.MemberCount)

	// Installed modules
	rows, _ := s.pool.Query(ctx, `SELECT module_name FROM metadata.module_installation WHERE workspace_id = $1`, id)
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var name string
			if rows.Scan(&name) == nil {
				detail.Modules = append(detail.Modules, name)
			}
		}
	}
	if detail.Modules == nil {
		detail.Modules = []string{}
	}

	// Storage (workspace schema size)
	var schema string
	s.pool.QueryRow(ctx, `SELECT database_schema FROM core.workspace WHERE id = $1`, id).Scan(&schema)
	if schema != "" {
		s.pool.QueryRow(ctx, `
			SELECT COALESCE(SUM(pg_total_relation_size(quote_ident(schemaname)||'.'||quote_ident(tablename))), 0)
			FROM pg_tables WHERE schemaname = $1
		`, schema).Scan(&detail.StorageUsedBytes)
	}

	return detail, nil
}

func (s *Service) UpdateWorkspaceStatus(ctx context.Context, id uuid.UUID, status string) error {
	if status != "active" && status != "suspended" {
		return fmt.Errorf("invalid status: must be 'active' or 'suspended'")
	}
	tag, err := s.pool.Exec(ctx, `UPDATE core.workspace SET subscription_status = $1, updated_at = now() WHERE id = $2 AND deleted_at IS NULL`, status, id)
	if err != nil {
		return fmt.Errorf("update workspace status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("workspace not found")
	}
	return nil
}

// ============================================================
// User Management (US3)
// ============================================================

type UserListItem struct {
	ID              uuid.UUID  `json:"id"`
	Email           string     `json:"email"`
	FirstName       *string    `json:"firstName"`
	LastName        *string    `json:"lastName"`
	IsDisabled      bool       `json:"isDisabled"`
	IsPlatformAdmin bool       `json:"isPlatformAdmin"`
	WorkspaceCount  int        `json:"workspaceCount"`
	CreatedAt       time.Time  `json:"createdAt"`
}

type UserList struct {
	Users []UserListItem `json:"users"`
	Total int            `json:"total"`
	Page  int            `json:"page"`
	Limit int            `json:"limit"`
}

func (s *Service) ListUsers(ctx context.Context, page, limit int, search, status string) (*UserList, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	conditions := []string{"u.deleted_at IS NULL"}
	args := []interface{}{}
	argIdx := 1

	if search != "" {
		conditions = append(conditions, fmt.Sprintf("(u.email ILIKE $%d OR u.first_name ILIKE $%d OR u.last_name ILIKE $%d)", argIdx, argIdx, argIdx))
		args = append(args, "%"+search+"%")
		argIdx++
	}
	if status == "enabled" {
		conditions = append(conditions, fmt.Sprintf("u.is_disabled = false"))
	} else if status == "disabled" {
		conditions = append(conditions, fmt.Sprintf("u.is_disabled = true"))
	}

	where := strings.Join(conditions, " AND ")

	var total int
	s.pool.QueryRow(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM core."user" u WHERE %s`, where), args...).Scan(&total)

	query := fmt.Sprintf(`
		SELECT u.id, u.email, u.first_name, u.last_name, u.is_disabled, u.is_platform_admin, u.created_at,
			(SELECT COUNT(*) FROM core.user_workspace uw WHERE uw.user_id = u.id AND uw.deleted_at IS NULL) AS workspace_count
		FROM core."user" u
		WHERE %s
		ORDER BY u.created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, argIdx, argIdx+1)
	args = append(args, limit, offset)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	var items []UserListItem
	for rows.Next() {
		var item UserListItem
		if err := rows.Scan(&item.ID, &item.Email, &item.FirstName, &item.LastName,
			&item.IsDisabled, &item.IsPlatformAdmin, &item.CreatedAt, &item.WorkspaceCount); err != nil {
			continue
		}
		items = append(items, item)
	}
	if items == nil {
		items = []UserListItem{}
	}

	return &UserList{Users: items, Total: total, Page: page, Limit: limit}, nil
}

type UserDetail struct {
	ID              uuid.UUID          `json:"id"`
	Email           string             `json:"email"`
	FirstName       *string            `json:"firstName"`
	LastName        *string            `json:"lastName"`
	IsDisabled      bool               `json:"isDisabled"`
	IsPlatformAdmin bool               `json:"isPlatformAdmin"`
	IsEmailVerified bool               `json:"isEmailVerified"`
	CreatedAt       time.Time          `json:"createdAt"`
	Workspaces      []UserWorkspace    `json:"workspaces"`
}

type UserWorkspace struct {
	WorkspaceID   uuid.UUID `json:"workspaceId"`
	WorkspaceName string    `json:"workspaceName"`
	Role          string    `json:"role"`
	JoinedAt      time.Time `json:"joinedAt"`
}

func (s *Service) GetUser(ctx context.Context, id uuid.UUID) (*UserDetail, error) {
	detail := &UserDetail{}
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, first_name, last_name, is_disabled, is_platform_admin, is_email_verified, created_at
		FROM core."user" WHERE id = $1 AND deleted_at IS NULL
	`, id).Scan(&detail.ID, &detail.Email, &detail.FirstName, &detail.LastName,
		&detail.IsDisabled, &detail.IsPlatformAdmin, &detail.IsEmailVerified, &detail.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	rows, _ := s.pool.Query(ctx, `
		SELECT uw.workspace_id, w.display_name, uw.role, uw.created_at
		FROM core.user_workspace uw JOIN core.workspace w ON w.id = uw.workspace_id
		WHERE uw.user_id = $1 AND uw.deleted_at IS NULL
		ORDER BY uw.created_at ASC
	`, id)
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var ws UserWorkspace
			if rows.Scan(&ws.WorkspaceID, &ws.WorkspaceName, &ws.Role, &ws.JoinedAt) == nil {
				detail.Workspaces = append(detail.Workspaces, ws)
			}
		}
	}
	if detail.Workspaces == nil {
		detail.Workspaces = []UserWorkspace{}
	}

	return detail, nil
}

func (s *Service) UpdateUserStatus(ctx context.Context, id uuid.UUID, isDisabled bool) error {
	if isDisabled {
		// Guard: cannot disable the last platform admin
		var isPlatformAdmin bool
		s.pool.QueryRow(ctx, `SELECT is_platform_admin FROM core."user" WHERE id = $1`, id).Scan(&isPlatformAdmin)
		if isPlatformAdmin {
			var adminCount int
			s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM core."user" WHERE is_platform_admin = true AND deleted_at IS NULL`).Scan(&adminCount)
			if adminCount <= 1 {
				return fmt.Errorf("cannot disable the last platform admin")
			}
		}
	}

	tag, err := s.pool.Exec(ctx, `UPDATE core."user" SET is_disabled = $1, updated_at = now() WHERE id = $2 AND deleted_at IS NULL`, isDisabled, id)
	if err != nil {
		return fmt.Errorf("update user status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("user not found")
	}
	return nil
}

func (s *Service) UpdateUserAdmin(ctx context.Context, id uuid.UUID, isPlatformAdmin bool) error {
	if !isPlatformAdmin {
		// Guard: cannot remove the last platform admin
		var adminCount int
		s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM core."user" WHERE is_platform_admin = true AND deleted_at IS NULL AND id != $1`, id).Scan(&adminCount)
		if adminCount < 1 {
			return fmt.Errorf("cannot remove the last platform admin")
		}
	}

	tag, err := s.pool.Exec(ctx, `UPDATE core."user" SET is_platform_admin = $1, updated_at = now() WHERE id = $2 AND deleted_at IS NULL`, isPlatformAdmin, id)
	if err != nil {
		return fmt.Errorf("update user admin: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("user not found")
	}
	return nil
}

// ============================================================
// Platform Settings (US4)
// ============================================================

type PlatformSettings struct {
	PlatformName        string   `json:"platformName"`
	SignupEnabled       bool     `json:"signupEnabled"`
	AllowedEmailDomains []string `json:"allowedEmailDomains"`
	DefaultModules      []string `json:"defaultModules"`
}

func (s *Service) GetSettings(ctx context.Context) (*PlatformSettings, error) {
	settings := &PlatformSettings{
		PlatformName:        "ISO BPMS",
		SignupEnabled:       true,
		AllowedEmailDomains: []string{},
		DefaultModules:      []string{"crm"},
	}

	rows, err := s.pool.Query(ctx, `SELECT key, value FROM core.platform_setting`)
	if err != nil {
		return settings, nil
	}
	defer rows.Close()

	for rows.Next() {
		var key string
		var value json.RawMessage
		if rows.Scan(&key, &value) != nil {
			continue
		}
		switch key {
		case "platform_name":
			json.Unmarshal(value, &settings.PlatformName)
		case "signup_enabled":
			json.Unmarshal(value, &settings.SignupEnabled)
		case "allowed_email_domains":
			json.Unmarshal(value, &settings.AllowedEmailDomains)
		case "default_modules":
			json.Unmarshal(value, &settings.DefaultModules)
		}
	}

	if settings.AllowedEmailDomains == nil {
		settings.AllowedEmailDomains = []string{}
	}
	if settings.DefaultModules == nil {
		settings.DefaultModules = []string{"crm"}
	}

	return settings, nil
}

func (s *Service) UpdateSettings(ctx context.Context, updates map[string]interface{}) (*PlatformSettings, error) {
	for key, val := range updates {
		switch key {
		case "platformName":
			v, _ := json.Marshal(val)
			s.pool.Exec(ctx, `INSERT INTO core.platform_setting (key, value, updated_at) VALUES ('platform_name', $1, now()) ON CONFLICT (key) DO UPDATE SET value = $1, updated_at = now()`, v)
		case "signupEnabled":
			v, _ := json.Marshal(val)
			s.pool.Exec(ctx, `INSERT INTO core.platform_setting (key, value, updated_at) VALUES ('signup_enabled', $1, now()) ON CONFLICT (key) DO UPDATE SET value = $1, updated_at = now()`, v)
		case "allowedEmailDomains":
			v, _ := json.Marshal(val)
			s.pool.Exec(ctx, `INSERT INTO core.platform_setting (key, value, updated_at) VALUES ('allowed_email_domains', $1, now()) ON CONFLICT (key) DO UPDATE SET value = $1, updated_at = now()`, v)
		case "defaultModules":
			v, _ := json.Marshal(val)
			s.pool.Exec(ctx, `INSERT INTO core.platform_setting (key, value, updated_at) VALUES ('default_modules', $1, now()) ON CONFLICT (key) DO UPDATE SET value = $1, updated_at = now()`, v)
		}
	}

	return s.GetSettings(ctx)
}

// GetSetting reads a single platform setting by key. Used by auth service for signup checks.
func (s *Service) GetSetting(ctx context.Context, key string) (json.RawMessage, error) {
	var value json.RawMessage
	err := s.pool.QueryRow(ctx, `SELECT value FROM core.platform_setting WHERE key = $1`, key).Scan(&value)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return value, nil
}
