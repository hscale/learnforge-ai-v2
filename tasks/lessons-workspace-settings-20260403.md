# Lessons Learned — Workspace Settings Overhaul (2026-04-03)

## SEGV from column scan mismatch

When adding new DB columns and scanning them in Go, ensure migration runs BEFORE any query uses the new columns. On production, the binary SEGV'd because the migration runner hadn't executed yet but GetCurrentWorkspace already scanned the new columns. Fix: run migration manually or ensure migration order is guaranteed.

## Text file busy on deploy

scp to an active binary causes "Text file busy". Fix: always stop service first, or scp to a temp file then mv.

## Spec-driven development works well

The speckit pipeline (spec → plan → research → data-model → contracts → tasks → implement) produced clean parallel agent execution. Backend and frontend agents could work simultaneously because contracts defined the interface upfront.

## System theme via matchMedia

Store preference ('light'|'dark'|'system') separately from effective theme. Use matchMedia change listener for real-time OS theme track.

## Password flow for OAuth users

Users with password_hash=NULL (Google-only) need a "Set Password" UX, not "Change Password". Backend skips current password verification when password_hash is NULL.
