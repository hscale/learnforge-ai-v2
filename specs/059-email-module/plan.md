# Implementation Plan: Email Module

**Branch**: `059-email-module` | **Date**: 2026-04-10 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/059-email-module/spec.md`

## Summary

Deliver an Email module for BPMS that turns the already-working channels-gateway email transport (IMAP IDLE + SMTP + Gmail push) into first-class product data: five metadata-driven objects (`email_account`, `email_thread`, `email_message`, `email_template`, `email_attachment`), a native Go mail-ingest service that parses MIME and writes normalized records, a premium three-pane React Mail page with Gmail-class keyboard UX and a composer that understands threading headers, Emails sections on Person/Company detail pages, five new workflow triggers and four new actions registered from the module manifest, and three starter workflows plus three starter templates shipped pre-installed.

The technical spine is **hybrid by design**: storage and schema live in metadata (so AI `query_data`, views, filters, relations, and workflow engine all work for free), but a small native Go service handles MIME parsing, thread resolution via `References` header walking, attachment persistence, and CRM auto-linking — because those are not expressible as JSON manifest rules. The Mail page is a bespoke React surface (not the generic `RecordListPage`) built on top of the same metadata/GraphQL endpoints.

## Technical Context

**Language/Version**: Go 1.25 (backend), TypeScript + React 18 (frontend)

**Primary Dependencies**:
- Backend: Chi v5, pgx v5, existing `engine/event` bus, existing `engine/workflow` executor, existing `channel` service (talks to channels-gateway), existing metadata + generic repository. New: Go standard library `net/mail` + `mime/multipart` for header/MIME normalization; `github.com/microcosm-cc/bluemonday` for server-side HTML sanitization before storage.
- Frontend: Apollo Client (`client` + `metaClient`), React Router, `@tabler/icons-react` (SVG, no emoji), existing `useAIChat`, existing `useLocale`, existing `useTheme`. New: `dompurify` for render-side HTML sanitization and a minimal `contenteditable` rich-text composer (no heavyweight editor library — the composer is simple enough that a controlled contenteditable with a small command surface suffices).

**Storage**: PostgreSQL 14+ multi-tenant workspace schemas — five new tables created at module install via the existing metadata DDL path. Attachment bytes on local filesystem at `/var/bpms/storage/email/<workspace_id>/<message_id>/<attachment_id>__<filename>`.

**Testing**: `backend/e2e_test.py` (existing Python E2E harness) + new `backend/internal/mail/ingest_test.go` Go unit tests for MIME parsing and thread resolution; frontend `npx vite build` gate plus manual verification in light and dark themes.

**Target Platform**: Linux ARM64 production server (Hetzner 135.181.46.209), macOS dev.

**Project Type**: Web application (Go backend + React frontend).

**Performance Goals**:
- Inbound message persisted within 2 s of webhook receipt at the BPMS API (SC-002 allows 10 s end-to-end).
- Mail page list view (first 50 threads) under 200 ms p95 (Constitution Principle VI).
- Keyboard shortcut response under 100 ms from keypress to visible change (SC-009, Principle VI).
- Search results under 2 s for the first 50 matches (FR-015).

**Constraints**:
- Frontend bundle delta: lazy-load the Mail page and composer via `React.lazy` so unused email code does not inflate the main bundle (Principle VI: 500 KB gzipped ceiling).
- Zero scripts must execute from any rendered HTML (SC-007) — DOMPurify with a strict allowlist, no script tags, no event handlers, no external resource prefetch.
- All colors must use CSS variables; no hardcoded hex outside the existing `TYPE_COLORS`/`STAGE_COLORS` exception (Principle V).
- All strings must have EN and VI translation keys (Principle V, memory `feedback_i18n_coverage.md`).
- Deploy follows the documented `stop -> reset-failed -> killall -> delete -> scp` sequence (memory `feedback_deploy_binary.md`).

**Scale/Scope**:
- Target first release: 5,000 email messages per workspace, 500 threads, 100 templates, 10 accounts per user, 1 GB of attachment bytes per workspace. None of these are hard ceilings — they set the index design.
- 5 new objects, ~60 new fields total, 4 new GraphQL-exposed relations, 5 new workflow triggers, 4 new workflow actions, 3 starter workflows, 3 starter templates, 1 new route (`/mail`), ~10 new React components, 1 new Go package (`backend/internal/mail`).

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Check | Status | Notes |
|---|---|---|---|
| I. Metadata-Driven Architecture | All five objects defined in `manifest.json`; no hardcoded Go structs; writes go through `GenericRepo` | PASS | Native mail-ingest is a service that writes metadata rows, not a hardcoded entity layer |
| II. Security & Data Safety | Credentials never returned in plaintext; HTML sanitized with DOMPurify on render and bluemonday on store; SQL via pgx parameterized; no inline GraphQL args | PASS | Double-sanitization: store clean, render clean |
| III. Code Quality | Only code strictly required by the 34 FRs is written; no speculative abstractions; no unrelated refactors | PASS | Composer is contenteditable, not a vendored editor |
| IV. Testing Standards | Go unit tests for ingest and thread resolver; Python E2E for happy and error paths; vite build green; manual light/dark walkthrough | PASS | Test plan enumerated in tasks.md |
| V. User Experience Consistency | Three-pane layout uses existing interaction patterns; all strings through `t()`; all colors via CSS variables; empty/loading/error states required; SVG icons only | PASS | Explicit tasks call out loading, empty, error states and dark-mode parity |
| VI. Performance Requirements | Indexed `thread_id`, `message_id`, `received_at`, `account_id`, normalized sender address; lazy-loaded route; virtualized thread list past 200 items; bundle stays under 500 KB gzipped | PASS | Performance budget captured per task |

No complexity-tracking violations.

## Project Structure

### Documentation (this feature)

```text
specs/059-email-module/
├── plan.md              # This file (/speckit.plan command output)
├── spec.md              # Feature specification (/speckit.specify output)
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/
│   └── graphql-surface.md  # New GraphQL queries/mutations and webhook payloads
├── checklists/
│   └── requirements.md  # Spec quality checklist (already passing)
└── tasks.md             # Phase 2 output (/speckit.tasks command)
```

### Source Code (repository root)

```text
backend/
├── internal/
│   ├── module/
│   │   └── modules/
│   │       └── email/
│   │           ├── manifest.json          # 5 objects, 5 triggers, 4 actions, 3 starter workflow refs, 3 starter template refs
│   │           ├── starter_workflows.json # Workflow definition blobs installed in draft on module install
│   │           └── starter_templates.json # Template rows inserted on module install
│   ├── mail/
│   │   ├── ingest.go                      # Subscribes to ChannelMessageReceived; orchestrates parse -> thread -> store -> link -> fire event
│   │   ├── ingest_test.go                 # Go unit tests: header parsing, threading, dedupe, attachment path, auto-link
│   │   ├── mime.go                        # Safe header decoding, address parsing, body MIME walk
│   │   ├── sanitize.go                    # bluemonday policy wrapper for stored HTML body
│   │   ├── thread.go                      # Thread resolver: References chain walk, Message-ID dedupe
│   │   ├── attachment.go                  # Disk writer under /var/bpms/storage/email/<workspace>/<message>/
│   │   └── crm_link.go                    # Auto-link by Person email, by Company domain, nil-safe
│   ├── engine/
│   │   └── workflow/
│   │       └── actions.go                 # Register email.reply / email.replyAll / email.forward / email.sendTemplate
│   └── graphql/
│       └── channel_webhook_handler.go     # Dispatch email channel messages to mail.Ingest
└── cmd/
    └── api/
        └── main.go                        # Wire mail.Ingest into the event bus subscriber list

