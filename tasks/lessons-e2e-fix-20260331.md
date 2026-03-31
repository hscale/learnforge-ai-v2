# Lessons Learned — E2E Workflow Builder Fix (2026-03-31)

## What went well
- Agent-browser E2E testing caught real bugs that unit tests would miss
- Systems thinking from earlier session correctly predicted the disconnected systems issue
- Raw fetch helper pattern cleanly solved Apollo cache incompatibility

## Patterns to repeat
- **Raw fetch for custom handlers**: When backend returns non-standard GraphQL (no __typename), bypass Apollo entirely
- **Shared auth helpers**: Export STORAGE_KEY and handleExpiredToken from client.ts for reuse across raw fetch modules
- **Module-level registration guards**: `let registered = false` pattern prevents duplicate side effects

## Mistakes / corrections
- Didn't restart backend after adding new migration — wasted time debugging "data: null" responses
- Apollo metaClient seemed to work in isolation but silently failed in React components due to cache write errors
- serializeToJson/deserializeFromJson signatures changed between DuraDX versions — always check the actual function signature

## Rules for next time
- After adding a new migration file, ALWAYS restart the backend before testing
- When a custom GraphQL handler returns "data: null", check if extractOperation parsed the operation name correctly
- Test API endpoints with curl BEFORE testing in the browser — isolates frontend vs backend issues
- For expired token handling: check expiry client-side BEFORE making the API call, don't rely only on server response
