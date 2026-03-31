<!--
Sync Impact Report
==================
- Version change: 1.0.0 → 1.1.0
- Modified principles:
  - III. Simplicity & Minimal Impact → III. Code Quality (expanded)
  - IV. CSS Variable Theming → V. User Experience Consistency (broadened)
  - V. Verification Before Done → IV. Testing Standards (comprehensive)
- Added principles:
  - VI. Performance Requirements (new)
- Unchanged principles:
  - I. Metadata-Driven Architecture
  - II. Security & Data Safety (renamed from "SQL & Security Safety")
- Added sections: none
- Removed sections: none
- Templates requiring updates:
  - .specify/templates/plan-template.md — ✅ no updates needed
    (Constitution Check section is generic; gates derived at plan time.
     Performance Goals field already exists in Technical Context.)
  - .specify/templates/spec-template.md — ✅ no updates needed
    (User stories already require independent testability; success
     criteria section supports measurable performance metrics.)
  - .specify/templates/tasks-template.md — ✅ no updates needed
    (Phase structure accommodates testing phases and performance
     validation tasks within each user story.)
  - .specify/templates/commands/*.md — N/A (directory does not exist)
- Follow-up TODOs: none
-->

# BPMS Constitution

## Core Principles

### I. Metadata-Driven Architecture

All objects, fields, relations, processes, and automations MUST be
defined as metadata and interpreted at runtime. No hardcoded entity
structs are permitted in the backend. All CRUD operations MUST go
through `GenericRepo` with runtime `ObjectConfig` resolved from
the metadata store.

- New entity types MUST be created via the metadata API or module
  manifest — never by adding Go structs.
- The GraphQL schema MUST be dynamically generated from metadata
  and cached per `metadata_version`.
- Module installation MUST produce real DDL (tables, columns, FKs)
  from the manifest, not static migration files.

**Rationale:** A metadata-driven engine enables zero-deploy schema
changes, per-workspace customization, and a module ecosystem that
ships JSON manifests instead of compiled code.

### II. Security & Data Safety

All dynamic DDL and DML MUST use parameterized queries or
`pgx.Identifier.Sanitize()` for identifier interpolation. GraphQL
handlers MUST read values from `req.Variables` — never from inline
query string interpolation.

- OWASP Top 10 vulnerabilities (SQL injection, XSS, command
  injection) MUST be actively prevented in every change.
- Frontend MUST sanitize user-generated content before rendering.
- Auth tokens MUST follow the two-step exchange flow
  (`loginToken` → `accessToken`) with JWT validation on every
  protected endpoint.
- Sensitive data (passwords, tokens, PII) MUST NOT appear in
  logs, error messages, or client-facing responses.

**Rationale:** A metadata-driven system that builds SQL at runtime
has an elevated injection surface. Parameterization is the only
acceptable mitigation.

### III. Code Quality

Every change MUST be as simple as possible and touch only what is
necessary. Code MUST be readable, maintainable, and correct
without requiring external documentation to understand intent.

- **Simplicity:** No speculative abstractions, no premature
  helpers, no feature flags for hypothetical futures. Three
  similar lines of code are preferred over a premature
  abstraction. YAGNI is non-negotiable.
- **Minimal impact:** Bug fixes MUST NOT include unrelated
  refactoring. Changes touch only what is necessary.
- **Naming:** Functions, variables, and types MUST have
  descriptive names that communicate intent. Abbreviations are
  prohibited except for widely-understood terms (`id`, `url`,
  `db`).
- **Error handling:** All errors MUST be handled explicitly.
  Backend functions MUST return errors, not panic. Frontend MUST
  display user-friendly messages for all failure modes.
- **Dead code:** Unused imports, variables, functions, and
  commented-out code MUST be removed, not left "for later."
- **Consistency:** New code MUST follow existing patterns in the
  same file/module. When two patterns exist, follow the newer
  one and file a task to migrate the older.

**Rationale:** Minimal-impact, well-named, consistently-styled
code reduces regression risk, accelerates onboarding, and keeps
the codebase navigable for a small team iterating rapidly.

### IV. Testing Standards

No task or feature MUST be marked complete without demonstrable
proof that it works. "It compiles" is not verification.

- **Backend coverage:** Every new API endpoint or mutation MUST
  have at least one happy-path test and one error-path test.
  Existing tests (`backend/e2e_test.py`) MUST pass before merge.
- **Frontend build gate:** `npx vite build` MUST succeed with
  zero errors and zero TypeScript warnings for every PR.
- **Browser verification:** Frontend changes MUST be manually
  verified in both light and dark themes before marking done.
- **Regression discipline:** When a bug is fixed, a test MUST be
  added that would have caught it. No "fix and forget."
- **Seed data validation:** After schema changes, `seed_data.py`
  MUST run successfully to verify end-to-end data flow.
- **Test isolation:** Tests MUST NOT depend on execution order or
  shared mutable state. Each test MUST set up and tear down its
  own data.

**Rationale:** Metadata-driven systems have failure modes that
static analysis cannot catch. Runtime verification with structured
test coverage is the primary quality gate.

### V. User Experience Consistency

The BPMS frontend MUST deliver a cohesive, predictable experience
across all pages, themes, and locales. Users MUST NOT encounter
visual or behavioral inconsistencies when navigating between
different object types or views.

- **CSS variable theming:** All UI colors MUST use CSS custom
  properties defined in `:root` and `[data-theme="dark"]`.
  Hardcoded `#hex`, `rgb()`, or `rgba()` values are prohibited
  in inline styles and CSS class definitions. The only exceptions
  are `TYPE_COLORS` and `STAGE_COLORS` maps for hue indicators.
- **Semantic variables:** New UI components MUST reference
  semantic variables (`--bg`, `--text`, `--primary`, `--border`,
  etc.) — never raw color values.
- **Dark mode parity:** Every frontend change MUST be verified in
  both light and dark themes. No "light-only" components.
- **i18n completeness:** All user-facing strings MUST have
  translation keys in both `en.json` and `vi.json`. No hardcoded
  English strings in JSX.
- **Layout consistency:** All list pages MUST support the same
  interaction patterns: inline edit, column reorder, filter/sort,
  side panel. New pages MUST NOT invent novel navigation or
  interaction paradigms.
- **Loading & empty states:** Every data-fetching view MUST show
  a loading indicator during fetch and a meaningful empty state
  when no records exist. No blank screens.
- **Error feedback:** User actions that fail MUST produce a
  visible, actionable error message within 200ms of the failure.

**Rationale:** A metadata-driven UI renders the same components
for every object type. Visual and behavioral consistency is the
primary signal that the system is trustworthy and professional.

### VI. Performance Requirements

The system MUST remain responsive under normal operational load.
Performance budgets are enforced, not aspirational.

- **API response time:** GraphQL queries for list views (up to
  50 records) MUST respond in <200ms at p95. Single-record
  queries MUST respond in <100ms at p95.
- **Frontend bundle size:** The production Vite build MUST NOT
  exceed 500KB gzipped for the main JS bundle. Lazy-load routes
  and heavy dependencies (workflow builder) via code splitting.
- **Initial page load:** Time to interactive MUST be <2s on a
  standard broadband connection (10 Mbps). No render-blocking
  resources beyond the critical CSS.
- **Database queries:** No single SQL query MUST perform a
  sequential scan on tables with >10,000 rows. Dynamic queries
  built by `GenericRepo` MUST use indexed columns for WHERE and
  ORDER BY clauses.
- **Memory discipline:** The Go backend MUST NOT accumulate
  unbounded in-memory state. Connection pools, caches, and
  buffers MUST have explicit size limits.
- **Perceived performance:** UI actions (click, type, drag) MUST
  provide visual feedback within 100ms. Use optimistic updates
  for mutations where safe.

**Rationale:** A metadata-driven system that builds queries at
runtime can silently degrade. Explicit budgets catch regressions
before users notice them.

## Technology Constraints

| Constraint | Rule |
|------------|------|
| **Backend language** | Go 1.25, Chi v5 router, pgx v5 driver |
| **Frontend framework** | React 18 + Vite, Apollo Client |
| **Database** | PostgreSQL 14+ with multi-tenant schemas |
| **Styling** | All styles in `app/src/index.css` — no CSS-in-JS, no Tailwind |
| **i18n** | EN/VI via `useLocale()` hook; all user-facing strings MUST have translation keys |
| **GraphQL clients** | Two Apollo clients: `client` (`/graphql`) and `metaClient` (`/metadata`); raw `fetch` for `/metadata` when Apollo cache causes issues |
| **Workflow builder** | `@duradx/workflow-builder-react` from local monorepo; peer deps aliased in `vite.config.ts` |

## Development Workflow

1. **Plan first** for any non-trivial change (3+ steps or
   architectural decisions). Write the plan to
   `tasks/todo-[name]-[timestamp].md`.
2. **Capture lessons** after corrections in
   `tasks/lessons-[name]-[timestamp].md`.
3. **Commit discipline**: one logical change per commit; never
   skip hooks (`--no-verify`).
4. **Field naming convention**: metadata stores camelCase
   (`nameFirstName`); DB columns are snake_case
   (`name_first_name`). Respect this boundary in all layers.
5. **Response shape convention**: lists return
   `data.{singular}.edges[].node` + `totalCount`; findOne returns
   `data.{singular}`.
6. **Performance check**: after adding new queries or UI
   components, verify against the budgets in Principle VI.

## Governance

This constitution is the highest-authority document for the BPMS
project. When it conflicts with other guidance, the constitution
wins.

- **Amendments** require: (1) a written proposal describing the
  change and rationale, (2) update to this file with version bump,
  (3) propagation check across `.specify/templates/` artifacts.
- **Version policy**: MAJOR for principle removals/redefinitions,
  MINOR for new principles or material expansions, PATCH for
  wording clarifications.
- **Compliance**: all PRs and code reviews MUST verify adherence
  to these principles. Violations MUST be justified in a
  Complexity Tracking table (see plan template).
- **Runtime guidance**: `CLAUDE.md` at the project root contains
  operational instructions that complement — but do not override —
  this constitution.

**Version**: 1.1.0 | **Ratified**: 2026-03-31 | **Last Amended**: 2026-03-31
