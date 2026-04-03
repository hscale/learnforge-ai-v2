# Lessons: AI Chatbot Core (2026-04-03)

## What went well
- OpenAI-compatible format works with any proxy/provider — switched from Anthropic to Gemini seamlessly
- ToolExecutor interface pattern makes adding tools trivial — 6 tools, same pattern
- In-memory session store avoids DB schema changes for v1
- Reusing entity engine, metadata service, workflow service meant zero new DB tables
- Enriched system prompt with full data model dramatically improved tool call accuracy

## Bugs found and fixed (5)
1. Empty response — aiproxies.win sends double `data: data:` prefix + Gemini uses `reasoning_text` field
2. Wrong workspace schema — handler built full UUID schema name, actual is first 16 hex chars via middleware.WorkspaceSchema()
3. Table name mismatch — metadata.Service.CreateTable used camelCase, ConfigBuilder resolves snake_case
4. Go 1.26 FIPS crash — crypto/fips140 init race on ARM64 static binaries. Fixed by building with Go 1.24.4
5. Tool iteration limit — 5 too low for multi-object queries, bumped to 10

## Key learnings
- Always use middleware.WorkspaceSchema() for workspace schema names, never build manually
- Always use entity engine for queries (not raw SQL) — it resolves table names correctly through metadata
- AI proxy streaming formats vary — handle double data: prefix, reasoning_text, null content fields
- Go 1.26 is broken for ARM64 static deploys — pin to Go 1.24.x for production builds
- System prompt quality directly determines tool call accuracy — include full data model with field types, relations, module grouping
