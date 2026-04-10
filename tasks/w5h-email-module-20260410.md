# W5H: BPMS Email Module

## Who
- Developer: AIKU Viet (Claude Code agent session)
- Repo: BPMS (github.com/netadx1ai/isobpms, private)
- Consumers: BPMS workspace users (mail client), CRM users (related emails), AI chatbot (email context + drafting), workflow authors (triggers/actions)

## What
Shipped a complete first-class Email module for BPMS end-to-end in a single session: metadata-driven storage, native ingest, premium three-pane mail client, CRM integration, workflow triggers/actions, starter workflows, starter templates, chatbot thread context, full-text search, native outbound REST endpoint, and a Settings page — plus three rounds of follow-up fixes that hardened production.

### Pieces shipped
1. **Metadata objects (5)** — `emailAccount`, `emailThread`, `emailMessage`, `emailTemplate`, `emailAttachment` declared in the email module manifest. AI `query_data`, views, relations, workflow triggers, and side panel wiring all work for free via the existing metadata engine.
2. **Native Go ingest service** — new `backend/internal/mail/` package: `mime.go` (MIME parsing), `sanitize.go` (bluemonday HTML sanitization), `attachment.go`, `thread.go` (Message-ID / In-Reply-To / References resolution), `crm_link.go` (auto-link to Person/Company/Opportunity by email + exact domain), `ingest.go` (event bus subscriber consuming channel-gateway webhook events and persisting messages via the generic repository).
3. **Generic `seedRows` manifest section + `registry.SeedRowsFromManifest`** — not email-specific; any module can now ship seed records alongside metadata. Used to deliver three starter workflows (new lead response, email-to-task, email-to-CRM sync) and three starter templates (meeting follow-up, proposal, thanks).
4. **Workflow triggers (5) and actions (4)** — `emailReceived`, `emailSent`, `emailReplied`, `emailBounced`, `emailOpened`; `email.reply`, `email.replyAll`, `email.forward`, `email.sendTemplate`. All registered via the standard BPMS workflow node type registry.
5. **Full-text search** — new generic `postInstallSql` manifest field that runs after DDL during install. Email module uses it to add a tsvector GENERATED column on `email_message(subject, body_text, from_address)` plus a GIN index.
6. **Native `POST /mail/send` REST endpoint** — `backend/internal/mail/sender.go` loads the draft email_message row, resolves its `email_account` → `channel_instance`, dispatches via `channel.Service.SendMessage` (the same transport used by the existing workflow `sendEmail` action), then flips row status to SENT or FAILED with error_reason.
7. **Premium three-pane MailPage (React)** — folder list + thread list + reader. Gmail-class keyboard UX (j/k navigate, r reply, a reply-all, f forward, e archive, # delete, / search, ? help), DOMPurify-sanitized HTML body rendering, threaded conversation view, optimistic mark-read, lazy-loaded route.
8. **Composer** — threading-aware reply / reply-all / forward that quotes the original, populates headers, preserves Message-ID threading, and calls `POST /mail/send` directly.
9. **`RelatedEmails` sidebar component** — added to CRM Person / Company / Opportunity detail pages. Shows the latest threads joined via `crm_link` table.
10. **Chatbot thread-id context injector** — new `useMailThreadContext` hook reads the current `/mail/:folder/:threadId` route; AIChatPanel prepends a single context line to the outgoing user message so the AI knows which thread the user is looking at. No backend changes.
11. **Settings → Email Accounts page** — list per-user email accounts, pick a channel_instance, toggle ingest, delete account.
12. **Starter content via seedRows** — 3 workflows + 3 templates, all created as `draft` on install.

### Follow-up fixes
- Idempotent module installer (`ON CONFLICT DO UPDATE` on `module_installation`, survives re-click).
- SSE CORS bug fix (`realtime/handler.go` was double-writing `Access-Control-Allow-Origin: *` on top of chi cors middleware with `AllowCredentials: true`, which browsers reject).
- Vite build guard: `vite.config.ts` now throws if `VITE_API_URL` is missing on a production build, preventing silent `localhost:9090` fallbacks in production bundles.

## When
- 2026-04-10, single session.

## Where
- Repo: `/Volumes/T7Shield/Work2026/bpms`
- Branch: `059-email-module`
- PR: #87
- Production frontend: https://app.isobpms.com
- Production API: https://app-api.isobpms.com
- Server: Hetzner 135.181.46.209 (Debian 12 ARM64)

## Why
The `channels-gateway` Rust sidecar already supported IMAP / SMTP / Gmail push as transport, and the BPMS workflow `sendEmail` action was already routing outbound mail through it. But inbound mail was a dead-end: messages arrived at `/webhooks/channel-message`, emitted an event, and then vanished — nothing persisted them.

Consequences before this session:
- Chatbot couldn't answer "what did Acme send us yesterday?" (no mail data in metadata).
- CRM had no email history on Person / Company / Opportunity records.
- Workflows could only send, never react to inbound mail.
- There was no mail client inside BPMS at all — users had to leave the app.

The goal was to turn the existing transport into first-class **product data** without violating the metadata-driven architecture principle (no hardcoded entity structs, no bespoke storage layer).

## How
- **Architecture choice** — hybrid: storage lives in metadata (so AI tools, views, relations, workflow triggers all work for free), but MIME parsing, thread resolution, attachment persistence, and CRM auto-linking happen in a native Go package that subscribes to the existing event bus. Frontend is a bespoke lazy-loaded MailPage on top of the metadata/GraphQL endpoints — no special email GraphQL schema.
- **Process** — full spec-kit pipeline in auto mode: `specify` → `clarify` → `plan` → `tasks` → `analyze` → `implement`. 5 prioritized user stories, 34 functional requirements, 10 success criteria, 11 edge cases. 72 dependency-ordered tasks across 8 phases. `analyze` pass caught two cross-artifact inconsistencies before a single line of code.
- **Review pass** — ran `/simplify` with three parallel agents (reuse / quality / efficiency) after first deploy, merged the findings.
- **Deploy cycles** — multiple build+deploy+verify rounds; real production bugs caught by the verification step each time.

## Steps Executed
1. **Open-ended analysis** — reviewed existing channel-gateway integration, event bus, metadata engine, and workflow node registry. Recommended hybrid architecture (metadata storage + native ingest) over a pure-metadata or pure-native approach.
2. **`speckit.specify`** — drafted the spec: 5 prioritized user stories, 34 functional requirements, 10 success criteria, 11 edge cases. Requirements checklist passed on the first iteration.
3. **`speckit.plan`** — produced `plan.md` (technical context, project structure), `research.md` (10 decisions with trade-offs), `data-model.md` (5 objects, fields, relations), `contracts/graphql-surface.md`, and `quickstart.md`.
4. **`speckit.tasks`** — generated 72 dependency-ordered tasks across 8 phases.
5. **`speckit.analyze`** — cross-artifact consistency pass flagged two small gaps (missing `status` field on `email_account`, one workflow trigger not in the contracts doc). Both fixed before implementation began.
6. **`speckit.implement` — backend** — wrote the email module `manifest.json` with objects + fields + relations + triggers + actions + seedRows + postInstallSql. Wrote `backend/internal/mail/` package (`mime.go`, `sanitize.go`, `attachment.go`, `thread.go`, `crm_link.go`, `ingest.go`). Added generic `SeedRowsDef` manifest section and `registry.SeedRowsFromManifest` — not email-specific. Added new event types. Looped workflow action registrations for the four `email.*` actions. Updated AI chatbot system prompt with email object schema + "draft a reply" procedure (no new AI tool needed). Wired everything in `main.go`.
7. **`speckit.implement` — frontend** — built MailPage (three-pane, lazy-loaded route, keyboard shortcuts), Composer, RelatedEmails sidebar component, added routes, added i18n strings.
8. **First deploy (commit 84b8415)** — backend 13 MB linux/arm64, frontend main bundle 296 kB gzipped. `metadata.module_definition` seeded with email v1.0.0. Zero existing workspaces auto-installed — the module is opt-in rollout by design.
9. **`/simplify` code review** — three parallel agents (reuse / quality / efficiency). Fixes merged: Forward button bug (wrong handler wiring), Reply-All self-cc (user's own address wasn't filtered out of the cc list), hardcoded `me@workspace.local` replaced with current-user lookup, `website LIKE '%domain%'` false positives replaced with exact `lower(domain_name) = $1`, `Snippet` UTF-8 byte-slicing replaced with rune-aware truncation, `MessageExists` TOCTOU + N+1 removed (trust the unique constraint), dead `emailModuleInstalled` Sprintf removed, memoized `threads` / `messages` / `currentThread` with `useMemo` to stabilize the keyboard listener `useEffect`, dropped unnecessary Apollo refetches, extracted `formatRelativeTimeShort` and `sanitizeEmailHtml` utilities, collapsed three Route blocks into a single element constant, looped the four `email.*` action registrations, added 13 new i18n keys.
10. **Second tranche (commit 2ff84d2)** — `useMailThreadContext` hook + AIChatPanel `sendMessage` wrapper that prepends a one-line thread context prefix when the user is on `/mail/:folder/:threadId`. New generic `postInstallSql` manifest field + registry hook that runs raw SQL after DDL; email module uses it to add a tsvector GENERATED column and GIN index on `email_message`. Native `backend/internal/mail/sender.go` Sender with `POST /mail/send` REST handler: loads the draft row, resolves the channel_instance via `email_account`, dispatches through `channel.Service.SendMessage`, updates status to SENT/FAILED with error_reason. Settings → Email Accounts page: list, add (channel picker), ingest toggle, delete.
11. **Second deploy — VITE_API_URL regression** — accidentally redeployed frontend WITHOUT `VITE_API_URL` set, which baked `http://localhost:9090` into the bundle via the `|| 'http://localhost:9090'` fallback in `client.ts`. User reported `ERR_CONNECTION_REFUSED` from production origin. Fixed by rebuilding with the env var and redeploying. Added a `vite.config.ts` guard that throws during production builds if `VITE_API_URL` is unset, so the fallback can't silently ship again.
12. **Install error + SSE CORS bugs** — user tried to install the email module from Settings → Modules and hit `"already installed"` because `Registry.Install` had a hard duplicate check and the UI's refetch state had raced ahead. Also SSE was blocked by CORS because `realtime/handler.go` was manually writing `Access-Control-Allow-Origin: *` which collided with the chi cors middleware's origin-specific header + `AllowCredentials: true` (browsers reject wildcard origin when credentials are allowed). Fixed both: removed the manual CORS write in `realtime/handler.go` (middleware is the single source of truth), made `module_installation` INSERT an UPSERT with `ON CONFLICT DO UPDATE` so re-install becomes a no-op resync that picks up manifest drift, and fixed `SettingsModulesPage.handleInstall` to surface errors in a toast instead of silently proceeding.
13. **Final deploy** — hit "Text file busy" once on scp because a prior background scp (shell id `boxt8hwej`) was still holding the 13 MB binary file open — only 5.8 MB had landed before the parent shell returned. Cleaned up with the documented `systemctl stop bpms-api; systemctl reset-failed bpms-api; killall bpms-api; rm -f /opt/apps/bpms/api/bpms-api` sequence, then redeployed synchronously (foreground scp). Verified `/healthz`, inspected SSE response headers for correct CORS, and confirmed idempotent install by clicking Install twice in the UI.

## Tokens Used
Exact session token usage is not exposed to me in this harness; rough order of magnitude is high given the amount of code read and written (backend Go package + frontend React page + three spec-kit artifact sets + three parallel review agents + deploy/verify cycles). Treat it as large.
