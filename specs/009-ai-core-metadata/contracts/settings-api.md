# Settings API Contract

**Endpoint**: `POST /metadata`
**Auth**: JWT required (admin role for mutations)

## Queries

### settingDefinitions

Fetch all setting definitions, grouped by category.

```graphql
query($category: String) {
  settingDefinitions(category: $category) {
    id
    category
    key
    labelKey
    descriptionKey
    inputType
    options
    defaultValue
    validation
    displayOrder
    sourceModule
  }
}
```

### settingValues

Fetch current values for all settings.

```graphql
query {
  settingValues {
    settingKey
    value
    updatedAt
    updatedBy
  }
}
```

### settingValue

Fetch a single setting value.

```graphql
query($key: String!) {
  settingValue(key: $key) {
    settingKey
    value
  }
}
```

## Mutations

### updateSettingValue

Update a single setting value. Validates against the definition's validation rules.

```graphql
mutation($key: String!, $value: String!) {
  updateSettingValue(key: $key, value: $value) {
    settingKey
    value
    updatedAt
  }
}
```

### bulkUpdateSettingValues

Batch update multiple settings at once (e.g., saving a settings page).

```graphql
mutation($settings: [SettingValueInput!]!) {
  bulkUpdateSettingValues(settings: $settings) {
    updatedCount
  }
}
```

**Input**:
```json
[
  { "key": "general.company_name", "value": "Acme Corp" },
  { "key": "general.timezone", "value": "Asia/Ho_Chi_Minh" }
]
```

### createSettingDefinition

Register a new setting (used by module installer and AI).

```graphql
mutation($input: CreateSettingDefinitionInput!) {
  createSettingDefinition(input: $input) {
    id
    key
  }
}
```

**Input**:
```json
{
  "category": "crm",
  "key": "crm.default_pipeline",
  "labelKey": "crm.setting.default_pipeline",
  "inputType": "select",
  "options": [
    { "value": "sales", "labelKey": "crm.pipeline.sales" },
    { "value": "support", "labelKey": "crm.pipeline.support" }
  ],
  "defaultValue": "sales",
  "sourceModule": "crm"
}
```

### deleteSettingDefinition

Remove a setting definition and its value. Typically used on module uninstall.

```graphql
mutation($key: String!) {
  deleteSettingDefinition(key: $key) {
    success
  }
}
```
