package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/google/uuid"
)

// ToolContext carries workspace info for tool execution.
type ToolContext struct {
	WorkspaceID uuid.UUID
	UserID      uuid.UUID
	Schema      string // workspace DB schema e.g. "workspace_<id>"
	Session     *Session
}

// ToolExecutor is the interface each tool implements.
type ToolExecutor interface {
	Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error)
}

// ToolRegistry manages tool definitions and executors.
type ToolRegistry struct {
	executors   map[string]ToolExecutor
	definitions []map[string]any
	mu          sync.RWMutex
}

// NewToolRegistry creates an empty registry.
func NewToolRegistry() *ToolRegistry {
	return &ToolRegistry{
		executors:   make(map[string]ToolExecutor),
		definitions: make([]map[string]any, 0),
	}
}

// Register adds a tool with its Anthropic schema definition.
func (r *ToolRegistry) Register(name string, executor ToolExecutor, definition map[string]any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.executors[name] = executor
	r.definitions = append(r.definitions, definition)
}

// ExecuteTool invokes a tool by name.
func (r *ToolRegistry) ExecuteTool(ctx context.Context, tc ToolContext, name string, input json.RawMessage) (json.RawMessage, error) {
	r.mu.RLock()
	executor, ok := r.executors[name]
	r.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
	return executor.Execute(ctx, tc, input)
}

// GetToolDefinitions returns all tool schemas for the Claude API request.
func (r *ToolRegistry) GetToolDefinitions() []map[string]any {
	r.mu.RLock()
	defer r.mu.RUnlock()
	defs := make([]map[string]any, len(r.definitions))
	copy(defs, r.definitions)
	return defs
}

// Tool definition builders

func QueryDataDefinition() map[string]any {
	return map[string]any{
		"name":        "query_data",
		"description": "Query business records. Use for questions about data: counts, lists, sums, filtered results. Available objects and fields are provided in the system prompt.",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"object_name": map[string]any{
					"type":        "string",
					"description": "Singular object name (e.g., 'company', 'person', 'opportunity')",
				},
				"filters": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"field":    map[string]any{"type": "string"},
							"operator": map[string]any{"type": "string", "enum": []string{"eq", "neq", "gt", "gte", "lt", "lte", "like", "in"}},
							"value":    map[string]any{},
						},
						"required": []string{"field", "operator", "value"},
					},
					"description": "Filter conditions",
				},
				"fields": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "Fields to return. Omit for all fields.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": "Max records to return (default 20, max 100)",
				},
				"order_by": map[string]any{
					"type":        "string",
					"description": "Field to sort by, prefix with - for descending",
				},
				"aggregation": map[string]any{
					"type":        "string",
					"enum":        []string{"count", "sum", "avg", "min", "max"},
					"description": "Aggregation function instead of returning records",
				},
				"aggregation_field": map[string]any{
					"type":        "string",
					"description": "Field to aggregate on (required for sum/avg/min/max)",
				},
			},
			"required": []string{"object_name"},
		},
	}
}

func CreateObjectsDefinition() map[string]any {
	return map[string]any{
		"name":        "create_objects",
		"description": "Create new business objects with fields and relations. Use when the user wants to track something new that doesn't exist yet.",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"objects": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"name_singular":  map[string]any{"type": "string"},
							"name_plural":    map[string]any{"type": "string"},
							"label_singular": map[string]any{"type": "string"},
							"label_plural":   map[string]any{"type": "string"},
							"icon":           map[string]any{"type": "string", "description": "Tabler icon name"},
							"fields": map[string]any{
								"type": "array",
								"items": map[string]any{
									"type": "object",
									"properties": map[string]any{
										"name":     map[string]any{"type": "string", "description": "camelCase field name"},
										"label":    map[string]any{"type": "string"},
										"type":     map[string]any{"type": "string", "enum": []string{"TEXT", "NUMBER", "BOOLEAN", "DATE_TIME", "CURRENCY", "EMAIL", "PHONE", "LINK", "SELECT", "MULTI_SELECT", "INTEGER", "RATING", "PERCENT", "RELATION"}},
										"options":  map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "For SELECT/MULTI_SELECT types"},
										"required": map[string]any{"type": "boolean"},
									},
									"required": []string{"name", "label", "type"},
								},
							},
						},
						"required": []string{"name_singular", "name_plural", "label_singular", "label_plural"},
					},
				},
				"relations": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"from_object": map[string]any{"type": "string"},
							"to_object":   map[string]any{"type": "string"},
							"type":        map[string]any{"type": "string", "enum": []string{"ONE_TO_MANY", "MANY_TO_ONE", "MANY_TO_MANY"}},
						},
						"required": []string{"from_object", "to_object", "type"},
					},
				},
			},
			"required": []string{"objects"},
		},
	}
}

