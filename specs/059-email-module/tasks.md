# Tasks: Email Module

**Input**: Design documents from `/specs/059-email-module/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/graphql-surface.md

**Organization**: Tasks are grouped by user story. US1 and US2 are both P1 and can be delivered in a single MVP slice. US3–US5 layer on top.

## Format: `[ID] [P?] [Story] Description`

- `[P]` means can run in parallel with other `[P]` tasks in the same phase (no file conflicts).
- `[Story]` is US1–US5 or SET/FOUND for setup/foundational work.

---

## Phase 1 — Setup

- [ ] **T001** [SET] Create directory `backend/internal/module/modules/email/` and empty `backend/internal/mail/` package directory.
- [ ] **T002** [SET] [P] Add `github.com/microcosm-cc/bluemonday` to `backend/go.mod` via `go get`.
- [ ] **T003** [SET] [P] Add `dompurify` to `app/package.json` via `npm install dompurify @types/dompurify`.
- [ ] **T004** [SET] [P] Create `app/src/components/mail/` directory.

**Checkpoint**: dependencies installed, scaffold directories exist.

---

## Phase 2 — Foundational (Blocking prerequisites for every user story)

- [ ] **T005** [FOUND] Write `backend/internal/module/modules/email/manifest.json` with all 5 objects, all fields and relations from `data-model.md`, the 5 triggers + 4 actions from `contracts/graphql-surface.md`, AND a `navigation_items` array containing one row `{path: "/mail", label_key: "nav.mail", icon: "IconMail"}`. The installer must UPSERT navigation rows on `(workspace_id, path)` per memory `feedback_module_nav_duplicates.md`.
- [ ] **T006** [FOUND] Write `backend/internal/module/modules/email/starter_templates.json` with 3 starter templates (Welcome, Meeting confirmation, Quote follow-up).
- [ ] **T007** [FOUND] Write `backend/internal/module/modules/email/starter_workflows.json` with 3 draft starter workflows (Notify on VIP sender, Auto-acknowledge support inbox, Convert unknown sender to lead).
- [ ] **T008** [FOUND] Extend the module installer (`backend/internal/module/registry.go` or equivalent) to read `starter_templates.json` and `starter_workflows.json` if present and upsert rows into `email_template` and `metadata.workflow_definition` at install time. Use UPSERT semantics (memory `feedback_module_upsert.md`).
- [ ] **T009** [FOUND] Add the post-install hook to create the `search_vector tsvector GENERATED` column and `GIN` index on `email_message`. Hook lives next to the generic DDL path and is no-op if the column already exists.
- [ ] **T010** [FOUND] Register the email module in the module registry so `registry.Install()` picks it up alongside CRM, HRM, etc.

**Checkpoint**: Installing the module on a workspace creates all tables, indexes, starter rows; frontend can list them via the metadata API.

---

## Phase 3 — User Story 1 (P1): Read, search, and reply to business email inside BPMS

**Goal**: A connected mailbox's inbound messages persist, appear on the Mail page, and can be replied to through a composer that preserves threading.

**Independent Test**: [quickstart.md — "Story 1 — receive and reply"](../quickstart.md).

### Backend — ingest

- [ ] **T011** [US1] Create `backend/internal/mail/mime.go` with helpers: `normalizeAddress`, `decodeHeader`, `parseAddressList`, `walkAttachments` (operating on the normalized payload from the gateway, not raw MIME).
- [ ] **T012** [US1] Create `backend/internal/mail/sanitize.go` with a `SanitizeHTML(in string) string` wrapper around `bluemonday.UGCPolicy()` customized per `research.md` #2 (allowed tags, attributes, styles).
- [ ] **T013** [US1] Create `backend/internal/mail/thread.go` implementing the thread resolver from `research.md` #3: walks References/In-Reply-To, dedupes by Message-ID, creates new `email_thread` if no parent found.
- [ ] **T014** [US1] Create `backend/internal/mail/attachment.go` with `WriteAttachment(workspaceID, messageID, attachmentID, filename, bytes)` that writes to `/var/bpms/storage/email/<workspace_id>/<message_id>/<attachment_id>__<sanitized_filename>`, enforces 25 MB per-message ceiling, returns file path.
- [ ] **T015** [US1] Create `backend/internal/mail/crm_link.go` with `AutoLinkSender(ctx, workspaceID, fromAddress) (personID *uuid.UUID, companyID *uuid.UUID)` that runs the resolver from `research.md` #5.
- [ ] **T016** [US1] Create `backend/internal/mail/ingest.go` with `type Ingester struct{ ... }` and `func (i *Ingester) HandleChannelMessage(ctx, evt)` that: checks account ingest flag, parses headers, resolves thread, writes `email_thread`/`email_message`/`email_attachment` via the generic repo, runs CRM auto-link, emits an `email.received` event on the bus.
- [ ] **T017** [US1] Create `backend/internal/mail/ingest_test.go` with Go unit tests for:
  - Header normalization (RFC 2047 decoding, lowercasing).
  - Thread resolver: new thread, reply in existing thread, deeply nested References.
  - Dedupe: same Message-ID arriving twice writes one row.
  - Attachment path construction and 25 MB ceiling.
  - CRM auto-link: Person match, Company domain match, no match.
- [ ] **T018** [US1] Wire `Ingester` into the event bus at `backend/cmd/api/main.go`, subscribing to `ChannelMessageReceived` for `channel_type == "email"`.
- [ ] **T019** [US1] Extend `backend/internal/graphql/channel_webhook_handler.go` to include the attachments array in the event payload (currently `gmail_push.rs` and `email_channel.rs` already forward attachments through the gateway; confirm the handler does not drop them on the way through).

### Backend — send and convenience

- [ ] **T020** [US1] Create `backend/internal/graphql/mail_handler.go` with:
  - `sendEmail` mutation resolver (contract 2.2).
  - `searchEmails` query resolver backed by `search_vector` (contract 2.1).
  - `markThreadRead`, `starThread`, `archiveThread`, `trashThread`, `retryFailedMessage` convenience mutations (contract 2.5).
- [ ] **T021** [US1] Register `mail_handler.go` resolvers alongside auth/process/metadata handlers in `backend/cmd/api/main.go`.
- [ ] **T022** [US1] Register `email.reply`, `email.replyAll`, `email.forward`, `email.sendTemplate` actions in `backend/internal/engine/workflow/actions.go`. Each delegates to the shared send path in `mail_handler.go` (or a helper package) so workflow-triggered and UI-triggered sends share one code path.
- [ ] **T023** [US1] Add REST endpoints `POST /mail/attachments/upload` and `GET /mail/attachments/:id/download` in a new `backend/internal/graphql/mail_attachments.go` handler. Enforce 25 MB cap on upload, row-level ownership check on download. Frontend callers MUST use `getValidToken()` from `app/src/graphql/client.ts` for Authorization headers per memory `feedback_token_refresh.md`.

### Backend — tests

- [ ] **T024** [US1] Extend `backend/e2e_test.py` with a happy-path email test: install module, create account, simulate webhook, assert thread/message/attachment rows, send reply via `sendEmail` mutation, assert threading headers on the gateway send call.
- [ ] **T025** [US1] Extend `backend/e2e_test.py` with an error-path test: ingest with `ingestEnabled=false` → no rows; oversized attachment → metadata rows but `filePath=NULL`; duplicate Message-ID → single row.

### Frontend — Mail page shell

- [ ] **T026** [US1] Create `app/src/pages/MailPage.tsx` as a three-pane layout shell with left column `FolderList`, middle column `ThreadList`, right column `ThreadViewer` or empty state. Lazy-loaded via `React.lazy` in the router.
- [ ] **T027** [US1] Wire routes `/mail`, `/mail/:folder`, `/mail/:folder/:threadId`, `/mail/drafts/:messageId` in `App.tsx`. Add sidebar nav entry "Mail" with icon.
- [ ] **T028** [US1] [P] Create `app/src/components/mail/FolderList.tsx` with Inbox, Starred, Sent, Drafts, Archive, Trash, Templates. Uses existing CSS variables.
- [ ] **T029** [US1] [P] Create `app/src/components/mail/ThreadList.tsx` that queries `emailThreads` via Apollo, filters by folder, renders virtualized (CSS `contain: strict` + windowed render for > 200 items), shows unread styling, snippet, date, sender. Keyboard cursor via `data-selected`.
- [ ] **T030** [US1] [P] Create `app/src/components/mail/SafeHtml.tsx` — a DOMPurify-backed component that accepts `html` prop and renders sanitized output inside a `div`. Strict allowlist per `research.md` #2.
- [ ] **T031** [US1] [P] Create `app/src/components/mail/ThreadViewer.tsx` that queries `emailThread(id)` with nested messages, renders each message with collapsible quoted-history block, uses `SafeHtml` for HTML bodies, shows attachments and action bar (Reply, Reply All, Forward, Archive, Delete, Star, Mark Unread). Image loading deferred behind a "Show images" toggle.
- [ ] **T032** [US1] [P] Create `app/src/components/mail/AttachmentList.tsx` for rendering attachment chips with download links (calls `/mail/attachments/:id/download`).

### Frontend — composer

- [ ] **T033** [US1] Create `app/src/components/mail/ChipInput.tsx` — controlled chip input with Person autocomplete querying the CRM via Apollo.
- [ ] **T034** [US1] Create `app/src/components/mail/TemplatePicker.tsx` — queries `emailTemplates`, shows a dropdown/modal with preview, on pick populates composer fields with variable substitution.
- [ ] **T035** [US1] Create `app/src/components/mail/Composer.tsx` — modal-style composer with account picker, To/Cc/Bcc `ChipInput`s, subject, rich-text contenteditable body with small formatting toolbar (bold/italic/underline/list/link/quote via `document.execCommand`), attachment drop zone calling the upload REST endpoint, template picker, Send button. On Send calls the `sendEmail` mutation. Sanitizes body through DOMPurify before submit.
- [ ] **T036** [US1] Composer reply mode: when opened with `{inReplyToMessageId, threadId, account}`, pre-fill recipients (excluding own address in Reply-All mode), subject (with "Re:" prefix), quoted body collapsed above the insertion point.

### Frontend — shortcuts and search

- [ ] **T037** [US1] Create `app/src/components/mail/useMailShortcuts.ts` with a single `keydown` listener that maps `j`, `k`, `r`, `a`, `f`, `e`, `#`, `s`, `u`, `/`, `c`, `?` to actions, and suppresses itself when the focused element is an `input`, `textarea`, or `[contenteditable=true]`.
- [ ] **T038** [US1] [P] Create `app/src/components/mail/ShortcutHelp.tsx` — overlay shown when `?` is pressed, listing all shortcuts. Uses the existing overlay/backdrop pattern.
- [ ] **T039** [US1] [P] Add a search box in the Mail page top bar bound to the `searchEmails` query; results replace the thread list while a query is active, with a "Clear" affordance. Debounced 250 ms.

