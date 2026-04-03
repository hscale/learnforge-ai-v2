# Quickstart — Workspace Settings Overhaul

Developer guide for implementing the workspace settings feature in BPMS.

---

## 1. Prerequisites

- **Go 1.25** installed
- **Node.js** (v18+) with npm
- **PostgreSQL 14+** running locally
- Backend on port **9090**, frontend on port **3001**
- Test credentials: `demo@bpms.dev` / `Demo1234!`

Start the stack:

```bash
# Terminal 1 — Backend
cd backend
export DATABASE_URL="postgres://$(whoami)@localhost:5432/bpms?sslmode=disable"
export JWT_SECRET="bpms-dev-secret-key"
export PORT=9090
go run ./cmd/api

# Terminal 2 — Frontend
cd app
VITE_API_URL=http://localhost:9090 npx vite --port 3001
```

---

## 2. Database Migration

Create `backend/internal/migration/migrations/009_workspace_settings.sql`:

```sql
-- Add workspace settings columns
ALTER TABLE core.workspace
  ADD COLUMN IF NOT EXISTS timezone VARCHAR(64) DEFAULT 'UTC',
  ADD COLUMN IF NOT EXISTS default_currency VARCHAR(3) DEFAULT 'USD',
  ADD COLUMN IF NOT EXISTS date_format VARCHAR(16) DEFAULT 'YYYY-MM-DD';

-- Add Google SSO column
ALTER TABLE core."user"
  ADD COLUMN IF NOT EXISTS google_sub VARCHAR(255) UNIQUE;

-- Index for Google SSO lookup
CREATE INDEX IF NOT EXISTS idx_user_google_sub ON core."user"(google_sub)
  WHERE google_sub IS NOT NULL;
```

Migrations auto-run on API startup. The migration number `009` follows the existing sequence (last is `008_workflow_execution.sql`).

---

## 3. Backend Changes

### Files to Modify

| File | Changes |
|------|---------|
| `backend/internal/core/models/models.go` | Add `Timezone`, `DefaultCurrency`, `DateFormat` to `Workspace` struct. Add `GoogleSub` to `User` struct. |
| `backend/internal/core/service/auth_service.go` | Add methods: `UpdateWorkspace()`, `UpdateProfile()`, `ChangePassword()`, `LinkGoogleAccount()`, `CreateWorkspace()`, `LeaveWorkspace()`. |
| `backend/internal/graphql/auth_resolver.go` | Add 6 new resolver functions matching the operations in `graphql-api.md`. |
| `backend/internal/graphql/handler.go` | Register new operation names in the `authResolvers` map. |

### New Files

| File | Purpose |
|------|---------|
| `backend/internal/migration/migrations/009_workspace_settings.sql` | Schema migration (see above). |

### Implementation Notes

- **updateWorkspace**: Query `core.workspace` by the workspace ID from the JWT claims. Build a dynamic `SET` clause for only the provided fields. Validate timezone against Go's `time.LoadLocation()`.
- **updateProfile**: Update both `core.user` and `core.user_workspace` in a single transaction.
- **changePassword**: Use `bcrypt.CompareHashAndPassword()` for current password verification. Check for `password_hash IS NULL` to handle the Google-signup-first-password case.
- **linkGoogleAccount**: Verify Google ID tokens by fetching Google's JWKS from `https://www.googleapis.com/oauth2/v3/certs`. Use `google_sub` as the unique identifier.
- **createWorkspace**: Reuse the existing workspace creation logic from `auth_service.go` signup flow. The key steps are: insert workspace row, create schema, install CRM module, add user_workspace membership.
- **leaveWorkspace**: Check admin count before allowing leave. Query `SELECT COUNT(*) FROM core.user_workspace WHERE workspace_id = $1 AND role IN ('admin', 'super_admin')`.

### Registering Resolvers in handler.go

Add to the `authResolvers` map in `handler.go`:

```go
"updateWorkspace":    h.resolveUpdateWorkspace,
"updateProfile":      h.resolveUpdateProfile,
"changePassword":     h.resolveChangePassword,
"linkGoogleAccount":  h.resolveLinkGoogleAccount,
"createWorkspace":    h.resolveCreateWorkspace,
"leaveWorkspace":     h.resolveLeaveWorkspace,
```

---

## 4. Frontend Changes

### Files to Modify

| File | Changes |
|------|---------|
| `app/src/App.tsx` | Add routes: `/settings/workspace`, `/settings/profile`, `/settings/accounts` |
| `app/src/components/SettingsLayout.tsx` | Add sidebar nav items for new settings pages |
| `app/src/components/Layout.tsx` | Add workspace switcher dropdown to sidebar (uses `listUserWorkspaces` query) |
| `app/src/hooks/useAuth.tsx` | Expose `switchWorkspace()` and `createWorkspace()` functions |
| `app/src/i18n/en.json` | Add translation keys for all new UI labels |
| `app/src/i18n/vi.json` | Add Vietnamese translations |

### New Files

