# 015 — AI Chatbot Navigation (W5H Summary)

## Who
- Developer: AIKU Viet (Claude Code assisted)
- Users: All ISO BPMS users interacting with AI chatbot

## What
- Added `navigate_ui` tool to AI chatbot enabling in-app navigation
- Fixed stale metadata context — snapshot now refreshes every message
- Simplified tool design — AI model constructs routes from system prompt context, no hardcoded matching

## When
- 2026-04-04

## Where
- Backend: `backend/internal/ai/` (tool_navigate.go, tools.go, system_prompt.go, handler.go), `backend/cmd/api/main.go`
- Frontend: `app/src/hooks/useAIChat.ts`, `app/src/components/AIChatPanel.tsx`
- Spec: `specs/015-ai-chatbot-navigate/`
- Production: https://app.isobpms.com (deployed)

## Why
- Users asking "navigate to CRM" or "show projects" got response "I can't navigate through the user interface"
- Root cause 1: No navigation tool existed in the AI tool registry
- Root cause 2: Metadata snapshot loaded once per session, never refreshed — AI didn't see newly installed modules

## How
1. Created `navigate_ui` tool (backend) — thin executor that validates route and passes to frontend
2. AI model determines correct route from data model in system prompt (e.g., `/objects/{namePlural}`, `/crm`, `/settings/*`)
3. Frontend `useAIChat` hook detects navigate_ui tool result → calls `useNavigate()` for client-side navigation
4. System prompt updated with navigation patterns and "data model is source of truth" rule
5. Handler.go refreshes metadata snapshot on every message, not just session creation

## Steps
1. Speckit specify → spec.md with 3 user stories, 8 requirements
2. Implemented navigate_ui tool executor (backend)
3. Added tool definition + registration in main.go
4. Updated system prompt with navigation tool + critical rules
5. Added onNavigate callback to useAIChat hook (frontend)
6. Wired useNavigate() in AIChatPanel
7. Built + deployed backend + frontend to production
8. Fixed stale context bug — metadata refresh per message
9. Simplified tool — removed hardcoded route matching, trust AI model
10. Redeployed to production

## Token Usage
- Estimated: ~150K input + ~30K output tokens across conversation