### Frontend — i18n and polish

- [ ] **T040** [US1] Add ~40 new translation keys to `app/src/i18n/en.json` and `app/src/i18n/vi.json`: folder names, shortcut labels, composer labels, action names, empty states, error messages.
- [ ] **T041** [US1] Add mail-specific utility classes to `app/src/index.css` using existing CSS variables: `.mail-thread-row`, `.mail-thread-row--unread`, `.mail-viewer`, `.mail-composer`, `.mail-chip`, etc. Verify dark mode parity.
- [ ] **T042** [US1] Add loading, empty, and error states to all mail components: no messages → friendly empty state with SVG illustration; fetch error → error card with retry; loading → skeleton rows.

**Checkpoint US1**: A user can connect a mailbox, receive mail, read a threaded conversation, reply through a composer, and use keyboard shortcuts to move around.

---

## Phase 4 — User Story 2 (P1): Inbound email becomes CRM context automatically

**Goal**: Inbound messages from known senders land on Person/Company detail pages and email workflow triggers fire.

Depends on Phase 2 and the ingest pipeline from US1 (T015, T016).

### Backend

- [ ] **T043** [US2] Add unit tests to `ingest_test.go` covering auto-link paths: Person match wins over Company match; Company domain match fallback; no match stays null.
- [ ] **T044** [US2] Ensure `email.received`, `email.threadStarted`, and `email.fromVip` events are emitted with the payloads documented in `contracts/graphql-surface.md` §4. VIP evaluation uses a workspace-setting list; if absent, the `email.fromVip` trigger simply never fires.
- [ ] **T045** [US2] Implement a VIP list workspace setting (reuse existing `platform_setting` or `core.workspace_setting` patterns). No UI yet; the value is seeded to empty on install.

