# Phase 0 Research — Email Module

**Feature**: 059-email-module | **Date**: 2026-04-10

## Decisions

### 1. Where MIME is parsed: Rust gateway or Go ingest?

**Decision**: Parse MIME once in the Go ingest service. The channels-gateway already uses `mail-parser` on the Rust side and forwards normalized `ChannelMessage` payloads containing sender, subject, plain text, HTML, and attachment entries. The Go ingest service does a second, lightweight normalization (RFC 2047 header decoding, address parsing, safe UTF-8, size guard) but does NOT re-parse raw MIME bytes.

**Why**: Keeping MIME knowledge on the gateway side means one canonical parser across all transports (IMAP, Gmail push, future S/MIME). Duplicating parsing in Go would double the attack surface for malformed-MIME bugs and would fork behavior across channels.

**Alternative considered**: Send raw RFC 822 bytes through the webhook, parse in Go. Rejected because the gateway already decomposes the message for Slack/Telegram/etc., and re-assembling raw bytes just to re-parse them would cost performance and correctness.

### 2. HTML sanitization: single-pass or double-pass?

**Decision**: **Double-pass**. Sanitize with `bluemonday` (UGC policy) in Go before storing `body_html`, and sanitize again with `DOMPurify` on the frontend right before `dangerouslySetInnerHTML` render. Store is clean, render is clean.

**Why**: A single store-time sanitization can silently let malicious markup through if the store is ever bypassed (e.g., a future admin import). A single render-time sanitization can silently fail if a non-React surface ever reads the field. Double-pass costs negligible CPU and is the industry norm for mail UIs.

**Policy details**:
- Allowed tags: `a`, `b`, `blockquote`, `br`, `code`, `div`, `em`, `h1`–`h6`, `hr`, `i`, `img`, `li`, `ol`, `p`, `pre`, `span`, `strong`, `table`, `tbody`, `td`, `th`, `thead`, `tr`, `u`, `ul`.
- Allowed attributes: `href` (on `a`, with `http`/`https`/`mailto` only), `src` (on `img`, with `cid:` for inline + `https:` optional), `alt`, `title`, `colspan`, `rowspan`, `style` (restricted to color, background-color, font-weight, font-style, text-decoration, text-align).
- External network loads: default deny. Images must be explicitly unblocked per message via a "Show images" affordance. CSS `url(...)` references stripped.
- Links force `rel="noopener noreferrer"` and `target="_blank"`.

**Alternative considered**: Store raw HTML and sanitize only on render. Rejected per defense-in-depth.

### 3. Thread resolution algorithm

**Decision**: Walk `References` header (space-separated Message-IDs, most recent last) and the `In-Reply-To` header. Use the following resolution order:

1. If the message's own `Message-ID` already exists in `email_message.message_id`, treat as duplicate and no-op (FR-003).
2. Otherwise, collect parent candidate IDs from `In-Reply-To` plus every entry in `References`.
3. Look up existing `email_message` rows whose `message_id` matches any candidate, in order from most-recent-references-entry down to `In-Reply-To`. Use the `thread_id` of the first match as this message's `thread_id`.
4. If none match, create a new `email_thread` and use its id.
5. Update the thread's `last_message_at`, `message_count`, and `participants` JSONB on insert.

**Why**: This is the RFC 5322 / Gmail-compatible algorithm. It tolerates subject changes, forked replies, and cross-client quirks. Subject-based matching is only used as a fallback when both `References` and `In-Reply-To` are absent (rare, mostly spam or hand-typed mails from scripts).

### 4. Attachment storage path and size ceiling

**Decision**: Store attachment bytes on disk under `/var/bpms/storage/email/<workspace_id>/<message_id>/<attachment_id>__<filename>`. Enforce a 25 MB total-payload ceiling per message at write time. If total size exceeds the ceiling, store metadata rows (filename, size, content type, inline flag) but set `file_path = NULL` and mark the parent message's `ingest_warning = "attachments_skipped"`.

**Why**: Filesystem matches the project's existing upload storage convention. 25 MB matches the channels-gateway default for the email channel (`default_max_attachment_bytes`). Storing bytes in Postgres would bloat the database and complicate backup rotation. S3 migration is explicitly deferred.

**Filename safety**: the filename segment of the stored path uses the DB-generated `attachment_id` as a prefix to prevent collisions and filename-based directory traversal. Original filename is preserved in the metadata row for UI display.

### 5. CRM auto-linking rules

**Decision**: On every inbound `email_message` insert, run this resolver in order:

1. Normalize sender address to lowercase.
2. Query `person` where `emails_primary_email` equals the sender address (exact match).
3. If exactly one match, set `email_message.person_id` and `email_thread.person_id` (if unset).
4. If not linked to a Person, extract domain (`@acme.test -> acme.test`), query `company` where `domain_name` equals the domain.
5. If exactly one match, set `email_message.company_id` and `email_thread.company_id` (if unset).
6. If any lookup returns zero or multiple rows, leave the relation null and log a debug line.

