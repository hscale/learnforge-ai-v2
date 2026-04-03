# GraphQL API Contracts — Workspace Settings Overhaul

BPMS uses a custom GraphQL handler (`backend/internal/graphql/handler.go`) with two-phase routing: static auth resolvers + dynamic entity resolvers. All operations below are **static auth resolvers** added to `auth_resolver.go`.

All variables are passed via the `variables` field in the JSON request body. The handler reads `req.Variables`, not inline query args.

---

## Mutations

### 1. updateWorkspace

Update workspace-level settings. Only admins and super_admins may call this.

**Operation:**

```graphql
mutation UpdateWorkspace($input: UpdateWorkspaceInput!) {
  updateWorkspace(input: $input) {
    id
    displayName
    logo
    timezone
    defaultCurrency
    dateFormat
  }
}
```

**Variables:**

```json
{
  "input": {
    "displayName": "Acme Corp",
    "logo": "https://example.com/logo.png",
    "timezone": "Asia/Ho_Chi_Minh",
    "defaultCurrency": "VND",
    "dateFormat": "DD/MM/YYYY"
  }
}
```

All fields in `input` are optional. Only provided fields are updated.

**Validation:**

| Field | Rule |
|-------|------|
| `displayName` | Non-empty string if provided |
| `timezone` | Valid IANA timezone (e.g. `America/New_York`, `Asia/Ho_Chi_Minh`) |
| `defaultCurrency` | 3-letter ISO 4217 code (e.g. `USD`, `VND`, `EUR`) |
| `dateFormat` | One of: `DD/MM/YYYY`, `MM/DD/YYYY`, `YYYY-MM-DD` |
| `logo` | Valid URL or empty string to remove |

**Auth:** JWT required. User must have `admin` or `super_admin` role in the current workspace.

**Errors:**

| Code | Message |
|------|---------|
| `FORBIDDEN` | `"insufficient permissions: admin role required"` |
| `BAD_REQUEST` | `"invalid timezone"` |
| `BAD_REQUEST` | `"invalid currency code"` |
| `BAD_REQUEST` | `"displayName cannot be empty"` |

---

### 2. updateProfile

Update the current user's profile information.

**Operation:**

```graphql
mutation UpdateProfile($input: UpdateProfileInput!) {
  updateProfile(input: $input) {
    id
    email
    firstName
    lastName
  }
}
```

**Variables:**

```json
{
  "input": {
    "firstName": "Hoang",
    "lastName": "Nguyen"
  }
}
```

All fields in `input` are optional. Only provided fields are updated.

**Backend behavior:** Updates both `core.user` (the user record) AND `core.user_workspace` (the workspace membership record) name fields to keep them in sync.

**Auth:** JWT required. Any authenticated user.

**Errors:**

| Code | Message |
|------|---------|
| `UNAUTHORIZED` | `"authentication required"` |

---

### 3. changePassword

Change the current user's password.

**Operation:**

```graphql
mutation ChangePassword($input: ChangePasswordInput!) {
  changePassword(input: $input) {
    success
  }
}
```

**Variables:**

```json
{
  "input": {
    "currentPassword": "OldPass123!",
    "newPassword": "NewPass456!"
  }
}
```

Both fields are required.

**Special case:** If the user has `password_hash = NULL` (e.g. signed up via Google), `currentPassword` may be an empty string `""` to allow setting an initial password.

**Auth:** JWT required. Any authenticated user.

**Errors:**

| Code | Message |
|------|---------|
| `UNAUTHORIZED` | `"authentication required"` |
| `BAD_REQUEST` | `"invalid current password"` |
| `BAD_REQUEST` | `"password too short"` (minimum 8 characters) |

---

### 4. linkGoogleAccount

Link a Google account to the current user for SSO.

**Operation:**

```graphql
mutation LinkGoogleAccount($idToken: String!) {
  linkGoogleAccount(idToken: $idToken) {
    success
    email
  }
}
```

**Variables:**

```json
{
  "idToken": "eyJhbGciOiJSUzI1NiIsInR5cCI6..."
}
```

