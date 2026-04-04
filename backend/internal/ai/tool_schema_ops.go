package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"bpms/internal/metadata"

	"github.com/google/uuid"
)

// ---- ai_add_field ----

type AddFieldExecutor struct {
	meta     *metadata.Service
	changelog *SchemaChangeLog
}

func NewAddFieldExecutor(meta *metadata.Service, changelog *SchemaChangeLog) *AddFieldExecutor {
	return &AddFieldExecutor{meta: meta, changelog: changelog}
}

type addFieldInput struct {
	ObjectName string   `json:"object_name"`
	Name       string   `json:"name"`
	Label      string   `json:"label"`
	Type       string   `json:"type"`
	IsNullable bool     `json:"is_nullable"`
	Options    []string `json:"options,omitempty"`
}

func (e *AddFieldExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	var in addFieldInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid input: %w", err)
	}
	if in.ObjectName == "" || in.Name == "" || in.Label == "" || in.Type == "" {
		return nil, fmt.Errorf("object_name, name, label, and type are required")
	}

	// Find the object metadata
	objects, err := e.meta.ListObjects(ctx, tc.WorkspaceID)
	if err != nil {
		return nil, fmt.Errorf("list objects: %w", err)
	}
	var objID string
	for _, o := range objects {
		if o.NameSingular == in.ObjectName || o.NamePlural == in.ObjectName {
			objID = o.ID.String()
			break
		}
	}
	if objID == "" {
		return nil, fmt.Errorf("object %s not found", in.ObjectName)
	}

	// Create field
	field, err := e.meta.CreateField(ctx, tc.WorkspaceID, tc.Schema, metadata.CreateFieldInput{
		ObjectMetadataID: safeParseUUID(objID),
		Name:             in.Name,
		Label:            in.Label,
		Type:             in.Type,
	})
	if err != nil {
		return nil, fmt.Errorf("create field: %w", err)
	}

	// Log change for rollback
	if e.changelog != nil {
		e.changelog.LogChange(ctx, tc.WorkspaceID, "add_field", in.ObjectName, in.Name,
			map[string]any{"field": in.Name, "type": in.Type, "label": in.Label},
			fmt.Sprintf("-- Rollback: drop column and field metadata for %s.%s", in.ObjectName, in.Name),
			tc.Session.ID.String())
	}

	return json.Marshal(map[string]any{
		"id":      field.ID,
		"name":    field.Name,
		"label":   field.Label,
		"type":    field.Type,
		"object":  in.ObjectName,
		"message": fmt.Sprintf("Added field '%s' (%s) to %s.", in.Label, in.Type, in.ObjectName),
	})
}

func AddFieldDefinition() map[string]any {
	return map[string]any{
		"name":        "ai_add_field",
		"description": "Add a new field to an existing object. Use when the user asks to add a column, property, or field to an object.",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"object_name": map[string]any{"type": "string", "description": "Singular object name (e.g., 'company', 'ticket')"},
				"name":        map[string]any{"type": "string", "description": "camelCase field name"},
				"label":       map[string]any{"type": "string", "description": "Human-readable label"},
				"type":        map[string]any{"type": "string", "enum": []string{"TEXT", "NUMBER", "BOOLEAN", "DATE_TIME", "EMAIL", "PHONE", "LINK", "SELECT", "MULTI_SELECT", "CURRENCY", "RATING", "PERCENT", "INTEGER", "JSON"}},
				"is_nullable": map[string]any{"type": "boolean", "default": true},
				"options":     map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "For SELECT/MULTI_SELECT types"},
			},
			"required": []string{"object_name", "name", "label", "type"},
		},
	}
}

// ---- ai_undo_schema_change ----

type UndoSchemaChangeExecutor struct {
	changelog *SchemaChangeLog
}

func NewUndoSchemaChangeExecutor(changelog *SchemaChangeLog) *UndoSchemaChangeExecutor {
	return &UndoSchemaChangeExecutor{changelog: changelog}
}

type undoInput struct {
	ChangeID string `json:"change_id,omitempty"`
}

func (e *UndoSchemaChangeExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	var in undoInput
	json.Unmarshal(input, &in)

	changeID := safeParseUUID(in.ChangeID)
	if changeID == uuid.Nil {
		// Get the latest un-rolled-back change
		latest, err := e.changelog.GetLatestUnrolledBack(ctx, tc.WorkspaceID)
		if err != nil {
			return nil, err
		}
		changeID = latest
	}

	msg, err := e.changelog.RollbackChange(ctx, changeID)
	if err != nil {
		return nil, err
	}

	return json.Marshal(map[string]any{
		"message":   msg,
		"change_id": changeID,
	})
}

func UndoSchemaChangeDefinition() map[string]any {
	return map[string]any{
		"name":        "ai_undo_schema_change",
		"description": "Roll back the most recent AI schema change (field addition, object creation, etc.). Use when the user asks to undo or revert a schema change.",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"change_id": map[string]any{"type": "string", "description": "Specific change ID to rollback. If omitted, rolls back the most recent change."},
			},
		},
	}
}

// ---- helpers ----

func safeParseUUID(s string) uuid.UUID {
	id, _ := uuid.Parse(s)
	return id
}
