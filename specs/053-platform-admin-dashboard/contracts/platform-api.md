# Platform Admin REST API Contract

**Base Path**: `/platform/api`  
**Auth**: All endpoints require valid JWT with `isPlatformAdmin: true`  
**Error Format**: `{ "error": "message" }`

---

## GET /platform/api/stats

Platform dashboard KPIs.

**Response 200**:
```json
{
  "totalWorkspaces": 12,
  "totalUsers": 47,
  "activeUsers24h": 15,
  "totalRecords": 3200,
  "storageUsedBytes": 524288000,
  "recentSignups7d": 3
}
```

---

## GET /platform/api/workspaces

List all workspaces with pagination and search.

**Query Params**:
- `page` (int, default 1)
- `limit` (int, default 20, max 100)
- `search` (string, optional — matches display_name or subdomain)
- `status` (string, optional — `active` or `suspended`)

**Response 200**:
```json
{
  "workspaces": [
    {
      "id": "uuid",
      "displayName": "Demo Workspace",
      "subdomain": "demo",
      "status": "active",
      "ownerEmail": "owner@example.com",
      "memberCount": 5,
      "moduleCount": 3,
      "createdAt": "2026-01-15T10:00:00Z"
    }
  ],
  "total": 12,
  "page": 1,
  "limit": 20
}
```

---

## GET /platform/api/workspaces/:id

Workspace detail with members and modules.

**Response 200**:
```json
{
  "id": "uuid",
  "displayName": "Demo Workspace",
  "subdomain": "demo",
  "status": "active",
  "logo": null,
  "timezone": "Asia/Ho_Chi_Minh",
  "defaultCurrency": "VND",
  "createdAt": "2026-01-15T10:00:00Z",
  "owner": {
    "id": "uuid",
    "email": "owner@example.com",
    "firstName": "Hung",
    "lastName": "Hoang"
  },
  "memberCount": 5,
  "modules": ["crm", "hrm", "project"],
  "storageUsedBytes": 10485760
}
```

---

## PATCH /platform/api/workspaces/:id/status

Suspend or activate a workspace.

**Request Body**:
```json
{
  "status": "suspended"
}
```
Values: `"active"` or `"suspended"`

**Response 200**:
```json
{
  "id": "uuid",
  "status": "suspended",
  "updatedAt": "2026-04-07T12:00:00Z"
}
```

---

## GET /platform/api/users

List all users with pagination and search.

**Query Params**:
- `page` (int, default 1)
- `limit` (int, default 20, max 100)
- `search` (string, optional — matches email, first_name, or last_name)
- `status` (string, optional — `enabled` or `disabled`)

**Response 200**:
```json
{
  "users": [
    {
      "id": "uuid",
      "email": "user@example.com",
      "firstName": "Hung",
      "lastName": "Hoang",
      "isDisabled": false,
      "isPlatformAdmin": false,
      "workspaceCount": 2,
      "createdAt": "2026-01-10T08:00:00Z",
      "lastLoginAt": "2026-04-07T09:00:00Z"
    }
  ],
  "total": 47,
  "page": 1,
  "limit": 20
}
```

---

## GET /platform/api/users/:id

User detail with workspace memberships.

**Response 200**:
```json
{
  "id": "uuid",
  "email": "user@example.com",
  "firstName": "Hung",
  "lastName": "Hoang",
  "isDisabled": false,
  "isPlatformAdmin": false,
  "isEmailVerified": true,
  "createdAt": "2026-01-10T08:00:00Z",
  "workspaces": [
    {
      "workspaceId": "uuid",
      "workspaceName": "Demo Workspace",
      "role": "admin",
      "joinedAt": "2026-01-10T08:00:00Z"
    }
  ]
}
```

---

## PATCH /platform/api/users/:id/status

Enable or disable a user account.

**Request Body**:
```json
{
  "isDisabled": true
}
```

**Response 200**:
```json
{
  "id": "uuid",
  "isDisabled": true,
  "updatedAt": "2026-04-07T12:00:00Z"
}
```

**Error 400** (last platform admin):
```json
{
  "error": "Cannot disable the last platform admin"
}
```

---

## PATCH /platform/api/users/:id/admin

Toggle platform admin status.

**Request Body**:
```json
{
  "isPlatformAdmin": true
}
```

**Response 200**:
```json
{
  "id": "uuid",
  "isPlatformAdmin": true,
  "updatedAt": "2026-04-07T12:00:00Z"
}
```

**Error 400** (last admin):
```json
{
  "error": "Cannot remove the last platform admin"
}
```

---

## GET /platform/api/settings

Get all platform settings.

**Response 200**:
```json
{
  "platformName": "ISO BPMS",
  "signupEnabled": true,
  "allowedEmailDomains": [],
  "defaultModules": ["crm"]
}
```

---

## PATCH /platform/api/settings

Update platform settings (partial update).

**Request Body** (all fields optional):
```json
{
  "platformName": "My BPMS Platform",
  "signupEnabled": false,
  "allowedEmailDomains": ["company.com", "partner.com"],
  "defaultModules": ["crm", "hrm"]
}
```

**Response 200**: Same shape as GET with updated values.
