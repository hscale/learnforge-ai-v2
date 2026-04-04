# Feature Specification: BPMS AI-Core Platform

**Feature Branch**: `009-ai-core-metadata`  
**Created**: 2026-04-04  
**Status**: Draft  
**Input**: Transform BPMS from metadata-driven BPM with AI sidecar into fully AI-core platform where AI creates, configures, translates, and evolves the entire system through metadata.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Dynamic Navigation from Metadata (Priority: P1)

An administrator installs a new module (e.g., Procurement). The system automatically registers sidebar navigation items (icon, label, route, ordering) in the database. The sidebar renders dynamically from metadata — no code changes or redeployment needed. Navigation items respect the user's active language and role-based visibility.

**Why this priority**: Navigation is the most visible part of the UI. Making it metadata-driven is the foundation that proves "everything is metadata" works. Every subsequent feature (modules, i18n, AI tools) depends on navigation being dynamic.

**Independent Test**: Install a module and verify new sidebar items appear without any frontend code changes. Remove the module and verify items disappear.

**Acceptance Scenarios**:

1. **Given** a workspace with the CRM module installed, **When** an admin installs the HRM module, **Then** HRM navigation items (Employees, Departments, Leave, etc.) appear in the sidebar within the same page session.
2. **Given** a user with "viewer" role, **When** they view the sidebar, **Then** admin-only navigation items (Settings, Data Model) are hidden.
3. **Given** navigation items in the database, **When** an admin reorders items via drag-drop or API, **Then** the sidebar reflects the new order immediately.
4. **Given** a workspace with 5 modules, **When** the user switches language from English to Vietnamese, **Then** all navigation labels display in Vietnamese.

---

### User Story 2 - Dynamic i18n with AI Auto-Translation (Priority: P1)

A workspace administrator adds a new language (e.g., Japanese) from the settings panel. The system creates the language record and AI automatically batch-translates all existing UI strings (core labels, module labels, field names) into the new language. Users can immediately switch to Japanese and see the entire interface translated. Human reviewers can mark translations as verified or correct them.

**Why this priority**: i18n is tightly coupled with navigation and module install. Without dynamic translations, new modules would show untranslated labels. This must ship alongside dynamic navigation.

**Independent Test**: Add Japanese as a language and verify all existing UI strings are translated and displayed correctly when a user switches to Japanese.

**Acceptance Scenarios**:

1. **Given** a workspace with English and Vietnamese active, **When** an admin adds Japanese, **Then** all existing translation keys (~200+) are auto-translated to Japanese within 60 seconds.
2. **Given** auto-translated strings, **When** a reviewer views the translation management UI, **Then** each string shows source ("ai" or "human") and verified status.
3. **Given** a missing translation for a key in Vietnamese, **When** the UI renders that key, **Then** it falls back to English, and if English is also missing, displays the key name.
4. **Given** a module install that introduces 20 new labels, **When** the install completes, **Then** translations for all active languages are generated automatically.
5. **Given** a user chatting with the AI assistant in Vietnamese, **When** they ask a question, **Then** the AI responds in Vietnamese.

---

### User Story 3 - AI Schema Tools (Priority: P2)

A business analyst tells the AI chatbot: "Add a Priority field to Tickets with options High, Medium, and Low." The AI creates the field via the metadata API, the field appears in the Tickets table immediately, and translations for "Priority" are auto-generated for all active languages. No developer involvement needed.

**Why this priority**: This is the first "AI as system architect" capability. It transforms the AI from a data assistant into a system builder — the core value proposition of AI-core BPMS.

**Independent Test**: Use the AI chatbot to create a new object with fields and verify it appears in the data model and is fully queryable.

**Acceptance Scenarios**:

1. **Given** an installed CRM module, **When** user tells AI "Add a Priority field to Tickets with High/Medium/Low", **Then** the field is created in metadata, the DB column is added, and the field appears in the Tickets list view.
2. **Given** a workspace with no custom objects, **When** user tells AI "Create an Asset Tracking module with assets, locations, and assignments", **Then** AI generates objects with appropriate fields, relations, and the module is immediately usable.
3. **Given** a field creation via AI, **When** the field is created, **Then** translations for the field label are auto-generated for all active languages.
4. **Given** an AI schema change, **When** the change completes, **Then** a rollback record is created so the change can be undone.

---

### User Story 4 - Dynamic Settings as Metadata (Priority: P2)

All workspace settings (general info, appearance, notifications, integrations) are stored as typed key-value metadata. The settings UI is generated dynamically from setting definitions — adding a new setting category requires only a database entry, not a new React page. AI can read and modify any setting via chat.

