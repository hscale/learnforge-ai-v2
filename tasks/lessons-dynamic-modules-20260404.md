# Lessons Learned: Dynamic Modules (010)
Date: 2026-04-04

## 1. Deploy Race Condition with systemd
systemd auto-restart can hold the binary file open after `systemctl stop`. The safe sequence is: `systemctl stop` -> `systemctl reset-failed` -> `killall bpms-api` (just in case) -> delete/replace binary -> `systemctl start`. Skipping `reset-failed` or `killall` can cause SCP to fail with "text file busy" or the old binary to restart before the new one is copied.

## 2. GraphQL Variable Names Must Match Handler Keys
The Go handler reads variables by exact key name (`vars["email"]`, `vars["password"]`). If the frontend sends `$e` instead of `$email`, the handler gets an empty string and silently proceeds with a nil/empty value. No error is raised — it just fails to match. Always verify variable names match between frontend query and backend handler.

## 3. Always Upsert Builtin Definitions
`SeedBuiltins()` was originally insert-only, so changes to manifest files (new nav items, translations) would not propagate to the database after initial seed. Changed to always upsert (INSERT ON CONFLICT UPDATE) so that restarting the API with updated manifests automatically syncs changes to the DB.

## 4. Module Installer Phases Should Call Shared Methods
Install() had inline code for registering nav items and translations (phases 4b and 4c) that duplicated logic already available in `RegisterNavItems()` and `RegisterTranslations()`. When the shared methods were improved, the inline code didn't benefit. Deduplicated to always call the shared methods.

## 5. Don't Double-Bump metadata_version
`registry.Install()` already bumps `metadata_version` at the end of installation. Callers (like `resolveInstallModuleFromManifest`) that also bumped version were causing a double increment per install. This is a silent bug — no error, just version numbers incrementing by 2 instead of 1. Found during code review.

## 6. Column Name Mismatch: database_schema vs db_schema
The `core.workspace` table has a column named `database_schema`, not `db_schema`. Using the wrong column name in queries silently returns empty results (no error from pgx when selecting non-matching rows). Always verify actual column names against migration SQL.

## 7. Code Review Catches Real Bugs
Running 3 parallel code review agents (reuse, quality, efficiency) found 7 issues, 3 of which were high severity:
- **Double version bump bug** — metadata_version incremented twice per install
- **Ignored query errors** — `rows.Err()` not checked after iteration in uninstall cleanup
- **Code duplication** — inline nav/translation registration duplicated shared methods

Lesson: automated code review after implementation is worth the token cost. The double version bump and ignored errors would have been hard to catch in manual review.

## 8. Query Data Before Deleting Metadata
The original uninstall code deleted object metadata first, then tried to look up table names to drop. By that point the metadata was gone, so no tables were dropped. Fix: query object names into a local slice BEFORE the delete loop, then use the cached names for table drops.

## 9. Two-Step AI Module Creation is Better UX
Immediate installation from AI generation gives no chance to review what will be created. The preview step (generate manifest -> show objects/fields/relations -> confirm) lets users verify the AI understood their intent before committing schema changes. This also enables the user to regenerate with a refined description if the preview doesn't match expectations.
