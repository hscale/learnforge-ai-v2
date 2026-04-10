# Contract — GraphQL surface, webhook payloads, storage paths

**Feature**: 059-email-module | **Date**: 2026-04-10

## 1. Dynamic GraphQL — generated from metadata

All five objects are exposed automatically by the existing `schema_generator.go` when the module is installed. No hand-written resolvers. The standard shape applies:

### Queries generated per object

```graphql
emailMessages(
  filter: EmailMessageFilterInput
  orderBy: [EmailMessageOrderByInput!]
  first: Int
  after: String
): EmailMessageConnection!

emailMessage(id: ID!): EmailMessage

emailThreads(
  filter: EmailThreadFilterInput
  orderBy: [EmailThreadOrderByInput!]
  first: Int
  after: String
): EmailThreadConnection!

emailThread(id: ID!): EmailThread

emailAccounts(filter: EmailAccountFilterInput, first: Int): EmailAccountConnection!
emailTemplates(filter: EmailTemplateFilterInput, first: Int): EmailTemplateConnection!
emailAttachments(filter: EmailAttachmentFilterInput, first: Int): EmailAttachmentConnection!
```

Connection shape matches existing convention: `edges[].node` + `totalCount`. findOne returns the raw object.

### Mutations generated per object

```graphql
createOneEmailMessage(input: CreateEmailMessageInput!): EmailMessage!
updateOneEmailMessage(id: ID!, input: UpdateEmailMessageInput!): EmailMessage!
deleteOneEmailMessage(id: ID!): Boolean!

# ...same for thread, account, template, attachment
```

## 2. New bespoke endpoints (small, hand-written)

### 2.1 Full-text search

```graphql
searchEmails(
  query: String!
  folder: String             # "inbox" | "sent" | "drafts" | "archive" | "trash"
  accountId: ID
  limit: Int = 50
): [EmailMessage!]!
```

Backed by the `search_vector` GIN index. Resolver lives in a new `backend/internal/graphql/mail_handler.go` to keep it off the auto-generated code path.

### 2.2 Send an email (compose or reply)

```graphql
sendEmail(input: SendEmailInput!): EmailMessage!

input SendEmailInput {
  accountId: ID!
  to: [String!]!
  cc: [String!]
  bcc: [String!]
  subject: String!
  bodyHtml: String!
  bodyText: String
  inReplyToMessageId: String     # RFC Message-ID; populates In-Reply-To + References on send
  threadId: ID                   # pre-existing thread to append to
  attachmentIds: [ID!]           # references pre-uploaded attachments
  templateId: ID                 # optional, for tracking
}
```

Resolver:
1. Validates the user owns `accountId`.
2. Creates the `email_message` row with status=`queued`.
3. Resolves threading: if `inReplyToMessageId` is set, fetches the References chain and appends the parent.
4. Calls the channels-gateway `/internal/send` with recipient, body, subject, and headers.
5. On success, updates status to `sent`, sets `sent_at`, emits `email.sent` event, returns the row.
6. On failure, updates status to `failed`, emits `email.bounced` event, returns the row with the error in `ingestWarning`.

### 2.3 Attachment upload (multipart, not GraphQL)

```
POST /mail/attachments/upload
Content-Type: multipart/form-data
Authorization: Bearer <token>

Body: file field, plus optional message_id form field

Response:
{
  "id": "uuid",
  "filename": "quote.pdf",
  "contentType": "application/pdf",
  "sizeBytes": 140231,
  "filePath": "/var/bpms/storage/email/<ws>/<msg>/uuid__quote.pdf"
}
```

REST endpoint (not GraphQL) because multipart uploads through GraphQL require server-side GraphQL-upload handling that this project does not currently carry. Matches the existing upload pattern used elsewhere in BPMS.

Server validates:
- Size ≤ 25 MB (reject with 413 otherwise).
- Path inside `/var/bpms/storage/email/<workspace_id>/`.
- File bytes scanned for zero-length / zero-byte edge case.

### 2.4 Attachment download

```
GET /mail/attachments/:id/download
Authorization: Bearer <token>
```

Streams the file with original filename in `Content-Disposition`. User must own a message linked to this attachment (row-level check).

### 2.5 Mark read / star / archive (convenience, atomic)

These are convenience wrappers that call `updateOneEmailMessage` and/or `updateOneEmailThread` but handle the "whole thread" semantics atomically on the server:

