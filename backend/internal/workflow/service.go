package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NodeType represents a registered workflow node type (trigger, action, human).
type NodeType struct {
	ID           uuid.UUID              `json:"id"`
	WorkspaceID  *uuid.UUID             `json:"workspaceId,omitempty"`
	ModuleName   *string                `json:"moduleName,omitempty"`
	Type         string                 `json:"type"`
	Category     string                 `json:"category"`
	Label        string                 `json:"label"`
	Description  *string                `json:"description,omitempty"`
	Icon         *string                `json:"icon,omitempty"`
	Color        *string                `json:"color,omitempty"`
	ColorHex     *string                `json:"colorHex,omitempty"`
	ConfigSchema json.RawMessage        `json:"configSchema"`
	IsActive     bool                   `json:"isActive"`
}

// Definition represents a saved workflow definition.
type Definition struct {
	ID            uuid.UUID       `json:"id"`
	WorkspaceID   uuid.UUID       `json:"workspaceId"`
	Name          string          `json:"name"`
	Description   *string         `json:"description,omitempty"`
	Status        string          `json:"status"`
	TriggerType   *string         `json:"triggerType,omitempty"`
	TriggerConfig json.RawMessage `json:"triggerConfig"`
	Definition    json.RawMessage `json:"definition"`
	Version       int             `json:"version"`
	CreatedBy     *uuid.UUID      `json:"createdBy,omitempty"`
	CreatedAt     time.Time       `json:"createdAt"`
	UpdatedAt     time.Time       `json:"updatedAt"`
}

// CreateWorkflowInput is the input for creating a workflow.
type CreateWorkflowInput struct {
	Name          string
	Description   *string
	TriggerType   *string
	TriggerConfig json.RawMessage
	Definition    json.RawMessage
}

// UpdateWorkflowInput is the input for updating a workflow.
type UpdateWorkflowInput struct {
	Name          *string
	Description   *string
	Status        *string
	TriggerType   *string
	TriggerConfig json.RawMessage
	Definition    json.RawMessage
}

// Service provides workflow CRUD and node type registry queries.
type Service struct {
	pool *pgxpool.Pool
}

// NewService creates a new workflow service.
func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

