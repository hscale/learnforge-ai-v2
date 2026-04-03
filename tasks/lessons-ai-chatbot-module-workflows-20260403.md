# Lessons Learned: AI Chatbot & Module Workflows (2026-04-03)

## What went well
- Adding module_name to workflow_definition with backfill from object_metadata was clean — one ALTER + UPDATE
- Sidebar per-module workflow links work naturally with the existing module group rendering pattern
- Workflow grouping by module makes the list page feel like a real BPMS

## What to improve
- Workflow definitions stored in two formats (DuraDX steps vs ReactFlow nodes/edges) — need to standardize on one format and convert on load/save
- The deserializeFromJson from DuraDX expects WorkflowDefinition.steps, but we store ReactFlow {nodes, edges} — always check the format before calling library deserializers
- Multiple agents editing execution_resolver.go caused conflicts in previous session — file-level locking or single-agent ownership is better for shared files

## Key decisions
- Added module_name to workflow_definition rather than deriving at query time — simpler queries, direct filtering
- Kept both format handlers in editor (ReactFlow + DuraDX) for backward compatibility
- Workflows visible in both the main /workflows page (all) and per-module sidebar links (filtered)
