# Lessons: AI Chat Persistence (2026-04-04)

## What went well
- Hybrid pattern (memory cache + DB) adds persistence without changing the hot path
- ConversationStore is a clean separation — SessionStore delegates to it
- Migration auto-runs on startup — zero manual DB work on deploy
- Frontend auto-resume (load recent within 24h) gives seamless UX after restart

## Bugs fixed
1. History click not loading — tool messages stored content as JSONB `{}` (object), frontend assumed string, `JSON.parse({})` threw, `.catch(() => {})` swallowed error silently
   - Fix: parseDBMessages() checks `typeof m.content` before parsing, handles objects/strings/empty

## Key decisions
- Conversations in core schema (not workspace schema) — simpler queries, workspace_id column for scoping
- Message content stored as JSONB — accommodates all types without schema changes
- Tool metadata (name, input, output, success) stored per message for audit
- 200 message limit per load — prevents slow rendering
- Title from first user message — simple, no AI summarization needed for v1

## Key learning
- Never use `.catch(() => {})` — always log errors. Silent catch hid the JSONB parsing bug completely.
- When storing mixed-type JSONB, the consumer must handle both string and object forms
