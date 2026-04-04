package navigation

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NavigationItem represents a sidebar menu entry.
type NavigationItem struct {
	ID           uuid.UUID  `json:"id"`
	WorkspaceID  uuid.UUID  `json:"workspaceId"`
	Key          string     `json:"key"`
	LabelKey     string     `json:"labelKey"`
	Icon         *string    `json:"icon"`
	Route        *string    `json:"route"`
	ParentID     *uuid.UUID `json:"parentId"`
	DisplayOrder int        `json:"displayOrder"`
	RoleFilter   string     `json:"roleFilter"`
	SourceModule *string    `json:"sourceModule"`
	IsActive     bool       `json:"isActive"`
}

// OrderInput is used for batch reordering.
type OrderInput struct {
	ID           uuid.UUID `json:"id"`
	DisplayOrder int       `json:"displayOrder"`
}

// Service manages navigation item CRUD.
type Service struct {
	pool *pgxpool.Pool
}

// NewService creates a new navigation service.
func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

// List returns all active navigation items for a workspace, filtered by role.
func (s *Service) List(ctx context.Context, workspaceID uuid.UUID, role string) ([]NavigationItem, error) {
	query := `
		SELECT id, workspace_id, key, label_key, icon, route, parent_id,
		       display_order, role_filter, source_module, is_active
		FROM metadata.navigation_item
		WHERE workspace_id = $1 AND is_active = true
		ORDER BY display_order, created_at`

	rows, err := s.pool.Query(ctx, query, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("list navigation items: %w", err)
	}
	defer rows.Close()

	var items []NavigationItem
	for rows.Next() {
		var item NavigationItem
		if err := rows.Scan(
			&item.ID, &item.WorkspaceID, &item.Key, &item.LabelKey,
			&item.Icon, &item.Route, &item.ParentID,
			&item.DisplayOrder, &item.RoleFilter, &item.SourceModule, &item.IsActive,
		); err != nil {
			return nil, fmt.Errorf("scan navigation item: %w", err)
		}
		// Filter by role: admin sees everything, member sees member items
		if role != "admin" && role != "owner" && item.RoleFilter == "admin" {
			continue
		}
		items = append(items, item)
	}
	return items, nil
}

// ListAll returns all navigation items including hidden ones (for admin editor).
func (s *Service) ListAll(ctx context.Context, workspaceID uuid.UUID) ([]NavigationItem, error) {
	query := `
		SELECT id, workspace_id, key, label_key, icon, route, parent_id,
		       display_order, role_filter, source_module, is_active
		FROM metadata.navigation_item
		WHERE workspace_id = $1
		ORDER BY display_order, created_at`

	rows, err := s.pool.Query(ctx, query, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("list all navigation items: %w", err)
	}
	defer rows.Close()

	var items []NavigationItem
	for rows.Next() {
		var item NavigationItem
		if err := rows.Scan(
			&item.ID, &item.WorkspaceID, &item.Key, &item.LabelKey,
			&item.Icon, &item.Route, &item.ParentID,
			&item.DisplayOrder, &item.RoleFilter, &item.SourceModule, &item.IsActive,
		); err != nil {
			return nil, fmt.Errorf("scan navigation item: %w", err)
		}
		items = append(items, item)
	}
	return items, nil
}

// Create inserts a new navigation item.
func (s *Service) Create(ctx context.Context, item NavigationItem) (*NavigationItem, error) {
	item.ID = uuid.New()
	_, err := s.pool.Exec(ctx, `
		INSERT INTO metadata.navigation_item
			(id, workspace_id, key, label_key, icon, route, parent_id,
			 display_order, role_filter, source_module, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		item.ID, item.WorkspaceID, item.Key, item.LabelKey,
		item.Icon, item.Route, item.ParentID,
		item.DisplayOrder, item.RoleFilter, item.SourceModule, true)
	if err != nil {
		return nil, fmt.Errorf("create navigation item: %w", err)
	}
	item.IsActive = true
	return &item, nil
}

// Update modifies a navigation item.
func (s *Service) Update(ctx context.Context, id uuid.UUID, item NavigationItem) (*NavigationItem, error) {
	_, err := s.pool.Exec(ctx, `
		UPDATE metadata.navigation_item
		SET label_key = $2, icon = $3, route = $4, display_order = $5,
		    role_filter = $6, is_active = $7
		WHERE id = $1`,
		id, item.LabelKey, item.Icon, item.Route,
		item.DisplayOrder, item.RoleFilter, item.IsActive)
	if err != nil {
		return nil, fmt.Errorf("update navigation item: %w", err)
	}
	item.ID = id
	return &item, nil
}

// Delete removes a navigation item.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM metadata.navigation_item WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete navigation item: %w", err)
	}
	return nil
}

// Reorder updates display_order for multiple items in a batch.
func (s *Service) Reorder(ctx context.Context, items []OrderInput) error {
	for _, item := range items {
		_, err := s.pool.Exec(ctx,
			`UPDATE metadata.navigation_item SET display_order = $2 WHERE id = $1`,
			item.ID, item.DisplayOrder)
		if err != nil {
			return fmt.Errorf("reorder navigation item %s: %w", item.ID, err)
		}
	}
	return nil
}

// DeleteByModule removes all navigation items for a specific module.
func (s *Service) DeleteByModule(ctx context.Context, workspaceID uuid.UUID, moduleName string) error {
	_, err := s.pool.Exec(ctx,
		`DELETE FROM metadata.navigation_item WHERE workspace_id = $1 AND source_module = $2`,
		workspaceID, moduleName)
	if err != nil {
		return fmt.Errorf("delete module navigation items: %w", err)
	}
	return nil
}

// BulkCreate inserts multiple navigation items (used by module installer).
func (s *Service) BulkCreate(ctx context.Context, items []NavigationItem) error {
	for i := range items {
		if items[i].ID == uuid.Nil {
			items[i].ID = uuid.New()
		}
		_, err := s.pool.Exec(ctx, `
			INSERT INTO metadata.navigation_item
				(id, workspace_id, key, label_key, icon, route, parent_id,
				 display_order, role_filter, source_module, is_active)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, true)
			ON CONFLICT (workspace_id, key) DO NOTHING`,
			items[i].ID, items[i].WorkspaceID, items[i].Key, items[i].LabelKey,
			items[i].Icon, items[i].Route, items[i].ParentID,
			items[i].DisplayOrder, items[i].RoleFilter, items[i].SourceModule)
		if err != nil {
			return fmt.Errorf("bulk create navigation item %s: %w", items[i].Key, err)
		}
	}
	return nil
}
