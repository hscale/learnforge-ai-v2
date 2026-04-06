# Lessons: AI Chat Voice & Speech (2026-04-06)

## What Went Well
1. **Browser-native APIs = zero backend changes** — Web Speech API (SpeechRecognition + SpeechSynthesis) works entirely client-side, no new endpoints or dependencies needed
2. **CSS hover reveal pattern** — `opacity: 0` on speak buttons with `parent:hover .btn { opacity: 1 }` keeps UI clean, only shows controls when user wants them
3. **Graceful degradation** — checking `isSupported` before rendering mic button means no broken UI on unsupported browsers (Firefox STT)
4. **Single build + deploy verified both themes** — CSS variables mean voice UI automatically works in dark theme with zero extra code

## Key Decisions
1. **Browser APIs over cloud APIs** — chose browser-native SpeechRecognition/SpeechSynthesis over OpenAI Whisper/TTS. Trade-off: lower quality for Vietnamese but works offline, no API costs, no backend proxy needed
2. **SVG inline components over icon library** — 5 small SVG components (20-30 lines each) keeps bundle lean and style consistent (1.5px stroke B2B aesthetic)
3. **Auto-speak as component state, not localStorage** — resets on page refresh, which is safer default (user won't be surprised by unexpected speech on next visit)

## Gotchas
1. **SpeechRecognition browser support** — Chrome/Edge use `webkitSpeechRecognition` prefix, Safari 14.1+ supports it natively, Firefox does NOT support it at all. Must check both `SpeechRecognition` and `webkitSpeechRecognition` on window
2. **Markdown in TTS** — must strip `**bold**`, `` `code` ``, and `|table|` syntax before feeding to SpeechSynthesis, otherwise it reads the markup characters aloud
3. **speechSynthesis.cancel() before speak** — must cancel any in-progress speech before starting new utterance, otherwise utterances queue up and overlap

## Patterns to Reuse
- `useSpeechRecognition()` hook is self-contained and reusable for any component needing voice input
- `speakText()` helper with markdown stripping is reusable for any TTS need
- CSS `.parent:hover .child { opacity: 1 }` pattern for progressive disclosure of action buttons
