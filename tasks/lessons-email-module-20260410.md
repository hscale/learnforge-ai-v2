# Lessons: BPMS Email Module (2026-04-10)

## Build / Deploy

1. **Never omit `VITE_API_URL` on production builds.**
   - Why: `app/src/graphql/client.ts` uses `import.meta.env.VITE_API_URL || 'http://localhost:9090'`. With the env var missing at build time, the fallback is baked into the bundle — the production site then tries to hit `http://localhost:9090` from a TLS origin and every request fails with `ERR_CONNECTION_REFUSED`. The browser gives no hint that the URL was wrong at *build* time.
   - How to apply: `vite.config.ts` now throws during production builds if `VITE_API_URL` is unset. Longer-term the `|| 'http://localhost:9090'` fallback itself is dangerous — even the guard only catches it for production builds. Consider removing the fallback entirely and failing loud in dev too.

2. **Background SCP of large binaries is unreliable in this harness.**
   - Why: A previous background scp (shell id `boxt8hwej`) partially uploaded the 13 MB `bpms-api-linux-arm64` binary — only 5.8 MB landed before the parent shell returned. The partial file was then held open by systemd's exec attempt, producing "Text file busy" and a restart loop.
   - How to apply: Use foreground `scp` (no `run_in_background`) for any file > 1 MB. After any failed deploy attempt, always run the full `systemctl stop bpms-api; systemctl reset-failed bpms-api; killall bpms-api 2>/dev/null; rm -f /opt/apps/bpms/api/bpms-api` sequence before retrying — this is already in the CLAUDE.md but it applies on *every* failed attempt, not only the first.

## CORS

3. **Never write CORS headers in two places. Exactly one source, always.**
   - Why: `realtime/handler.go` was manually calling `w.Header().Set("Access-Control-Allow-Origin", "*")` on top of the chi `cors` middleware which was writing an origin-specific header and `AllowCredentials: true`. Browsers reject `Access-Control-Allow-Origin: *` when credentials are allowed, so SSE broke in production even though local dev worked.
   - How to apply: CORS goes in exactly one layer. For BPMS that layer is the chi middleware. Handlers that `w.Header().Set("Access-Control-*", ...)` are bugs. This generalizes the existing memory `feedback_cors_headers.md` ("never add CORS in both nginx and backend") to: **one source of CORS headers, period**.

## Module Installer

4. **Module installers must be idempotent.**
   - Why: `Registry.Install` had a hard duplicate check that errored on re-install. First click succeeded, UI refetch missed it, user clicked again, got an error, UI stayed in a bad state. Also prevented manifest drift (new fields, new nav items, updated translations) from being picked up without a manual re-install dance.
   - How to apply: Re-running Install should be a **no-op resync**. Phase 5 `module_installation` INSERT must be `INSERT ... ON CONFLICT DO UPDATE`. All child tables (object metadata, field metadata, nav items, workflow node types, seed rows) should already be UPSERTs — matches the existing memory `feedback_module_upsert.md`. The installer should iterate to a fixpoint; if it errors, surface the error in the UI rather than silently succeeding (`SettingsModulesPage.handleInstall` was swallowing errors).

## Security / Sanitization

5. **Double-pass HTML sanitization is cheap insurance.**
   - Why: Email bodies are arbitrary user input from the wild internet. Sanitized by `bluemonday` on store AND by `DOMPurify` on render. The extracted `sanitizeEmailHtml` frontend util keeps the allowlist in one place.
   - How to apply: Single-pass at either end creates a latent XSS vector the first time someone bypasses the "normal" write path (admin import, direct SQL, future background job, migration script). Double-pass costs negligible CPU and protects against future code that adds new ingress paths. Apply this pattern to any rich-text field whose source is not fully trusted.

## React Perf

6. **Memoize derived values or lose every `useCallback` downstream.**
   - Why: `MailPage` initially computed `threads`, `messages`, and `currentThread` inline on every render. Every `useCallback` that depended on them got a fresh reference each render, which in turn caused the global keyboard listener `useEffect` to tear down and re-attach on every render. Noticeable input lag and dropped keypresses.
   - How to apply: `useMemo` the three derived arrays. Cheap check: **is a `useEffect` deps array referencing a value that's recomputed inline every render? If yes, memoize that value.** A stale `useCallback` is usually downstream of an un-memoized derived value, not an un-memoized callback.

## AI Chatbot

