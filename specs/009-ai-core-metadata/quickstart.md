# Quickstart: BPMS AI-Core Platform

**Branch**: `009-ai-core-metadata`

## Prerequisites

- Go 1.25+ installed
- Node.js 18+ with npm
- PostgreSQL 14+ running locally
- Backend running on port 9090
- Frontend dev server on port 3001

## Development Order

### Phase 1: Database Migration

```bash
# The migration auto-runs on backend startup
cd backend
export DATABASE_URL="postgres://$(whoami)@localhost:5432/bpms?sslmode=disable"
export JWT_SECRET="bpms-dev-secret-key"
go run ./cmd/api
# Check logs for "Applied migration 016_ai_core_metadata.sql"
```

### Phase 2: Backend Services

New Go packages to implement (in order):

1. `internal/navigation/service.go` — Navigation CRUD
2. `internal/i18n/service.go` — Translation CRUD + batch fetch
3. `internal/i18n/auto_translate.go` — AI batch translation
4. `internal/setting/service.go` — Setting definition + value CRUD
5. Extend `internal/graphql/metadata_handler.go` — New query/mutation handlers
6. Extend `internal/module/registry.go` — Auto-register nav + translations + settings on install
7. New AI tools in `internal/ai/` — 17 new tool files

### Phase 3: Frontend

1. Rewrite `hooks/useLocale.tsx` — Fetch from /metadata, cache in localStorage
2. Rewrite `components/Layout.tsx` sidebar — Render from navigation metadata
3. New `pages/LanguageSettingsPage.tsx` — Language management
4. New `components/TranslationManager.tsx` — Translation review UI
5. New `pages/SettingsDynamicPage.tsx` — Dynamic settings renderer
6. Update AI chat panel — Display new tool results

## Testing

```bash
# Backend: run existing e2e tests (should still pass)
python3 backend/e2e_test.py

# Backend: test new endpoints manually
# 1. Fetch navigation items
curl -X POST http://localhost:9090/metadata \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"query":"{ navigationItems { id key labelKey route parentId displayOrder } }"}'

# 2. Fetch translations flat map
curl -X POST http://localhost:9090/metadata \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"query":"{ translationsFlatMap(langCode: \"en\") }"}'

# 3. Add a language with auto-translate
curl -X POST http://localhost:9090/metadata \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"query":"mutation { addLanguage(input: {code: \"ja\", label: \"Japanese\", nativeLabel: \"日本語\", autoTranslate: true}) { id autoTranslateStatus } }"}'

# 4. Test AI schema tool via chat
curl -X POST http://localhost:9090/ai/chat \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"message": "Add a Priority field to tasks with options High, Medium, Low"}'

# Frontend: build check
cd app && npx vite build

# Seed data: verify still works after migration
python3 backend/seed_data.py
```

## Key Files to Modify

| File | Change |
|------|--------|
| `backend/internal/migration/migrations/016_ai_core_metadata.sql` | New tables + seed data |
| `backend/cmd/api/main.go` | Wire new services + register new AI tools |
| `backend/internal/graphql/metadata_handler.go` | Add navigation/i18n/settings handlers |
| `backend/internal/module/registry.go` | Extend Install() for nav/translations/settings |
| `app/src/hooks/useLocale.tsx` | Rewrite to fetch from metadata API |
| `app/src/components/Layout.tsx` | Dynamic sidebar from navigation metadata |
| `app/src/App.tsx` | Add routes for new settings pages |

## Verification Checklist

- [ ] Migration 016 applies cleanly
- [ ] Core navigation items seeded (Dashboard, Tasks, Workflows, Settings)
- [ ] Default languages seeded (English, Vietnamese)
- [ ] Existing en.json/vi.json content migrated to translation table
- [ ] Sidebar renders from metadata (no hardcoded items)
- [ ] Language switch works with DB-backed translations
- [ ] Module install creates navigation items + translations
- [ ] AI chat can create objects, add fields via new tools
- [ ] Settings page renders dynamically from definitions
- [ ] Existing e2e tests pass
- [ ] Frontend builds without errors
- [ ] seed_data.py runs successfully
