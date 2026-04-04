# Lessons Learned — UX Improvements (2026-04-05)

## 1. Backend response key is always singular
The BPMS GraphQL backend returns list results under `data.{singular}` (e.g., `data.company`), not `data.{plural}` (e.g., `data.companies`). When writing frontend queries that use the plural form in the query (`companies(filter:...)`), always check BOTH `data[plural]` and `data[singular]` for the response.

## 2. pgx `= ANY($N)` requires typed arrays
When using pgx with `= ANY($N)` for the `in` filter operator, the value must be a typed Go slice (`[]string`), not `[]interface{}`. JSON-decoded arrays from GraphQL variables arrive as `[]interface{}` — must convert before passing to pgx.

## 3. React useEffect with optional chaining deps
`target?.singular` in a useEffect dependency array works correctly — React detects the change from `undefined` to `"company"`. However, extracting to a local variable (`const targetSingular = target?.singular`) makes the dependency tracking clearer and avoids potential issues.

## 4. Module-level Map cache needs no eviction for typical use
A `Map<string, string>` cache for resolved relation names at module scope works fine for SPA sessions. Typical usage resolves ~100-500 unique records. LRU is unnecessary complexity at this scale.

## 5. Batch resolution adds complexity without proportional benefit
The initial N+1 fix (batching relation IDs into a single `{id: {in: [...]}}` query) introduced timing bugs (stale callbacks, race conditions with React effect lifecycle). Individual `resolveRecord` calls with a simple Map cache are simpler and fast enough — 20 queries for 20 cells is negligible. The cache prevents re-fetching on subsequent renders.

## 6. Code review agents find real bugs
Three parallel review agents (reuse, quality, efficiency) found actionable issues: infinite useEffect loop risk, fragile querySelector-based blur handling, duplicated utilities, per-render Intl.NumberFormat allocation. Worth running on any non-trivial changeset.

## 7. SCP to production can truncate binaries
When deploying to remote servers, `scp` of large binaries can be interrupted or truncated. Using `gzip -c | scp | gunzip` is more reliable — the compressed file transfers faster and corruption is detected by gunzip.

## 8. Extract shared utilities early
`camelToSnake` was duplicated in 3 files + inlined 3 more times. `capitalize` was duplicated in 4 files. Both should have been in `utils/strings.ts` from the start. Rule: if you write a string utility, check `utils/strings.ts` first.
