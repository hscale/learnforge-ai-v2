package metadata

import (
	"context"
	"fmt"
	"time"

	"bpms/internal/core/models"
	"bpms/internal/engine/entity"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Service manages object and field metadata.
// When objects/fields are created, it triggers DDL via the table manager.
type Service struct {
	pool         *pgxpool.Pool
	tableManager *entity.TableManager
}

// NewService creates a new metadata service.
func NewService(pool *pgxpool.Pool, tableManager *entity.TableManager) *Service {
	return &Service{pool: pool, tableManager: tableManager}
}

// Pool returns the underlying database pool.
func (s *Service) Pool() *pgxpool.Pool {
	return s.pool
}

// ListObjects returns all object metadata for a workspace.
func (s *Service) ListObjects(ctx context.Context, workspaceID uuid.UUID) ([]models.ObjectMetadata, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, workspace_id, name_singular, name_plural, label_singular, label_plural,
		       description, icon, is_custom, is_active, is_system, is_remote, is_searchable,
		       is_label_synced_with_name, label_identifier_field_metadata_id,
		       image_identifier_field_metadata_id, module_name, created_at, updated_at
		FROM metadata.object_metadata
		WHERE workspace_id = $1
		ORDER BY name_singular
	`, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("list objects: %w", err)
	}
	defer rows.Close()

	var objects []models.ObjectMetadata
	for rows.Next() {
		var o models.ObjectMetadata
		err := rows.Scan(
			&o.ID, &o.WorkspaceID, &o.NameSingular, &o.NamePlural,
			&o.LabelSingular, &o.LabelPlural, &o.Description, &o.Icon,
			&o.IsCustom, &o.IsActive, &o.IsSystem, &o.IsRemote, &o.IsSearchable,
			&o.IsLabelSyncedWithName, &o.LabelIdentifierFieldMetadataID,
			&o.ImageIdentifierFieldMetadataID, &o.ModuleName, &o.CreatedAt, &o.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan object: %w", err)
		}
		objects = append(objects, o)
	}
	return objects, rows.Err()
}

// GetObject returns a single object metadata by ID.
func (s *Service) GetObject(ctx context.Context, id uuid.UUID) (*models.ObjectMetadata, error) {
	var o models.ObjectMetadata
	err := s.pool.QueryRow(ctx, `
		SELECT id, workspace_id, name_singular, name_plural, label_singular, label_plural,
		       description, icon, is_custom, is_active, is_system, is_remote, is_searchable,
		       is_label_synced_with_name, label_identifier_field_metadata_id,
		       image_identifier_field_metadata_id, module_name, created_at, updated_at
		FROM metadata.object_metadata WHERE id = $1
	`, id).Scan(
		&o.ID, &o.WorkspaceID, &o.NameSingular, &o.NamePlural,
		&o.LabelSingular, &o.LabelPlural, &o.Description, &o.Icon,
		&o.IsCustom, &o.IsActive, &o.IsSystem, &o.IsRemote, &o.IsSearchable,
		&o.IsLabelSyncedWithName, &o.LabelIdentifierFieldMetadataID,
		&o.ImageIdentifierFieldMetadataID, &o.ModuleName, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get object: %w", err)
	}
	return &o, nil
}

// CreateObject creates a custom object metadata entry and a real DB table.
func (s *Service) CreateObject(ctx context.Context, workspaceID uuid.UUID, wsSchema string, input CreateObjectInput) (*models.ObjectMetadata, error) {
	o := &models.ObjectMetadata{
		ID:                    uuid.New(),
		WorkspaceID:           workspaceID,
		NameSingular:          input.NameSingular,
		NamePlural:            input.NamePlural,
		LabelSingular:         input.LabelSingular,
		LabelPlural:           input.LabelPlural,
		Description:           input.Description,
		Icon:                  input.Icon,
		IsCustom:              true,
		IsActive:              true,
		IsSystem:              false,
		IsSearchable:          true,
		IsLabelSyncedWithName: boolOr(input.IsLabelSyncedWithName, true),
		CreatedAt:             time.Now(),
		UpdatedAt:             time.Now(),
	}

	_, err := s.pool.Exec(ctx, `
		INSERT INTO metadata.object_metadata
			(id, workspace_id, name_singular, name_plural, label_singular, label_plural,
			 description, icon, is_custom, is_active, is_system, is_searchable,
			 is_label_synced_with_name, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`, o.ID, o.WorkspaceID, o.NameSingular, o.NamePlural, o.LabelSingular, o.LabelPlural,
		o.Description, o.Icon, o.IsCustom, o.IsActive, o.IsSystem, o.IsSearchable,
		o.IsLabelSyncedWithName, o.CreatedAt, o.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create object: %w", err)
	}

	// Trigger DDL: create real DB table (empty, fields added later)
	// Table name must be snake_case to match ConfigBuilder's resolution
	if s.tableManager != nil && wsSchema != "" {
		tableName := camelToSnake(o.NameSingular)
		if err := s.tableManager.CreateTable(ctx, wsSchema, tableName, nil); err != nil {
			return nil, fmt.Errorf("create table for %s: %w", tableName, err)
		}
	}

	// Bump metadata version
	s.bumpVersion(ctx, workspaceID)

	return o, nil
}

// UpdateObject updates an object metadata entry.
func (s *Service) UpdateObject(ctx context.Context, id uuid.UUID, input UpdateObjectInput) (*models.ObjectMetadata, error) {
	_, err := s.pool.Exec(ctx, `
		UPDATE metadata.object_metadata SET
			label_singular = COALESCE($2, label_singular),
			label_plural = COALESCE($3, label_plural),
			description = COALESCE($4, description),
			icon = COALESCE($5, icon),
			is_active = COALESCE($6, is_active),
			updated_at = now()
		WHERE id = $1
	`, id, input.LabelSingular, input.LabelPlural, input.Description, input.Icon, input.IsActive)
	if err != nil {
		return nil, fmt.Errorf("update object: %w", err)
	}

	return s.GetObject(ctx, id)
}

// DeleteObject deletes an object metadata entry and drops its table.
func (s *Service) DeleteObject(ctx context.Context, id uuid.UUID, wsSchema string) (*models.ObjectMetadata, error) {
	obj, err := s.GetObject(ctx, id)
	if err != nil {
		return nil, err
	}

	_, err = s.pool.Exec(ctx, `DELETE FROM metadata.object_metadata WHERE id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("delete object: %w", err)
	}

	// Drop the actual table
	if s.tableManager != nil && wsSchema != "" {
		tableName := camelToSnake(obj.NameSingular)
		if err := s.tableManager.DropTable(ctx, wsSchema, tableName); err != nil {
			// Log but don't fail — metadata is already deleted
			fmt.Printf("warning: failed to drop table %s.%s: %v\n", wsSchema, tableName, err)
		}
	}

	s.bumpVersion(ctx, obj.WorkspaceID)

	return obj, nil
}

// ListFields returns all field metadata for an object.
func (s *Service) ListFields(ctx context.Context, objectMetadataID uuid.UUID) ([]models.FieldMetadata, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, workspace_id, object_metadata_id, name, label, type,
		       description, icon, is_custom, is_active, is_system, is_nullable, is_unique,
		       default_value, options, settings, module_name, created_at, updated_at
		FROM metadata.field_metadata
		WHERE object_metadata_id = $1
		ORDER BY name
	`, objectMetadataID)
	if err != nil {
		return nil, fmt.Errorf("list fields: %w", err)
	}
	defer rows.Close()

	var fields []models.FieldMetadata
	for rows.Next() {
		var f models.FieldMetadata
		err := rows.Scan(
			&f.ID, &f.WorkspaceID, &f.ObjectMetadataID, &f.Name, &f.Label, &f.Type,
			&f.Description, &f.Icon, &f.IsCustom, &f.IsActive, &f.IsSystem,
			&f.IsNullable, &f.IsUnique, &f.DefaultValue, &f.Options, &f.Settings,
			&f.ModuleName, &f.CreatedAt, &f.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan field: %w", err)
		}
		fields = append(fields, f)
	}
	return fields, rows.Err()
}

// CreateField creates a field metadata entry and adds a column to the table.
func (s *Service) CreateField(ctx context.Context, workspaceID uuid.UUID, wsSchema string, input CreateFieldInput) (*models.FieldMetadata, error) {
	f := &models.FieldMetadata{
		ID:               uuid.New(),
		WorkspaceID:      workspaceID,
		ObjectMetadataID: input.ObjectMetadataID,
		Name:             input.Name,
		Label:            input.Label,
		Type:             input.Type,
		Description:      input.Description,
		Icon:             input.Icon,
		IsCustom:         true,
		IsActive:         true,
		IsNullable:       boolOr(input.IsNullable, true),
		DefaultValue:     input.DefaultValue,
		Options:          input.Options,
		Settings:         input.Settings,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	_, err := s.pool.Exec(ctx, `
		INSERT INTO metadata.field_metadata
			(id, workspace_id, object_metadata_id, name, label, type,
			 description, icon, is_custom, is_active, is_nullable, is_unique,
			 default_value, options, settings, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
	`, f.ID, f.WorkspaceID, f.ObjectMetadataID, f.Name, f.Label, f.Type,
		f.Description, f.Icon, f.IsCustom, f.IsActive, f.IsNullable, f.IsUnique,
		f.DefaultValue, f.Options, f.Settings, f.CreatedAt, f.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create field: %w", err)
	}

	// Trigger DDL: add column to the entity table
	if s.tableManager != nil && wsSchema != "" {
		// Resolve object name
		obj, err := s.GetObject(ctx, input.ObjectMetadataID)
		if err != nil {
			return nil, fmt.Errorf("resolve object for field DDL: %w", err)
		}

		if err := s.tableManager.AddColumn(ctx, wsSchema, camelToSnake(obj.NameSingular), entity.FieldDef{
			Name:     f.Name,
			Column:   camelToSnake(f.Name),
			Type:     f.Type,
			Nullable: f.IsNullable,
			Unique:   f.IsUnique,
		}); err != nil {
			return nil, fmt.Errorf("add column %s to %s: %w", f.Name, obj.NameSingular, err)
		}
	}

	// Bump metadata version
	s.bumpVersion(ctx, workspaceID)

	return f, nil
}

func (s *Service) bumpVersion(ctx context.Context, workspaceID uuid.UUID) {
	s.pool.Exec(ctx,
		"UPDATE core.workspace SET metadata_version = metadata_version + 1, updated_at = now() WHERE id = $1",
		workspaceID)
}

// Input types

type CreateObjectInput struct {
	NameSingular          string
	NamePlural            string
	LabelSingular         string
	LabelPlural           string
	Description           *string
	Icon                  *string
	IsLabelSyncedWithName *bool
}

type UpdateObjectInput struct {
	LabelSingular *string
	LabelPlural   *string
	Description   *string
	Icon          *string
	IsActive      *bool
}

type CreateFieldInput struct {
	ObjectMetadataID uuid.UUID
	Name             string
	Label            string
	Type             string
	Description      *string
	Icon             *string
	IsNullable       *bool
	DefaultValue     map[string]interface{}
	Options          map[string]interface{}
	Settings         map[string]interface{}
}

func boolOr(b *bool, def bool) bool {
	if b != nil {
		return *b
	}
	return def
}

func camelToSnake(s string) string {
	var result []byte
	for i, c := range s {
		if c >= 'A' && c <= 'Z' {
			if i > 0 {
				result = append(result, '_')
			}
			result = append(result, byte(c+32))
		} else {
			result = append(result, byte(c))
		}
	}
	return string(result)
}
