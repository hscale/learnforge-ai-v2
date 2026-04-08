# Data Model: AI-First UX Redesign

**Branch**: `054-ai-first-ux` | **Date**: 2026-04-08

## Overview

This feature introduces no new database entities or backend data models. All data is frontend-only (component props, React state, CSS). The primary data flows reuse existing APIs.

## Frontend Data Structures

### QuickActionCard (component prop type)

```
QuickActionCard {
  id: string                    // unique key (e.g., "pending_tasks")
  labelKey: string              // i18n translation key
  icon: ReactNode               // Tabler SVG icon component
  message: string               // text sent to AI when tapped
  metricKey: string             // key in dashboardMetrics response
  variant: "default" | "danger" // visual style
}
```

**Source**: Static array defined in AIHomePage.tsx. Counts populated from dashboardMetrics GraphQL query at runtime.

### AIGreeting (derived at render)

```
Greeting {
  timeOfDay: "morning" | "afternoon" | "evening"   // derived from Date.now()
  userName: string                                   // from useAuth().user.firstName
  locale: string                                     // from useLocale().locale
}
```

**Source**: Computed at render time from auth context and system clock. No persistence needed.

### FloatingChatBar (component state)

```
FloatingChatBarState {
  inputText: string     // draft message text
  isExpanded: boolean   // whether side panel is open
}
```

**Source**: React useState within FloatingChatBar component. Resets on unmount (by design — draft is ephemeral).

## Existing Data Dependencies

| API | Query | Used By | Fields Used |
|-----|-------|---------|-------------|
| /graphql | dashboardMetrics | QuickActionCards | pendingTasks, pendingApprovals, overdueItems, activeWorkflows, runningExecutions, failedExecutions |
| /ai/chat | POST (SSE stream) | useAIChat hook | Unchanged — full chat pipeline |
| /ai/conversations/recent | GET | useAIChat hook | Unchanged — session restore |

## State Transitions

### Sidebar

```
Collapsed (56px) --[mouse enter]--> Expanded (240px) --[mouse leave]--> Collapsed (56px)
```

### AI Home Page

```
Empty (greeting + cards) --[user sends message]--> Chat Active (messages visible, cards hidden)
                         --[clear session]--> Empty (greeting + cards restored)
```

### Floating Chat Bar (on non-AI pages)

```
Visible (input bar) --[user sends message]--> Panel Open (side panel slides in)
                    --[close panel]--> Visible (input bar persists)
```

### Mobile Bottom Nav

```
AI Chat tab (active) | Tasks tab | Search (opens palette) | Menu (opens overlay)
```
