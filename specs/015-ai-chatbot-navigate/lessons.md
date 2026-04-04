# Lessons: AI Chatbot navigate_ui

1. **Context freshness matters more than tool logic.** The root cause of broken navigation was a stale metadata snapshot, not missing route-matching code. The AI had outdated object lists and produced wrong routes. Fixing the refresh schedule fixed the feature.

2. **Trust the AI model.** Hardcoding route resolution in the tool duplicates what the LLM already knows from its system prompt context. Keep tools thin (just accept a route and return it to the frontend), put knowledge in the prompt. The model constructs `/objects/companies` from knowing the object's plural name -- no lookup table needed.

3. **"Show X" is navigation, not data query.** The system prompt needs explicit disambiguation: "show me companies" means navigate to the list page, not query and return company records inline. Without this guidance the model defaults to data retrieval.

4. **Metadata snapshots should refresh per-message, not per-session.** Modules can be installed mid-conversation. A user might say "install Finance module" then immediately "show me Invoices" -- the snapshot must include the newly installed objects or the model cannot navigate to them.