```graphql
markThreadRead(threadId: ID!, isRead: Boolean!): EmailThread!
starThread(threadId: ID!, isStarred: Boolean!): EmailThread!
archiveThread(threadId: ID!): EmailThread!
trashThread(threadId: ID!): EmailThread!
retryFailedMessage(messageId: ID!): EmailMessage!
```

## 3. Inbound webhook from channels-gateway (existing)

Already handled by `backend/internal/graphql/channel_webhook_handler.go`. For the email module we extend that handler to dispatch matching messages to `mail.Ingest` in addition to publishing to the event bus.

Incoming shape (from the gateway) — no change:

```json
{
  "tenant_id": "<workspace_uuid>",
  "channel_type": "email",
  "channel_instance_id": "<uuid>",
  "sender": {
    "address": "alice@acme.test",
    "display_name": "Alice Example"
  },
  "message": {
    "content": "plain text body",
    "subject": "Re: Quote",
    "html": "<sanitized-ish html>",
    "message_id": "<abc@acme.test>",
    "in_reply_to": "<xyz@our.test>",
    "references": "<xyz@our.test> <pqr@our.test>",
    "received_at": "2026-04-10T12:34:56Z",
    "attachments": [
      {
        "filename": "invoice.pdf",
        "content_type": "application/pdf",
        "content_id": null,
        "size_bytes": 104853,
        "data_base64": "<base64>"
      }
    ]
  },
  "metadata": { "raw_headers": { ... } }
}
```

The ingest service:
1. Checks `email_account.ingest_enabled` for the matching `channel_instance_id`; if false, no-op.
2. Normalizes headers, parses addresses.
3. Runs the thread resolver.
4. Writes `email_thread` (if new), `email_message`, and `email_attachment` rows via the generic repo.
5. Writes attachment bytes to disk (skipping if >25 MB total).
6. Runs CRM auto-link.
7. Publishes a new `email.received` event (in addition to the original `ChannelMessageReceived`).

## 4. Workflow node types registered on install

From `manifest.json`:

### Triggers

| Type | Label | Payload includes |
|---|---|---|
| `email.received` | Email received | `messageId`, `threadId`, `fromAddress`, `subject`, `personId?`, `companyId?` |
| `email.sent` | Email sent | `messageId`, `threadId`, `toAddresses`, `subject` |
| `email.bounced` | Email bounced | `messageId`, `threadId`, `errorMessage` |
| `email.threadStarted` | Email thread started | `threadId`, `subject`, `fromAddress` |
| `email.fromVip` | Email from VIP sender | `messageId`, `threadId`, `fromAddress`; condition evaluates against workspace VIP list |

### Actions

| Type | Label | Config fields |
|---|---|---|
| `email.reply` | Reply to email | `messageBody` (rich text, supports `{{record.*}}` variables), `accountId` picker |
| `email.replyAll` | Reply-all to email | same as reply |
| `email.forward` | Forward email | `toAddresses`, `messageBody` prefix, `accountId` |
| `email.sendTemplate` | Send email template | `templateId` picker, `toField` (field name on the record that holds the email), `accountId` |

Editor components for these actions live in `app/src/workflow/bpms-editors.tsx`.

## 5. Storage path contract

Attachments MUST be written at exactly:

```
/var/bpms/storage/email/<workspace_id>/<message_id>/<attachment_id>__<sanitized_filename>
```

- `workspace_id`: UUID string, no braces.
- `message_id`: the DB UUID of the `email_message` row (not the RFC Message-ID).
- `attachment_id`: the DB UUID of the `email_attachment` row.
- `sanitized_filename`: the original filename with any `/`, `\`, `..`, null byte, or control characters replaced by `_`. Limit 200 chars.

This contract is enforced by `backend/internal/mail/attachment.go` and unit-tested there.

## 6. AI system prompt additions (not a code contract, but a documented surface)

The following paragraph will be appended to `backend/internal/ai/system_prompt.go` so the chatbot knows the module exists:

> The workspace has an email module with `email_thread` and `email_message` objects. Use `query_data` to answer questions about past emails (sender, subject, body, date). When the user is viewing a thread, the current `thread_id` is injected in the context — use it when they ask to summarize or draft a reply. To draft a reply: call `create_record` on `email_message` with `direction=outbound`, `status=draft`, `threadId=<current thread>`, `inReplyTo=<parent message_id>`, and the draft body, then call `navigate_ui` to `/mail/drafts/<new id>` to open the composer. Do not auto-send; the user always confirms. For composing a brand-new email without a thread, omit `threadId` and `inReplyTo`.

No new AI tool. Three existing tools (`query_data`, `create_record`, `navigate_ui`) cover every email interaction.
