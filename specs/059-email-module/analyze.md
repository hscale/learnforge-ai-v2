# Cross-Artifact Analysis — Email Module

**Feature**: 059-email-module | **Date**: 2026-04-10 | **Type**: Non-destructive consistency pass

## Artifacts checked

- spec.md (34 FRs, 10 SCs, 5 user stories, 11 edge cases)
- plan.md (technical context, constitution check, structure)
- research.md (10 decisions)
- data-model.md (5 objects, state machines)
- contracts/graphql-surface.md (5 bespoke endpoints + webhook + workflow nodes)
- tasks.md (72 tasks across 8 phases)

## FR coverage matrix

| FR | Covered by task(s) | Notes |
|---|---|---|
| FR-001 persist inbound | T016, T017 | |
| FR-002 thread by References | T013, T017 | |
| FR-003 dedupe Message-ID | T013, T017, T025 | |
| FR-004 attachments + 25 MB | T014, T017, T025 | |
| FR-005 workspace + per-user scope | T005 (manifest), T016 | |
| FR-006 auto-link Person | T015, T017, T043, T050 | |
| FR-007 auto-link Company | T015, T017, T043, T050 | |
| FR-008 non-blocking linking | T015, T016 | |
| FR-009 three-pane Mail page | T026, T028, T029, T031 | |
| FR-010 render HTML + collapse quotes | T030, T031 | |
| FR-011 composer | T033–T036 | |
| FR-012 threading headers on reply | T020, T022, T036 | |
| FR-013 Reply All self-exclude | T036 | |
| FR-014 keyboard shortcuts | T037, T038 | |
| FR-015 search | T020, T039 | |
| FR-016 star/archive/delete/read | T020, T031 | |
| FR-017 failed retry | T020, T031 | |
| FR-018 Emails on Person/Company | T046, T047, T048 | |
| FR-019 trigger node types | T005 manifest, T022 actions side | |
| FR-020 action node types | T022 | |
| FR-021 starter workflows | T007, T008, T064 | |
| FR-022 template CRUD | Auto-generated from manifest | |
| FR-023 variable interpolation | T022 (email.sendTemplate) | |
| FR-024 starter templates | T006, T008, T065 | |
| FR-025 admin add/edit/test/remove | T059, T060 (builds on existing SettingsChannelsPage) | |
| FR-026 ingestEnabled toggle | T016 guard, T058, T060, T063 | |
| FR-027 plain-language errors | T059 | |
| FR-028 chatbot via query_data | T052 (system prompt update) | No new tool |
| FR-029 thread context injection | T053, T054 | |
| FR-030 draft not auto-send | T055 | |
| FR-031 TTS email bodies | T056 | |
| FR-032 sanitize scripts | T012, T030 | double-pass |
| FR-033 external link rel | T030 | |
| FR-034 malformed MIME partial | T011, T016 (ingestWarning field) | |

All 34 FRs covered.

## SC coverage

| SC | Verification |
|---|---|
| SC-001 one-hour session in BPMS only | Manual walkthrough per quickstart |
| SC-002 < 10 s end-to-end | T018 subscription timing, manual check |
| SC-003 95% auto-link rate | T050, T043 unit tests + sample review |
| SC-004 90 s admin setup | Manual timing per quickstart Story 4 |
| SC-005 chatbot summary in one turn | T057 manual |
| SC-006 99% threading preservation | T024 header assertion + manual cross-client |
| SC-007 zero script execution | T030 DOMPurify + T012 bluemonday; spot-check 1000 samples deferred to release test |
| SC-008 starter content visible on fresh install | T064, T065 |
| SC-009 shortcut < 100 ms | T037 single listener, manual perf check |
| SC-010 ingestEnabled=false produces zero rows | T058, T063 |

All 10 SCs have a verification path.

## Edge-case coverage

| Edge case | Handled in |
|---|---|
| Malformed MIME | T011, T016, ingestWarning field in data-model |
| Attachment > 25 MB | T014, T025 |
| Duplicate Message-ID | T013, T025 data-model unique constraint |
| Thread stitching across subject change | T013 (References-based, ignores subject) |
| Unknown sender no CRM match | T015 (no match leaves null) |
| Outbound send failure | T020 (sendEmail status=failed) |
| Hostile HTML | T012 + T030 double-pass |
| Channel opt-out | T016 guard, T058 |
| Reply-All self-cc | T036 |
| Collapsed quote | T031 |
| Shortcut suppression in inputs | T037 |

All 11 edge cases covered.

## Entity / contract / task alignment

- All 5 objects in data-model.md are created via T005 manifest.
- All 5 bespoke endpoints in contracts are created by T020, T021, T023.
- All 5 workflow triggers and 4 actions in contracts are registered by T005 (manifest) and T022 (actions.go).
- The `search_vector` generated column from data-model.md §3 is created by T009.
- The attachment path contract from contracts §5 is implemented by T014.
- The AI system prompt addition from contracts §6 is implemented by T052.

No orphan artifacts. No phantom tasks pointing at nonexistent files.

## Consistency with project memory

Checked against user's auto-memory:

| Memory | Compliance |
|---|---|
| `feedback_module_upsert.md` — UPSERT on module install | T008 explicitly specifies UPSERT |
| `feedback_i18n_coverage.md` — wrap strings from first commit | T040, T049, T062, T071 audit |
| `feedback_deploy_binary.md` — stop→reset→kill→delete→scp | Plan constraints section references it |
| `feedback_ai_tool_design.md` — thin executors, prompt not code | Research #8 and T052 avoid a new tool |
| `project_workflow_architecture.md` — auto-register triggers/actions | T005 follows the same path |
| `feedback_cors_headers.md` — no double CORS | No CORS changes in this feature |
| `feedback_token_refresh.md` — use getValidToken() in raw fetch | T023 attachment endpoints must use getValidToken() — add to T023 description |
| `feedback_module_nav_duplicates.md` — ON CONFLICT on navigation_item | T005 manifest must include nav_item with upsert behavior |

Two follow-through items:
1. **T023** should explicitly state that the frontend caller uses `getValidToken()` from `client.ts` for the upload/download REST calls. Updated inline note below.
2. **T005** must include a navigation_item row for "Mail" with the manifest's UPSERT semantics so re-install doesn't duplicate the sidebar entry.

Both are annotations rather than structural changes — I'll apply them to tasks.md before implementation.

## Constitution re-check

All six principles still pass on Phase 1 design output. No complexity-table entries needed.

## Verdict

**Consistent.** Ready to proceed to `speckit.implement` once the two follow-through annotations above are merged into tasks.md.
