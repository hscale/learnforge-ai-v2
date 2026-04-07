# Research: Platform Super Admin Dashboard

**Feature**: 053-platform-admin-dashboard  
**Date**: 2026-04-07

## R1: Platform Admin Access Control Pattern

**Decision**: Add `is_platform_admin BOOLEAN DEFAULT false` column to `core."user"` table. Include in JWT claims as `isPlatformAdmin`. Backend middleware checks this claim on all `/platform/api/*` routes.

**Rationale**: Simplest approach — a single boolean flag. No need for a separate "platform role" table since there's only one platform role (admin vs not). The flag is independent of workspace membership, so a user can be both a workspace member and a platform admin.

**Alternatives considered**:
- Separate `platform_role` table with multiple roles (super_admin, billing_admin, support_admin) — YAGNI, only one platform role needed now.
- Role hierarchy where workspace "owner" auto-gets platform access — wrong semantics, platform admin is about the SaaS operator, not a workspace owner.

## R2: Platform Settings Storage

**Decision**: Create `core.platform_setting` table with key-value pairs (key TEXT PRIMARY KEY, value JSONB). Seeded with defaults on migration.

**Rationale**: A key-value table is flexible and avoids schema changes when adding new settings. JSONB values allow structured data (e.g., default_modules as an array). Settings are singleton (one row per key, not per workspace).

**Alternatives considered**:
- Single row with typed columns — requires migration for every new setting.
- Environment variables — not changeable at runtime without restart.
- Reuse existing `core.setting` table (workspace-scoped) — wrong scope, platform settings are global.

## R3: API Design — REST vs GraphQL

**Decision**: Use REST endpoints at `/platform/api/*` instead of extending the existing GraphQL endpoints.

**Rationale**: The existing GraphQL layer is tightly coupled to workspace context (workspace schema, metadata resolution). Platform admin queries operate on the `core` schema without any workspace context. A separate REST API is cleaner than special-casing the GraphQL handler. This also follows the pattern already used for `/metadata` which uses raw POST.

**Alternatives considered**:
- Extend `/graphql` with platform queries — would require bypassing workspace schema resolution, polluting the entity-focused GraphQL schema.
- Extend `/metadata` — wrong semantic grouping, metadata is workspace-scoped.

## R4: Frontend Routing — Lazy Loading

**Decision**: Lazy-load all `/platform/*` route components using `React.lazy()`. The `PlatformLayout` and its child pages are in a separate chunk.

**Rationale**: Platform admin pages are accessed by very few users. Lazy loading prevents adding to the main bundle size (Constitution Principle VI: <500KB gzipped). Regular users never download platform admin code.

**Alternatives considered**:
- Eager load with tree-shaking — still includes code in bundle even if route is never visited.
- Separate SPA — over-engineered for 4 pages, requires separate build/deploy.

## R5: Workspace Suspension Enforcement

**Decision**: Use existing `subscription_status` column on `core.workspace`. When suspended, set to `'suspended'`. The auth service's workspace resolution step checks this status and returns an error if suspended.

**Rationale**: The column already exists with a default of `'active'`. No schema change needed for workspace status. The enforcement point is in the auth flow when resolving workspace context after login.

**Alternatives considered**:
- Separate `is_suspended` boolean — redundant with `subscription_status`.
- Middleware-level check — too late, better to catch at auth/workspace-selection time.

## R6: User Account Disabling

**Decision**: Add `is_disabled BOOLEAN DEFAULT false` to `core."user"`. Check during login (password verification step) before issuing tokens.

**Rationale**: Clear, explicit column. Checked early in the auth flow so disabled users get a clear error message ("Account disabled") rather than a generic auth failure.

**Alternatives considered**:
- Soft-delete (set `deleted_at`) — wrong semantics, disabled is reversible while delete implies permanent.
- Revoke all tokens — doesn't prevent new logins, only blocks existing sessions.

## R7: First Platform Admin Designation

**Decision**: Migration 023 sets `is_platform_admin = true` for the user with email `hoanganhhung.vp@gmail.com`. This is the known super admin account per user requirements.

**Rationale**: The simplest bootstrapping approach. Future platform admins can be designated by existing platform admins through the UI.

**Alternatives considered**:
- CLI tool — over-engineered for initial setup.
- Environment variable (PLATFORM_ADMIN_EMAIL) checked on startup — couples runtime config to user identity.
