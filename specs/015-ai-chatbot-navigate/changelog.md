# Changelog: AI Chatbot navigate_ui Tool

## Feature
- AI chatbot can navigate the app via `navigate_ui` tool -- user says "show me Companies" and the UI navigates there
- AI model constructs routes directly from its data model context (object metadata in system prompt)

## Fixes
- **Metadata snapshot refresh per message** -- previously only refreshed on session creation, causing stale context when modules were installed mid-conversation
- **Simplified tool design** -- removed hardcoded route matching logic; the LLM already knows the data model from its system prompt and constructs correct routes itself

## Files Changed
| File | Change |
|------|--------|
| `backend/internal/ai/tool_navigate.go` | New -- navigate_ui tool definition and handler |
| `backend/internal/ai/tools.go` | Register navigate_ui tool |
| `backend/internal/ai/system_prompt.go` | Add navigation disambiguation (nav intent vs data query) |
| `backend/internal/ai/handler.go` | Refresh metadata snapshot on every message, not just session init |
| `backend/cmd/api/main.go` | Wire navigate tool dependencies |
| `app/src/hooks/useAIChat.ts` | Handle navigate_ui tool result -- trigger React Router navigation |
| `app/src/components/AIChatPanel.tsx` | Show navigation confirmation in chat UI |
