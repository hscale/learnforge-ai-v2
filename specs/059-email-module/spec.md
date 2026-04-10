# Feature Specification: Email Module

**Feature Branch**: `059-email-module`
**Created**: 2026-04-10
**Status**: Draft
**Input**: User description: "Email module for BPMS — metadata-driven storage, native mail ingest, premium mail UI, chatbot email queryability, starter workflows and templates."

## User Scenarios & Testing *(mandatory)*

### User Story 1 — Read, search, and reply to business email inside BPMS (Priority: P1)

A salesperson connects their work mailbox under Settings and then uses a dedicated Mail page inside BPMS to triage their inbox, read threaded conversations, reply or forward with templates, and attach files — without leaving the product for Outlook or Gmail.

**Why this priority**: This is the unlock. Without inbound email persistence and a usable mail UI, nothing else (chatbot email context, workflows on email events, CRM linking) can deliver value. It is the minimum viable slice of the module.

**Independent Test**: Connect one IMAP/SMTP or Gmail account, send a real email into the mailbox from an outside address, open the Mail page in BPMS, verify the message appears in the correct thread, open it, reply from BPMS, and confirm the reply arrives at the outside address with correct threading headers.

**Acceptance Scenarios**:

1. **Given** a user has connected one email account under Settings, **When** a new message arrives at that mailbox, **Then** it appears in the user's Mail page inbox within 10 seconds, grouped into the correct thread, with sender, subject, snippet preview, date, and read/unread state.
2. **Given** a user opens a thread in the Mail page, **When** they click Reply and type a message, **Then** the draft pre-fills the recipient and subject, quotes the original body, and on Send delivers the message through the connected account with `In-Reply-To` and `References` headers that keep it in the original thread on the recipient side.
3. **Given** a user selects a message with attachments, **When** they click an attachment, **Then** it downloads successfully and any inline images are rendered safely inside the message body.
4. **Given** a user is viewing their inbox, **When** they press `j`/`k` to move between messages, `r` to reply, `e` to archive, `#` to delete, and `/` to search, **Then** each shortcut performs the expected action without touching the mouse.
5. **Given** a user is composing a new message, **When** they pick a template from the template picker, **Then** the subject and body populate with template content and any record-variable placeholders (e.g., `{{record.name}}`) are left for the user to confirm or replace.

---

### User Story 2 — Inbound email becomes CRM context automatically (Priority: P1)

When a message arrives from an address that matches an existing CRM Person, or a domain that matches an existing Company, BPMS links the message to that record so the full email history appears on the Person and Company detail pages, and CRM workflows can react to email events.

**Why this priority**: This is where the module pays for itself. The value of email-in-BPMS over email-in-Gmail is that every message becomes addressable business context. Without auto-linking, users would have to categorize emails by hand and the module would be strictly worse than their mail client.

**Independent Test**: Create a Person record with an email address, send a message from that address into a connected mailbox, open the Person detail page, confirm the Emails section shows the message thread and clicking it opens the thread in the Mail page.

**Acceptance Scenarios**:

1. **Given** a Person exists with email `alice@acme.test`, **When** an inbound message arrives from `alice@acme.test`, **Then** the resulting email message record is linked to that Person and appears under the Emails section on the Person's detail page.
2. **Given** a Company exists with domain `acme.test`, **When** an inbound message arrives from an unknown address `unknown@acme.test`, **Then** the message is linked to that Company (not to a Person) and appears on the Company's detail page.
3. **Given** an inbound message has no matching Person or Company, **When** it is ingested, **Then** the message is still persisted with no CRM relation, but is discoverable in the Mail page and through the chatbot's data queries.
4. **Given** a workflow is configured with trigger `email.received` and a condition that the sender is on the VIP list, **When** a matching message arrives, **Then** the workflow fires and the configured follow-up action runs (notify, create task, etc.).

---

### User Story 3 — Chatbot can read, summarize, and draft replies against my email (Priority: P2)

The user opens the floating AI chat panel and asks questions like "Show me unread emails from Acme this week", "Summarize the latest thread with Bob", or "Draft a reply to this message that proposes a call next week". The chatbot reads the persisted email records, answers naturally, and when asked to draft, opens a pre-filled composer.

**Why this priority**: Email context inside the AI chatbot is the experience that makes the whole module feel premium and differentiated. But it depends on P1 (data has to exist) and cannot be tested before P1 is live.

**Independent Test**: With the Mail page populated from P1, open the AI chat panel on a Person detail page and ask "What was the last email from this person about?" — confirm the chatbot answers with content derived from real persisted messages, and that asking it to draft a reply opens the composer with a pre-filled body.

**Acceptance Scenarios**:

