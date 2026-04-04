# Lessons Learned: RBAC, i18n, Tasks Module — 2026-04-04

## 1. Read-side without write-side is a security hole
Implementing `FindManyWithRole` (filtering SELECT columns) without `UpdateWithRole` (filtering UPDATE payload) means users can still write to fields they cannot see. Always implement read and write enforcement together — never ship one without the other.

## 2. Hardcoded strings accumulate fast in new pages
Every new page or component added without `t()` wrapping adds 10-20 untranslated strings. By the time we audited, 94 strings across 7 files were hardcoded English. Need i18n linting in CI (e.g., eslint rule that flags string literals in JSX) to catch these at PR time.

## 3. i18n must be baked in from the start
Retrofitting `t()` calls into existing pages is tedious and error-prone — you have to match every string to a key, add it to both dictionaries, and verify nothing breaks. Wrapping strings with `t()` during initial development takes seconds per string; doing it later takes minutes.

## 4. getToken()/metaFetch() duplicated across 7 components
The pattern of reading JWT from localStorage and calling the metadata endpoint was copy-pasted into SettingsModulesPage, SettingsRolesPage, DataModelDetailPage, LanguageSettingsPage, TranslationManager, OnboardingPage, and Layout. Should extract to a shared `useMetaFetch()` hook that handles auth, error handling, and token refresh in one place.

## 5. camelToSnake duplicated 7 times
A properly exported `CamelToSnake()` function exists in `module/registry.go`, but `metadata_handler.go`, `entity_resolver.go`, and several other files each had their own local copy. When we found a bug in one, the others still had the buggy version. Lesson: grep for duplicate utility functions before adding new ones.

## 6. systemColumns hardcoded in two places
The list of system columns (`id`, `created_at`, `updated_at`, `created_by_id`, `deleted_at`, `position`) appears in both `config_builder.go` and `generic.go`. If a new system column is added to one but not the other, queries break silently. Should be a shared `var SystemColumns` constant.

## 7. Clean module separation beats hybrid objects
Tasks was originally a CRM object (deactivated) plus a core `task_assignment` table from the BPM engine. This caused confusion: which table is canonical? Which API creates tasks? Extracting it into a standalone module with its own manifest, triggers, and actions made everything cleaner and eliminated the ambiguity.

## 8. Permission table existed since migration 002 but was never wired up
The `metadata.field_permission` table was created 5 days ago in the initial schema but had zero code reading from it. Schema-first design is good, but unused tables create a false sense of security — someone might assume permissions are enforced when they are not. If you create a table, wire it up in the same PR or leave a prominent TODO.

## 9. Code review (simplify) catches real bugs
Running the `/simplify` skill on the dynamic modules PR found: (a) double `metadata_version` bump — `Install()` already bumps, and the caller bumped again; (b) missing write-side field permission enforcement; (c) ignored `rows.Err()` after iteration in cleanup queries. Automated simplification review is worth the extra pass on every PR.
