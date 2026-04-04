# Feature Specification: AI Chat Persistence

**Feature Branch**: `012-ai-chat-persistence`
**Created**: 2026-04-04
**Status**: Draft
**Input**: Persist AI chatbot conversations to database with hybrid in-memory/DB approach

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Conversations Survive Server Restart (Priority: P1)

A user has an ongoing AI chat conversation with context about their
workspace. The server restarts (deploy, crash, maintenance). When
the user returns, the chat panel loads their most recent conversation
with full message history — they can continue where they left off
without re-explaining context.

**Why this priority**: Without persistence, every deploy loses all
active conversations. Users lose trust in the AI assistant if
context disappears unpredictably.

**Independent Test**: User sends a message, server restarts, user
refreshes the page — the chat panel shows the previous conversation
with all messages intact.

**Acceptance Scenarios**:

1. **Given** a user with an active conversation, **When** the server
   restarts and the user reopens the chat, **Then** all previous
   messages (user, assistant, tool calls, tool results) are displayed.
2. **Given** a conversation with 50+ messages, **When** loaded from
   storage, **Then** all messages render correctly with proper
   formatting (markdown, tables, tool cards).
3. **Given** a loaded conversation, **When** the user sends a new
   message, **Then** the AI has full context from the stored
   conversation history and responds coherently.

---

### User Story 2 - Conversation History List (Priority: P2)

A user opens the chat panel and sees a list of their past
conversations. Each shows a title (derived from the first message
or AI-generated summary), date, and message count. The user can
select any conversation to view it, or start a new one.

**Why this priority**: Users need to find and revisit past
conversations — especially ones where the AI created objects or
modified data. This is essential for accountability.

**Independent Test**: User has 5 past conversations. Opens chat,
sees a list with titles and dates, clicks one, sees the full
message history.

**Acceptance Scenarios**:

1. **Given** a user with multiple past conversations, **When** they
   open the chat panel, **Then** they see a list of conversations
   sorted by most recent, showing title and relative time.
2. **Given** the conversation list, **When** the user clicks a
   conversation, **Then** the full message history loads in the
   chat panel.
3. **Given** the conversation list, **When** the user clicks
   "New Chat", **Then** a fresh conversation starts with the
   welcome message.

---

### User Story 3 - AI Tool Execution Audit Trail (Priority: P2)

An admin reviews what the AI assistant has done in the workspace —
which objects were created, records modified, workflows built. The
conversation history serves as an audit trail showing the exact
tool calls, their inputs, and results, linked to the user who
initiated them.

**Why this priority**: When AI modifies real data (creates objects,
updates records, deletes entries), there must be a traceable record
of what happened and who authorized it.

**Independent Test**: Admin opens a past conversation where AI
created an object. The tool call shows the exact input (object
name, fields) and result (created ID).

**Acceptance Scenarios**:

1. **Given** a conversation where the AI used tools, **When** viewing
   the conversation history, **Then** tool calls are visible with
   tool name, input parameters, and result/error.
2. **Given** multiple users in a workspace, **When** an admin
   reviews conversations, **Then** each conversation shows which
   user initiated it.

---

### User Story 4 - Auto-Resume Last Conversation (Priority: P3)

When a user opens the chat panel, if they have a recent conversation
(within the last 24 hours), the system automatically loads it
instead of showing a blank chat. This provides continuity without
requiring the user to manually find their last conversation.

**Why this priority**: Convenience feature — reduces friction for
returning users. Lower priority because the history list (US2)
already enables manual resumption.

**Independent Test**: User chats, closes the panel, reopens it
within 24 hours — the same conversation loads automatically.

**Acceptance Scenarios**:

1. **Given** a user who chatted 2 hours ago, **When** they open the
   chat panel, **Then** the last conversation loads automatically.
2. **Given** a user who last chatted 48 hours ago, **When** they
   open the chat panel, **Then** a fresh conversation starts with
   the welcome message.

---

### Edge Cases

- Conversation has 500+ messages — must paginate or limit loaded
  messages to avoid slow rendering (load last 100, lazy-load older).
- Two browser tabs open the same conversation — changes in one tab
  should not corrupt the other (last-write-wins is acceptable).
- User deletes their account — conversations must be cleaned up.
- Server restart during an active streaming response — the partial
  response should be saved up to the last complete message.
- Conversation references objects/records that were later deleted —
  tool results should still display the historical data.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST persist every message (user, assistant,
  tool_call, tool_result) to durable storage within the same
  request that processes it.
- **FR-002**: System MUST load conversation history from storage
  when a user references an existing session ID.
- **FR-003**: System MUST provide an endpoint to list a user's
  conversations (scoped to workspace), returning title, date,
  message count, sorted by most recent.
- **FR-004**: System MUST auto-generate a conversation title from
  the first user message (truncated to 100 characters).
- **FR-005**: System MUST maintain the in-memory session cache for
  active conversations to avoid database reads on every message.
- **FR-006**: System MUST populate the in-memory cache from the
  database when a session is requested but not in memory (cache miss
  after restart).
- **FR-007**: System MUST store tool execution details (tool name,
  input, output, success/failure, duration) as part of the message
  record for audit purposes.
- **FR-008**: System MUST scope all conversation data to the
  workspace and user — no cross-tenant or cross-user access.
- **FR-009**: Frontend MUST show a conversation history list in the
  chat panel header, allowing users to switch between conversations.
- **FR-010**: Frontend MUST auto-load the most recent conversation
  (within 24 hours) when the chat panel opens.
- **FR-011**: System MUST limit stored messages per conversation to
  200 to bound storage growth. Older messages beyond this limit are
  pruned from the AI context but retained in storage for audit.

### Key Entities

- **Conversation**: A chat session between a user and the AI.
  Attributes: unique ID, workspace, user, title, message count,
  status (active/archived), creation and last activity timestamps.
- **ConversationMessage**: A single exchange unit within a
  conversation. Attributes: sequential order, role (user/assistant/
  tool), content, optional tool metadata (name, input, output,
  success, duration), timestamp.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Conversations survive server restarts with 100%
  message retention — no data loss on deploy.
- **SC-002**: Loading a conversation with 100 messages completes
  in under 1 second.
- **SC-003**: Users can view and resume any past conversation
  within 2 clicks from the chat panel.
- **SC-004**: The conversation list loads in under 500ms showing
  the 20 most recent conversations.
- **SC-005**: Every AI tool execution is traceable to a specific
  user, conversation, and timestamp.

## Assumptions

- The existing authentication and workspace scoping (JWT with
  workspace_id) is reused — no new auth logic needed.
- Conversations are stored in the shared `core` schema (not
  workspace schemas) since they reference workspace_id as a column.
- In-memory session cache remains the primary read path for active
  conversations. Database is the persistence layer, not the hot path.
- Message content is stored as JSON to accommodate all message
  types (text, tool calls, tool results) without schema changes.
- Conversation retention is indefinite in v1 — no auto-deletion
  policy. Archival can be added later.
- The frontend conversation list is a simple dropdown or sidebar
  within the existing chat panel — not a separate page.
