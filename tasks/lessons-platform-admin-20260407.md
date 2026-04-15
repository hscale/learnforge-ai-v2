# Lessons: Platform Super Admin Dashboard — 2026-04-07

1. **Migration must be registered in migrator.go** — Creating the SQL file is not enough; must add it to the `files` list in `RunCoreMigrations()`. Missed this initially, causing "column does not exist" errors on production.

2. **Shell escaping eats bcrypt hashes** — `$2a$10$...` bcrypt hashes contain `$` which gets interpreted as shell variables. Use SQL files uploaded via SCP, not inline shell commands.

3. **GraphQL requires variables, not inline args** — BPMS GraphQL handler reads `req.Variables`, not inline query arguments. Login test failed with "invalid credentials" when using inline args because email/password were empty strings.

4. **SCP to Hetzner ARM64 is very slow** — 25-230 KB/s with frequent timeouts. Solution: gzip binary (12MB → 4.2MB), split into 1MB chunks, upload sequentially, reassemble on server.

5. **pgcrypto gen_salt('bf') uses cost 6 by default** — Go's bcrypt library works with any cost, but explicitly use `gen_salt('bf', 10)` to match Go's default cost of 10.
