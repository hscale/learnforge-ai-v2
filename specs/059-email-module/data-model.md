# Phase 1 Data Model — Email Module

**Feature**: 059-email-module | **Date**: 2026-04-10

All five objects below ship in `backend/internal/module/modules/email/manifest.json`. At install time, the module installer creates one real PostgreSQL table per object in the workspace schema, plus foreign keys on the relation fields. Field names are camelCase in metadata, snake_case in the DB (existing BPMS convention).

## Objects

### 1. email_account

One configured mailbox owned by a user. The `channelInstanceId` points at an existing row in the channels-gateway admin API — this module never creates its own transport, it just references one.

| Field | Type | Null | Unique | Notes |
|---|---|---|---|---|
| id | UUID | no | yes | system pk |
| ownerId | RELATION(user) | no | no | per-user ownership |
| channelInstanceId | TEXT | no | yes | references channels-gateway channel instance id |
| displayName | TEXT | no | no | e.g., "Work mailbox" |
| emailAddress | EMAIL | no | no | the From/Reply-To address |
| signature | TEXT | yes | no | appended on send |
| ingestEnabled | BOOLEAN | no | no | opt-out toggle (FR-026); default true |
| createdAt | DATE_TIME | no | no | system |
| updatedAt | DATE_TIME | no | no | system |

Indexes: `(owner_id)`, `(channel_instance_id)`.

### 2. email_thread

One conversation. A thread belongs to the workspace, not to a specific user — multiple users' accounts may participate in the same thread when addressed together.

| Field | Type | Null | Unique | Notes |
|---|---|---|---|---|
| id | UUID | no | yes | system pk |
| subject | TEXT | yes | no | denormalized from first message |
| participants | JSON | no | no | array of {address, name} dicts |
| lastMessageAt | DATE_TIME | no | no | for ordering |
| messageCount | INTEGER | no | no | denormalized counter |
| state | SELECT | no | no | values: `open`, `archived`, `snoozed`, `trash`; default `open` |
| personId | RELATION(person) | yes | no | first-linked CRM Person |
| companyId | RELATION(company) | yes | no | first-linked CRM Company |
| opportunityId | RELATION(opportunity) | yes | no | manual assignment from UI |
| createdAt | DATE_TIME | no | no | system |
| updatedAt | DATE_TIME | no | no | system |

Indexes: `(last_message_at DESC)`, `(state, last_message_at DESC)`, `(person_id)`, `(company_id)`.

### 3. email_message

One email, sent or received. The heart of the module.

| Field | Type | Null | Unique | Notes |
|---|---|---|---|---|
| id | UUID | no | yes | system pk |
| threadId | RELATION(email_thread) | no | no | resolved by ingest |
| accountId | RELATION(email_account) | yes | no | null for inbound on a shared account, outbound always set |
| direction | SELECT | no | no | `inbound` / `outbound` |
| status | SELECT | no | no | `draft`, `queued`, `sent`, `failed`, `bounced`, `received` |
| messageId | TEXT | yes | yes | RFC 5322 Message-ID; UNIQUE for dedupe (FR-003) |
| inReplyTo | TEXT | yes | no | parent Message-ID header value |
| referencesHeader | TEXT | yes | no | full References header, space-separated |
| fromAddress | EMAIL | no | no | normalized lowercase |
| fromName | TEXT | yes | no | display name |
| toAddresses | JSON | no | no | array of strings |
| ccAddresses | JSON | yes | no | array of strings |
| bccAddresses | JSON | yes | no | array of strings (outbound only) |
| subject | TEXT | yes | no | as received |
| bodyText | TEXT | yes | no | plain text body |
| bodyHtml | TEXT | yes | no | sanitized by bluemonday before store |
| snippet | TEXT | yes | no | first 140 chars of body_text, for list view |
| receivedAt | DATE_TIME | yes | no | set on inbound ingest |
| sentAt | DATE_TIME | yes | no | set on outbound send success |
| isRead | BOOLEAN | no | no | default false for inbound, true for outbound |
| isStarred | BOOLEAN | no | no | default false |
| ingestWarning | TEXT | yes | no | `attachments_skipped`, `partial_mime`, etc. |
| personId | RELATION(person) | yes | no | auto-linked by sender address |
| companyId | RELATION(company) | yes | no | auto-linked by sender domain |
| opportunityId | RELATION(opportunity) | yes | no | manual tagging |
| createdAt | DATE_TIME | no | no | system |
| updatedAt | DATE_TIME | no | no | system |

