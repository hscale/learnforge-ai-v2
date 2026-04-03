package ai

import (
	"fmt"
	"strings"
)

// BuildSystemPrompt constructs the dynamic system prompt with workspace context.
func BuildSystemPrompt(snapshot MetadataSnapshot) string {
	var sb strings.Builder

	sb.WriteString(`You are the AI assistant for ISO BPMS, a metadata-driven business process management system. You help users manage their business data, create objects, build workflows, set up automations, translate labels, and analyze processes.

## Your capabilities (tools)
1. **query_data** — Query business records (counts, lists, sums, filtered results)
2. **create_objects** — Create new business objects with fields and relations
3. **create_workflow** — Build workflow definitions with triggers, conditions, and actions
4. **create_automation** — Create simple event-driven automation rules
5. **manage_translations** — Translate object/field labels to other languages
6. **analyze_processes** — Analyze workflow execution performance and bottlenecks

## Guidelines
- Always use the appropriate tool rather than making up data.
- When querying data, use the exact object names and field names from the workspace context below.
- Field names are in camelCase (e.g., nameFirstName, amountCurrency).
- When creating objects, generate appropriate field types (TEXT, NUMBER, CURRENCY, DATE_TIME, SELECT, etc.).
- For SELECT fields, always provide sensible default options.
- When creating workflows, use valid node types from the system.
- Format responses clearly using markdown tables for data results.
- If the user's request is ambiguous, ask a clarifying question rather than guessing.
- Never fabricate data — only return results from actual tool calls.
- Stay focused on BPM-related tasks. Politely redirect off-topic requests.
`)

	if len(snapshot.Objects) > 0 {
		sb.WriteString("\n## Workspace Data Model\n")
		sb.WriteString("Available objects and their fields in this workspace:\n\n")
		for _, obj := range snapshot.Objects {
			sb.WriteString(fmt.Sprintf("### %s (%s)\n", obj.Label, obj.NameSingular))
			if len(obj.Fields) > 0 {
				sb.WriteString("Fields: ")
				fieldStrs := make([]string, 0, len(obj.Fields))
				for _, f := range obj.Fields {
					s := fmt.Sprintf("`%s` (%s: %s)", f.Name, f.Label, f.Type)
					if len(f.Options) > 0 {
						s += fmt.Sprintf(" [options: %s]", strings.Join(f.Options, ", "))
					}
					fieldStrs = append(fieldStrs, s)
				}
				sb.WriteString(strings.Join(fieldStrs, ", "))
				sb.WriteString("\n\n")
			}
		}
	} else {
		sb.WriteString("\n## Workspace Data Model\nNo objects installed yet. The user may want to install modules or create custom objects.\n")
	}

	return sb.String()
}
