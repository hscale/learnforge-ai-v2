# Lessons: AI Chat Persistence (2026-04-04)

## What went well
- Hybrid pattern (memory cache + DB) adds persistence without changing the hot path
- ConversationStore is a clean separation — SessionStore delegates to it
- Migration auto-runs on startup — zero manual DB work on deploy
- Frontend auto-resume (load recent within 24h) gives seamless UX after restart

## Key decisions
- Conversations in core schema (not workspace schema) — simpler queries, workspace_id column for scoping
- Message content stored as JSONB — accommodates all message types without schema changes
- Tool metadata (name, input, output, success, duration) stored per message for audit
- 200 message limit per conversation load — prevents slow rendering on large conversations
- Title from first user message — simple, no AI summarization needed for v1