1. **Given** there are persisted messages from `alice@acme.test`, **When** the user asks the chatbot "Summarize the last email from Alice", **Then** the chatbot returns a summary derived from that message's body within one turn, without the user pasting any content.
2. **Given** the user is viewing a thread on the Mail page, **When** they ask the chatbot "Draft a reply suggesting a meeting Tuesday", **Then** the composer opens with a pre-filled body and the original thread's recipients/subject already populated.
3. **Given** the user has auto-speak enabled in the chatbot, **When** they ask "Read me the latest message from Bob", **Then** the chatbot's response is spoken aloud using the existing voice feature.

---

### User Story 4 — Admin configures a mailbox in 90 seconds (Priority: P2)

A workspace admin opens Settings, adds an email channel (IMAP/SMTP or Gmail), and within 90 seconds has a working connection with the account visible on the Mail page.

**Why this priority**: Setup friction is the silent killer. If an admin cannot get to "first green checkmark" fast, the module stalls before anyone uses it.

**Independent Test**: From a fresh install, starting on the Settings > Channels page, time how long it takes an admin who has their credentials ready to add an email channel and see the "connected" indicator.

**Acceptance Scenarios**:

1. **Given** an admin is on Settings > Channels, **When** they click "Add email" and enter host, port, username, password, and from-address, **Then** the channel is created and shows a green connected indicator within 15 seconds.
2. **Given** the connection test fails, **When** the admin is shown the error, **Then** the error message identifies which field or credential is likely wrong (host, port, TLS, credentials) in plain language.
3. **Given** an admin wants to stop auto-ingesting messages from a configured mailbox temporarily, **When** they toggle the "Ingest inbound messages" switch off, **Then** new messages from that channel are no longer persisted into email records but the channel itself stays connected.

---

### User Story 5 — Ship-ready starter workflows and templates out of the box (Priority: P3)

After installing the email module, the workspace already has three functioning starter workflows (notify on VIP sender, auto-acknowledge support mailbox, convert unknown sender to lead) and three starter templates (welcome, meeting confirmation, quote follow-up) visible in their respective editors in a draft state so admins can review and activate them.

**Why this priority**: Demonstrates value on day one and teaches users by example what the module can do. Not blocking for MVP but strongly improves time-to-value.

**Independent Test**: Install the email module on a fresh workspace, open the Workflows page, confirm the three starter workflows exist in draft state and can be inspected in the editor. Open the Mail page composer, open the template picker, confirm the three starter templates are present.

**Acceptance Scenarios**:

1. **Given** the email module has just been installed, **When** an admin opens the Workflows page, **Then** exactly three starter email workflows exist in draft status with meaningful names and descriptions.
2. **Given** a user opens the composer on the Mail page, **When** they open the template picker, **Then** the three starter templates are listed under a "Starter" or "System" category.

---

### Edge Cases

- **Malformed MIME**: an inbound message with a corrupt or truncated MIME body must be persisted with whatever headers and text are recoverable and marked with an ingest-warning flag, rather than silently dropped.
- **Attachment exceeds 25 MB ceiling**: attachment metadata (filename, size, content type) is stored but the bytes are skipped and the message is marked "some attachments skipped (size limit)".
- **Duplicate delivery**: the same RFC 5322 `Message-ID` arriving twice (e.g., IMAP replay) must not produce two records — the second delivery is a no-op.
- **Thread stitching across subject changes**: a reply that edits the subject line must still be stitched into the original thread by `References` header chain, not by subject match.
- **Unknown sender with no CRM match**: the message persists with no Person/Company relation; it still appears in the inbox and remains queryable.
- **Outbound send failure**: an SMTP failure during reply produces an `email.bounced`-style event, the message status becomes "failed", and the composer shows an actionable retry affordance.
- **HTML body with scripts or trackers**: hostile HTML must be sanitized before render (no script execution, no external network calls), with a one-click "view original" escape hatch that still does not execute scripts.
- **Opt-out on a channel**: when a mailbox has ingestion disabled, inbound messages are still received by the gateway but are not persisted into the module tables; no records are created and no workflows fire on them.
- **Multi-recipient replies (Reply All)**: Reply All must exclude the user's own address from the recipient list to prevent self-cc loops.
- **Reply quoting on top-post**: quoted history is collapsed by default with an affordance to expand; the cursor lands above the quoted block on reply.
- **Keyboard shortcuts inside form fields**: `j/k/r/e/#//` must not fire while the user is typing in the composer, search box, or any form input.

## Requirements *(mandatory)*

### Functional Requirements

**Data persistence**