7. **Thin AI tools, domain knowledge in the system prompt.**
   - Why: Instead of adding a dedicated `compose_reply` AI tool, extended the system prompt with the email object schema + the "draft a reply" procedure (call `create_record` on emailMessage with `direction=OUTBOUND` + `status=DRAFT`, then `navigate_ui` to the composer). The chatbot picked it up with zero new tool code.
   - How to apply: Before writing a new AI tool, ask: "can this be accomplished by existing tools if the model knows a little more?" If yes, add to the system prompt instead. Fewer tools = smaller tool-choice latency + fewer bugs. Matches the existing memory `feedback_ai_tool_design.md`.

8. **Per-request page context as a user-message prefix is simpler than a new backend field.**
   - Why: The thread-id context needs to reach the AI on every turn while the user is on `/mail/:folder/:threadId`. Instead of adding a new field to the chat protocol, the `useMailThreadContext` hook + `AIChatPanel.sendMessage` wrapper prepends one line of context to the outgoing user message. No backend changes, no protocol changes, no session state.
   - How to apply: Per-request ephemeral context = user-message prefix. Session-wide stable context = system prompt. New field in the protocol only when neither of those fits. Costs one line per turn, saves a migration.

## Data Layer

9. **`%q` string formatting in Go does NOT fully sanitize SQL identifiers.**
   - Why: Used `%q` in a few places for consistency with existing codebase patterns (automation engine). This is tech debt — `%q` escapes quotes for Go string literals, not for Postgres identifiers. `pgx.Identifier{s}.Sanitize()` is the right call.
   - How to apply: Any code that interpolates a table or column name into SQL must use `pgx.Identifier.Sanitize()`. Consider introducing a `sqlIdent(s string) string` helper so the right pattern is the easy pattern. Audit existing `%q` usages in SQL generation.

10. **Use rune-aware truncation on non-ASCII text.**
    - Why: `Snippet(body, 140)` was originally byte-slicing, which splits Vietnamese (é, ạ, ừ) and Japanese characters mid-codepoint and produces invalid UTF-8. Converting to `[]rune` before slicing fixes it.
    - How to apply: Any helper that truncates "text" by length MUST operate on runes, not bytes, unless the length is explicitly a byte budget (network buffer, etc.). Worth an audit of other text-truncation helpers in the BPMS codebase — this is a Vietnamese-market product, ASCII assumptions will bite.

11. **Unanchored `LIKE '%domain%'` produces false positives AND defeats indexes.**
    - Why: The original CRM auto-link code searched `website LIKE '%acme.test%'`, which matches `notacme.test.com` and also forces a full scan (leading wildcard = no btree index use). Replaced with exact `lower(domain_name) = $1` against a dedicated `domain_name` column.
    - How to apply: Leading-wildcard `LIKE` is almost always wrong for lookups. If you need substring match, you need a GIN index with `pg_trgm`. If you need exact domain / subdomain match, extract the normalized value into its own column and compare with `=`.

12. **Drop redundant pre-check queries when the unique constraint is the authority.**
    - Why: `MessageExists` was doing a SELECT before every INSERT on top of a `UNIQUE(message_id)` constraint that would catch duplicates anyway. Belt-and-suspenders that actually introduced a real TOCTOU race window (check says "no" → another process inserts → our insert fails anyway), an N+1 pattern on batch ingest, and extra latency.
    - How to apply: **If the DB enforces it, trust the DB.** Replace "SELECT then INSERT" with "INSERT ... ON CONFLICT DO NOTHING" or just let the constraint fire and handle the error. One round-trip instead of two, no TOCTOU, cleaner code.

## Patterns to Reuse

- **Generic `seedRows` manifest section + `registry.SeedRowsFromManifest`** — not email-specific, any module can now ship starter content (workflows, templates, example records) alongside metadata.
- **Generic `postInstallSql` manifest field** — for things the metadata engine can't express (tsvector GENERATED columns, GIN indexes, partial indexes, CHECK constraints, triggers). Runs after DDL during install. Any module that needs raw SQL hooks can use this.
- **Hybrid architecture (metadata storage + native worker)** — when a domain needs heavy processing (MIME parsing, PDF extraction, image resizing, LLM calls) but you want AI/views/relations/triggers "for free", put storage in metadata and processing in a native Go package that subscribes to the event bus. This is the template for future modules like Documents, Contracts, Calls, Tickets.
- **Lazy-loaded route + code-split bundle for heavy pages** — MailPage is a big component with DOMPurify and a rich body renderer. Route-level `lazy()` kept it out of the main bundle. Apply to any page > 50 kB gzipped.
