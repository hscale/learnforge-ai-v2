# Lessons Learned — AI Chatbot Side Panel (2026-04-06)

## 1. 100vh vs 100dvh on mobile
- `100vh` on mobile browsers includes area behind navigation bar/address bar
- `100dvh` (dynamic viewport height) accounts for browser chrome
- Always use `100dvh` with `100vh` fallback for fullscreen mobile overlays
- Order matters: `height: 100vh; height: 100dvh;` (dvh second to override)

## 2. Safe area insets for mobile input
- Mobile devices with gesture bars/notches need `env(safe-area-inset-bottom)` padding
- Without it, input fields get hidden behind system UI
- Apply to the input container, not the overall panel

## 3. Lifting state for layout-integrated panels
- Floating components (FAB+popup) manage their own open/close state
- Layout-integrated panels need state lifted to the parent Layout component
- This allows the panel to participate in the flex layout properly

## 4. Async TTS with fallback pattern
- Server-side TTS (TTS-1) gives better voice quality but may be unavailable
- Pattern: try API first in try/catch, fall back to browser SpeechSynthesis
- Use HTMLAudioElement for API audio, check both audio.paused and speechSynthesis.speaking for state

## 5. CSS animation on flex children
- `@keyframes` animating width from 0 to target works for slide-in effect
- Must also animate `min-width` to prevent flex from fighting the animation
