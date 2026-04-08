# Quickstart: AI-First UX Redesign

**Branch**: `054-ai-first-ux` | **Date**: 2026-04-08

## Prerequisites

- Node.js 18+ and npm/pnpm
- Backend running on port 9090 (`cd backend && go run ./cmd/api`)
- Test credentials: `demo@bpms.dev` / `Demo1234!`

## Development Setup

```bash
# Switch to feature branch
cd /Volumes/T7Shield/Work2026/bpms
git checkout 054-ai-first-ux

# Start frontend dev server
cd app
VITE_API_URL=http://localhost:9090 npx vite --port 3001
```

## What to Verify

### Desktop (>768px viewport)

1. **Login** at http://localhost:3001/login with test credentials
2. **AI Home**: Should land on /ai (not /dashboard) with greeting + 6 quick action cards
3. **Sidebar**: Should be collapsed (56px icons only), expand on hover to 240px
4. **Quick Actions**: Tap a card -- should send message to AI and show response
5. **Navigation**: Click a sidebar module -- should navigate to that page, sidebar collapses
6. **Floating Bar**: On any non-AI page, a chat input bar should appear at bottom
7. **Cmd+K**: Type a non-matching query -- should show "Ask AI" fallback option
8. **Theme**: Toggle dark/light -- all new components should respect theme

### Mobile (<768px viewport)

1. **Bottom Nav**: 4-item nav at bottom (AI Chat, Tasks, Search, Menu)
2. **Full-Screen Chat**: AI chat fills entire screen above bottom nav
3. **Voice Input**: Mic button visible and at least 44px
4. **Menu**: Tapping Menu shows full sidebar overlay
5. **Touch Targets**: All buttons/cards at least 44x44px

### Build Check

```bash
cd app
npx vite build  # Must succeed with zero errors
```

## Key Files

| File | Change Type | Description |
|------|-------------|-------------|
| `app/src/pages/AIHomePage.tsx` | NEW | Full-page AI chat with greeting + quick action cards |
| `app/src/components/QuickActionCards.tsx` | NEW | Metric cards grid for empty chat state |
| `app/src/components/FloatingChatBar.tsx` | NEW | Persistent chat input on non-chat pages |
| `app/src/components/MobileBottomNav.tsx` | NEW | Bottom nav for mobile viewports |
| `app/src/components/AIGreeting.tsx` | NEW | Time-aware greeting component |
| `app/src/components/Layout.tsx` | MODIFIED | Collapsed sidebar, floating bar, mobile layout |
| `app/src/components/CommandPalette.tsx` | MODIFIED | AI fallback option |
| `app/src/App.tsx` | MODIFIED | /ai route, default redirect |
| `app/src/index.css` | MODIFIED | All new styles |
| `app/src/i18n/en.json` | MODIFIED | New translation keys |
| `app/src/i18n/vi.json` | MODIFIED | New translation keys |