- **FR-001**: System MUST persist every inbound message from any enabled email channel as a durable record with sender, recipients, subject, body (text and sanitized HTML), received timestamp, and full header metadata.
- **FR-002**: System MUST resolve each persisted message into a conversation thread by walking the RFC 5322 `References` and `In-Reply-To` headers and MUST create a new thread when no prior message exists.
- **FR-003**: System MUST dedupe by RFC 5322 `Message-ID` so that the same delivery received twice produces exactly one stored record.
- **FR-004**: System MUST persist attachment metadata (filename, content type, size, inline flag) for every attachment and MUST store attachment bytes on disk when the total attachment payload for a message is 25 MB or less. Larger payloads MUST store metadata only and mark the message "some attachments skipped".
- **FR-005**: System MUST scope email storage per workspace and MUST scope inbox ownership per user.

**Auto-linking to CRM**

- **FR-006**: System MUST attempt to link each inbound message to a CRM Person whose primary email matches the sender address.
- **FR-007**: When no Person matches but a CRM Company has a domain matching the sender address domain, the system MUST link the message to that Company.
- **FR-008**: Auto-linking MUST be non-blocking: a failure to match or link MUST NOT prevent the message from being persisted.

**Mail UI**

- **FR-009**: Users MUST be able to open a dedicated Mail page that shows a folder list, a thread list for the selected folder, and a thread viewer for the selected thread in a three-pane layout.
- **FR-010**: The thread viewer MUST render both plain text and sanitized HTML bodies, MUST collapse quoted history by default, and MUST offer a "view original" affordance.
- **FR-011**: Users MUST be able to compose new messages and reply, reply-all, or forward existing messages through a composer that supports to/cc/bcc chips, subject, rich text body, attachment upload, and template selection.
- **FR-012**: On Reply, the system MUST pre-fill recipients, subject (prefixed with "Re:" if not already), quoted original body, and set `In-Reply-To`/`References` headers so the outgoing message threads correctly on the recipient side.
- **FR-013**: Reply All MUST exclude the current user's own email addresses from the outgoing recipient list.
- **FR-014**: The Mail page MUST support Gmail-style keyboard shortcuts: `j`/`k` next/previous, `r` reply, `a` reply all, `f` forward, `e` archive, `#` delete, `s` star, `u` mark unread, `/` focus search, `c` compose. Shortcuts MUST be suppressed while the user is typing in an input or textarea.
- **FR-015**: Users MUST be able to search their mail by sender, subject, body text, and date range with results appearing within 2 seconds for the first 50 matches.
- **FR-016**: Users MUST be able to star, archive, delete, and mark-as-read/unread individual messages and whole threads.
- **FR-017**: The Mail page MUST surface failed outbound messages with a visible status and a one-click retry.

**CRM integration**

- **FR-018**: Person and Company detail pages MUST show an Emails section listing related threads in reverse-chronological order; clicking a thread MUST deep-link to that thread on the Mail page.

**Workflows**

- **FR-019**: The email module MUST register workflow trigger types `email.received`, `email.sent`, `email.bounced`, `email.threadStarted`, and `email.fromVip` so workflows can fire on email events.
- **FR-020**: The email module MUST register workflow action types `email.reply`, `email.replyAll`, `email.forward`, and `email.sendTemplate` so workflows can respond to events by sending mail.
- **FR-021**: The module MUST ship three starter workflows in draft state: "Notify on VIP sender", "Auto-acknowledge support inbox", "Convert unknown sender to lead".

**Templates**

- **FR-022**: Users MUST be able to create, edit, and delete workspace-shared email templates with a name, subject, body, and optional variable list.
- **FR-023**: Templates MUST support record-variable interpolation (e.g., `{{record.name}}`) when invoked from a workflow action that has a record context.
- **FR-024**: The module MUST ship three starter templates: "Welcome", "Meeting confirmation", "Quote follow-up".

**Settings / admin**

- **FR-025**: Admins MUST be able to add, edit, test, and remove email channels from Settings with credentials never exposed back in plain text after save.
- **FR-026**: Each email channel MUST have an "Ingest inbound messages" toggle; when off, inbound messages from that channel MUST NOT be persisted and MUST NOT trigger workflows.
- **FR-027**: Connection test failures MUST report which field or credential is likely at fault in plain language.

**Chatbot integration**

- **FR-028**: The AI chat panel MUST be able to answer questions about persisted email records (e.g., "what did Alice email me last week") using the existing data-query tool without requiring a new dedicated email tool.
- **FR-029**: When the user is on a thread view in the Mail page, the AI chat panel's context MUST include the current thread identifier so that "summarize this" and "draft a reply" resolve to that thread.
- **FR-030**: "Draft a reply" MUST open the composer pre-filled with the generated draft body, not send automatically.
- **FR-031**: Existing text-to-speech MUST work on email bodies by applying the same preprocessing as other chatbot messages (strip HTML, normalize tables and lists).

