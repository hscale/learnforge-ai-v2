# Lessons Learned — LearnForge AI v2

## Server & Deployment

- **aarch64 server not amd64** — Always check `uname -m` before building. Cross-compile with `GOARCH=arm64` or the binary will fail to execute.
- **SCP "Text file busy" when replacing running binary** — Stop the service first (`systemctl stop`), upload to `/tmp`, then `mv` to the target path.
- **SCP `dist/` creates nested dirs** — Use `scp dist/*` not `scp -r dist/` to avoid double-nested directory structure on the remote.
- **Cloudflare caching stale JS bundles** — Clean the remote `dist/` directory before uploading new builds. Hashed filenames help but old files linger.

## AI / DashScope

- **DashScope Wanx image gen and TTS hang indefinitely** — Need explicit 90-second timeout on HTTP client. Default Go `http.Client` has no timeout.

## Frontend / Backend Integration

- **`auto_approve` field name mismatch** — Frontend sent camelCase (`autoApprove`), backend expected snake_case (`auto_approve`). Always verify JSON field tags match.
- **EventSource doesn't support auth headers** — SSE via `EventSource` cannot send Authorization headers. Use polling with `fetch` instead when auth is required.

## Build & Tooling

- **bpms-nodes.ts pre-existing TS errors** — Platform had existing TypeScript errors in workflow builder. Skip `tsc` type-checking, use Vite-only build (`vite build`).
- **Config.go and main.go edits can be reverted by linter** — Auto-formatters and linters may rewrite imports or struct fields. Always verify files after running `go build` or `golangci-lint`.

## Database

- **PostgreSQL needs pgcrypto extension for gen_random_bytes** — Run `CREATE EXTENSION IF NOT EXISTS pgcrypto;` in the database before the app starts, or the migration will fail.
