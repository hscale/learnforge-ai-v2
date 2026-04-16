# Lessons Learned: LearnForge AI ISOBPMS Integration

**Date:** 2026-04-16
**Task:** Wire LearnForge AI course generation module into ISOBPMS core platform (metadata-driven objects, module manifest, DuraDX workflow nodes, event bus, entity engine)

---

## 1. JSONB fields from pgx entity engine return parsed Go types, not strings

The entity engine's `GenericRepo` uses pgx to scan rows. JSONB columns come back as parsed Go types (`map[string]interface{}` for objects, `[]interface{}` for arrays), not as raw JSON strings. Code that assumes `string` and calls `json.Unmarshal` on the value will panic or silently fail.

**Fix:** Add a `toJSONBytes()` helper that checks the concrete type and calls `json.Marshal` to re-serialize before sending over the API. This is the inverse of what most people expect — you marshal *out* of the database, not *into* it.

---

## 2. Module manifest nav routes must use camelCase plural names

The sidebar resolves nav item routes by matching against `metadata.object_metadata.namePlural`. Module manifests that use kebab-case routes (e.g., `glossary-terms`) will silently fail to match — the sidebar link renders but navigates to a 404.

**Rule:** Always use the exact camelCase plural from the object definition (e.g., `glossaryTerms`, not `glossary-terms`). The frontend `RecordListPage` route param is `/:plural` which must match `namePlural`.

---

## 3. Module manifest label keys must match frontend i18n dictionary keys

Translation keys in the module manifest's `translations` section are inserted into `metadata.translation` and looked up by the frontend `useLocale()` hook. If the manifest uses a prefix like `core.nav.courses` but the i18n dictionary expects `nav.courses`, the label will show the raw key string.

**Rule:** Check the existing i18n dictionary (`app/src/i18n/en.json`) for the key format convention before defining manifest translation keys. The ISOBPMS convention uses flat keys without a `core.` prefix for module-contributed labels.

---

## 4. Entity engine events fire with the caller's context

When a mutation triggers an event (e.g., `learnforge.courseCreated`), the event bus dispatches to async subscribers (audit logger, automation engine, pg_notify) using the HTTP request's `context.Context`. If the HTTP response completes before all subscribers finish, those goroutines receive a canceled context.

**Impact:** Async subscribers like audit logging and pg_notify may log `context canceled` errors. These are non-fatal — the record was already persisted. Background goroutines that need to outlive the request should use `context.Background()` with a timeout, but the built-in subscribers are designed to tolerate cancellation gracefully.

---

## 5. DashScope Wanx image API can return 404

The Qwen/DashScope Wanx image generation API occasionally returns HTTP 404 for illustration requests, particularly when the service is under load or the prompt triggers content filtering. This causes course generation to fail if image steps are blocking.

**Rule:** All media generation steps (illustrations, audio narration) must be non-blocking. Wrap them in error handlers that log the failure and continue with a placeholder or skip. Course content integrity should never depend on successful image/audio generation.
