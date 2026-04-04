# Research: BPMS AI-Core Platform

**Branch**: `009-ai-core-metadata` | **Date**: 2026-04-04

## R1: Translation Fetch Strategy at Page Load

**Decision**: Fetch all translations for the active language as a single flat map on app init, cache in localStorage keyed by `bpms_translations_{lang}_{version}`.

**Rationale**: Current i18n loads ~80 keys from static JSON. Dynamic i18n will grow to ~500-2000 keys. A single fetch of 2000 key-value pairs is ~50-100KB JSON, well within acceptable payload. Caching by metadata_version means the fetch only happens on first load or after schema changes.

**Alternatives considered**:
- Per-module lazy loading: Adds complexity for marginal benefit at <10K keys. Rejected.
- Service worker cache: Adds PWA dependency. localStorage is simpler and already used for locale preference. Rejected.
- IndexedDB: Overkill for flat key-value map. Rejected.

## R2: AI Auto-Translation Implementation

**Decision**: Use the same LLM endpoint (OpenAI-compatible API, currently Gemini 2.5 Pro) that powers the AI chatbot. Batch translations in groups of 50 keys per LLM call with a structured JSON output format.

**Rationale**: No additional service dependency. The LLM already handles multilingual content in chat responses. Batching 50 keys per call keeps token usage reasonable (~2000 tokens per batch) while completing 200+ keys in 4-5 API calls (~15-30 seconds).

**Alternatives considered**:
- Google Cloud Translation API: Better translation quality for rare languages, but adds dependency and cost. Can be added later as a provider option. Rejected for v1.
- DeepL API: Same concern — additional service. Rejected for v1.
- Pre-computed translations shipped with modules: Doesn't support adding new languages dynamically. Rejected.

**Translation prompt strategy**:
```
Translate the following UI strings from English to {target_language}.
Context: Business process management software.
Domain terms: {glossary entries for this language}
Return JSON: {"key": "translated_value", ...}
Preserve placeholders like {{variable}} exactly as-is.
```

## R3: Navigation Metadata Table Design

**Decision**: Single `metadata.navigation_item` table with parent_id for nesting. Module installer writes nav items on install, deletes on uninstall. Core nav items (Dashboard, Tasks, Workflows, Settings) are seeded in migration.

**Rationale**: Current Layout.tsx has a mix of hardcoded static items and dynamic module groups. Moving all items to a single table unifies the pattern. Parent-child relationships handle module grouping (module name is a parent nav item, objects are children).

**Alternatives considered**:
- Keep hardcoded core items + only dynamic module items: Easier migration but violates "100% metadata" goal. Rejected.
- Two tables (nav_group + nav_item): Over-normalized for the current need. Parent_id self-reference is sufficient. Rejected.

## R4: Settings Metadata vs Current Implementation

**Decision**: Create `metadata.setting_definition` (schema) + `metadata.setting_value` (data) tables. Migrate existing workspace settings (timezone, currency, date_format from migration 014) to the new tables. Settings UI renders dynamically from definitions.

**Rationale**: Current SettingsWorkspacePage.tsx has hardcoded TIMEZONES (24), CURRENCIES (12), DATE_FORMATS (3) arrays. Moving these to setting definitions with `type: "select"` and `options` JSON enables modules to register their own settings without UI code changes.

**Alternatives considered**:
- Keep existing settings table + add definition layer: Creates two sources of truth. Rejected.
- JSON blob per workspace: Loses typed validation and UI generation capability. Rejected.

## R5: AI Tool Expansion Architecture

**Decision**: Keep the existing `ToolExecutor` interface and `ToolRegistry` pattern. Add new tool files organized by domain (schema_ops, workflow_compose, navigation, i18n, settings, data_ops). Register all tools in main.go.

**Rationale**: The existing pattern is clean and extensible. Each tool is a separate file with a Definition function and Executor struct. No need for a plugin system at this scale (25-30 tools).

**Alternatives considered**:
- Auto-discovery of tools via Go reflection: Adds magic, harder to debug. Rejected.
- Tool categories with middleware: Premature abstraction. The flat registry works fine. Rejected.

## R6: Module Manifest Extension for Navigation + Settings + Translations

**Decision**: Extend the manifest.json format with three new optional arrays: `navigation`, `settings`, and `translations`. Existing manifests without these fields continue to work (backward compatible). Module installer processes new arrays during Install().

**Rationale**: Navigation items, settings, and base translations are module-specific and should ship with the module. The manifest is already the central definition — extending it keeps everything in one place.

**Manifest extension example**:
```json
{
  "navigation": [
    { "key": "crm", "label": "CRM", "icon": "M12...", "order": 100, "role": "member" },
    { "key": "crm.people", "label": "People", "icon": "M12...", "route": "/objects/people", "parent": "crm", "order": 1 }
  ],
  "settings": [
    { "key": "crm.pipeline_stages", "label": "Pipeline Stages", "type": "json", "default": "[...]", "category": "crm" }
  ],
  "translations": {
    "en": { "crm.object.person": "Person", "crm.field.firstName": "First Name" },
    "vi": { "crm.object.person": "Người liên hệ", "crm.field.firstName": "Tên" }
  }
}
```

## R7: Rollback Strategy for AI Schema Changes

**Decision**: Create a `metadata.schema_change_log` table that records every AI-initiated schema change (object created, field added, field modified, field removed) with a `rollback_sql` column containing the reverse DDL. Undo executes the rollback SQL in reverse order.

**Rationale**: AI schema changes are the highest-risk AI operation. A dedicated change log with pre-computed rollback SQL enables one-click undo without complex state diffing.

**Alternatives considered**:
- Full schema snapshot before/after: Storage-heavy, complex diff. Rejected.
- Soft-delete only (mark as inactive): Doesn't handle DDL changes (column type changes). Rejected.

## R8: Language Direction (RTL) Support Scope

**Decision**: Store `direction` field on language record. Apply `dir="rtl"` attribute on the `<html>` element when active language is RTL. Use CSS logical properties (`margin-inline-start` instead of `margin-left`) in new components only. Full sidebar mirroring is out of scope.

**Rationale**: Supporting Arabic/Hebrew text direction is straightforward with the `dir` attribute. Full layout mirroring requires CSS refactoring across all components — too much scope for this feature.

**Alternatives considered**:
- Full RTL layout mirroring: Requires refactoring all CSS to logical properties. Out of scope. Deferred.
- No RTL support: Limits market reach. At minimum, store the direction metadata for future use. Rejected.
