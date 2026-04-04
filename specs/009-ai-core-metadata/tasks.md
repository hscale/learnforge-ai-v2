# Tasks: BPMS AI-Core Platform

**Input**: Design documents from `/specs/009-ai-core-metadata/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Database migration and new Go service packages

- [x] T001 Create migration file `backend/internal/migration/migrations/016_ai_core_metadata.sql` with all 6 new tables (navigation_item, language, translation, setting_definition, setting_value, schema_change_log) per data-model.md, including indexes on (workspace_id, key) columns and unique constraints
- [x] T000 Add seed data to migration: insert core navigation items (Dashboard, My Tasks, Pending Approvals, Workflows, Settings, Data Model, Modules, Workspace, Account, Members, Appearance) for each existing workspace using a DO block that iterates workspaces
- [x] T000 Add seed data to migration: insert default languages (English as default, Vietnamese) for each existing workspace
- [x] T000 Add seed data to migration: insert core setting definitions (general.company_name, general.timezone, general.currency, general.date_format, appearance.theme, appearance.language) with input_type, options, and default_value for each existing workspace
- [x] T000 Create i18n seed script `backend/internal/migration/seed_translations.go` that reads `app/src/i18n/en.json` and `app/src/i18n/vi.json`, maps flat keys to namespaced keys (e.g., "dashboard" → "core.nav.dashboard"), and inserts into metadata.translation with source='seed' for each workspace

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Backend services that ALL user stories depend on — navigation, i18n, and settings CRUD

**CRITICAL**: No user story work can begin until this phase is complete

- [x] T000 [P] Create navigation service `backend/internal/navigation/service.go` with NavigationService struct: List(workspaceID, role) → []NavigationItem, Create(item), Update(id, item), Delete(id), Reorder(items []OrderInput), DeleteByModule(workspaceID, moduleName) — all using pgx parameterized queries
- [x] T000 [P] Create i18n service `backend/internal/i18n/service.go` with I18nService struct: ListLanguages(workspaceID), AddLanguage(lang), UpdateLanguage(id, lang), RemoveLanguage(id), GetTranslationsFlatMap(workspaceID, langCode) → map[string]string, UpsertTranslation(t), BulkUpsertTranslations(langCode, translations, source) with skip-if-verified logic, GetTranslationStats(workspaceID)
- [x] T000 [P] Create setting service `backend/internal/setting/service.go` with SettingService struct: ListDefinitions(workspaceID, category), GetValue(workspaceID, key), UpdateValue(workspaceID, key, value, userID) with validation against definition rules, BulkUpdateValues(settings), CreateDefinition(def), DeleteDefinition(key), DeleteByModule(workspaceID, moduleName)
- [x] T000 Extend metadata handler `backend/internal/graphql/metadata_handler.go` — add routing for navigation queries/mutations (navigationItems, createNavigationItem, updateNavigationItem, deleteNavigationItem, reorderNavigationItems) per contracts/navigation-api.md
- [ ] T010 Extend metadata handler `backend/internal/graphql/metadata_handler.go` — add routing for i18n queries/mutations (languages, translations, translationsFlatMap, translationStats, addLanguage, updateLanguage, removeLanguage, upsertTranslation, bulkUpsertTranslations, triggerAutoTranslate) per contracts/i18n-api.md
- [ ] T011 Extend metadata handler `backend/internal/graphql/metadata_handler.go` — add routing for settings queries/mutations (settingDefinitions, settingValues, settingValue, updateSettingValue, bulkUpdateSettingValues, createSettingDefinition, deleteSettingDefinition) per contracts/settings-api.md
- [ ] T012 Wire new services in `backend/cmd/api/main.go` — instantiate NavigationService, I18nService, SettingService with pool, pass to metadata handler
- [ ] T013 Extend module installer `backend/internal/module/registry.go` — in Install() method, after creating objects/fields/relations, process manifest.navigation array → insert navigation_item records, process manifest.translations object → bulk insert translation records, process manifest.settings array → insert setting_definition records
- [ ] T014 Extend module installer `backend/internal/module/registry.go` — in Uninstall() method (if exists) or add cleanup logic, call navigationService.DeleteByModule() and settingService.DeleteByModule() to remove module-specific records
- [ ] T015 Update CRM module manifest `backend/internal/module/modules/crm/manifest.json` — add navigation array with CRM group item + child items (People, Companies, Opportunities, Tasks, Notes) with icons, routes, and display_order; add translations object with en/vi labels for all CRM objects and fields

**Checkpoint**: Backend APIs for navigation, i18n, and settings are functional. Module install auto-registers nav items + translations.

---

## Phase 3: User Story 1 - Dynamic Navigation from Metadata (Priority: P1) MVP

**Goal**: Sidebar renders entirely from navigation metadata. Module install auto-populates sidebar. Role-based filtering works.

**Independent Test**: Install a module → new sidebar items appear. Change role → admin items hidden. Reorder items → sidebar updates.

### Implementation for User Story 1

- [ ] T016 [US1] Rewrite sidebar in `app/src/components/Layout.tsx` — replace hardcoded MODULE_ORDER, MODULE_LABELS, ICON_MAP, OTHER_NAV arrays with a single fetch to `/metadata` for navigationItems query. Build tree from flat list using parentId. Render groups (items with children) as collapsible sections, leaf items as nav links. Preserve existing visual styling (CSS classes, icons).
- [ ] T017 [US1] Update sidebar in `app/src/components/Layout.tsx` — filter navigation items by role: compare item.roleFilter against user's workspace role from auth context. Hide items where user role is insufficient (e.g., viewer cannot see admin items).
- [ ] T018 [US1] Add navigation item reordering in `app/src/components/Layout.tsx` — implement drag-drop reorder for nav items within a group using HTML5 Drag API (existing pattern from column reorder). On drop, call reorderNavigationItems mutation on /metadata.
- [ ] T019 [US1] Update all 9 module manifests (`backend/internal/module/modules/*/manifest.json`) — add navigation array with module group item + child object items with correct icons (SVG paths from existing ICON_MAP), routes (/objects/{plural}), and display_order following existing module order

**Checkpoint**: Sidebar is 100% metadata-driven. No hardcoded navigation items remain in Layout.tsx.

---

## Phase 4: User Story 2 - Dynamic i18n with AI Auto-Translation (Priority: P1)

**Goal**: All UI strings served from DB translations. New languages can be added with AI auto-translate. Human review UI for translations.

**Independent Test**: Add Japanese language → all strings auto-translated → switch to Japanese → entire UI displays in Japanese.

### Implementation for User Story 2

- [ ] T020 [US2] Create AI auto-translate service `backend/internal/i18n/auto_translate.go` — AutoTranslateService struct with BatchTranslate(workspaceID, targetLangCode, keys []TranslationKey) method. Batches 50 keys per LLM call using existing AI chat LLM endpoint (OpenAI-compatible). Prompt includes domain context and glossary. Returns translated map. Skips verified keys.
- [ ] T021 [US2] Integrate auto-translate into AddLanguage flow in `backend/internal/i18n/service.go` — when a new language is added with autoTranslate=true, fetch all English translations for the workspace, call AutoTranslateService.BatchTranslate, bulk-insert results with source='ai'. Run asynchronously (goroutine) and return status.
- [ ] T022 [US2] Integrate auto-translate into module install in `backend/internal/module/registry.go` — after inserting English translations from manifest, for each active non-English language, call AutoTranslateService.BatchTranslate for the new keys only
- [ ] T023 [US2] Rewrite `app/src/hooks/useLocale.tsx` — replace static JSON import with fetch from `/metadata` translationsFlatMap query. Cache in localStorage keyed by `bpms_i18n_{langCode}_{metadataVersion}`. On language change, fetch new translations. Fallback chain: translation map → key name. Export same t(key) API for backward compatibility.
- [ ] T024 [US2] Fetch available languages in `app/src/hooks/useLocale.tsx` — add languages query to useLocale hook. Expose `languages` array and `setLocale(code)` to language picker. Update locale picker in Layout.tsx topbar to render dynamically from languages list (not hardcoded EN/VI toggle).
- [ ] T025 [US2] Create language settings page `app/src/pages/LanguageSettingsPage.tsx` — list all languages with code, label, nativeLabel, isDefault, isActive status. Add language button opens form (code, label, nativeLabel, direction, autoTranslate checkbox). Remove language button with confirmation. Set default language. Route: /settings/languages.
- [ ] T026 [US2] Create translation manager component `app/src/components/TranslationManager.tsx` — table of translations filterable by namespace and language. Columns: namespace, key, value, source badge (ai/human/seed), verified checkbox. Inline edit for value field (click to edit). On save, call upsertTranslation mutation. Search/filter by key substring. Route: /settings/translations.
- [ ] T027 [US2] Add routes for language and translation pages in `app/src/App.tsx` — add /settings/languages → LanguageSettingsPage, /settings/translations → TranslationManager. Add navigation items for these in the Settings section of the core navigation seed data.
- [ ] T028 [US2] Update AI chat system prompt in `backend/internal/ai/service.go` — detect user's active language from JWT/workspace settings. Include instruction in system prompt: "The user's interface language is {lang}. Respond in {lang}." Pass language context to all tool responses.

**Checkpoint**: UI fully internationalized from DB. New languages auto-translated by AI. Translation management UI functional.

---

## Phase 5: User Story 3 - AI Schema Tools (Priority: P2)

**Goal**: AI chatbot can create objects, add/modify/remove fields, and add relations. All changes logged with rollback capability.

**Independent Test**: Tell AI "Create an Asset object with name, location, and status fields" → object appears in Data Model and is queryable.

### Implementation for User Story 3

- [ ] T029 [P] [US3] Create schema change log service in `backend/internal/ai/schema_change_log.go` — SchemaChangeLog struct with LogChange(workspaceID, changeType, targetObject, targetField, detail, rollbackSQL, sessionID) and RollbackChange(changeID) methods. RollbackChange executes the stored rollback_sql within a transaction.
- [ ] T030 [P] [US3] Create AI tool `backend/internal/ai/tool_schema_ops.go` — implement ai_create_object tool: validates input, calls metadataService to create object_metadata + field_metadata entries, calls tableManager.CreateTable for DDL, logs to schema_change_log with rollback SQL (DROP TABLE + DELETE metadata), auto-generates translations for all labels via i18nService, registers navigation item via navigationService
- [ ] T031 [US3] Add ai_add_field tool in `backend/internal/ai/tool_schema_ops.go` — validates field doesn't already exist on object, calls metadataService to create field_metadata, calls tableManager.AddColumn for DDL, logs to schema_change_log with rollback SQL (DROP COLUMN + DELETE metadata), auto-generates translations for field label
- [ ] T032 [US3] Add ai_modify_field tool in `backend/internal/ai/tool_schema_ops.go` — supports changing label, type (with safe type casting), and options. Logs old state to schema_change_log with rollback SQL. Updates translations if label changed.
- [ ] T033 [US3] Add ai_remove_field tool in `backend/internal/ai/tool_schema_ops.go` — validates field is not a system field, logs field metadata + column DDL to schema_change_log for rollback, drops column, deletes field_metadata. Removes associated translations.
- [ ] T034 [US3] Add ai_add_relation tool in `backend/internal/ai/tool_schema_ops.go` — creates relation between two objects (MANY_TO_ONE: adds FK column, ONE_TO_MANY: adds FK on target, MANY_TO_MANY: creates junction table). Logs to schema_change_log.
- [ ] T035 [US3] Add ai_undo_schema_change tool in `backend/internal/ai/tool_schema_ops.go` — fetches most recent un-rolled-back change from schema_change_log (or by ID), executes rollback_sql in transaction, marks rolled_back_at. Reports what was undone.
- [ ] T036 [US3] Register all schema tools in `backend/cmd/api/main.go` — add ai_create_object, ai_add_field, ai_modify_field, ai_remove_field, ai_add_relation, ai_undo_schema_change to the AI tool registry with their definitions and executors

**Checkpoint**: AI can create/modify/remove objects and fields. All changes have rollback. Translations auto-generated.

---

## Phase 6: User Story 4 - Dynamic Settings as Metadata (Priority: P2)

**Goal**: Settings UI rendered from metadata definitions. AI can read/write settings. Modules register own settings.

**Independent Test**: Insert a new setting_definition row → setting appears in Settings UI with correct input type → change value → persisted.

### Implementation for User Story 4

- [ ] T037 [P] [US4] Create dynamic settings page `app/src/pages/SettingsDynamicPage.tsx` — fetch settingDefinitions grouped by category. Render each category as a section. For each definition, render appropriate input: text → input, number → number input, toggle → switch, select → dropdown (options from definition.options with translated labels), color → color picker, textarea → textarea. On change, call updateSettingValue mutation. Show saved confirmation.
- [ ] T038 [P] [US4] Create AI settings tool `backend/internal/ai/tool_settings.go` — implement ai_configure_setting tool: action "get" reads setting value, action "set" validates against definition rules and updates. Also implement ai_get_system_status tool: returns installed modules count, total objects, total records per object, active workflows, active languages, translation coverage stats.
- [ ] T039 [US4] Update module manifests to include settings — add settings array to CRM manifest (`backend/internal/module/modules/crm/manifest.json`) with at least one setting (e.g., crm.default_pipeline with options). Verify module install creates the setting definition.
- [ ] T040 [US4] Replace hardcoded settings pages — update `app/src/pages/SettingsWorkspacePage.tsx` to use SettingsDynamicPage for general/workspace settings instead of hardcoded TIMEZONES/CURRENCIES/DATE_FORMATS arrays. Keep specialized pages (SettingsAccountPage, SettingsMembersPage) as-is since they have complex non-setting UI.
- [ ] T041 [US4] Register settings and system status tools in `backend/cmd/api/main.go` — add ai_configure_setting and ai_get_system_status to the AI tool registry
- [ ] T042 [US4] Add settings route in `app/src/App.tsx` — ensure /settings/general renders SettingsDynamicPage with category="general" filter. Update settings navigation items in seed data if needed.

**Checkpoint**: Settings are metadata-driven. AI can read/write settings. Modules register own settings on install.

---

## Phase 7: User Story 5 - AI Workflow Composer (Priority: P3)

**Goal**: AI generates complete workflow definitions from natural language descriptions.

**Independent Test**: Tell AI "When a deal closes, create an invoice and notify the sales manager" → workflow appears in builder with correct nodes and edges.

### Implementation for User Story 5

- [ ] T043 [US5] Create AI workflow composer tool `backend/internal/ai/tool_workflow_compose.go` — implement ai_compose_workflow tool: takes natural language description, uses LLM to analyze intent and map to available node types (fetched from workflow_node_type table), generates DuraDX-compatible workflow definition JSON (nodes array with id/type/position/data + edges array with source/target), saves via workflowService as draft. Include the node type registry in the LLM prompt so AI knows available triggers/actions.
- [ ] T044 [US5] Add ai_activate_workflow tool in `backend/internal/ai/tool_workflow_compose.go` — validates workflow definition (all required node configs present, edges form valid graph), updates workflow status from draft to active via workflowService
- [ ] T045 [US5] Register workflow composer tools in `backend/cmd/api/main.go` — add ai_compose_workflow and ai_activate_workflow to the AI tool registry

**Checkpoint**: AI can create workflows from natural language. Workflows render correctly in builder and can be activated.

---

## Phase 8: User Story 6 - AI Dynamic Views & Dashboards (Priority: P3)

**Goal**: AI creates saved views (table, kanban, calendar) and dashboard widgets from natural language.

**Independent Test**: Tell AI "Show deals over $10K as kanban by stage" → kanban view created and accessible from view dropdown.

### Implementation for User Story 6

- [ ] T046 [P] [US6] Create AI view tool `backend/internal/ai/tool_navigation.go` — implement ai_create_view tool: takes object name, view type, filters, sorts, group_by, columns. Creates view_metadata record in existing metadata.view table (already exists from migration 002). Returns view ID.
- [ ] T047 [P] [US6] Create AI data ops tools `backend/internal/ai/tool_data_ops.go` — implement ai_bulk_update tool: builds UPDATE SQL with parameterized WHERE clause from filter, executes via pool. Implement ai_aggregate_query tool: builds SELECT with COUNT/SUM/AVG/MIN/MAX + optional GROUP BY, returns results as JSON.
- [ ] T048 [US6] Create AI navigation tools in `backend/internal/ai/tool_navigation.go` — implement ai_set_navigation tool: supports add/remove/reorder/toggle actions on navigation items via NavigationService
- [ ] T049 [US6] Create AI i18n tools `backend/internal/ai/tool_i18n.go` — implement ai_add_language (calls i18nService.AddLanguage with autoTranslate), ai_translate_keys (calls AutoTranslateService for specific keys), ai_fix_translation (calls i18nService.UpsertTranslation with corrected value)
- [ ] T050 [US6] Register all remaining AI tools in `backend/cmd/api/main.go` — add ai_create_view, ai_bulk_update, ai_aggregate_query, ai_set_navigation, ai_add_language, ai_translate_keys, ai_fix_translation to the tool registry

**Checkpoint**: AI can create views, bulk update data, run aggregations, manage navigation, and handle translations via chat.

---

## Phase 9: Polish & Cross-Cutting Concerns

**Purpose**: Verification, cleanup, and cross-story integration

- [ ] T051 Update all 8 remaining module manifests (`backend/internal/module/modules/{hrm,project,finance,inventory,document,helpdesk,procurement,marketing}/manifest.json`) — add navigation arrays with module group + child items, add translations object with en/vi labels for all objects and fields in each module
- [ ] T052 Update AI system prompt in `backend/internal/ai/service.go` — list all 25+ tools with brief descriptions so AI knows its full capabilities. Group tools by domain (schema, workflow, i18n, navigation, settings, data, system) in the prompt.
- [ ] T053 Verify frontend build succeeds: run `cd app && npx vite build` — fix any TypeScript errors from Layout.tsx rewrite, useLocale.tsx rewrite, and new pages
- [ ] T054 Verify existing e2e tests pass: run `python3 backend/e2e_test.py` — ensure new migration and service changes don't break existing functionality
- [ ] T055 Verify seed data: run `python3 backend/seed_data.py` — ensure seed script works with new migration (translation, navigation, settings tables populated)
- [ ] T056 Verify dark mode: check all new pages (LanguageSettingsPage, TranslationManager, SettingsDynamicPage) use CSS variables from index.css, no hardcoded colors
- [ ] T057 Remove hardcoded i18n artifacts — delete static imports of en.json/vi.json from useLocale.tsx (keep files as seed source only). Remove MODULE_ORDER, MODULE_LABELS, ICON_MAP, OTHER_NAV constants from Layout.tsx. Remove hardcoded TIMEZONES, CURRENCIES, DATE_FORMATS from SettingsWorkspacePage.tsx.

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — can start immediately
- **Foundational (Phase 2)**: Depends on Phase 1 (migration must exist) — BLOCKS all user stories
- **US1 Navigation (Phase 3)**: Depends on Phase 2 — MVP
- **US2 i18n (Phase 4)**: Depends on Phase 2 — can run in parallel with US1
- **US3 AI Schema (Phase 5)**: Depends on Phase 2 + US2 (for auto-translate on schema changes)
- **US4 Settings (Phase 6)**: Depends on Phase 2 — can run in parallel with US1/US2
- **US5 Workflow Composer (Phase 7)**: Depends on Phase 2 — independent of other stories
- **US6 Views & Dashboards (Phase 8)**: Depends on Phase 2 — independent of other stories
- **Polish (Phase 9)**: Depends on all user stories being complete

### User Story Dependencies

- **US1 (P1)**: Phase 2 only — can start immediately after Foundational
- **US2 (P1)**: Phase 2 only — can start in parallel with US1
- **US3 (P2)**: Phase 2 + US2 (needs auto-translate service from T020-T022)
- **US4 (P2)**: Phase 2 only — can start in parallel with US1/US2
- **US5 (P3)**: Phase 2 only — independent
- **US6 (P3)**: Phase 2 only — independent

### Within Each User Story

- Backend services before frontend pages
- Service layer before handler/API layer
- Core implementation before integration with other stories

### Parallel Opportunities

- Phase 2: T006, T007, T008 can all run in parallel (separate packages)
- Phase 3 + 4: US1 and US2 can run in parallel (different files)
- Phase 5 + 6: US3 and US4 can run in parallel (after US2 completes)
- Phase 7 + 8: US5 and US6 can run in parallel
- Within US3: T029, T030 can run in parallel
- Within US4: T037, T038 can run in parallel
- Within US6: T046, T047 can run in parallel

---

## Parallel Example: User Story 1 + User Story 2

```
# After Phase 2 (Foundational) completes, launch in parallel:

# US1 - Navigation (Frontend developer)
T016: Rewrite sidebar in Layout.tsx
T017: Add role filtering
T018: Add drag-drop reorder
T019: Update module manifests

# US2 - i18n (Backend developer)
T020: Create auto-translate service
T021: Integrate into AddLanguage flow
T022: Integrate into module install
T023: Rewrite useLocale.tsx
T024: Fetch available languages
T025: Create LanguageSettingsPage
T026: Create TranslationManager
T027: Add routes
T028: Update AI system prompt
```

---

## Implementation Strategy

### MVP First (US1 + US2)

1. Complete Phase 1: Setup (migration + seed data)
2. Complete Phase 2: Foundational (backend services + API endpoints)
3. Complete Phase 3: US1 - Dynamic Navigation
4. Complete Phase 4: US2 - Dynamic i18n
5. **STOP and VALIDATE**: Sidebar is metadata-driven, languages are dynamic, translations auto-generated
6. Deploy and demo

### Incremental Delivery

1. Setup + Foundational → Backend ready
2. US1 (Navigation) → Sidebar dynamic → Deploy
3. US2 (i18n) → Full multilingual → Deploy
4. US3 (AI Schema) → AI creates objects/fields → Deploy
5. US4 (Settings) → Settings dynamic → Deploy
6. US5 (Workflow Composer) → AI creates workflows → Deploy
7. US6 (Views) → AI creates views → Deploy
8. Polish → Production ready

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story is independently completable and testable
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Total: 57 tasks across 9 phases
