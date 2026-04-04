package setting

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Definition describes a workspace setting schema.
type Definition struct {
	ID             uuid.UUID        `json:"id"`
	WorkspaceID    uuid.UUID        `json:"workspaceId"`
	Category       string           `json:"category"`
	Key            string           `json:"key"`
	LabelKey       string           `json:"labelKey"`
	DescriptionKey *string          `json:"descriptionKey"`
	InputType      string           `json:"inputType"`
	Options        *json.RawMessage `json:"options"`
	DefaultValue   *string          `json:"defaultValue"`
	Validation     *json.RawMessage `json:"validation"`
	DisplayOrder   int              `json:"displayOrder"`
	SourceModule   *string          `json:"sourceModule"`
}

// Value holds an actual setting value per workspace.
type Value struct {
	SettingKey string     `json:"settingKey"`
	Value      string     `json:"value"`
	UpdatedAt  string     `json:"updatedAt"`
	UpdatedBy  *uuid.UUID `json:"updatedBy"`
}

// Service manages workspace setting definitions and values.
type Service struct {
	pool *pgxpool.Pool
}

// NewService creates a new setting service.
func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

// ListDefinitions returns setting definitions, optionally filtered by category.
func (s *Service) ListDefinitions(ctx context.Context, workspaceID uuid.UUID, category string) ([]Definition, error) {
	query := `
		SELECT id, workspace_id, category, key, label_key, description_key,
		       input_type, options, default_value, validation, display_order, source_module
		FROM metadata.setting_definition
		WHERE workspace_id = $1`
	args := []any{workspaceID}

	if category != "" {
		query += " AND category = $2"
		args = append(args, category)
	}
	query += " ORDER BY category, display_order"

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list setting definitions: %w", err)
	}
	defer rows.Close()

	var defs []Definition
	for rows.Next() {
		var d Definition
		if err := rows.Scan(&d.ID, &d.WorkspaceID, &d.Category, &d.Key,
			&d.LabelKey, &d.DescriptionKey, &d.InputType, &d.Options,
			&d.DefaultValue, &d.Validation, &d.DisplayOrder, &d.SourceModule); err != nil {
			return nil, fmt.Errorf("scan setting definition: %w", err)
		}
		defs = append(defs, d)
	}
	return defs, nil
}

// GetValue returns the current value for a setting key.
func (s *Service) GetValue(ctx context.Context, workspaceID uuid.UUID, key string) (*Value, error) {
	var v Value
	err := s.pool.QueryRow(ctx, `
		SELECT setting_key, value, updated_at, updated_by
		FROM metadata.setting_value
		WHERE workspace_id = $1 AND setting_key = $2`, workspaceID, key).
		Scan(&v.SettingKey, &v.Value, &v.UpdatedAt, &v.UpdatedBy)
	if err != nil {
		// Return default value from definition if no explicit value set
		var def string
		defErr := s.pool.QueryRow(ctx, `
			SELECT COALESCE(default_value, '')
			FROM metadata.setting_definition
			WHERE workspace_id = $1 AND key = $2`, workspaceID, key).Scan(&def)
		if defErr != nil {
			return nil, fmt.Errorf("setting %s not found: %w", key, err)
		}
		return &Value{SettingKey: key, Value: def}, nil
	}
	return &v, nil
}

// UpdateValue sets a setting value.
func (s *Service) UpdateValue(ctx context.Context, workspaceID uuid.UUID, key string, value string, userID uuid.UUID) (*Value, error) {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO metadata.setting_value (id, workspace_id, setting_key, value, updated_at, updated_by)
		VALUES ($1, $2, $3, $4, now(), $5)
		ON CONFLICT (workspace_id, setting_key)
		DO UPDATE SET value = $4, updated_at = now(), updated_by = $5`,
		uuid.New(), workspaceID, key, value, userID)
	if err != nil {
		return nil, fmt.Errorf("update setting value: %w", err)
	}
	return &Value{SettingKey: key, Value: value, UpdatedBy: &userID}, nil
}

// BulkUpdateValues updates multiple settings at once.
func (s *Service) BulkUpdateValues(ctx context.Context, workspaceID uuid.UUID, settings map[string]string, userID uuid.UUID) (int, error) {
	count := 0
	for key, value := range settings {
		_, err := s.UpdateValue(ctx, workspaceID, key, value, userID)
		if err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

// GetAllValues returns all setting values for a workspace.
func (s *Service) GetAllValues(ctx context.Context, workspaceID uuid.UUID) ([]Value, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT setting_key, value, updated_at, updated_by
		FROM metadata.setting_value
		WHERE workspace_id = $1
		ORDER BY setting_key`, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("get all setting values: %w", err)
	}
	defer rows.Close()

	var values []Value
	for rows.Next() {
		var v Value
		if err := rows.Scan(&v.SettingKey, &v.Value, &v.UpdatedAt, &v.UpdatedBy); err != nil {
			return nil, fmt.Errorf("scan setting value: %w", err)
		}
		values = append(values, v)
	}
	return values, nil
}

// CreateDefinition registers a new setting definition.
func (s *Service) CreateDefinition(ctx context.Context, def Definition) (*Definition, error) {
	def.ID = uuid.New()
	_, err := s.pool.Exec(ctx, `
		INSERT INTO metadata.setting_definition
			(id, workspace_id, category, key, label_key, description_key,
			 input_type, options, default_value, validation, display_order, source_module)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		ON CONFLICT (workspace_id, key) DO NOTHING`,
		def.ID, def.WorkspaceID, def.Category, def.Key,
		def.LabelKey, def.DescriptionKey, def.InputType, def.Options,
		def.DefaultValue, def.Validation, def.DisplayOrder, def.SourceModule)
	if err != nil {
		return nil, fmt.Errorf("create setting definition: %w", err)
	}
	return &def, nil
}

// DeleteDefinition removes a setting definition and its value.
func (s *Service) DeleteDefinition(ctx context.Context, workspaceID uuid.UUID, key string) error {
	s.pool.Exec(ctx, `DELETE FROM metadata.setting_value WHERE workspace_id = $1 AND setting_key = $2`, workspaceID, key)
	_, err := s.pool.Exec(ctx, `DELETE FROM metadata.setting_definition WHERE workspace_id = $1 AND key = $2`, workspaceID, key)
	if err != nil {
		return fmt.Errorf("delete setting definition: %w", err)
	}
	return nil
}

// DeleteByModule removes all setting definitions for a module.
func (s *Service) DeleteByModule(ctx context.Context, workspaceID uuid.UUID, moduleName string) error {
	// First delete values for module settings
	s.pool.Exec(ctx, `
		DELETE FROM metadata.setting_value
		WHERE workspace_id = $1 AND setting_key IN (
			SELECT key FROM metadata.setting_definition WHERE workspace_id = $1 AND source_module = $2
		)`, workspaceID, moduleName)
	// Then delete definitions
	_, err := s.pool.Exec(ctx, `
		DELETE FROM metadata.setting_definition WHERE workspace_id = $1 AND source_module = $2`,
		workspaceID, moduleName)
	if err != nil {
		return fmt.Errorf("delete module settings: %w", err)
	}
	return nil
}