**Why**: Matches the spec's FR-006/FR-007 exactly. Non-blocking per FR-008. The "exactly one" rule prevents ambiguous auto-assignment to the wrong Person when two contacts share an email.

**Follow-up**: a later release can add opt-in fuzzy matching (display-name heuristics) behind a workspace setting.

### 6. Composer rich-text surface

**Decision**: Plain `contenteditable=true` on a div, plus a thin formatting toolbar (bold, italic, underline, bullet list, numbered list, link, quote) that uses `document.execCommand` for the initial release. On send, serialize innerHTML through DOMPurify with the same allowlist used for rendering.

**Why**: The composer needs approximately 8 formatting features. A 200 KB rich-text library (Slate, Tiptap, Lexical, etc.) would consume the entire Principle VI bundle budget for a single page. `contenteditable` has known quirks but the feature surface is small enough that the cost-benefit favors avoiding a library dependency.

**Tradeoff**: cursor edge cases and nested list behavior on Safari will be occasionally rough. That is an acceptable tradeoff for the first release; a follow-up task can migrate to Tiptap behind a lazy import if the feedback demands it.

### 7. Keyboard shortcut scope and focus handling

**Decision**: Implement shortcuts in a single `useMailShortcuts` hook that attaches one `keydown` listener on the `MailPage` root. The listener suppresses itself when `document.activeElement` is any `input`, `textarea`, `[contenteditable="true"]`, or any element with `data-mail-shortcuts-ignore`. The `?` key opens a shortcut help overlay.

**Why**: One central handler keeps the debug story simple (one place to breakpoint when a shortcut misfires) and prevents shortcut handlers leaking across routes. Per memory `feedback_css_cascade_order.md`-adjacent lessons, centralizing complex interaction is safer than sprinkling listeners.

### 8. Chatbot integration — reuse `query_data`, not a new tool

**Decision**: Add no new AI tool. Instead:

1. Extend the AI system prompt with a paragraph describing the `email_thread` and `email_message` objects so the model knows they exist and can use `query_data`, `create_record`, `update_record` against them.
2. Add a new route-aware context injector in `AIChatPanel` that reads `useMailThreadContext()` and appends the current `thread_id` to the system context whenever the user is on `/mail/:folder/:threadId`.
3. "Draft a reply" works by the model calling `create_record` on `email_message` with `direction = outbound`, `status = draft`, `in_reply_to = <parent_message_id>`, `thread_id = <current_thread_id>`, then calling `navigate_ui` to `/mail/drafts/<new_message_id>` to open the composer.

**Why**: Keeps the AI tool surface small (per memory `feedback_ai_tool_design.md`: thin executors, domain knowledge in the system prompt). Gives the chatbot email capabilities essentially for free. Avoids a bespoke `compose_reply` tool that would be one more thing to maintain.

### 9. Search implementation

**Decision**: Use PostgreSQL full-text search on a `GENERATED` `search_vector tsvector` column on `email_message` covering `from_address`, `subject`, and `body_text`. Back it with a `GIN` index. Query via a new `searchEmails` GraphQL query that the Mail page search box calls.

**Why**: Meets FR-015 (2 s for 50 matches) comfortably at our scale (5 K messages/workspace). No external search infrastructure, no reindex jobs, no new operational surface. The `GENERATED` column keeps search in sync with writes automatically.

### 10. Route layout

**Decision**: Routes:

- `/mail` → redirects to `/mail/inbox`
- `/mail/:folder` → shows the thread list for the folder; thread viewer is empty-state
- `/mail/:folder/:threadId` → thread list highlights the selected thread; thread viewer renders it
- `/mail/drafts/:messageId` → opens the composer in-place (thread viewer column replaced by composer)

**Why**: Deep-linkable. Back/forward browser semantics match Gmail muscle memory. Chatbot "navigate to the draft" target is unambiguous.

## Rejected directions

- **A hardcoded Go `mail` package with its own tables and GraphQL types.** Violates Principle I and forfeits the free `query_data` AI integration. See Summary in plan.md.
- **Tiptap / Lexical / Slate for the composer.** Too heavy for a first release; defer.
- **Storing attachments in Postgres `bytea`.** Bloats DB, complicates backups, no benefit at 25 MB ceiling.
- **A dedicated `compose_email` AI tool.** Violates memory `feedback_ai_tool_design.md`. `create_record` + `navigate_ui` already compose the same effect.
- **Background worker queue for ingest.** The `ChannelMessageReceived` event bus is already asynchronous and the ingest pipeline takes a few hundred milliseconds per message. A separate queue adds operational complexity with no throughput need at current scale.

## Open questions deferred to later releases

- S3-compatible attachment storage (path-compatible, transparent migration).
- Snooze, smart labels, conversation muting.
- iCal event parsing into BPMS calendar records.
- Signature templating language (variables, conditionals).
- Per-user preferences for composer defaults (font, sign-off).
- Cross-workspace email federation for multi-tenant shared support inboxes.
