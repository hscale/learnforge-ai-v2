package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NodeType represents a registered workflow node type (trigger, action, human).
type NodeType struct {
	ID           uuid.UUID       `json:"id"`
	WorkspaceID  *uuid.UUID      `json:"workspaceId,omitempty"`
	ModuleName   *string         `json:"moduleName,omitempty"`
	Type         string          `json:"type"`
	Category     string          `json:"category"`
	Label        string          `json:"label"`
	Description  *string         `json:"description,omitempty"`
	Icon         *string         `json:"icon,omitempty"`
	Color        *string         `json:"color,omitempty"`
	ColorHex     *string         `json:"colorHex,omitempty"`
	ConfigSchema json.RawMessage `json:"configSchema"`
	IsActive     bool            `json:"isActive"`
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
	ModuleName    *string         `json:"moduleName,omitempty"`
	CreatedBy     *uuid.UUID      `json:"createdBy,omitempty"`
	CreatedAt     time.Time       `json:"createdAt"`
	UpdatedAt     time.Time       `json:"updatedAt"`
}

// WorkflowSummary is a lightweight view for list pages (omits definition blob).
type WorkflowSummary struct {
	ID          uuid.UUID  `json:"id"`
	WorkspaceID uuid.UUID  `json:"workspaceId"`
	Name        string     `json:"name"`
	Description *string    `json:"description,omitempty"`
	Status      string     `json:"status"`
	TriggerType *string    `json:"triggerType,omitempty"`
	Version     int        `json:"version"`
	ModuleName  *string    `json:"moduleName,omitempty"`
	CreatedBy   *uuid.UUID `json:"createdBy,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

type CreateWorkflowInput struct {
	Name          string
	Description   *string
	TriggerType   *string
	TriggerConfig json.RawMessage
	Definition    json.RawMessage
	ModuleName    *string
}

type UpdateWorkflowInput struct {
	Name          *string
	Description   *string
	Status        *string
	TriggerType   *string
	TriggerConfig json.RawMessage
	Definition    json.RawMessage
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

const (
	allColumns  = "id, workspace_id, name, description, status, trigger_type, trigger_config, definition, version, module_name, created_by, created_at, updated_at"
	listColumns = "id, workspace_id, name, description, status, trigger_type, version, module_name, created_by, created_at, updated_at"
)

func scanDefinition(row pgx.Row) (*Definition, error) {
	var def Definition
	err := row.Scan(
		&def.ID, &def.WorkspaceID, &def.Name, &def.Description, &def.Status,
		&def.TriggerType, &def.TriggerConfig, &def.Definition, &def.Version,
		&def.ModuleName, &def.CreatedBy, &def.CreatedAt, &def.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &def, nil
}

func scanSummary(rows pgx.Rows) (WorkflowSummary, error) {
	var s WorkflowSummary
	err := rows.Scan(
		&s.ID, &s.WorkspaceID, &s.Name, &s.Description, &s.Status,
		&s.TriggerType, &s.Version, &s.ModuleName, &s.CreatedBy, &s.CreatedAt, &s.UpdatedAt,
	)
	return s, err
}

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

func (s *Service) CreateWorkflow(ctx context.Context, workspaceID uuid.UUID, input CreateWorkflowInput) (*Definition, error) {
	id := uuid.New()
	triggerConfig := json.RawMessage(`{}`)
	if input.TriggerConfig != nil {
		triggerConfig = input.TriggerConfig
	}
	definition := json.RawMessage(`{}`)
	if input.Definition != nil {
		definition = input.Definition
	}

	row := s.pool.QueryRow(ctx, `
		INSERT INTO metadata.workflow_definition
			(id, workspace_id, name, description, status, trigger_type, trigger_config, definition, version, module_name)
		VALUES ($1, $2, $3, $4, 'draft', $5, $6, $7, 1, $8)
		RETURNING `+allColumns,
		id, workspaceID, input.Name, input.Description,
		input.TriggerType, triggerConfig, definition, input.ModuleName,
	)
	return scanDefinition(row)
}

// UpdateWorkflow uses COALESCE to update in a single round-trip.
// Scoped by workspace_id for security.
func (s *Service) UpdateWorkflow(ctx context.Context, id, workspaceID uuid.UUID, input UpdateWorkflowInput) (*Definition, error) {
	row := s.pool.QueryRow(ctx, `
		UPDATE metadata.workflow_definition
		SET name = COALESCE($3, name),
		    description = COALESCE($4, description),
		    status = COALESCE($5, status),
		    trigger_type = COALESCE($6, trigger_type),
		    trigger_config = COALESCE($7, trigger_config),
		    definition = COALESCE($8, definition),
		    updated_at = now()
		WHERE id = $1 AND workspace_id = $2
		RETURNING `+allColumns,
		id, workspaceID,
		input.Name, input.Description, input.Status, input.TriggerType,
		input.TriggerConfig, input.Definition,
	)
	def, err := scanDefinition(row)
	if err != nil {
		return nil, fmt.Errorf("update workflow %s: %w", id, err)
	}
	return def, nil
}

// GetWorkflow fetches a single workflow, scoped by workspace_id.
func (s *Service) GetWorkflow(ctx context.Context, id, workspaceID uuid.UUID) (*Definition, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT `+allColumns+`
		FROM metadata.workflow_definition
		WHERE id = $1 AND workspace_id = $2
	`, id, workspaceID)
	def, err := scanDefinition(row)
	if err != nil {
		return nil, fmt.Errorf("get workflow %s: %w", id, err)
	}
	return def, nil
}

// ListWorkflows returns lightweight summaries (omits definition blob).
func (s *Service) ListWorkflows(ctx context.Context, workspaceID uuid.UUID) ([]WorkflowSummary, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+listColumns+`
		FROM metadata.workflow_definition
		WHERE workspace_id = $1
		ORDER BY updated_at DESC
	`, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("list workflows: %w", err)
	}
	defer rows.Close()

	var result []WorkflowSummary
	for rows.Next() {
		s, err := scanSummary(rows)
		if err != nil {
			return nil, fmt.Errorf("scan workflow: %w", err)
		}
		result = append(result, s)
	}
	return result, nil
}

// DeleteWorkflow removes a workflow, scoped by workspace_id.
func (s *Service) DeleteWorkflow(ctx context.Context, id, workspaceID uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM metadata.workflow_definition WHERE id = $1 AND workspace_id = $2`, id, workspaceID)
	if err != nil {
		return fmt.Errorf("delete workflow %s: %w", id, err)
	}
	return nil
}

func (s *Service) ActivateWorkflow(ctx context.Context, id, workspaceID uuid.UUID) (*Definition, error) {
	status := "active"
	return s.UpdateWorkflow(ctx, id, workspaceID, UpdateWorkflowInput{Status: &status})
}

func (s *Service) PauseWorkflow(ctx context.Context, id, workspaceID uuid.UUID) (*Definition, error) {
	status := "paused"
	return s.UpdateWorkflow(ctx, id, workspaceID, UpdateWorkflowInput{Status: &status})
}