### Frontend

- [ ] **T046** [US2] Create `app/src/components/RelatedEmails.tsx` that queries `emailThreads(filter: {personId: $id})` or `{companyId: $id}`, renders a reverse-chronological list, and links each item to `/mail/inbox/<threadId>`.
- [ ] **T047** [US2] Add `RelatedEmails` to the Person detail page layout (an "Emails" section below existing related records).
- [ ] **T048** [US2] Add `RelatedEmails` to the Company detail page layout.
- [ ] **T049** [US2] Add EN/VI translation keys for the new section heading and empty states.

### Tests

- [ ] **T050** [US2] Extend `e2e_test.py` with: create Person(email=alice@acme.test), simulate inbound from alice@acme.test, assert the resulting message has `personId` set; create Company(domain=acme.test), inbound from stranger@acme.test, assert `companyId` set and `personId` null.
- [ ] **T051** [US2] Create a workflow with `email.received` trigger and a notify action in the e2e test, assert notification fires on inbound.

**Checkpoint US2**: Sending an email from a known contact lands it on the contact's detail page and fires matching workflows.

---

## Phase 5 — User Story 3 (P2): Chatbot email queryability

**Goal**: The AI chat panel can read, summarize, and draft against email without any new AI tool.

### Backend

- [ ] **T052** [US3] Extend `backend/internal/ai/system_prompt.go` with the email-module paragraph from `contracts/graphql-surface.md` §6.