**Why this priority**: Settings as metadata completes the "everything is metadata" foundation and enables AI to configure the workspace.

**Independent Test**: Add a new setting definition to the database and verify a corresponding UI control appears in the settings page without code changes.

**Acceptance Scenarios**:

1. **Given** setting definitions in the database, **When** a user opens the Settings page, **Then** settings are rendered dynamically with appropriate input controls (toggle, text, select, color picker) based on the setting type.
2. **Given** a workspace setting for "company name", **When** a user tells AI "Change our company name to Acme Corp", **Then** the AI updates the setting and the change is reflected in the UI.
3. **Given** a module that defines its own settings (e.g., CRM email integration), **When** the module is installed, **Then** its settings appear in a dedicated section under Settings.

---

### User Story 5 - AI Workflow Composer (Priority: P3)

A process manager tells the AI: "When a deal closes, create an invoice in Finance and notify the sales manager." The AI generates a complete workflow definition with the appropriate trigger (stageChanged on Opportunity), action nodes (createRecord for Invoice, sendNotification), and edges connecting them. The workflow appears in the workflow builder for review and activation.

**Why this priority**: Workflow composition from natural language is a high-value AI capability but depends on the metadata foundation (P1) and schema tools (P2) being in place first.

**Independent Test**: Describe a business process in natural language and verify the AI creates a valid, activatable workflow definition.

**Acceptance Scenarios**:

1. **Given** installed CRM and Finance modules, **When** user tells AI "When a deal closes, create an invoice and notify sales manager", **Then** AI creates a workflow with trigger node, createRecord action, sendNotification action, and proper edges.
2. **Given** an AI-generated workflow, **When** user opens it in the workflow builder, **Then** all nodes and edges render correctly and the workflow can be activated.
3. **Given** an active AI-generated workflow, **When** a deal status changes to "Closed Won", **Then** the workflow executes: invoice is created and notification is sent.

---

### User Story 6 - AI Dynamic Views & Dashboards (Priority: P3)

A sales manager tells the AI: "Show me a kanban board of deals grouped by stage." The AI creates a saved view definition with the appropriate view type, filters, grouping, and column configuration. The view is immediately accessible and persisted for future use. Dashboard widgets can similarly be created and arranged via AI commands.

**Why this priority**: Dynamic views are the user-facing payoff of the metadata architecture. They depend on all prior layers being functional.

**Independent Test**: Ask AI to create a filtered, sorted view of any object and verify it renders correctly with the specified configuration.

**Acceptance Scenarios**:

1. **Given** CRM opportunities data, **When** user tells AI "Show deals over $10K as kanban by stage", **Then** AI creates a kanban view with amount filter and stage grouping.
2. **Given** an AI-created view, **When** user navigates to the object list, **Then** the view appears in the saved views dropdown.
3. **Given** a dashboard with no widgets, **When** user tells AI "Add a chart showing monthly revenue", **Then** a widget definition is created and rendered on the dashboard.

---

### Edge Cases

- What happens when AI generates a translation that conflicts with an existing human-verified translation? Human-verified translations are never overwritten by AI; AI translation is skipped for that key.
- What happens when a module is uninstalled but its navigation items have been manually reordered? Navigation items are removed; custom ordering of remaining items is preserved.
- What happens when AI creates a field with the same name as an existing field? AI checks for name conflicts before creation and reports the conflict to the user with suggestions.
- What happens when all translations for a language are deleted? The language remains active; fallback chain serves English strings until translations are regenerated.
- What happens when AI generates an invalid workflow (e.g., missing required node config)? Workflow is saved as draft with validation errors displayed; it cannot be activated until errors are resolved.
- What happens when a setting definition type changes (e.g., from text to select)? Existing values are preserved if compatible; incompatible values are flagged for admin review.

## Requirements *(mandatory)*

### Functional Requirements

**Dynamic Navigation**
- **FR-001**: System MUST store navigation items as metadata records with icon, label, route, display order, parent reference, and role filter.
- **FR-002**: System MUST render the sidebar dynamically from navigation metadata, not hardcoded components.
- **FR-003**: System MUST auto-register navigation items when a module is installed and remove them when uninstalled.
- **FR-004**: System MUST filter navigation items based on the authenticated user's role.
- **FR-005**: System MUST support nested navigation (parent-child menu items).

