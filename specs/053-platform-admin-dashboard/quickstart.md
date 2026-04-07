# Quickstart: Platform Super Admin Dashboard

**Feature**: 053-platform-admin-dashboard

## Prerequisites

- Go 1.25+, Node.js 18+, PostgreSQL 14+
- Backend running on port 9090
- Frontend running on port 3001
- Database with existing BPMS schema (migrations 001-022 applied)

## Setup

### 1. Apply Migration

The new migration (023_platform_admin.sql) runs automatically on API startup. It:
- Adds `is_platform_admin` and `is_disabled` columns to `core."user"`
- Creates `core.platform_setting` table with default values
- Sets `is_platform_admin = true` for `hoanganhhung.vp@gmail.com`

### 2. Start Backend

```bash
cd backend
export DATABASE_URL="postgres://$(whoami)@localhost:5432/bpms?sslmode=disable"
export JWT_SECRET="bpms-dev-secret-key"
export PORT=9090
go run ./cmd/api
```

### 3. Start Frontend

```bash
cd app
VITE_API_URL=http://localhost:9090 npx vite --port 3001
```

### 4. Access Platform Admin

1. Log in as `hoanganhhung.vp@gmail.com` (or any user with `is_platform_admin=true`)
2. A "Platform Admin" link appears in the sidebar (only visible to platform admins)
3. Navigate to `/platform` to see the dashboard

### 5. Manual Testing Checklist

- [ ] Platform dashboard shows correct KPI counts
- [ ] Workspace list loads with search working
- [ ] Can suspend and reactivate a workspace
- [ ] User list loads with email search working
- [ ] Can disable and enable a user account
- [ ] Disabled user cannot log in
- [ ] Suspended workspace blocks access for its members
- [ ] Platform settings save and persist on reload
- [ ] All pages work in dark mode
- [ ] All pages work in Vietnamese locale
- [ ] Non-admin users cannot access /platform routes (redirected)
- [ ] Non-admin API requests get 403

## Key Files

| Area | File | Purpose |
|------|------|---------|
| Migration | `backend/internal/migration/migrations/023_platform_admin.sql` | Schema changes |
| Backend | `backend/internal/platform/handler.go` | REST API handlers |
| Backend | `backend/internal/platform/service.go` | Business logic |
| Backend | `backend/internal/platform/middleware.go` | Access control |
| Frontend | `app/src/pages/platform/PlatformDashboardPage.tsx` | Dashboard KPIs |
| Frontend | `app/src/pages/platform/PlatformWorkspacesPage.tsx` | Workspace management |
| Frontend | `app/src/pages/platform/PlatformUsersPage.tsx` | User management |
| Frontend | `app/src/pages/platform/PlatformSettingsPage.tsx` | Platform config |
| Frontend | `app/src/components/PlatformLayout.tsx` | Platform admin layout |