| File | Purpose |
|------|---------|
| `app/src/pages/WorkspaceSettingsPage.tsx` | Form for workspace display name, logo, timezone, currency, date format |
| `app/src/pages/ProfileSettingsPage.tsx` | Form for first name, last name, avatar |
| `app/src/pages/AccountSettingsPage.tsx` | Change password form, Google account linking, danger zone (leave workspace) |
| `app/src/components/WorkspaceSwitcher.tsx` | Dropdown component for switching/creating workspaces |

### Frontend Implementation Notes

- All API calls use the existing Apollo `client` (not `metaClient`) since these go to `/graphql`.
- Use `useMutation` from Apollo Client for all mutations.
- After `switchWorkspace` or `createWorkspace`, exchange the returned `loginToken` via `getAccessTokensFromLoginToken`, store the new access token, then reload the page to reinitialize Apollo with the new workspace context.
- Use CSS variables for all colors (see `--bg-card`, `--border`, `--text`, etc. in `index.css`).
- Form styles should follow the existing pattern in `LoginPage.tsx` (input groups with labels).

---

## 5. Testing

### Manual Verification Checklist

**Workspace Settings (admin only):**
1. Log in as `demo@bpms.dev`, navigate to Settings > Workspace
2. Change display name, save, verify it updates in the sidebar
3. Change timezone and currency, reload, verify values persist
4. Log in as a non-admin user, verify the Workspace settings page shows a permission error or is hidden

**Profile:**
1. Navigate to Settings > Profile
2. Update first name and last name, save
3. Verify the name updates in the topbar user display

**Change Password:**
1. Navigate to Settings > Account
2. Enter current password and new password, submit
3. Log out, log in with the new password
4. Verify old password no longer works

**Workspace Switching:**
1. Create a new workspace via the workspace switcher
2. Verify you land in the new workspace with CRM module installed
3. Switch back to the original workspace
4. Verify data is isolated between workspaces

**Leave Workspace:**
1. As a non-admin member, leave a workspace
2. Verify the workspace no longer appears in the switcher
3. As the only admin, attempt to leave — verify the error message

### API-Level Testing

```bash
# Get a token
TOKEN=$(curl -s http://localhost:9090/graphql \
  -H "Content-Type: application/json" \
  -d '{"query":"mutation{getLoginTokenFromCredentials(email:\"demo@bpms.dev\",password:\"Demo1234!\"){loginToken{token}}}"}' \
  | jq -r '.data.getLoginTokenFromCredentials.loginToken.token')

ACCESS=$(curl -s http://localhost:9090/graphql \
  -H "Content-Type: application/json" \
  -d "{\"query\":\"mutation{getAccessTokensFromLoginToken(loginToken:\\\"$TOKEN\\\"){tokens{accessToken{token}}}}\"}" \
  | jq -r '.data.getAccessTokensFromLoginToken.tokens.accessToken.token')

# Test updateWorkspace
curl -s http://localhost:9090/graphql \
  -H "Authorization: Bearer $ACCESS" \
  -H "Content-Type: application/json" \
  -d '{"query":"mutation($input:UpdateWorkspaceInput!){updateWorkspace(input:$input){id displayName timezone}}","variables":{"input":{"displayName":"Test Corp","timezone":"Asia/Ho_Chi_Minh"}}}' | jq .

# Test updateProfile
curl -s http://localhost:9090/graphql \
  -H "Authorization: Bearer $ACCESS" \
  -H "Content-Type: application/json" \
  -d '{"query":"mutation($input:UpdateProfileInput!){updateProfile(input:$input){id email firstName lastName}}","variables":{"input":{"firstName":"Test","lastName":"User"}}}' | jq .

# Test changePassword
curl -s http://localhost:9090/graphql \
  -H "Authorization: Bearer $ACCESS" \
  -H "Content-Type: application/json" \
  -d '{"query":"mutation($input:ChangePasswordInput!){changePassword(input:$input){success}}","variables":{"input":{"currentPassword":"Demo1234!","newPassword":"NewPass456!"}}}' | jq .
```

---

## 6. Deploy

After all changes are tested locally:

```bash
# Backend: cross-compile and upload
cd backend
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bpms-api-linux-arm64 ./cmd/api
sshpass -p '...' scp bpms-api-linux-arm64 root@135.181.46.209:/opt/apps/bpms/api/bpms-api
ssh root@135.181.46.209 "chmod +x /opt/apps/bpms/api/bpms-api && systemctl restart bpms-api"

# Frontend: build and upload
cd app
VITE_API_URL=https://app-api.isobpms.com npx vite build
tar czf /tmp/fe.tar.gz -C dist .
sshpass -p '...' scp /tmp/fe.tar.gz root@135.181.46.209:/tmp/fe.tar.gz
ssh root@135.181.46.209 "cd /opt/apps/bpms/frontend && rm -rf * && tar xzf /tmp/fe.tar.gz"
```

Migration `009_workspace_settings.sql` runs automatically on API startup. No manual DB intervention needed.

Verify after deploy:
- `https://app-api.isobpms.com/healthz` returns 200
- `https://app.isobpms.com` loads the SPA
- Settings pages are accessible and functional
