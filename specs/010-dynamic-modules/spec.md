# Feature Specification: Dynamic Module System

**Feature Branch**: `010-dynamic-modules`  
**Created**: 2026-04-04  
**Status**: Draft  
**Input**: Refactor modules from hardcoded JSON manifests to fully dynamic metadata-driven modules. AI chatbot creates complete business modules from natural language.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - AI Creates a Module from Natural Language (Priority: P1)

A business admin tells the AI chatbot: "I need a Fleet Management module with vehicles, drivers, trips, and maintenance logs." The AI generates a complete module with objects, fields, relations, navigation items, and translations — then installs it. The module appears in the sidebar immediately with all objects queryable and records creatable. No developer involvement, no deployment, no downtime.

**Why this priority**: This is the core value proposition — zero-code module creation via AI. Everything else supports this capability.

**Independent Test**: Tell AI to create a module → verify objects appear in sidebar, records can be created, navigation works, translations exist for all active languages.

**Acceptance Scenarios**:

1. **Given** a workspace with CRM installed, **When** a user tells AI "Create a Fleet Management module with vehicles, drivers, trips, and maintenance", **Then** the AI creates 4 objects with appropriate fields (vehicle gets plate number, make, model, VIN; driver gets license, phone; trip gets start/end location and time; maintenance gets type, cost, date), creates relations between them, registers navigation items, generates translations, and the module is immediately usable.
2. **Given** the AI has created a module, **When** a user navigates to the new module's objects in the sidebar, **Then** the record list page loads with correct columns matching the generated fields.
3. **Given** the AI has created a module, **When** a user creates a record in one of the new objects, **Then** the record is saved and appears in the list with all field values persisted.
4. **Given** a workspace with 3 active languages (EN, VI, JA), **When** AI creates a module, **Then** all labels (objects, fields, module name) are translated to all 3 languages automatically.

---

### User Story 2 - Module Definitions Stored in Database (Priority: P1)

All module definitions — both the original 9 builtin modules and any AI-created modules — are stored in the database. The system loads module definitions from the database first, falling back to embedded files only for initial seeding. This enables dynamic module management without code changes.

**Why this priority**: This is the foundation that enables all other stories. Without DB-stored modules, AI-created modules have nowhere to persist.

**Independent Test**: Verify existing 9 modules are seeded in DB on first boot, module install reads from DB, new modules can be added to DB and installed.

**Acceptance Scenarios**:

1. **Given** a fresh workspace, **When** the system starts, **Then** all 9 builtin module definitions are seeded into the database with source='builtin'.
2. **Given** a workspace with modules in the database, **When** the Modules settings page loads, **Then** it shows all available modules (builtin + AI-created) with their source, status, and description.
3. **Given** an AI-created module in the database, **When** a user installs it, **Then** the install flow works identically to builtin modules (creates tables, metadata, navigation, translations).
4. **Given** a builtin module, **When** a user attempts to delete it, **Then** the system prevents deletion (builtin modules can only be deactivated, not removed).

---

### User Story 3 - Enhanced Module Management UI (Priority: P2)

The Settings > Modules page is enhanced to support the full module lifecycle: browse available modules (builtin + AI-created), install, deactivate, reactivate, and uninstall. A "Create Module" button lets users describe what they need in natural language, preview the generated structure, and install with one click.

**Why this priority**: The UI is the primary way non-technical users interact with modules. Without it, module creation is limited to chatbot-only interaction.

**Independent Test**: Open Modules page → see all modules with source badges → click Create Module → describe a module → preview structure → install → verify in sidebar.

**Acceptance Scenarios**:

1. **Given** the Modules settings page, **When** it loads, **Then** each module card shows: name, description, icon, source badge (Builtin/AI/Custom), status (Available/Installed/Deactivated), object count, and action buttons.
2. **Given** the Modules page, **When** user clicks "Create Module", **Then** a dialog opens with a natural language input field where they describe the module they need.
3. **Given** the Create Module dialog with a description entered, **When** user clicks "Generate", **Then** the AI generates a module structure preview showing objects, fields, and relations in a visual tree.
4. **Given** a generated module preview, **When** user clicks "Install", **Then** the module is installed and appears in the sidebar immediately.
5. **Given** an AI-created module that is installed, **When** user clicks "Uninstall", **Then** the module's objects, tables, navigation items, and translations are removed.

---

### User Story 4 - Module Templates (Priority: P3)

The system offers pre-defined module templates for common business needs (Asset Management, Fleet Management, Real Estate, Event Management, Quality Management, Training/LMS, Compliance, etc.). Users can browse templates and install them with one click, or use them as starting points for AI customization.