### Frontend

- [ ] **T053** [US3] Create `app/src/hooks/useMailThreadContext.ts` that returns the current thread id when the route matches `/mail/**/:threadId`, otherwise null.
- [ ] **T054** [US3] Wire `useMailThreadContext` into `AIChatPanel`'s system-context injector so the current thread id is appended to the panel's session context when present.
- [ ] **T055** [US3] On chatbot `create_record` calls targeting `email_message`, ensure the UI opens the composer at `/mail/drafts/<id>` when the chatbot follows up with `navigate_ui`. No code change expected — this is a verification that the existing composer route handles the draft id correctly (add a small test if needed).
- [ ] **T056** [US3] Verify TTS preprocessing handles HTML email bodies: strip tags and normalize lists/tables per existing `feedback_tts_text_processing.md`. If a gap exists, add the email case to the preprocessing util.

### Tests

- [ ] **T057** [US3] Manual chatbot verification per quickstart "Story 3 — chatbot". Capture a short scripted test transcript in the quickstart doc.

**Checkpoint US3**: Asking the chatbot about email yields a real answer; "draft a reply" opens the composer.

---

## Phase 6 — User Story 4 (P2): Admin flow

**Goal**: Adding a mailbox is fast and the ingest opt-out toggle works.

### Backend

- [ ] **T058** [US4] Ensure `email_account.ingestEnabled` is respected in the ingest path (guard in `ingest.go`). Covered partially by T016; add an explicit regression test.

### Frontend

- [ ] **T059** [US4] In the existing `SettingsChannelsPage.tsx`, improve the "Add email" flow: clearer field labels, port defaults (993/465), plain-language error surface when the connection test fails (map gateway error codes to localized strings like "Wrong username or password" / "Can't reach IMAP server — check host/port").
- [ ] **T060** [US4] Create a new `SettingsEmailAccountsPage.tsx` at `app/src/pages/SettingsEmailAccountsPage.tsx` that lists per-user `email_account` rows with the "Ingest inbound messages" toggle surfaced as a prominent switch. Reuse the existing settings layout.
- [ ] **T061** [US4] Add nav entry for "Email Accounts" under Settings and wire the route.
- [ ] **T062** [US4] Add EN/VI translation keys for all new settings strings.

### Tests

- [ ] **T063** [US4] Extend `e2e_test.py` with: toggle `ingestEnabled=false`, simulate inbound, assert zero new messages; toggle back on, simulate, assert one message.

**Checkpoint US4**: An admin can add, test, and opt-out a mailbox in under 90 seconds.

---

## Phase 7 — User Story 5 (P3): Starter workflows and templates ship in box

Covered mostly by Phase 2 foundational tasks (T006, T007, T008). This phase adds the acceptance verification and any UI needed to surface them.

- [ ] **T064** [US5] After module install, open the Workflows page and visually verify that the three starter workflows exist in draft. If the sidebar does not surface starter workflows in a discoverable way, add a "Starter" filter pill (reuse the existing chip UI).
- [ ] **T065** [US5] Verify templates appear in the composer template picker under a "Starter" category, grouped ahead of user-created templates.
- [ ] **T066** [US5] Add a short in-app notice (toast or banner) on first entry to the Mail page after install: "3 starter workflows and 3 starter templates are ready — review them under Workflows / Templates." One-time, dismissible, translation-keyed.

**Checkpoint US5**: A fresh install advertises its out-of-box value.

---

## Phase 8 — Cross-cutting polish (apply after US1–US5 are green)

- [ ] **T067** [POLISH] [P] Run `npx vite build` and verify the main bundle stays under the 500 KB gzipped ceiling (Principle VI). If it grows, ensure the Mail page and composer are in lazy chunks.
- [ ] **T068** [POLISH] [P] Run the full `backend/e2e_test.py` suite and confirm green.
- [ ] **T069** [POLISH] [P] Run `go test ./internal/mail/...` and confirm green.
- [ ] **T070** [POLISH] [P] Manual light/dark theme walkthrough of the Mail page and all new settings pages (Principle V).
- [ ] **T071** [POLISH] [P] i18n audit: grep new files for hardcoded strings, confirm all strings route through `t()`.
- [ ] **T072** [POLISH] Update project CLAUDE.md with a small "Email module" section pointing to the module directory and the new UI.

---

## Parallel execution hints

Within each phase, tasks marked `[P]` touch different files and can be run in parallel by separate implementers or separate agent subtasks. Serial tasks inside a phase generally share a file (e.g., `ingest.go` tasks) and should be sequenced.

## Independent test checkpoints

Each user story has its own checkpoint in `quickstart.md`. After finishing a story, run that story's checkpoint independently before moving to the next — this validates the MVP discipline of the spec.
