# Lessons: AI Chatbot Core (2026-04-03)

## What went well
- OpenAI-compatible format is more portable than direct Anthropic API — works with any proxy/provider
- Tool executor interface pattern (ToolExecutor with Execute method) makes adding new tools trivial
- In-memory session store avoids DB schema changes for v1; easy to swap to persistent later
- Reusing existing services (entity engine, metadata service, workflow service) meant zero new DB tables

## What to watch
- OpenAI streaming tool_calls are indexed by `index` field, not by ID — must accumulate arguments across multiple chunks
- Session messages must store the full assistant message including tool_calls array, not just text — otherwise the API loop breaks
- The proxy at aiproxies.win expects `Authorization: Bearer` header, not `x-api-key`
- Default API key is hardcoded in config as fallback — should move to env-only for production security