app/
└── src/
    ├── pages/
    │   └── MailPage.tsx                   # Three-pane shell; lazy-loaded
    ├── components/
    │   ├── mail/
    │   │   ├── FolderList.tsx             # Inbox / Starred / Sent / Drafts / Archive / Trash / Templates
    │   │   ├── ThreadList.tsx             # Virtualized list with unread styling, density toggle, keyboard cursor
    │   │   ├── ThreadViewer.tsx           # Collapsed quotes, inline images, attachment chips, action bar
    │   │   ├── SafeHtml.tsx               # DOMPurify wrapper component, used only for email bodies
    │   │   ├── Composer.tsx               # Modal composer: to/cc/bcc chips, subject, rich text, attach, template picker
    │   │   ├── ChipInput.tsx              # Reusable address chip input with Person autocomplete
    │   │   ├── TemplatePicker.tsx         # Template listing and preview in composer
    │   │   ├── AttachmentList.tsx         # Read-side attachments with download
    │   │   ├── ShortcutHelp.tsx           # '?' overlay showing all shortcuts
    │   │   └── useMailShortcuts.ts        # Gmail-style keyboard hook, suppressed while typing in inputs
    │   └── RelatedEmails.tsx              # Emails section for Person/Company detail pages
    ├── hooks/
    │   └── useMailThreadContext.ts        # Exposes current thread_id to AIChatPanel when route matches /mail/**/:threadId
    ├── workflow/
    │   └── bpms-editors.tsx               # Add editors for email.reply and email.sendTemplate
    ├── i18n/
    │   ├── en.json                        # +40 new mail strings
    │   └── vi.json                        # +40 new mail strings
    └── index.css                          # Mail-specific utility classes using existing CSS variables
```

**Structure Decision**: Web application layout (Go backend + React frontend). All five new objects ship via the module manifest at `backend/internal/module/modules/email/manifest.json`, and a single new Go package `backend/internal/mail/` holds the ingest logic. Frontend adds one new route (`/mail`) with a dedicated components directory under `app/src/components/mail/`, keeping mail UI isolated from generic record pages. No new Go modules, no new npm workspace, no database migration files (module DDL auto-runs at install).

## Complexity Tracking

No constitutional violations. All complexity items fall inside existing patterns:

| Item | Pattern reused |
|---|---|
| New workflow triggers/actions | Same registration path as CRM module (`manifest.json -> metadata.workflow_node_type`) |
| New objects/fields | Same module installer DDL path as CRM, HRM, Finance, etc. |
| Mail page custom UI | Same pattern as WorkflowEditorPage (bespoke surface on top of metadata API) |
| Related Emails section | Same pattern as existing `RelatedRecords` component |
| Chatbot thread context | Same context-injection pattern already used for current record/object |
| Channel opt-out toggle | Same pattern as existing channel `enabled` flag |
