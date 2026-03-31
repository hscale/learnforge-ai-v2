# Implementation Plan: SaaS Settings — Modules, Members, Roles

**Branch**: `002-saas-settings` | **Date**: 2026-03-31 | **Spec**: [spec.md](spec.md)

## Summary

Add three Settings pages (Modules, Members with invite, Roles with enforcement) to make BPMS a functional SaaS product. Backend changes: module activate/deactivate API, invitation system, role-based permission middleware. Frontend: two new Settings pages + permission-aware UI.

## Technical Context

**Language/Version**: Go 1.25 (backend), React 18 + TypeScript (frontend)
**Storage**: PostgreSQL 14+ with existing core/metadata/workspace schemas
**New tables**: `core.workspace_invitation` (invitations)
**Modified tables**: `core.user_workspace` (role enforcement), `metadata.object_metadata` (is_active toggle)
**Constraints**: No new field types, no schema migrations beyond the invitation table

## Constitution Check

| Principle | Gate | Status |
|-----------|------|--------|
| I. Metadata-Driven | Module activate/deactivate uses existing is_active field | PASS |
| II. Security | Permission middleware enforces roles on every mutation | PASS |
| III. Code Quality | 3 focused changes: module API, member API, permission middleware | PASS |
| IV. Testing | Manual verification + existing e2e tests | PASS |
| V. UX Consistency | Settings pages follow existing SettingsLayout pattern | PASS |
| VI. Performance | Permission check is O(1) role lookup from JWT context | PASS |

## Project Structure

```text
backend/
  internal/
    graphql/
      metadata_handler.go          # Updated: deactivateModule, reactivateModule
      auth_resolver.go             # Updated: inviteMember, removeMember, updateMemberRole, listMembers
      handler.go                   # Updated: permission middleware
    migration/
      007_invitation_table.sql     # NEW: workspace_invitation table

app/
  src/
    pages/
      SettingsModulesPage.tsx       # NEW: module management UI
      SettingsMembersPage.tsx       # NEW: member management UI (replaces inline in App.tsx)
    App.tsx                        # Updated: routes + role-aware settings nav
    i18n/en.json, vi.json          # Updated: new labels
```
