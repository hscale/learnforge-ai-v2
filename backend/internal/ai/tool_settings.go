package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"bpms/internal/setting"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ---- ai_configure_setting ----

type ConfigureSettingExecutor struct {
	settingSvc *setting.Service
}

func NewConfigureSettingExecutor(settingSvc *setting.Service) *ConfigureSettingExecutor {
	return &ConfigureSettingExecutor{settingSvc: settingSvc}
}

type configureSettingInput struct {
	Action string `json:"action"` // "get" or "set"
	Key    string `json:"key"`
	Value  string `json:"value,omitempty"`
}

func (e *ConfigureSettingExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	var in configureSettingInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid input: %w", err)
	}
	if in.Key == "" {
		return nil, fmt.Errorf("key is required")
	}

	switch in.Action {
	case "get":
		v, err := e.settingSvc.GetValue(ctx, tc.WorkspaceID, in.Key)
		if err != nil {
			return nil, fmt.Errorf("get setting: %w", err)
		}
		return json.Marshal(map[string]any{
			"key":   v.SettingKey,
			"value": v.Value,
		})
	case "set":
		if in.Value == "" {
			return nil, fmt.Errorf("value is required for set action")
		}
		v, err := e.settingSvc.UpdateValue(ctx, tc.WorkspaceID, in.Key, in.Value, tc.UserID)
		if err != nil {
			return nil, fmt.Errorf("set setting: %w", err)
		}
		return json.Marshal(map[string]any{
			"key":     v.SettingKey,
			"value":   v.Value,
			"message": fmt.Sprintf("Setting '%s' updated to '%s'.", in.Key, in.Value),
		})
	default:
		return nil, fmt.Errorf("action must be 'get' or 'set'")
	}
}

func ConfigureSettingDefinition() map[string]any {
	return map[string]any{
		"name":        "ai_configure_setting",
		"description": "Get or set a workspace setting. Use when the user asks to change company name, timezone, currency, theme, or other settings.",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"action": map[string]any{"type": "string", "enum": []string{"get", "set"}},
				"key":    map[string]any{"type": "string", "description": "Setting key (e.g., 'general.company_name', 'general.timezone', 'appearance.theme')"},
				"value":  map[string]any{"type": "string", "description": "New value (required for 'set' action)"},
			},
			"required": []string{"action", "key"},
		},
	}
}

// ---- ai_get_system_status ----

type GetSystemStatusExecutor struct {
	pool *pgxpool.Pool
}

func NewGetSystemStatusExecutor(pool *pgxpool.Pool) *GetSystemStatusExecutor {
	return &GetSystemStatusExecutor{pool: pool}
}

func (e *GetSystemStatusExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	result := map[string]any{}

	// Installed modules
	var moduleCount int
	e.pool.QueryRow(ctx, `SELECT COUNT(*) FROM metadata.module_installation WHERE workspace_id = $1 AND is_active = true`, tc.WorkspaceID).Scan(&moduleCount)
	result["installed_modules"] = moduleCount

	// Total objects
	var objectCount int
	e.pool.QueryRow(ctx, `SELECT COUNT(*) FROM metadata.object_metadata WHERE workspace_id = $1 AND is_active = true`, tc.WorkspaceID).Scan(&objectCount)
	result["total_objects"] = objectCount

	// Active workflows
	var workflowCount int
	e.pool.QueryRow(ctx, `SELECT COUNT(*) FROM metadata.workflow_definition WHERE workspace_id = $1 AND status = 'active'`, tc.WorkspaceID).Scan(&workflowCount)
	result["active_workflows"] = workflowCount

	// Languages
	var langCount int
	e.pool.QueryRow(ctx, `SELECT COUNT(*) FROM metadata.language WHERE workspace_id = $1 AND is_active = true`, tc.WorkspaceID).Scan(&langCount)
	result["active_languages"] = langCount

	// Translation coverage
	var enKeys, totalTranslations int
	e.pool.QueryRow(ctx, `SELECT COUNT(*) FROM metadata.translation WHERE workspace_id = $1 AND lang_code = 'en'`, tc.WorkspaceID).Scan(&enKeys)
	e.pool.QueryRow(ctx, `SELECT COUNT(*) FROM metadata.translation WHERE workspace_id = $1`, tc.WorkspaceID).Scan(&totalTranslations)
	result["english_keys"] = enKeys
	result["total_translations"] = totalTranslations

	result["message"] = fmt.Sprintf("Workspace has %d modules, %d objects, %d active workflows, %d languages, %d translation keys.",
		moduleCount, objectCount, workflowCount, langCount, enKeys)

	return json.Marshal(result)
}

func GetSystemStatusDefinition() map[string]any {
	return map[string]any{
		"name":        "ai_get_system_status",
		"description": "Get workspace overview: installed modules, object count, active workflows, languages, translation coverage. Use when the user asks about system status or workspace info.",
		"input_schema": map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		},
	}
}
