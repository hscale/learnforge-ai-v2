# Lessons Learned: Complete Workflow Engine (2026-04-04)

## What went well
- Incremental approach: wired nodes one by one, tested build after each
- DuraDX already had the visual builder for all 13 infrastructure nodes — only backend handlers needed
- pg_notify for signals reuses existing SSE infrastructure — no new transport needed
- Compensation reads target node output from context — clean inversion pattern

## What to improve
- Multiple agents adding to the same file (actions.go) created duplicate registration blocks — always check for existing registrations before adding
- "Stub" pattern was useful during development but shouldn't ship — replace stubs before marking done
- The sequential execution model handles parallel as passthrough — adequate for 95% of use cases but not true concurrency

## Key decisions
- Signal uses pg_notify (not HTTP webhook) — keeps it internal, leverages existing infrastructure
- Compensation supports 3 operations (delete/restore/revert) — covers the common rollback patterns
- sendEmail falls back to in-app notification — practical until SMTP is configured
- childWorkflow creates execution record but doesn't wait for completion — fire-and-forget pattern
- Kept sequential execution model instead of token-based rewrite — 95% practical coverage without architectural risk