**Why this priority**: Templates reduce the effort for common use cases and demonstrate the system's flexibility. They also serve as good examples for AI module generation quality.

**Independent Test**: Browse template gallery → select a template → preview its structure → install → verify all objects and fields are created correctly.

**Acceptance Scenarios**:

1. **Given** the Modules page, **When** user views the available modules section, **Then** template modules are displayed alongside builtin modules with a "Template" badge.
2. **Given** a template module, **When** user clicks "Install", **Then** the module is installed with the full template structure (objects, fields, relations, navigation, translations).
3. **Given** a template module, **When** user clicks "Customize", **Then** the AI opens a dialog pre-filled with the template's description, allowing modifications before installation.

---

### Edge Cases

- What happens when AI generates a module with an object name that already exists? The system checks for name conflicts and appends a numeric suffix or asks the user to rename.
- What happens when an AI-created module is uninstalled but other modules reference its objects? The system warns about dependencies and requires confirmation or blocks the uninstall.
- What happens when two users simultaneously create modules with the same name? Database unique constraints prevent duplicates; the second user gets a clear error.
- What happens when AI generates an unreasonable number of objects (e.g., 50)? The system limits AI-generated modules to 10 objects maximum per module.
- What happens when a builtin module's embedded manifest is updated in a new release? The system detects version differences and offers to update the DB definition.

## Requirements *(mandatory)*

### Functional Requirements

**Module Storage**
- **FR-001**: System MUST store all module definitions (builtin and dynamic) as metadata records with name, version, description, icon, full manifest, source type, and active status.
- **FR-002**: System MUST seed all builtin module definitions into the database on first workspace creation.
- **FR-003**: System MUST load module definitions from the database when installing a module, falling back to embedded files only if no database record exists.
- **FR-004**: System MUST prevent deletion of builtin modules (source='builtin'); they can only be deactivated or reactivated.

**AI Module Creation**
- **FR-005**: AI MUST be able to generate a complete module manifest from a natural language description, including objects, fields with appropriate types, relations, navigation items, and translations.
- **FR-006**: AI MUST suggest contextually appropriate field types based on field names (e.g., "email" gets EMAIL type, "date" gets DATE_TIME, "amount" gets CURRENCY, "status" gets SELECT).
- **FR-007**: AI MUST detect and create relations between objects based on naming conventions and semantic relationships (e.g., trip has a vehicle, maintenance belongs to a vehicle).
- **FR-008**: AI MUST generate navigation items for the new module (group + child items with icons).
- **FR-009**: AI MUST auto-translate all labels to all active workspace languages on module creation.
- **FR-010**: AI-generated modules MUST be limited to a maximum of 10 objects per module.

**Module Management**
- **FR-011**: Users MUST be able to install, deactivate, reactivate, and uninstall modules from the settings UI.
- **FR-012**: Uninstalling a module MUST remove its objects, database tables, navigation items, settings, and translations.
- **FR-013**: System MUST warn users about cross-module dependencies before allowing uninstall.
- **FR-014**: The Modules page MUST display each module's source (Builtin, AI, Template), status, description, and object count.

**Module Templates**
- **FR-015**: System MUST provide at least 5 pre-defined module templates for common business domains.
- **FR-016**: Users MUST be able to install templates with one click or customize them via AI before installation.

### Key Entities

- **Module Definition**: A stored module blueprint — name, version, description, icon, full manifest (objects/fields/relations/navigation/translations), source type (builtin/ai/template/user), active status, creation date.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users can create a complete business module with 3-5 objects entirely through natural language in under 60 seconds (AI processing time).
- **SC-002**: AI-created modules are immediately usable — records can be created within 5 seconds of module installation completing.
- **SC-003**: 100% of existing builtin modules continue to work identically after the refactor — zero regressions.
- **SC-004**: Module creation via AI produces appropriate field types in 90%+ of cases without manual correction.
- **SC-005**: All labels in AI-created modules are auto-translated to every active workspace language.
- **SC-006**: Uninstalling an AI-created module cleanly removes all artifacts (tables, metadata, navigation, translations) with zero orphaned data.

## Assumptions

- The existing module install flow (registry.Install) is stable and does not need rearchitecting — only the manifest source changes from filesystem to database.
- AI translation quality is sufficient for field labels without a dedicated translation service — the same LLM endpoint used for chat handles translations.
- Module templates are stored as static definitions in the database (source='template'), not as embedded files. They are seeded alongside builtin modules.
- The 10-object limit per AI-generated module is sufficient for most business domains. Users needing more can create multiple related modules.
- Uninstall is a destructive operation — there is no undo. Users are warned before proceeding.
- Cross-module relations (e.g., an AI module referencing CRM objects) are supported and follow the existing graceful-skip pattern for missing targets.
