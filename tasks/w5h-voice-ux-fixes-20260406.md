# W5H: Voice UX Fixes & Polish (PRs #50-#58)

## Who
AIKU Viet

## What
8 iterative fixes/features after the initial voice implementation:

1. **PR#50** — Voice locale-aware: map app locale to BCP-47 for STT/TTS
2. **PR#51** — Speaking bar replaces input when AI talks (wave animation + stop button)
3. **PR#52** — TTS reads table data naturally ("Row 1: Name is John, Email is...")
4. **PR#53** — TTS reads numbered lists/bullets (1. -> "Point 1,")
5. **PR#54** — Clear voice transcript + stop mic on send
6. **PR#55** — Fix voice input duplicate text (separate final vs interim SpeechRecognition results)
7. **PR#56** — Fix Google login white page on mobile (enable FedCM + ITP support)
8. **PR#58** — Branded QR code on login (logo center, ISO BPMS text, save as PNG)

## When
2026-04-06

## Where
- Production: app.isobpms.com
- Files: AIChatPanel.tsx, AIChatMessage.tsx, LoginPage.tsx, index.css

## Why
Polish voice UX after initial implementation, fix mobile-specific issues, add login sharing capability via QR code.

## How
- Browser APIs: SpeechRecognition isFinal flag to separate final vs interim results, SpeechSynthesis for TTS
- GSI FedCM (use_fedcm_for_prompt) for native credential picker on mobile
- SVG QR code rendered to Canvas API with 3x scale for retina-quality PNG download
- Markdown-to-speech conversion: tables to "Row N: header is value", numbered lists to "Point N,"

## Steps
Each fix followed the same cycle: edit -> tsc -> vite build -> deploy -> branch -> commit -> push -> PR -> merge

## Tokens
~80K input, ~30K output across all fixes