func CreateWorkflowDefinition() map[string]any {
	return map[string]any{
		"name":        "create_workflow",
		"description": "Create a workflow definition with triggers, conditions, and actions. Use for multi-step business processes.",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"name":           map[string]any{"type": "string"},
				"description":    map[string]any{"type": "string"},
				"trigger_type":   map[string]any{"type": "string", "enum": []string{"recordCreated", "recordUpdated", "recordDeleted", "fieldChanged", "stageChanged", "scheduled", "manual"}},
				"trigger_object": map[string]any{"type": "string", "description": "Object that triggers the workflow"},
				"trigger_config": map[string]any{"type": "object", "description": "Trigger-specific configuration"},
				"nodes": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"id":     map[string]any{"type": "string"},
							"type":   map[string]any{"type": "string"},
							"label":  map[string]any{"type": "string"},
							"config": map[string]any{"type": "object"},
						},
						"required": []string{"id", "type", "label"},
					},
				},
				"edges": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"source": map[string]any{"type": "string"},
							"target": map[string]any{"type": "string"},
							"label":  map[string]any{"type": "string"},
						},
						"required": []string{"source", "target"},
					},
				},
			},
			"required": []string{"name", "trigger_type", "trigger_object", "nodes", "edges"},
		},
	}
}

func CreateAutomationDefinition() map[string]any {
	return map[string]any{
		"name":        "create_automation",
		"description": "Create a simple automation rule: when an event occurs and conditions are met, execute actions. Simpler than workflows — for single-trigger rules.",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"name":        map[string]any{"type": "string"},
				"object_name": map[string]any{"type": "string", "description": "Object to watch for events"},
				"trigger_event": map[string]any{
					"type": "string",
					"enum": []string{"created", "updated", "deleted", "field_changed"},
				},
				"conditions": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"field":    map[string]any{"type": "string"},
							"operator": map[string]any{"type": "string", "enum": []string{"eq", "neq", "gt", "gte", "lt", "lte", "contains"}},
							"value":    map[string]any{},
						},
						"required": []string{"field", "operator", "value"},
					},
				},
				"actions": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"type":   map[string]any{"type": "string", "enum": []string{"sendEmail", "sendNotification", "createTask", "createRecord", "updateRecord", "deleteRecord", "assignOwner", "addNote"}},
							"config": map[string]any{"type": "object"},
						},
						"required": []string{"type", "config"},
					},
				},
			},
			"required": []string{"name", "object_name", "trigger_event", "actions"},
		},
	}
}

func ManageTranslationsDefinition() map[string]any {
	return map[string]any{
		"name":        "manage_translations",
		"description": "Translate object labels, field labels, or content to another language. Use when the user asks to translate or add language support.",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"scope":           map[string]any{"type": "string", "enum": []string{"object", "fields", "all"}, "description": "What to translate"},
				"object_name":     map[string]any{"type": "string", "description": "Object whose labels to translate"},
				"target_language": map[string]any{"type": "string", "enum": []string{"en", "vi", "ja", "ko", "zh"}, "description": "Target language code"},
				"translations": map[string]any{
					"type":                 "object",
					"description":          "Map of field_name → translated_label. Auto-generated if omitted.",
					"additionalProperties": map[string]any{"type": "string"},
				},
			},
			"required": []string{"scope", "object_name", "target_language"},
		},
	}
}

func CreateRecordDefinition() map[string]any {
	return map[string]any{
		"name":        "create_record",
		"description": "Create a new record in any existing object. Use when the user asks to add, create, or log something — tasks, notes, companies, people, tickets, invoices, reminders, etc. Use the exact object nameSingular and camelCase field names from the data model.",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"object_name": map[string]any{
					"type":        "string",
					"description": "Singular object name (e.g., 'task', 'note', 'company', 'person', 'ticket')",
				},
				"data": map[string]any{
					"type":        "object",
					"description": "Field values for the new record. Use camelCase field names matching the data model.",
				},
			},
			"required": []string{"object_name", "data"},
		},
	}
}

func UpdateRecordDefinition() map[string]any {
	return map[string]any{
		"name":        "update_record",
		"description": "Update an existing record. Use when the user asks to change, update, modify, rename, or set a field on an existing record. Requires the record ID — query first if you don't have it.",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"object_name": map[string]any{
					"type":        "string",
					"description": "Singular object name (e.g., 'company', 'ticket', 'opportunity')",
				},
				"record_id": map[string]any{
					"type":        "string",
					"description": "UUID of the record to update",
				},
				"data": map[string]any{
					"type":        "object",
					"description": "Fields to update with new values. Only include fields that should change.",
				},
			},
			"required": []string{"object_name", "record_id", "data"},
		},
	}
}

