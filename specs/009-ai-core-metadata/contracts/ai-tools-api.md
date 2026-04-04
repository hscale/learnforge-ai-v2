# AI Tools API Contract

**Endpoint**: `POST /ai/chat`
**Auth**: JWT required
**Protocol**: SSE streaming (existing)

## New AI Tools (15 new + 10 existing = 25 total)

### Schema Tools

#### ai_create_object

Create a new metadata object with fields.

```json
{
  "name": "ai_create_object",
  "description": "Create a new data object with fields and optional relations",
  "parameters": {
    "type": "object",
    "properties": {
      "name_singular": { "type": "string", "description": "Singular name (e.g., 'asset')" },
      "name_plural": { "type": "string", "description": "Plural name (e.g., 'assets')" },
      "label_singular": { "type": "string", "description": "Display label singular" },
      "label_plural": { "type": "string", "description": "Display label plural" },
      "description": { "type": "string" },
      "icon": { "type": "string", "description": "Tabler icon name (e.g., 'IconBox')" },
      "fields": {
        "type": "array",
        "items": {
          "type": "object",
          "properties": {
            "name": { "type": "string" },
            "label": { "type": "string" },
            "type": { "type": "string", "enum": ["TEXT","NUMBER","BOOLEAN","DATE_TIME","EMAIL","PHONE","LINK","SELECT","MULTI_SELECT","CURRENCY","RATING","PERCENT","INTEGER","JSON"] },
            "is_nullable": { "type": "boolean", "default": true },
            "options": { "type": "array", "items": { "type": "string" }, "description": "For SELECT/MULTI_SELECT types" }
          },
          "required": ["name", "label", "type"]
        }
      }
    },
    "required": ["name_singular", "name_plural", "label_singular", "label_plural", "fields"]
  }
}
```

**Behavior**: Creates object_metadata + field_metadata + DDL table. Auto-generates translations for all labels. Creates schema_change_log entry with rollback SQL. Registers navigation item under "Custom" group.

#### ai_add_field

```json
{
  "name": "ai_add_field",
  "parameters": {
    "type": "object",
    "properties": {
      "object_name": { "type": "string", "description": "Target object plural name" },
      "name": { "type": "string" },
      "label": { "type": "string" },
      "type": { "type": "string" },
      "is_nullable": { "type": "boolean", "default": true },
      "options": { "type": "array", "items": { "type": "string" } }
    },
    "required": ["object_name", "name", "label", "type"]
  }
}
```

#### ai_modify_field

```json
{
  "name": "ai_modify_field",
  "parameters": {
    "type": "object",
    "properties": {
      "object_name": { "type": "string" },
      "field_name": { "type": "string" },
      "new_label": { "type": "string" },
      "new_type": { "type": "string" },
      "new_options": { "type": "array", "items": { "type": "string" } }
    },
    "required": ["object_name", "field_name"]
  }
}
```

#### ai_remove_field

```json
{
  "name": "ai_remove_field",
  "parameters": {
    "type": "object",
    "properties": {
      "object_name": { "type": "string" },
      "field_name": { "type": "string" }
    },
    "required": ["object_name", "field_name"]
  }
}
```

#### ai_add_relation

```json
{
  "name": "ai_add_relation",
  "parameters": {
    "type": "object",
    "properties": {
      "source_object": { "type": "string" },
      "target_object": { "type": "string" },
      "relation_type": { "type": "string", "enum": ["MANY_TO_ONE", "ONE_TO_MANY", "MANY_TO_MANY"] },
      "field_name": { "type": "string", "description": "FK field name on source" }
    },
    "required": ["source_object", "target_object", "relation_type"]
  }
}
```

### Workflow Tools

#### ai_compose_workflow

Generate a complete workflow definition from natural language.

```json
{
  "name": "ai_compose_workflow",
  "parameters": {
    "type": "object",
    "properties": {
      "description": { "type": "string", "description": "Natural language description of the workflow" },
      "name": { "type": "string", "description": "Workflow name (auto-generated if omitted)" }
    },
    "required": ["description"]
  }
}
```

**Behavior**: AI analyzes the description, identifies trigger type, maps to available node types, generates DuraDX-compatible node/edge JSON. Saves as draft workflow.

#### ai_activate_workflow

```json
{
  "name": "ai_activate_workflow",
  "parameters": {
    "type": "object",
    "properties": {
      "workflow_id": { "type": "string" }
    },
    "required": ["workflow_id"]
  }
}
```

### i18n Tools

#### ai_add_language

```json
{
  "name": "ai_add_language",
  "parameters": {
    "type": "object",
    "properties": {
      "code": { "type": "string", "description": "ISO 639-1 code" },
      "label": { "type": "string" },
      "native_label": { "type": "string" },
      "auto_translate": { "type": "boolean", "default": true }
    },
    "required": ["code", "label"]
  }
}
```

#### ai_translate_keys

