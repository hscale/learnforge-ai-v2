# Quickstart — Email Module

**Feature**: 059-email-module | **Date**: 2026-04-10

This document describes what a developer sees when the feature is freshly installed and how to verify it end-to-end. It doubles as the manual-test script for `speckit.implement`'s verify phase.

## Prerequisites

- Backend and frontend running locally (`go run ./cmd/api` on :9090 and `npx vite --port 3001`).
- Channels-gateway running and reachable via `CHANNELS_GATEWAY_URL`.
- A test email account (IMAP + SMTP) whose credentials are available. A dev Gmail app password works.
- Seed data loaded (`python3 backend/seed_data.py`) so there is at least one CRM Person with a matching email and one Company with a matching domain.

## Installation walkthrough

1. **Start the backend.** The module is compiled in (the installer runs automatically when a workspace is created after install, and the module row is idempotent).
2. **Install the email module on the demo workspace.** Log in as `demo@bpms.dev`, navigate to Settings → Modules, click Install next to "Email". Confirm the five objects appear under Settings → Data Model.
3. **Verify starter templates.** Open Mail (top nav or sidebar), click Compose, open the template picker. Three starter templates should be listed under "Starter": Welcome, Meeting confirmation, Quote follow-up.
4. **Verify starter workflows.** Navigate to Workflows. Three new workflows exist in draft status: "Notify on VIP sender", "Auto-acknowledge support inbox", "Convert unknown sender to lead".
5. **Connect a mailbox.** Settings → Channels → Add Email. Enter IMAP host/port, SMTP host/port, username, password, from address. Save. The channel must show a green connected indicator within 15 s.
6. **Link the channel to an email account in the module.** Settings → Email Accounts → Add Account. Pick the channel instance from the dropdown, set display name and signature, leave "Ingest inbound messages" on. Save.

## P1 acceptance walkthrough

### Story 1 — receive and reply

1. From an external mailbox (not the connected one), send a plain-text email to the connected mailbox.
2. Wait ≤ 10 s.
3. In BPMS, open Mail → Inbox. The new message must be in the list with unread styling, sender, subject, and snippet.
4. Click the thread. The viewer pane shows the message body. If HTML, it renders with quotes collapsed by default.
5. Press `r`. The composer opens with recipient, subject (prefixed with "Re:" if not already), and quoted body pre-filled.
6. Type a reply, click Send.
7. From the external mailbox, confirm the reply arrived. Inspect the headers — `In-Reply-To` and `References` should be set to the original Message-ID.
8. Reply again from the external side. In BPMS Mail, the new inbound message must appear inside the same thread (not a new one).

### Story 2 — CRM auto-linking

1. Ensure a Person exists with `emailsPrimaryEmail = alice@acme.test`.
2. From `alice@acme.test`, send a message to the connected mailbox.
3. In BPMS Mail, open the new thread — the Thread Viewer header should show a "Linked to Alice (acme.test)" badge.
4. Navigate to Alice's Person detail page. The Emails section lists the thread; clicking it deep-links to `/mail/inbox/<threadId>`.
5. From an unknown address at `acme.test`, send another message. The thread should link to the Company (Acme) even though no matching Person exists.

### Story 3 — chatbot

1. Open the AI chat panel on the Inbox.
2. Ask: "What was the last email from Alice?" — the bot should answer with a summary derived from the real persisted message body.
3. Open the thread viewer. Ask: "Draft a reply suggesting a call on Tuesday". The composer should open with a pre-filled body keyed to the current thread.
4. Turn on auto-speak in the chat panel. Ask: "Read me the last email from Alice". The response should be spoken aloud.

### Story 4 — admin flow

1. Time 90 s on a stopwatch. Start on Settings → Channels with credentials ready.
2. Click Add Email, enter all fields, Save. Stopwatch must stop below 90 s when the green indicator appears.
3. Toggle "Ingest inbound messages" off. Send another external message to the mailbox. Wait 30 s. Confirm no new row in `email_message`.
4. Toggle it back on. Subsequent messages resume ingest.

### Story 5 — starter content

Already covered in step 3 and 4 of the installation walkthrough.

## Edge-case spot checks

- **Duplicate Message-ID**: from Postgres, re-`INSERT` a webhook payload with an existing `message_id` and confirm the second insert is a no-op (unique constraint).
- **Oversize attachment**: send a 30 MB attachment. The message stores with `ingestWarning = "attachments_skipped"` and the attachment row has `filePath = NULL`.
- **Hostile HTML**: send a message containing `<script>alert(1)</script>` and an `onclick` handler. Open the thread. Confirm no alert fires and the DOM inspector shows neither the script tag nor the onclick attribute.
- **Reply-All self-exclusion**: forward a message where the user's own address is in the Cc. Press `a` to reply-all. Confirm the composer's Cc chip list does NOT contain the user's own address.
- **Shortcut suppression**: with the composer open, press `e`. It must NOT archive the thread (because the composer text area has focus).

## Build gate

```bash
# Backend
cd backend
go build ./...

# Frontend
cd ../app
npx vite build

# Tests
cd ../backend
go test ./internal/mail/...
python3 e2e_test.py
```

All four must pass before the feature is considered done.
