# Lessons Learned — AI Chatbot Integration (2026-03-31)

## What went well
- DuraDX already had full AI infrastructure (AIChatPanel, tools, streaming) — zero new AI code needed
- Backend proxy pattern cleanly solved CORS issue

## Mistakes / corrections
- Tried direct browser→API (CORS blocked), then tried deep import to override config (build failed), then tried relative URL (wrong port). Final solution: Go backend proxy + strip upstream CORS headers
- Vite aggressively caches DuraDX source — must delete node_modules/.vite AND restart Vite after changing DuraDX source

## Rules for next time
- When integrating external AI APIs with browser frontends, ALWAYS proxy through backend — never call directly from browser
- When modifying a local linked package, kill Vite + delete .vite cache before testing
- Check for duplicate CORS headers when proxying — upstream + middleware both add Access-Control-Allow-Origin