**Backend behavior:**

1. Verify the Google ID token against Google's public keys
2. Extract `sub` (Google user ID) and `email` from the token
3. Verify the token email matches the authenticated user's email
4. Store `google_sub` in the `core.user` table
5. Return success with the linked email

**Auth:** JWT required. Any authenticated user.

**Errors:**

| Code | Message |
|------|---------|
| `UNAUTHORIZED` | `"authentication required"` |
| `BAD_REQUEST` | `"invalid Google ID token"` |
| `BAD_REQUEST` | `"email mismatch: token email does not match account"` |
| `CONFLICT` | `"Google account already linked to another user"` |

---

### 5. createWorkspace

Create a new workspace for the current user.

**Operation:**

```graphql
mutation CreateWorkspace($displayName: String!) {
  createWorkspace(displayName: $displayName) {
    loginToken {
      token
    }
  }
}
```

**Variables:**

```json
{
  "displayName": "My New Workspace"
}
```

**Backend behavior:**

1. Create a new row in `core.workspace` with the given display name
2. Create the PostgreSQL schema `workspace_<id>`
3. Add the current user as `super_admin` in `core.user_workspace`
4. Run the CRM module installer (creates default objects/tables)
5. Create the `member` entity in the workspace schema
6. Return a login token scoped to the new workspace (frontend exchanges this for access tokens via the existing `getAccessTokensFromLoginToken` flow)

**Auth:** JWT required. Any authenticated user.

**Errors:**

| Code | Message |
|------|---------|
| `UNAUTHORIZED` | `"authentication required"` |
| `BAD_REQUEST` | `"displayName is required"` |

---

### 6. leaveWorkspace

Leave a workspace. The user's membership is removed.

**Operation:**

```graphql
mutation LeaveWorkspace($workspaceId: ID!) {
  leaveWorkspace(workspaceId: $workspaceId) {
    success
  }
}
```

**Variables:**

```json
{
  "workspaceId": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Auth:** JWT required. Any authenticated user.

**Errors:**

| Code | Message |
|------|---------|
| `UNAUTHORIZED` | `"authentication required"` |
| `FORBIDDEN` | `"cannot leave as only admin"` |
| `FORBIDDEN` | `"owner must transfer ownership first"` |
| `NOT_FOUND` | `"workspace membership not found"` |

---

## Queries

### 7. listUserWorkspaces (existing)

List all workspaces the current user belongs to.

**Operation:**

```graphql
query ListUserWorkspaces {
  listUserWorkspaces {
    id
    displayName
    logo
    role
  }
}
```

**Variables:** None.

**Auth:** JWT required.

**Note:** This query already exists in `auth_resolver.go`. No changes needed.

---

### 8. switchWorkspace (existing)

Switch to a different workspace. Returns a login token for the target workspace.

**Operation:**

```graphql
mutation SwitchWorkspace($workspaceId: ID!) {
  switchWorkspace(workspaceId: $workspaceId) {
    loginToken {
      token
    }
  }
}
```

**Variables:**

```json
{
  "workspaceId": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Auth:** JWT required. User must be a member of the target workspace.

**Note:** This mutation already exists in `auth_resolver.go`. No changes needed.

---

## Endpoint

All operations go through `POST /graphql` with the standard request body:

```json
{
  "query": "mutation UpdateWorkspace($input: UpdateWorkspaceInput!) { ... }",
  "variables": { "input": { "displayName": "New Name" } }
}
```

The handler matches operation names in `authResolvers` map (see `handler.go`). New operations must be registered there and implemented in `auth_resolver.go`.

---

## Response Shape

Success responses follow the standard GraphQL shape:

```json
{
  "data": {
    "updateWorkspace": {
      "id": "...",
      "displayName": "New Name",
      ...
    }
  }
}
```

Error responses:

```json
{
  "errors": [
    {
      "message": "insufficient permissions: admin role required",
      "extensions": { "code": "FORBIDDEN" }
    }
  ]
}
```
