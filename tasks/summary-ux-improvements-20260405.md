## W5H Summary — UX Improvements for Non-Technical Users

**Who:** AIKU Viet (developer), targeting non-technical BPMS end users
**What:** Major UX overhaul — relation fields show names instead of UUIDs, type-aware create forms, toast notifications, MULTI_SELECT chips, RATING stars, rich empty states, locale-aware formatting
**When:** 2026-04-04 to 2026-04-05
**Where:** ISO BPMS app (https://app.isobpms.com), backend + frontend
**Why:** Non-technical users couldn't use the app — relation fields showed raw UUIDs (e.g., `a3f2c1`), create forms were all plain text inputs, saves failed silently, no validation feedback
**How:** 4-phase implementation: (1) Backend metadata API enrichment + RelationPicker component, (2) Toast system + type-aware RecordForm, (3) MULTI_SELECT/RATING/empty states, (4) Validation + locale polish. Code review via 3 parallel agents. E2E tested on production.

### Steps Completed

1. **Phase 1A — Backend** (`metadata_handler.go`): Added `relationDefinition` to field nodes and `labelField` to object nodes in resolveListObjects. Two-pass approach: load all fields first, then enrich RELATION fields with target object info from `relation_metadata` table.

2. **Phase 1B — RelationPicker** (`RelationPicker.tsx`): New searchable autocomplete component with debounced ilike search, keyboard navigation, name cache, dropdown with label + subtitle.

3. **Phase 1C-E — Integration**: Wired RelationPicker into EditableCell (display resolved names, edit via picker), RecordListPage (relation target map from metadata), SidePanel (relation metadata + toast), RecordForm (relations in create form).

4. **Phase 2A — Toast** (`Toast.tsx`): ToastProvider context + useToast hook, auto-dismiss 4s, success/error/info variants.

5. **Phase 2B — Type-aware RecordForm**: SELECT dropdown, DATE picker, NUMBER input, BOOLEAN toggle, EMAIL/LINK typed inputs, required field markers.

6. **Phase 2C — Toast on mutations**: SidePanel and RecordListPage save/create operations now show toast feedback.

7. **Phase 3 — MULTI_SELECT/RATING/Empty States**: MultiSelectInput chip component, RATING star display/edit, rich empty states with icon + title + CTA button.

8. **Phase 4 — Polish**: Locale-aware currency (Intl.NumberFormat), locale-aware date formatting, i18n keys (12 EN + 12 VI).

9. **Code Review** (3 parallel agents): Fixed N+1 query (batch resolution), useEffect dependency bug, fragile querySelector blur, extracted shared utilities (camelToSnake, capitalize), hoisted Intl.NumberFormat, memoized field maps, removed dead code.

10. **E2E Testing + Deploy**: Deployed to production (135.181.46.209), verified 20/20 relation cells show company names on People list. Fixed backend `in` filter for UUID arrays, simplified batch to individual resolution for reliability.

### Files Changed

**New files (3):**
- `app/src/components/RelationPicker.tsx`
- `app/src/components/Toast.tsx`
- `app/src/components/MultiSelectInput.tsx`

**Modified files (10):**
- `backend/internal/graphql/metadata_handler.go` — relation metadata enrichment
- `backend/internal/core/repository/generic.go` — fixed `in` filter for UUID arrays
- `app/src/components/EditableCell.tsx` — RelationPicker, MULTI_SELECT, RATING, locale
- `app/src/components/RecordForm.tsx` — type-aware inputs
- `app/src/components/SidePanel.tsx` — relation metadata + toast
- `app/src/pages/RecordListPage.tsx` — relation map, toast, empty states
- `app/src/main.tsx` — ToastProvider wrapper
- `app/src/utils/strings.ts` — shared camelToSnake, capitalize
- `app/src/i18n/en.json` / `vi.json` — 12 new keys each
- `app/src/index.css` — 315 lines new styles

### Token Usage (estimated)
- Planning + exploration: ~30K tokens
- Implementation (4 phases): ~80K tokens
- Code review (3 agents): ~120K tokens
- E2E testing + fixes: ~150K tokens
- Total session: ~380K tokens
