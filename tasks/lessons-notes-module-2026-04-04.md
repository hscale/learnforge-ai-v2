# Lessons Learned: Notes Module Extraction (2026-04-04)

## 1. Module migration requires upsert, not insert

When extracting an object from one module to another (e.g., note from CRM → standalone notes module), the metadata rows already exist in `object_metadata` and `field_metadata`. A plain INSERT will fail with a unique constraint violation. Must use `ON CONFLICT DO UPDATE` for both tables so the installer can claim ownership of existing metadata rows and update them with the new module's values.

## 2. Stale nav items persist in DB

Removing a navigation item or translation from a module's `manifest.json` does not automatically delete it from the database. The installer only adds/updates — it never deletes. After migrating note out of CRM, the old `crm.notes` nav items (2 rows) and translations (8 rows) remained in `metadata.navigation_item` and `metadata.translation`. Must manually DELETE stale entries or build a reconciliation step into the installer.

## 3. CreateTable IF NOT EXISTS skips new columns

When a table already exists (because the object was previously installed by another module), `CREATE TABLE IF NOT EXISTS` silently succeeds without adding any new columns that the new module manifest defines. Must follow up with `AddColumn` (ALTER TABLE ADD COLUMN IF NOT EXISTS) for each field to ensure missing columns are added to existing tables.

## 4. Parallel i18n agents are effective

Running 2 background agents to fix i18n in different files simultaneously saved significant time. ~80 strings were fixed across 4 files in ~6 minutes vs what would have been 12+ minutes sequentially. The key is ensuring agents work on non-overlapping files — both agents needed to update `en.json` and `vi.json`, so the second agent's changes had to be merged carefully to avoid conflicts.

## 5. Universal modules need linkedRecordId + linkedObjectName

The cross-module linking pattern uses two fields: `linkedRecordId` (UUID of the target record) and `linkedObjectName` (string name of the target object type, e.g., "company", "employee", "ticket"). This allows notes and tasks to reference any record in any module without requiring foreign key constraints to specific module tables. The tradeoff is no referential integrity at the DB level, but the flexibility to link across module boundaries is essential for universal modules.