func DeleteRecordDefinition() map[string]any {
	return map[string]any{
		"name":        "delete_record",
		"description": "Delete (soft-delete) a record. Use when the user asks to remove, delete, or trash a record. Requires the record ID — query first if you don't have it.",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"object_name": map[string]any{
					"type":        "string",
					"description": "Singular object name",
				},
				"record_id": map[string]any{
					"type":        "string",
					"description": "UUID of the record to delete",
				},
			},
			"required": []string{"object_name", "record_id"},
		},
	}
}

func GetCurrentTimeDefinition() map[string]any {
	return map[string]any{
		"name":        "get_current_time",
		"description": "Get the current server date and time. Use this when the user asks about 'today', 'now', 'overdue', 'upcoming', or any time-relative question. Call this BEFORE query_data when filtering by dates.",
		"input_schema": map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		},
	}
}

func NavigateUIDefinition() map[string]any {
	return map[string]any{
		"name":        "navigate_ui",
		"description": "Navigate the user to a page in the application. Use when the user asks to go to, open, show, or navigate to a page. You determine the correct route from the data model and available pages.",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"route": map[string]any{
					"type":        "string",
					"description": "The frontend route path to navigate to. Use: /dashboard, /crm, /workflows, /tasks, /objects/{namePlural} for object LIST pages (e.g. /objects/people), /object/{nameSingular}/{id} for a specific RECORD (e.g. /object/person/uuid — note singular!), /settings, /settings/data-model, /settings/modules, /settings/members, /settings/roles, /settings/languages, /settings/translations, /settings/navigation, /settings/apis, /settings/audit-log, /settings/appearance, /settings/profile, /settings/general, /settings/workspaces",
				},
				"label": map[string]any{
					"type":        "string",
					"description": "Human-readable label for the page, shown in the confirmation message",
				},
			},
			"required": []string{"route", "label"},
		},
	}
}

func AnalyzeProcessesDefinition() map[string]any {
	return map[string]any{
		"name":        "analyze_processes",
		"description": "Analyze workflow execution performance. Find bottlenecks, slow steps, failure rates. Use when user asks about process efficiency or performance.",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"workflow_id":      map[string]any{"type": "string", "description": "Specific workflow to analyze. Omit for all workflows."},
				"time_range_days":  map[string]any{"type": "integer", "description": "Look back N days (default 30)"},
				"metric":          map[string]any{"type": "string", "enum": []string{"execution_time", "failure_rate", "bottlenecks", "throughput", "overview"}, "description": "What to analyze (default: overview)"},
			},
		},
	}
}

func SendChannelMessageDefinition() map[string]any {
	return map[string]any{
		"name":        "send_channel_message",
		"description": "Send a message through a configured messaging channel (Telegram, Slack, Zalo, Email, WhatsApp, etc.). Use when the user asks to send a message, notify someone, or communicate through a specific channel. Call list_channels first to see what channels are available.",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"channel_type": map[string]any{
					"type":        "string",
					"description": "Channel type to send through: telegram, slack, discord, email, whatsapp, zalo_oa, zalo_zns, zalo_personal, webhook, etc.",
				},
				"recipient": map[string]any{
					"type":        "string",
					"description": "Recipient identifier — chat ID for Telegram, channel name for Slack, email address for email, phone number for WhatsApp/Zalo ZNS, etc.",
				},
				"message": map[string]any{
					"type":        "string",
					"description": "Message text content to send.",
				},
				"subject": map[string]any{
					"type":        "string",
					"description": "Optional subject line (for email channels only).",
				},
			},
			"required": []string{"channel_type", "recipient", "message"},
		},
	}
}

func ZaloContactsDefinition() map[string]any {
	return map[string]any{
		"name":        "zalo_contacts",
		"description": "List friends/contacts from the connected Zalo Personal account. Returns user IDs, display names, and Zalo names. Use this to find the correct recipient ID before sending a Zalo message.",
		"input_schema": map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		},
	}
}

func ZaloOAFollowersDefinition() map[string]any {
	return map[string]any{
		"name":        "zalo_oa_followers",
		"description": "List followers of the connected Zalo Official Account with pagination. Returns user IDs, display names, and avatars. Use these OA user IDs (not phone numbers) to send Zalo OA messages. CS messages can only be sent to users who interacted within 7 days.",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"offset": map[string]any{
					"type":        "integer",
					"description": "Pagination offset (default 0). Use to get next page.",
				},
				"count": map[string]any{
					"type":        "integer",
					"description": "Number of followers per page (default 50, max 50).",
				},
			},
		},
	}
}

func ListChannelsDefinition() map[string]any {
	return map[string]any{
		"name":        "list_channels",
		"description": "List all configured messaging channels in the workspace. Shows channel type, name, health status. Call this before send_channel_message to see what channels are available.",
		"input_schema": map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		},
	}
}
