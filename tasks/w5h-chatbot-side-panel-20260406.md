# W5H Summary: AI Chatbot Side Panel + TTS-1 Voice

**Date:** 2026-04-06
**Developer:** AIKU Viet (Claude Code assisted)
**Estimated tokens:** ~80K

---

## What

- Converted AI chatbot from floating popup (FAB + fixed panel) to a docked right side panel (380px) inside the app layout flex container
- Added topbar toggle button + kept FAB button at bottom-right with AI robot icon
- Fixed mobile input overlap by using `100dvh` + `safe-area-inset-bottom`
- Added server-side TTS-1 voice integration via aiproxies.win `/v1/audio/speech` proxy endpoint with browser SpeechSynthesis fallback
- Added backend proxy route for `/ai/v1/audio/speech`

## Who

- Developer: AIKU Viet (Claude Code assisted)

## When

- 2026-04-06

## Where

Files changed:

| File | Change |
|------|--------|
| `app/src/index.css` | Rewrote `.ai-panel` from fixed to flex child, added `.ai-fab`, mobile `100dvh` fix |
| `app/src/components/Layout.tsx` | Moved AIChatPanel into layout flex, added topbar icon btn + FAB btn, state management |
| `app/src/components/AIChatPanel.tsx` | Async TTS-1 API with browser fallback, removed isOpen guard |
| `backend/cmd/api/main.go` | Added `/ai/v1/audio/speech` proxy route |
| `app/src/components/AIChatButton.tsx` | No longer used (replaced by inline Layout code) |

## Why

- Side panel is standard UX for chat assistants (like Copilot, Intercom)
- Mobile input was hidden behind Android navigation bar with `100vh`
- Browser TTS quality is poor especially for Vietnamese; TTS-1 via API gives natural voice

## How

1. Changed `.ai-panel` CSS from `position:fixed` to flex child with `border-left`, slide-in animation
2. Lifted chat state from AIChatButton to Layout component
3. Added `topbar-icon-btn` for desktop toggle
4. Added FAB button that hides when panel is open
5. Mobile: `position:fixed` + `100dvh` + `safe-area-inset-bottom` padding
6. TTS: async `speakText()` tries `POST /ai/v1/audio/speech` first, falls back to browser SpeechSynthesis
7. Backend: added `POST /ai/v1/audio/speech` route to existing AI proxy handler

## Steps

1. Read current AIChatButton, AIChatPanel, Layout, index.css
2. Rewrote `.ai-panel` CSS (fixed → flex child)
3. Updated Layout.tsx (import AIChatPanel, add state, topbar btn, FAB btn)
4. Updated AIChatPanel.tsx (async TTS-1 + fallback)
5. Added backend proxy route for audio/speech
6. Built + deployed frontend + backend to production (135.181.46.209)
7. Fixed mobile input overlap (`100dvh` + `safe-area-inset-bottom`)
8. Added FAB button back with AI robot icon
9. Redeployed frontend
