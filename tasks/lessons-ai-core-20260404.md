# Lessons Learned — AI Core Platform (2026-04-04)

## What went well
- speckit pipeline (specify → plan → tasks → implement) worked smoothly in auto mode
- Parallel agent execution for research + implementation saved time
- e2e-fix browser testing caught 3 real issues before users hit them
- Making module relation errors non-fatal was a pragmatic fix that unblocked AI module creation

## What to improve
1. **Migration file list is hardcoded** — migrator.go has a static list of migration files. New migrations must be manually added. Should auto-discover from filesystem.
2. **Translation keys mismatch** — nav items used "core.nav.dashboard" but translations stored as "dashboard" under namespace "core". The t() function had to handle both formats. Should standardize: either always use flat keys or always use namespaced keys.
3. **SettingsLayout double-wrapping** — new pages (LanguageSettingsPage, TranslationManager) initially wrapped in SettingsLayout but they're already rendered inside it via Outlet. Pattern: child routes of SettingsLayout should NOT wrap in SettingsLayout.
4. **AI-generated module relations** — the LLM sometimes generates relation sourceField names that don't match the fields array. Made relations non-fatal but should add validation in the ai_create_module tool before calling Install().
5. **Frontend variable pattern** — metadata handler reads from req.Variables, not inline GraphQL args. Frontend must send variables separately, not interpolate into query string.

## Patterns established
- **Metadata-first**: every new feature asks "is this metadata?" before writing code
- **AI tool pattern**: struct with deps → Execute(ctx, tc, input) → json.RawMessage
- **Navigation items**: SVG path strings in DB, rendered with inline <svg> (no Tabler icon dependency for dynamic items)
- **i18n fallback chain**: DB translations → static JSON → English → key name
- **Module install hooks**: manifest.Navigation, manifest.Translations, manifest.Settings processed in Install()