**Dynamic i18n**
- **FR-006**: System MUST store supported languages as metadata records with code, label, native label, text direction, and default flag.
- **FR-007**: System MUST store all translatable strings as metadata records with namespace, key, language code, value, source indicator, and verification flag.
- **FR-008**: System MUST auto-generate translations for all active languages when new translatable content is introduced (module install, field creation, navigation item creation).
- **FR-009**: System MUST support a fallback chain: requested language -> default language (English) -> raw key name.
- **FR-010**: System MUST allow human reviewers to correct and verify AI-generated translations.
- **FR-011**: System MUST never overwrite human-verified translations during auto-translation.
- **FR-012**: System MUST namespace translations by module (e.g., "core.sidebar.dashboard", "crm.field.email").
- **FR-013**: System MUST support RTL text direction for languages that require it.

**Dynamic Settings**
- **FR-014**: System MUST store all workspace settings as typed key-value metadata with category, label, description, input type, default value, and validation rules.
- **FR-015**: System MUST render settings UI dynamically from setting definitions.
- **FR-016**: System MUST allow modules to register their own settings on install.
- **FR-017**: System MUST scope settings per workspace.

**AI Schema Tools**
- **FR-018**: AI MUST be able to create new objects with fields and relations via natural language commands.
- **FR-019**: AI MUST be able to add, modify, and remove fields on existing objects.
- **FR-020**: AI MUST create rollback records for all schema changes, allowing undo operations.
- **FR-021**: AI MUST auto-generate translations for all labels introduced by schema changes.

**AI Workflow Composer**
- **FR-022**: AI MUST be able to generate workflow definitions (trigger, action nodes, edges) from natural language descriptions.
- **FR-023**: AI-generated workflows MUST be valid and renderable in the visual workflow builder.
- **FR-024**: AI-generated workflows MUST be saved as drafts requiring explicit activation.

**AI Views & Dashboards**
- **FR-025**: AI MUST be able to create saved view definitions (table, kanban, calendar) with filters, sorts, and grouping from natural language.
- **FR-026**: AI MUST be able to create and arrange dashboard widget definitions.

**AI Tool Infrastructure**
- **FR-027**: System MUST expand the AI tool registry to support schema, workflow, navigation, i18n, and system tools (target: 25+ tools).
- **FR-028**: AI tools MUST respect the authenticated user's role and permissions.
- **FR-029**: AI MUST detect and respond in the user's active language.

### Key Entities

- **Navigation Item**: Represents a sidebar menu entry — icon (SVG path), label key (references translation), route path, display order, parent item reference, role filter, source module.
- **Language**: A supported language — code (ISO 639-1), display label, native label, text direction (LTR/RTL), default flag, active flag.
- **Translation**: A localized string — namespace, key, language code, translated value, source (ai/human/import), verified flag.
- **Setting Definition**: A workspace setting schema — category, key, label, description, input type (text/toggle/select/number/color), default value, validation rules, source module.
- **Setting Value**: An actual setting value per workspace — setting key, value, workspace reference.
- **AI Tool Definition**: A registered AI capability — name, description, parameter schema, handler reference, required permission.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Adding a new language results in all existing UI strings being translated within 60 seconds, with zero manual intervention required.
- **SC-002**: Installing a new module results in navigation items, translations, and settings appearing in the UI within the same user session — no page refresh or redeployment needed.
- **SC-003**: Users can create a new data object with fields entirely through AI chat in under 2 minutes, compared to 10+ minutes via the manual settings UI.
- **SC-004**: AI-generated workflows are valid (pass schema validation) in at least 90% of attempts from clear natural language descriptions.
- **SC-005**: The system supports at least 10 active languages simultaneously without noticeable UI performance degradation.
- **SC-006**: 100% of sidebar navigation items, settings labels, and field labels are served from metadata — zero hardcoded UI strings remain.
- **SC-007**: AI responds in the user's active language with contextually appropriate translations in 95%+ of interactions.
- **SC-008**: Any AI schema change can be rolled back within 30 seconds via a single undo action.

## Assumptions

- The existing metadata architecture (object_metadata, field_metadata) and dynamic GraphQL schema generation provide a stable foundation that will not require significant rearchitecting.
- The current AI chatbot infrastructure (SSE streaming, tool dispatch) can be extended with additional tools without breaking existing functionality.
- AI translation quality from the LLM is sufficient for business use without requiring a dedicated translation API (e.g., Google Translate) — human review serves as the quality gate.
- Workspace sizes will remain moderate (under 50 modules, under 500 objects, under 10,000 translation keys) so that fetching all translations per language at page load is acceptable.
- The existing module manifest format (JSON) can be extended with navigation_items, settings, and translation keys without breaking installed modules.
- RTL language support is limited to text direction and content alignment — full RTL layout mirroring (e.g., sidebar on right) is out of scope for this feature.
- Dashboard widgets are limited to predefined types (count, chart, list, metric) — custom widget rendering is out of scope.
- AI auto-translation happens server-side using the same LLM endpoint used for the AI chatbot; no additional AI service is required.
