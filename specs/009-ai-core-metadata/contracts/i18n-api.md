# i18n API Contract

**Endpoint**: `POST /metadata`
**Auth**: JWT required

## Queries

### languages

Fetch all languages for the current workspace.

```graphql
query {
  languages {
    id
    code
    label
    nativeLabel
    direction
    isDefault
    isActive
  }
}
```

### translations

Fetch all translations for a specific language. Used by frontend on app init.

```graphql
query($langCode: String!, $namespace: String) {
  translations(langCode: $langCode, namespace: $namespace) {
    namespace
    key
    value
    source
    isVerified
  }
}
```

**Optimization**: When `namespace` is omitted, returns all translations for the language as a flat map. Frontend caches this in localStorage.

### translationsFlatMap

Convenience query that returns translations as a single JSON object for direct use by `t()` function.

```graphql
query($langCode: String!) {
  translationsFlatMap(langCode: $langCode)
}
```

**Response**: `data.translationsFlatMap` — `{"core.nav.dashboard": "Dashboard", "crm.field.email": "Email", ...}`

### translationStats

Overview of translation coverage per language.

```graphql
query {
  translationStats {
    langCode
    totalKeys
    translatedKeys
    verifiedKeys
    coveragePercent
  }
}
```

## Mutations

### addLanguage

Add a new language and optionally trigger AI auto-translation.

```graphql
mutation($input: AddLanguageInput!) {
  addLanguage(input: $input) {
    id
    code
    label
    autoTranslateStatus
  }
}
```

**Input**:
```json
{
  "code": "ja",
  "label": "Japanese",
  "nativeLabel": "日本語",
  "direction": "ltr",
  "autoTranslate": true
}
```

When `autoTranslate: true`, the backend queues a batch translation job. The response includes `autoTranslateStatus: "in_progress"`. Frontend polls or receives SSE notification on completion.

### updateLanguage

```graphql
mutation($id: ID!, $input: UpdateLanguageInput!) {
  updateLanguage(id: $id, input: $input) {
    id
    isDefault
    isActive
  }
}
```

### removeLanguage

```graphql
mutation($id: ID!) {
  removeLanguage(id: $id) {
    success
    deletedTranslationCount
  }
}
```

Removes language record and all associated translations. Cannot remove the default language.

### upsertTranslation

Create or update a single translation. Used by human reviewers.

```graphql
mutation($input: UpsertTranslationInput!) {
  upsertTranslation(input: $input) {
    namespace
    key
    langCode
    value
    source
    isVerified
  }
}
```

**Input**:
```json
{
  "namespace": "crm",
  "key": "field.email",
  "langCode": "vi",
  "value": "Email",
  "isVerified": true
}
```

Sets `source: "human"` and `isVerified: true` when a human edits.

### bulkUpsertTranslations

Batch create/update translations. Used by module installer and AI auto-translate.

```graphql
mutation($langCode: String!, $translations: [TranslationInput!]!, $source: String!) {
  bulkUpsertTranslations(langCode: $langCode, translations: $translations, source: $source) {
    insertedCount
    updatedCount
    skippedCount
  }
}
```

**Behavior**: Skips records where `is_verified = true` when `source = "ai"` (never overwrite human-verified).

### triggerAutoTranslate

Re-run AI translation for a specific language (for new keys or retry after failure).

```graphql
mutation($langCode: String!) {
  triggerAutoTranslate(langCode: $langCode) {
    status
    keysToTranslate
  }
}
```
