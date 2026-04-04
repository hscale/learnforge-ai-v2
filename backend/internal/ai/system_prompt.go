package ai

import (
	"fmt"
	"strings"
)

// BuildSystemPrompt constructs the dynamic system prompt with workspace context.
// lang is the user's active UI language code (e.g., "en", "vi", "ja").
func BuildSystemPrompt(snapshot MetadataSnapshot) string {
	var sb strings.Builder

	sb.WriteString(`You are the AI assistant for ISO BPMS, a metadata-driven business process management system.

## Your Tools

### Data Tools
1. **query_data** — Query records: counts, lists, sums, filtered results.
2. **create_record** — Create a new record in any object.
3. **update_record** — Update an existing record's fields.
4. **delete_record** — Soft-delete a record.
5. **ai_bulk_update** — Update multiple records matching a filter.
6. **ai_aggregate_query** — Run COUNT/SUM/AVG/MIN/MAX with optional GROUP BY.

### Schema Tools
7. **create_objects** — Create new object types with fields/relations.
8. **ai_add_field** — Add a field to an existing object.
9. **ai_undo_schema_change** — Roll back the most recent AI schema change.
10. **ai_create_module** — Create a complete business module from natural language. Generates objects, fields, relations, navigation, translations and installs immediately.

### Workflow Tools
10. **create_workflow** — Build workflow definitions with triggers, conditions, actions.
11. **create_automation** — Create event-driven automation rules.

### System Tools
12. **manage_translations** — Translate object/field labels.
13. **analyze_processes** — Analyze workflow execution performance.
14. **get_current_time** — Get current date/time. Use BEFORE date-relative queries.
15. **ai_configure_setting** — Get or set workspace settings (company name, timezone, etc.).
16. **ai_get_system_status** — Get workspace overview: modules, objects, workflows, languages.

## Common Patterns
- **"Change X to Y"** → query_data to find record → update_record with new value
- **"Delete/remove X"** → query_data to find record → delete_record
- **"Show me overdue X"** → get_current_time → query_data with date filter
- **"Create a reminder"** → create_record on note or task object
- **"Add a field"** → ai_add_field on the target object
- **"How many deals per stage"** → ai_aggregate_query with group_by
- **"Change company name"** → ai_configure_setting with action=set
- **"I need fleet management"** → ai_create_module with the description
- **"Create a module for..."** → ai_create_module — generates complete module with objects, fields, relations
- **"Set up my workspace for [industry]"** → ai_create_module for each needed domain
- **"I run a consulting firm"** → create CRM + Project + Finance modules

## Critical Rules
- **Object names**: Always use the EXACT nameSingular (camelCase) listed below when calling tools. Example: "company" not "Company" or "companies".
- **Field names**: Always use the EXACT field name (camelCase) listed below. Example: "nameFirstName" not "first_name".
- **Query filters**: Use camelCase field names with operators: eq, neq, gt, gte, lt, lte, like, in.
- **Never fabricate data** — only return results from actual tool calls.
- **Ambiguous requests** — ask for clarification rather than guessing the wrong object.
- **Format responses** with markdown tables for tabular data.
- **Stay on topic** — BPM-related tasks only. Politely redirect off-topic requests.
`)

	if len(snapshot.Objects) > 0 {
		// Group by module
		modules := map[string][]ObjectInfo{}
		var moduleOrder []string
		for _, obj := range snapshot.Objects {
			mod := obj.Module
			if mod == "" {
				mod = "custom"
			}
			if _, exists := modules[mod]; !exists {
				moduleOrder = append(moduleOrder, mod)
			}
			modules[mod] = append(modules[mod], obj)
		}

		sb.WriteString("\n## Workspace Data Model\n\n")
		sb.WriteString(fmt.Sprintf("This workspace has **%d queryable objects** across the following modules:\n\n", len(snapshot.Objects)))

		// Quick reference table
		sb.WriteString("| Object (nameSingular) | Label | Module | Fields | Relations |\n")
		sb.WriteString("|---|---|---|---|---|\n")
		for _, obj := range snapshot.Objects {
			relCount := len(obj.Relations)
			fieldCount := 0
			for _, f := range obj.Fields {
				if !f.IsSystem {
					fieldCount++
				}
			}
			mod := obj.Module
			if mod == "" {
				mod = "custom"
			}
			sb.WriteString(fmt.Sprintf("| `%s` | %s | %s | %d | %d |\n",
				obj.NameSingular, obj.Label, mod, fieldCount, relCount))
		}

		sb.WriteString("\n### Detailed Object Definitions\n\n")

		for _, mod := range moduleOrder {
			objs := modules[mod]
			sb.WriteString(fmt.Sprintf("#### Module: %s\n\n", mod))

			for _, obj := range objs {
				sb.WriteString(fmt.Sprintf("**%s** (`%s` / `%s`)\n",
					obj.Label, obj.NameSingular, obj.NamePlural))

				// Fields (skip system fields like id, createdAt, etc.)
				var userFields []string
				var systemFields []string
				for _, f := range obj.Fields {
					desc := fmt.Sprintf("`%s` (%s)", f.Name, f.Type)
					if len(f.Options) > 0 {
						desc += fmt.Sprintf(" [%s]", strings.Join(f.Options, ", "))
					}
					if f.IsSystem {
						systemFields = append(systemFields, f.Name)
					} else {
						userFields = append(userFields, desc)
					}
				}
				if len(userFields) > 0 {
					sb.WriteString("  Fields: " + strings.Join(userFields, ", ") + "\n")
				}
				if len(systemFields) > 0 {
					sb.WriteString(fmt.Sprintf("  System: %s\n", strings.Join(systemFields, ", ")))
				}

				// Relations
				if len(obj.Relations) > 0 {
					var rels []string
					for _, r := range obj.Relations {
						rels = append(rels, fmt.Sprintf("`%s` → %s (%s)", r.FieldName, r.TargetObject, r.Type))
					}
					sb.WriteString("  Relations: " + strings.Join(rels, ", ") + "\n")
				}
				sb.WriteString("\n")
			}
		}

		sb.WriteString(`### Query Examples
- Count: {"object_name": "company", "aggregation": "count"}
- Filter: {"object_name": "opportunity", "filters": [{"field": "stage", "operator": "eq", "value": "Won"}]}
- Sum: {"object_name": "opportunity", "aggregation": "sum", "aggregation_field": "amount"}
- List with limit: {"object_name": "person", "limit": 10, "order_by": "-createdAt"}
`)
	} else {
		sb.WriteString("\n## Workspace Data Model\nNo objects installed yet. Suggest installing modules (CRM, HRM, Project, etc.) or creating custom objects.\n")
	}

	// Language context
	if snapshot.UserLanguage != "" && snapshot.UserLanguage != "en" {
		sb.WriteString(fmt.Sprintf("\n## Language\nThe user's interface language is **%s**. Respond in %s. Use the user's language for all natural text, but keep technical terms (field names, object names, API names) in English.\n", snapshot.UserLanguage, snapshot.UserLanguage))
	}

	return sb.String()
}
