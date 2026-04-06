# W5H: AI Chat Voice & Speech

## Who
- Developer: AIKU Viet (Claude Code agent)
- User: BPMS admin/users interacting with AI chatbot

## What
Added voice input (speech-to-text) and voice output (text-to-speech) to the AI chatbot panel using browser-native Web Speech APIs. No backend changes required.

### Features Added
1. **Voice Input** — Mic button (SVG) next to textarea, uses `SpeechRecognition` API
2. **Voice Output** — Speaker icon on each assistant message (appears on hover), uses `SpeechSynthesis` API
3. **Auto-speak Toggle** — Automatically reads new AI responses aloud when enabled

### Files Modified
| File | Change |
|------|--------|
| `app/src/components/AIChatPanel.tsx` | Added mic button, auto-speak toggle, speech recognition hook, speech synthesis helpers, 5 SVG icon components |
| `app/src/components/AIChatMessage.tsx` | Added speaker/stop SVG icons, `onSpeak`/`isSpeaking` props, speak button on assistant & welcome messages |
| `app/src/index.css` | Added ~100 lines: `.ai-voice-btn`, `.ai-speak-btn`, `.ai-input-row`, `.ai-input-toolbar`, pulse animation |

## When
- 2026-04-06

## Where
- Production: https://app.isobpms.com (deployed and verified)
- Source: `app/src/components/AIChatPanel.tsx`, `AIChatMessage.tsx`, `index.css`

## Why
- Enable hands-free interaction with AI chatbot
- Improve accessibility for users who prefer voice
- Support mobile users (complementing native keyboard mic)
- B2B users can listen to AI responses while multitasking

## How
- **STT**: Browser `SpeechRecognition` API (Chrome/Edge/Safari 14.1+), continuous mode with interim results
- **TTS**: Browser `SpeechSynthesis` API (all modern browsers), strips markdown before speaking
- **Icons**: Custom B2B-style SVGs (1.5px stroke, 20x20/16x16 viewBox)
- **UX**: Mic pulse animation when recording, speak button hidden until hover, auto-speak persists in component state
- **Graceful degradation**: Mic button hidden if browser doesn't support SpeechRecognition

## Steps Executed
1. Read current AIChatPanel.tsx, AIChatMessage.tsx, index.css
2. Added `useSpeechRecognition` hook + `speakText`/`stopSpeaking` helpers to AIChatPanel
3. Created 5 SVG icon components (MicIcon, MicOffIcon, SpeakerIcon, SpeakerMuteIcon, AutoSpeakIcon)
4. Updated AIChatPanel input area: mic button + textarea + send in a row, auto-speak toolbar below
5. Updated AIChatMessage: added onSpeak/isSpeaking props, speak button on assistant messages
6. Added CSS: voice button, speak button (hover reveal), pulse animation, toolbar styles
7. TypeScript check: `npx tsc --noEmit` — clean
8. Vite build: success (81.93 KB CSS, 1081 KB JS)
9. Deployed frontend to production (135.181.46.209)
10. E2E verification via agent-browser: all 5 checks passed in light + dark theme, zero errors

## Token Usage
- Estimated ~50K input tokens, ~15K output tokens for implementation + e2e verification