// ListNodeTypes returns all active node types visible to a workspace (global + workspace-specific).
func (s *Service) ListNodeTypes(ctx context.Context, workspaceID uuid.UUID) ([]NodeType, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, workspace_id, module_name, type, category, label, description,
		       icon, color, color_hex, config_schema, is_active
		FROM metadata.workflow_node_type
		WHERE is_active = true
		  AND (workspace_id IS NULL OR workspace_id = $1)
		ORDER BY category, label
	`, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("list node types: %w", err)
	}
	defer rows.Close()

	var result []NodeType
	for rows.Next() {
		var nt NodeType
		if err := rows.Scan(
			&nt.ID, &nt.WorkspaceID, &nt.ModuleName, &nt.Type, &nt.Category,
			&nt.Label, &nt.Description, &nt.Icon, &nt.Color, &nt.ColorHex,
			&nt.ConfigSchema, &nt.IsActive,
		); err != nil {
			return nil, fmt.Errorf("scan node type: %w", err)
		}
		result = append(result, nt)
	}
	return result, nil
}

// CreateWorkflow inserts a new workflow definition.
func (s *Service) CreateWorkflow(ctx context.Context, workspaceID uuid.UUID, input CreateWorkflowInput) (*Definition, error) {
	def := &Definition{
		ID:          uuid.New(),
		WorkspaceID: workspaceID,
		Name:        input.Name,
		Description: input.Description,
		Status:      "draft",
		TriggerType: input.TriggerType,
		Version:     1,
	}

	if input.TriggerConfig != nil {
		def.TriggerConfig = input.TriggerConfig
	} else {
		def.TriggerConfig = json.RawMessage(`{}`)
	}
	if input.Definition != nil {
		def.Definition = input.Definition
	} else {
		def.Definition = json.RawMessage(`{}`)
	}

	err := s.pool.QueryRow(ctx, `
		INSERT INTO metadata.workflow_definition
			(id, workspace_id, name, description, status, trigger_type, trigger_config, definition, version)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING created_at, updated_at
	`, def.ID, def.WorkspaceID, def.Name, def.Description, def.Status,
		def.TriggerType, def.TriggerConfig, def.Definition, def.Version,
	).Scan(&def.CreatedAt, &def.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create workflow: %w", err)
	}

	return def, nil
}

// UpdateWorkflow updates an existing workflow definition.
func (s *Service) UpdateWorkflow(ctx context.Context, id uuid.UUID, input UpdateWorkflowInput) (*Definition, error) {
	def, err := s.GetWorkflow(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Name != nil {
		def.Name = *input.Name
	}
	if input.Description != nil {
		def.Description = input.Description
	}
	if input.Status != nil {
		def.Status = *input.Status
	}
	if input.TriggerType != nil {
		def.TriggerType = input.TriggerType
	}
	if input.TriggerConfig != nil {
		def.TriggerConfig = input.TriggerConfig
	}
	if input.Definition != nil {
		def.Definition = input.Definition
	}

	err = s.pool.QueryRow(ctx, `
		UPDATE metadata.workflow_definition
		SET name = $2, description = $3, status = $4, trigger_type = $5,
		    trigger_config = $6, definition = $7, updated_at = now()
		WHERE id = $1
		RETURNING updated_at
	`, id, def.Name, def.Description, def.Status, def.TriggerType,
		def.TriggerConfig, def.Definition,
	).Scan(&def.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("update workflow: %w", err)
	}

	return def, nil
}

// GetWorkflow fetches a single workflow by ID.
func (s *Service) GetWorkflow(ctx context.Context, id uuid.UUID) (*Definition, error) {
	var def Definition
	err := s.pool.QueryRow(ctx, `
		SELECT id, workspace_id, name, description, status, trigger_type,
		       trigger_config, definition, version, created_by, created_at, updated_at
		FROM metadata.workflow_definition
		WHERE id = $1
	`, id).Scan(
		&def.ID, &def.WorkspaceID, &def.Name, &def.Description, &def.Status,
		&def.TriggerType, &def.TriggerConfig, &def.Definition, &def.Version,
		&def.CreatedBy, &def.CreatedAt, &def.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get workflow %s: %w", id, err)
	}
	return &def, nil
}

// ListWorkflows returns all workflows for a workspace.
func (s *Service) ListWorkflows(ctx context.Context, workspaceID uuid.UUID) ([]Definition, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, workspace_id, name, description, status, trigger_type,
		       trigger_config, definition, version, created_by, created_at, updated_at
		FROM metadata.workflow_definition
		WHERE workspace_id = $1
		ORDER BY updated_at DESC
	`, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("list workflows: %w", err)
	}
	defer rows.Close()

	var result []Definition
	for rows.Next() {
		var def Definition
		if err := rows.Scan(
			&def.ID, &def.WorkspaceID, &def.Name, &def.Description, &def.Status,
			&def.TriggerType, &def.TriggerConfig, &def.Definition, &def.Version,
			&def.CreatedBy, &def.CreatedAt, &def.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan workflow: %w", err)
		}
		result = append(result, def)
	}
	return result, nil
}

// DeleteWorkflow removes a workflow definition.
func (s *Service) DeleteWorkflow(ctx context.Context, id uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM metadata.workflow_definition WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete workflow %s: %w", id, err)
	}
	return nil
}

// ActivateWorkflow sets a workflow to 'active' status.
func (s *Service) ActivateWorkflow(ctx context.Context, id uuid.UUID) (*Definition, error) {
	status := "active"
	return s.UpdateWorkflow(ctx, id, UpdateWorkflowInput{Status: &status})
}

// PauseWorkflow sets a workflow to 'paused' status.
func (s *Service) PauseWorkflow(ctx context.Context, id uuid.UUID) (*Definition, error) {
	status := "paused"
	return s.UpdateWorkflow(ctx, id, UpdateWorkflowInput{Status: &status})
}