Indexes:
- `UNIQUE (message_id)` — dedupe
- `(thread_id, received_at DESC)` — thread viewer query
- `(account_id, received_at DESC)` — folder queries
- `(from_address)` — sender history
- `(person_id)`, `(company_id)` — related-records queries
- `GIN(search_vector)` — full-text search (see research.md #9)

Generated column:
```sql
search_vector tsvector GENERATED ALWAYS AS (
  setweight(to_tsvector('simple', coalesce(from_address,'')), 'A') ||
  setweight(to_tsvector('simple', coalesce(subject,'')), 'B') ||
  setweight(to_tsvector('simple', coalesce(body_text,'')), 'C')
) STORED
```

This column is added by a small post-install hook because metadata DDL does not express generated columns directly.

### 4. email_template

Workspace-shared body blueprints with variable interpolation.

| Field | Type | Null | Unique | Notes |
|---|---|---|---|---|
| id | UUID | no | yes | system pk |
| name | TEXT | no | yes | unique per workspace |
| subject | TEXT | no | no | supports `{{record.field}}` variables |
| body | TEXT | no | no | supports `{{record.field}}` variables |
| category | SELECT | no | no | values: `starter`, `sales`, `support`, `marketing`, `custom`; default `custom` |
| variables | JSON | yes | no | optional list of declared variable names |
| createdAt | DATE_TIME | no | no | system |
| updatedAt | DATE_TIME | no | no | system |

Indexes: `(category, name)`.

### 5. email_attachment

One file attached to a message. Bytes on disk, metadata here.

| Field | Type | Null | Unique | Notes |
|---|---|---|---|---|
| id | UUID | no | yes | system pk |
| messageId | RELATION(email_message) | no | no | |
| filename | TEXT | no | no | original, sanitized for display |
| contentType | TEXT | no | no | MIME type |
| sizeBytes | INTEGER | no | no | exact size |
| isInline | BOOLEAN | no | no | default false |
| contentId | TEXT | yes | no | for inline images (`cid:...`) |
| filePath | TEXT | yes | no | absolute path on disk; null if skipped |
| createdAt | DATE_TIME | no | no | system |

Indexes: `(message_id)`, `(content_id)`.

## Relationships

```
user (existing)
  └── email_account [1..N] (ownerId)
        └── email_message [0..N] (accountId)
              ├── email_attachment [0..N] (messageId)
              └── email_thread (threadId)
                    ├── person [0..1] (personId) — optional CRM link
                    ├── company [0..1] (companyId) — optional CRM link
                    └── opportunity [0..1] (opportunityId) — optional CRM link

email_template  (workspace-shared, standalone)
```

## State machine — email_message.status

```
outbound:  draft ── (user clicks Send) ──► queued ── (smtp ok) ──► sent
                                                └── (smtp err) ──► failed ── (retry) ──► queued
                                                                                         └── (bounce) ──► bounced
inbound:                                        received (final)
```

No other transitions are allowed. The status column is enum-validated.

## State machine — email_thread.state

```
open ──► archived (user action)
open ──► snoozed (deferred; feature out of scope v1 but enum value reserved)
open ──► trash (user action)
archived ──► open (un-archive)
trash ──► open (restore within 30 days; hard-delete after)
```

## Validation rules derived from the spec

- `email_message.from_address` MUST be lowercase (enforced in ingest writer).
- `email_message.messageId` UNIQUE constraint enforces FR-003 (dedupe).
- `email_message.direction` must be one of the two enum values (DB CHECK).
- `email_message.status` must be one of the six enum values (DB CHECK).
- `email_account.ingestEnabled` default true; the toggle lives in the same UI that creates the account.
- `email_template.name` UNIQUE per workspace (enforced by `UNIQUE (workspace_id, name)` after the module installer adds the workspace scoping, matching CRM pattern).
- `email_attachment.filePath` MUST be inside `/var/bpms/storage/email/<workspace_id>/` (enforced in the attachment writer; path traversal is rejected).

## Quantities and index sizing

At the target scale (5,000 messages/workspace):

| Index | Estimated size | Query coverage |
|---|---|---|
| `email_message_pkey` | ~0.5 MB | PK lookup |
| `email_message_message_id_uniq` | ~1 MB | dedupe on ingest |
| `email_message_thread_received_idx` | ~1 MB | thread viewer |
| `email_message_account_received_idx` | ~1 MB | folder queries |
| `email_message_from_idx` | ~0.5 MB | sender history, chatbot queries |
| `email_message_search_gin` | ~3 MB | full-text search |
| `email_message_person_idx` | ~0.3 MB | related-records |
| `email_message_company_idx` | ~0.3 MB | related-records |

Total index footprint is acceptable (<10 MB per workspace at target scale).