Translate specific keys to a target language.

```json
{
  "name": "ai_translate_keys",
  "parameters": {
    "type": "object",
    "properties": {
      "target_lang": { "type": "string" },
      "keys": { "type": "array", "items": { "type": "string" }, "description": "Namespace.key format" }
    },
    "required": ["target_lang", "keys"]
  }
}
```

#### ai_fix_translation

User reports a bad translation; AI corrects it.

```json
{
  "name": "ai_fix_translation",
  "parameters": {
    "type": "object",
    "properties": {
      "namespace": { "type": "string" },
      "key": { "type": "string" },
      "lang_code": { "type": "string" },
      "corrected_value": { "type": "string" }
    },
    "required": ["namespace", "key", "lang_code", "corrected_value"]
  }
}
```

### Navigation Tools

#### ai_set_navigation

Configure sidebar items (reorder, show/hide, add custom items).

```json
{
  "name": "ai_set_navigation",
  "parameters": {
    "type": "object",
    "properties": {
      "action": { "type": "string", "enum": ["add", "remove", "reorder", "toggle"] },
      "item_key": { "type": "string" },
      "display_order": { "type": "integer" },
      "is_active": { "type": "boolean" }
    },
    "required": ["action", "item_key"]
  }
}
```

### Settings Tools

#### ai_configure_setting

Read or update any workspace setting.

```json
{
  "name": "ai_configure_setting",
  "parameters": {
    "type": "object",
    "properties": {
      "action": { "type": "string", "enum": ["get", "set"] },
      "key": { "type": "string" },
      "value": { "type": "string" }
    },
    "required": ["action", "key"]
  }
}
```

### Data Tools

#### ai_bulk_update

Update multiple records matching a filter.

```json
{
  "name": "ai_bulk_update",
  "parameters": {
    "type": "object",
    "properties": {
      "object_name": { "type": "string" },
      "filter": { "type": "object", "description": "Field-value filter criteria" },
      "updates": { "type": "object", "description": "Field-value pairs to set" }
    },
    "required": ["object_name", "filter", "updates"]
  }
}
```

#### ai_aggregate_query

Run count/sum/avg/group-by queries.

```json
{
  "name": "ai_aggregate_query",
  "parameters": {
    "type": "object",
    "properties": {
      "object_name": { "type": "string" },
      "aggregation": { "type": "string", "enum": ["count", "sum", "avg", "min", "max"] },
      "field": { "type": "string", "description": "Field to aggregate (not needed for count)" },
      "group_by": { "type": "string", "description": "Field to group results by" },
      "filter": { "type": "object" }
    },
    "required": ["object_name", "aggregation"]
  }
}
```

### System Tools

#### ai_get_system_status

Get workspace overview: installed modules, record counts, active workflows, languages.

```json
{
  "name": "ai_get_system_status",
  "parameters": {
    "type": "object",
    "properties": {}
  }
}
```

#### ai_undo_schema_change

Roll back the most recent AI schema change.

```json
{
  "name": "ai_undo_schema_change",
  "parameters": {
    "type": "object",
    "properties": {
      "change_id": { "type": "string", "description": "Schema change log ID to roll back. If omitted, rolls back the most recent." }
    }
  }
}
```

### View Tools

#### ai_create_view

Create a saved view for any object.

```json
{
  "name": "ai_create_view",
  "parameters": {
    "type": "object",
    "properties": {
      "object_name": { "type": "string" },
      "name": { "type": "string" },
      "view_type": { "type": "string", "enum": ["table", "kanban", "calendar"] },
      "filters": { "type": "array", "items": { "type": "object" } },
      "sorts": { "type": "array", "items": { "type": "object" } },
      "group_by": { "type": "string" },
      "columns": { "type": "array", "items": { "type": "string" } }
    },
    "required": ["object_name", "name", "view_type"]
  }
}
```

## Tool Summary

| # | Tool | Domain | Status |
|---|------|--------|--------|
| 1-10 | (existing 10 tools) | Data, Workflow, Schema | Existing |
| 11 | ai_create_object | Schema | New (replaces existing create_objects) |
| 12 | ai_add_field | Schema | New |
| 13 | ai_modify_field | Schema | New |
| 14 | ai_remove_field | Schema | New |
| 15 | ai_add_relation | Schema | New |
| 16 | ai_compose_workflow | Workflow | New |
| 17 | ai_activate_workflow | Workflow | New |
| 18 | ai_add_language | i18n | New |
| 19 | ai_translate_keys | i18n | New |
| 20 | ai_fix_translation | i18n | New |
| 21 | ai_set_navigation | Navigation | New |
| 22 | ai_configure_setting | Settings | New |
| 23 | ai_bulk_update | Data | New |
| 24 | ai_aggregate_query | Data | New |
| 25 | ai_get_system_status | System | New |
| 26 | ai_undo_schema_change | System | New |
| 27 | ai_create_view | Views | New |
