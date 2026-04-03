# Lessons Learned: Real Business Data Models (2026-04-04)

## What went well
- Parallel agents editing different manifest files is ideal — zero file contention
- Metadata-driven architecture means enriching models is just JSON edits — no code changes needed
- Existing module installer handles new objects/fields automatically on next install

## What to improve
- Some manifests had duplicate fields after agent edits (phone, linkedInUrl in CRM) — agents should check for existing fields before adding
- Line items stored as JSON field is practical but loses queryability — future: consider sub-table pattern
- No i18n keys added for new fields — sidebar labels will fall back to snakeToLabel() conversion

## Key decisions
- Line items stored as JSON (not separate LineItem table) — simpler for metadata-driven system
- JournalEntry uses JSON lines field for debit/credit rows — avoids another sub-table
- Vendor enriched in Procurement module (shared) rather than creating a new cross-module entity
- PerformanceReview as separate object (not embedded in Employee) — supports history and workflows