**Safety and sanitation**

- **FR-032**: HTML rendering MUST strip scripts, event handlers, and external network references by default.
- **FR-033**: External links in message bodies MUST open with `rel="noopener noreferrer"` and `target="_blank"` semantics.
- **FR-034**: Malformed MIME MUST be stored best-effort with a visible "partial" indicator rather than silently dropped.

### Key Entities

- **Email account**: a per-user configured mailbox within a workspace, tied to one channel instance in the channels gateway. Holds display name, signature, and an "ingest enabled" flag. One user can have multiple accounts.
- **Email thread**: a grouping of related messages that form one conversation. Holds subject, participants, last-message timestamp, message count, state (open/archived/snoozed), and optional relations to one Person, one Company, and one Opportunity.
- **Email message**: a single sent or received email. Holds direction (inbound/outbound), status (draft/queued/sent/failed/bounced), Message-ID, In-Reply-To, References, from, to, cc, bcc, subject, text body, sanitized HTML body, received-at, sent-at, read flag, star flag, relations to the thread, to the owning account, and optionally to a CRM Person/Company/Opportunity.
- **Email template**: a reusable subject and body blueprint with optional record-variable placeholders, owned by the workspace (not a user), with name and category.
- **Email attachment**: one file attached to a message. Holds filename, content type, size, inline flag, content-id, and a file path pointer under the workspace storage directory.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A user can read, search, reply to, and archive email entirely inside BPMS without opening any external mail client for a representative one-hour workday session.
- **SC-002**: Inbound messages appear on the user's Mail page in under 10 seconds from the moment they hit the mailbox (measured from mail server delivery timestamp to UI render).
- **SC-003**: 95% of inbound messages from known senders (email matches an existing Person or domain matches a Company) are automatically linked to the correct CRM record with no manual tagging.
- **SC-004**: A first-time admin can connect a new mailbox and see the "connected" indicator in under 90 seconds, measured from clicking "Add email".
- **SC-005**: Asking the AI chat panel "Summarize the last email from a named contact" returns an answer derived from real persisted message content within one chat turn, with no copy-paste.
- **SC-006**: Reply threading is preserved on the recipient side (the reply lands inside the original conversation) for at least 99% of replies sent from BPMS across the three most common mail clients (Gmail, Outlook, Apple Mail).
- **SC-007**: Zero scripts execute from rendered HTML bodies in a corpus of 1,000 sample messages collected from real inboxes, including messages explicitly crafted to probe the sanitizer.
- **SC-008**: After installation on a fresh workspace, three starter workflows and three starter templates are visible in the respective editors without any manual import step.
- **SC-009**: Keyboard-first users can complete the top five mail actions (next, reply, archive, delete, search) without touching the mouse, and each shortcut's response is under 100 ms from keypress to visible change.
- **SC-010**: A connected mailbox with "Ingest inbound messages" toggled off produces zero new email records over a 24-hour window and fires zero email workflows.

## Assumptions

- The channels-gateway IMAP/SMTP and Gmail push transports are already in production and will continue to deliver `ChannelMessageReceived` webhooks to the BPMS backend. The email module is built on top of that existing transport, not replacing it.
- The existing metadata-driven object engine can host these five objects as a module manifest the same way the CRM module hosts Person/Company/Opportunity. No changes to the object engine are assumed beyond whatever small additions are needed for the mail ingest service to write through it.
- `/var/bpms/storage` is writable on both local dev and production (Hetzner 135.181.46.209) and is backed up alongside the database.
- Attachment bytes will live on the local filesystem, not an object store, for the first release. A future release may migrate to S3-compatible storage without changing the metadata shape.
- Rich-text composition in the composer is based on a small, well-understood rich-text editing surface; a full-fidelity Word-equivalent is explicitly out of scope.
- Full-text search uses PostgreSQL's built-in search against sender/subject/body fields. A dedicated search engine is out of scope for this release.
- Contacts auto-complete in the composer draws from CRM Person records in the same workspace, not a separate address book.
- Email signatures are stored per email account and appended on send; a full templating language for signatures is out of scope.
- Calendar invites (iCal attachments) are persisted as attachments but are not parsed into BPMS calendar events in this release.
- Snooze, smart labels, and conversation muting are out of scope for the initial release. Star, archive, and delete are in scope.
- Mobile support for the Mail page is expected to work via the existing responsive patterns (bottom nav, collapsible panels) but a native mobile app experience is out of scope.
- Access control mirrors the existing record-level and field-level permissions: a user sees only messages on accounts they own, unless they have been granted workspace-wide mail-admin permission.
