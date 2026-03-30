package view

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// View represents a loaded view with its configuration.
type View struct {
	ID               uuid.UUID
	WorkspaceID      uuid.UUID
	ObjectMetadataID uuid.UUID
	Name             string
	Type             string // table, kanban, calendar, timeline
	Icon             *string
	Position         int
	IsCompact        bool
	Key              *string
	Fields           []ViewField
	Filters          []ViewFilter
	Sorts            []ViewSort
}

// ViewField represents field visibility and ordering in a view.
type ViewField struct {
	ID              uuid.UUID
	FieldMetadataID uuid.UUID
	FieldName       string
	Position        int
	Size            int
	IsVisible       bool
}

// ViewFilter represents a filter applied to a view.
type ViewFilter struct {
	ID              uuid.UUID
	FieldMetadataID uuid.UUID
	FieldName       string
	Operand         string
	Value           *string
	DisplayValue    *string
}

// ViewSort represents a sort applied to a view.
type ViewSort struct {
	ID              uuid.UUID
	FieldMetadataID uuid.UUID
	FieldName       string
	Direction       string
}

// Engine resolves views from metadata.
type Engine struct {
	pool *pgxpool.Pool
}

// NewEngine creates a new view engine.
func NewEngine(pool *pgxpool.Pool) *Engine {
	return &Engine{pool: pool}
}

// ListViews returns all views for an object in a workspace.
func (e *Engine) ListViews(ctx context.Context, workspaceID, objectMetadataID uuid.UUID) ([]View, error) {
	rows, err := e.pool.Query(ctx, `
		SELECT id, workspace_id, object_metadata_id, name, type, icon, position, is_compact, key
		FROM metadata.view
		WHERE workspace_id = $1 AND object_metadata_id = $2 AND deleted_at IS NULL
		ORDER BY position
	`, workspaceID, objectMetadataID)
	if err != nil {
		return nil, fmt.Errorf("list views: %w", err)
	}
	defer rows.Close()

	var views []View
	for rows.Next() {
		var v View
		if err := rows.Scan(&v.ID, &v.WorkspaceID, &v.ObjectMetadataID,
			&v.Name, &v.Type, &v.Icon, &v.Position, &v.IsCompact, &v.Key); err != nil {
			return nil, fmt.Errorf("scan view: %w", err)
		}
		views = append(views, v)
	}
	return views, rows.Err()
}

// GetView loads a complete view with fields, filters, and sorts.
func (e *Engine) GetView(ctx context.Context, viewID uuid.UUID) (*View, error) {
	var v View
	err := e.pool.QueryRow(ctx, `
		SELECT id, workspace_id, object_metadata_id, name, type, icon, position, is_compact, key
		FROM metadata.view WHERE id = $1 AND deleted_at IS NULL
	`, viewID).Scan(&v.ID, &v.WorkspaceID, &v.ObjectMetadataID,
		&v.Name, &v.Type, &v.Icon, &v.Position, &v.IsCompact, &v.Key)
	if err != nil {
		return nil, fmt.Errorf("get view: %w", err)
	}

	// Load fields
	fieldRows, err := e.pool.Query(ctx, `
		SELECT vf.id, vf.field_metadata_id, fm.name, vf.position, vf.size, vf.is_visible
		FROM metadata.view_field vf
		JOIN metadata.field_metadata fm ON fm.id = vf.field_metadata_id
		WHERE vf.view_id = $1
		ORDER BY vf.position
	`, viewID)
	if err != nil {
		return nil, fmt.Errorf("load view fields: %w", err)
	}
	defer fieldRows.Close()

	for fieldRows.Next() {
		var f ViewField
		if err := fieldRows.Scan(&f.ID, &f.FieldMetadataID, &f.FieldName, &f.Position, &f.Size, &f.IsVisible); err != nil {
			return nil, fmt.Errorf("scan view field: %w", err)
		}
		v.Fields = append(v.Fields, f)
	}

	// Load filters
	filterRows, err := e.pool.Query(ctx, `
		SELECT vf.id, vf.field_metadata_id, fm.name, vf.operand, vf.value, vf.display_value
		FROM metadata.view_filter vf
		JOIN metadata.field_metadata fm ON fm.id = vf.field_metadata_id
		WHERE vf.view_id = $1
	`, viewID)
	if err != nil {
		return nil, fmt.Errorf("load view filters: %w", err)
	}
	defer filterRows.Close()

	for filterRows.Next() {
		var f ViewFilter
		if err := filterRows.Scan(&f.ID, &f.FieldMetadataID, &f.FieldName, &f.Operand, &f.Value, &f.DisplayValue); err != nil {
			return nil, fmt.Errorf("scan view filter: %w", err)
		}
		v.Filters = append(v.Filters, f)
	}

	// Load sorts
	sortRows, err := e.pool.Query(ctx, `
		SELECT vs.id, vs.field_metadata_id, fm.name, vs.direction
		FROM metadata.view_sort vs
		JOIN metadata.field_metadata fm ON fm.id = vs.field_metadata_id
		WHERE vs.view_id = $1
	`, viewID)
	if err != nil {
		return nil, fmt.Errorf("load view sorts: %w", err)
	}
	defer sortRows.Close()

	for sortRows.Next() {
		var s ViewSort
		if err := sortRows.Scan(&s.ID, &s.FieldMetadataID, &s.FieldName, &s.Direction); err != nil {
			return nil, fmt.Errorf("scan view sort: %w", err)
		}
		v.Sorts = append(v.Sorts, s)
	}

	return &v, nil
}

// CreateView creates a new view.
func (e *Engine) CreateView(ctx context.Context, input CreateViewInput) (*View, error) {
	id := uuid.New()
	_, err := e.pool.Exec(ctx, `
		INSERT INTO metadata.view
			(id, workspace_id, object_metadata_id, name, type, icon, position, is_compact, key, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, now(), now())
	`, id, input.WorkspaceID, input.ObjectMetadataID, input.Name, input.Type,
		input.Icon, input.Position, input.IsCompact, input.Key)
	if err != nil {
		return nil, fmt.Errorf("create view: %w", err)
	}

	return e.GetView(ctx, id)
}

// UpdateView updates a view's properties.
func (e *Engine) UpdateView(ctx context.Context, viewID uuid.UUID, input UpdateViewInput) (*View, error) {
	_, err := e.pool.Exec(ctx, `
		UPDATE metadata.view SET
			name = COALESCE($2, name),
			type = COALESCE($3, type),
			icon = COALESCE($4, icon),
			is_compact = COALESCE($5, is_compact),
			updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL
	`, viewID, input.Name, input.Type, input.Icon, input.IsCompact)
	if err != nil {
		return nil, fmt.Errorf("update view: %w", err)
	}

	return e.GetView(ctx, viewID)
}

// DeleteView soft-deletes a view.
func (e *Engine) DeleteView(ctx context.Context, viewID uuid.UUID) error {
	_, err := e.pool.Exec(ctx,
		"UPDATE metadata.view SET deleted_at = now(), updated_at = now() WHERE id = $1",
		viewID)
	return err
}

// Input types

type CreateViewInput struct {
	WorkspaceID      uuid.UUID
	ObjectMetadataID uuid.UUID
	Name             string
	Type             string
	Icon             *string
	Position         int
	IsCompact        bool
	Key              *string
}

type UpdateViewInput struct {
	Name      *string
	Type      *string
	Icon      *string
	IsCompact *bool
}
