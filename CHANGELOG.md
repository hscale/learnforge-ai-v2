# Changelog

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased] — LearnForge AI ISOBPMS Integration — 2026-04-16

### Added
- LearnForge AI module manifest with 4 metadata-driven objects (`course`, `lesson`, `quiz`, `glossaryTerm`), 3 relations, nav items, and EN/VI translations
- 8 DuraDX workflow node types for LearnForge: 5 triggers (`learnforge.courseCreated`, `learnforge.courseCompleted`, `learnforge.lessonCompleted`, `learnforge.quizSubmitted`, `learnforge.enrollmentChanged`) and 3 actions (`learnforge.generateOutline`, `learnforge.generateQuiz`, `learnforge.assignCourse`)
- 5 event types on the entity engine event bus for LearnForge lifecycle events
- `toJSONBytes()` helper for re-marshaling JSONB fields from pgx entity engine (fields arrive as parsed Go `map`/`slice`, not raw strings)

### Changed
- LearnForge Store refactored from standalone REST/SQL to entity engine `GenericRepo` persistence — all CRUD now goes through the metadata-driven path
- Module nav routes use camelCase plural names matching `metadata.object_metadata.namePlural` (previously kebab-case, which broke sidebar routing)
- Module manifest label keys aligned with frontend i18n dictionary keys (removed erroneous `core.` prefix)

### Fixed
- JSONB field parsing for pgx: entity engine returns parsed Go types (`map[string]interface{}`, `[]interface{}`), not JSON strings — added marshal-back step before API response serialization
- Nav routes for LearnForge module objects now resolve correctly in sidebar (camelCase match)
- Translation key mismatch between module manifest and frontend i18n dictionaries

### Technical
- ~50 Qwen 3.5+ API calls via DashScope for course generation testing (parse, outline, lessons, quizzes, glossary, summaries)
- Estimated ~200K input + ~150K output tokens consumed during integration testing
- DashScope Wanx image API 404 errors handled gracefully — illustration/audio steps are non-blocking

## [Unreleased] — Email Module (PR #87)

### Added
- Email module with five metadata-driven objects (`emailAccount`, `emailThread`, `emailMessage`, `emailTemplate`, `emailAttachment`), nine relations including four cross-module links to CRM (person/company/opportunity), five workflow triggers (`email.received`, `email.sent`, `email.bounced`, `email.threadStarted`, `email.fromVip`), four workflow actions (`email.reply`, `email.replyAll`, `email.forward`, `email.sendTemplate`), three starter workflows (Notify on VIP sender, Auto-acknowledge support inbox, Convert unknown sender to lead), and three starter templates (Welcome, Meeting confirmation, Quote follow-up).
- Native Go `backend/internal/mail/` package: Ingester subscribes to `ChannelMessageReceived`, parses MIME, resolves threads by `References` header chain, dedupes by RFC 5322 `Message-ID`, writes email_thread/email_message/email_attachment rows, stores attachment bytes under `/var/bpms/storage/email/<workspace>/<message>/`, auto-links inbound senders to CRM Person (by exact email) then Company (by exact domain). Sender delivers outbound messages via the channels-gateway and exposes `POST /mail/send`.
- Lazy-loaded three-pane React `MailPage.tsx` with folder list, virtualized thread list, thread viewer with DOMPurify HTML rendering, modal composer with threading-aware reply/reply-all/forward (Reply-All self-cc exclusion), Gmail-style keyboard shortcuts (`j k r a f e # s / c ?`), shortcut help overlay, search, and module-missing empty state.
- `RelatedEmails` sidebar component on CRM Person, Company, and Opportunity detail pages.
- Settings → Email Accounts page — per-user account list, channel picker for linking, ingest-enabled toggle, delete.
- Chatbot thread context injection: new `useMailThreadContext` hook + AIChatPanel `sendMessage` wrapper prepends a one-line context hint when the user is viewing `/mail/:folder/:threadId`, so "summarize this" and "draft a reply" resolve to the active thread with no backend changes.
- Generic `SeedRowsDef` and `PostInstallSQL` manifest sections so any module can ship starter data and run one-off DDL without modifying the module registry.
- Full-text search on emails via a tsvector GENERATED column + GIN index registered through the new `postInstallSql` hook.
- `app/src/utils/time.ts` — `formatRelativeTimeShort` utility (ready for InboxPage and NotificationBell to adopt).
- `app/src/utils/sanitizeHtml.ts` — shared DOMPurify policy.
- 36 new EN + VI translation keys for the Mail UI, Settings → Email Accounts, and the chatbot flow.
- AI system prompt additions teaching the chatbot the email object schema and the draft-reply flow (no new AI tool).

### Changed
- `Registry.Install` is now idempotent on re-install. Previously hard-errored on duplicate installation; now re-syncs the manifest and UPSERTs the `module_installation` row. Matches the existing UPSERT semantics of every other phase.
- `vite.config.ts` fails the production build if `VITE_API_URL` is not set in the environment. Prevents silent `http://localhost:9090` fallback from being baked into the bundle.
- `SettingsModulesPage.handleInstall` surfaces backend errors via `alert()` instead of silently proceeding.

### Fixed
- SSE `/events` endpoint was manually setting `Access-Control-Allow-Origin: *`, which clashed with the chi cors middleware's `AllowCredentials: true` (browsers reject wildcard origin when credentials are allowed). Removed the manual header; CORS now comes from the chi middleware alone.
- `mail.Snippet` no longer byte-slices UTF-8 text. Now converts to `[]rune` before truncation so Vietnamese/Japanese/emoji bodies don't split mid-codepoint.
- `mail.AutoLinkSender` dropped the unanchored `website LIKE '%domain%'` fallback. Was matching `notacme.test.com` when searching for `acme.test`, and the leading wildcard also defeated the btree index on `website`. Now uses exact `lower(domain_name) = $1`.
- `MailPage` "Forward" button was wired to `openComposerNew` (blank composer). Now has a dedicated `openComposerForward` handler with proper `Fwd:` subject prefix and quoted-original body.
- `MailPage` Reply-All excludes the current user's own email from the Cc list (self-cc prevention).
- `MailPage` composer used a hardcoded `me@workspace.local` as from_address. Now uses the authenticated user's email from `useAuth()`.
- `MailPage` drafts/sent folders previously showed inbox content. Now return empty until server-side message-direction filtering lands.

### Removed
- `MessageExists` pre-check from the mail ingest pipeline. Was a TOCTOU-racy redundant round-trip; the unique constraint on `message_id` is the authority, caught via `errors.As` on `*pgconn.PgError` with code `23505`.

## [054] AI-First UX Redesign — 2026-04-08

### Added
- AI Chat as default landing page at `/ai` with full-width centered layout (720px max)
- Time-aware greeting component (Good morning/afternoon/evening + user name)
- 6 quick action metric cards on empty chat (pending tasks, approvals, overdue, create, summary, activity)
- Collapsed sidebar (56px icons-only, hover-expands to 240px with smooth CSS transitions)
- Floating chat bar at bottom of non-AI pages for persistent AI access
- Mobile bottom navigation bar (AI Chat, Tasks, Search, Menu) replacing hamburger menu
- Command palette (Cmd+K) AI fallback — "Ask AI: {query}" when no commands match
- 18 new i18n keys (EN + VI) for all AI-first UI strings
- 5 new components: AIHomePage, AIGreeting, QuickActionCards, FloatingChatBar, MobileBottomNav

### Changed
- Default authenticated redirect: `/dashboard` → `/ai` (App.tsx, GuestRoute, PlatformRoute)
- Onboarding completion redirect: `/dashboard` → `/ai`
- Workspace switch redirect: `/tasks` → `/ai`
- Platform admin "back" button: `/dashboard` → `/ai`
- AI topbar button and FAB hidden on /ai route (AI is the main content)
- AIChatPanel listens for `bpms-ai-send` custom events from floating bar

### Fixed
- Mobile bottom nav overlapping AI chat input area (56px padding-bottom)
- Sidebar user profile section at bottom (avatar, name, theme toggle, settings, logout) — accessible on mobile via Menu
- Floating chat bar no longer overlaps expanded sidebar on hover (CSS `:has()` + `padding-left` transition)
- Sidebar z-index raised above floating chat bar to prevent overlap
- Workflow editor mobile responsive: palette hidden behind toggle button, toolbar compact icons-only, canvas fills screen

## [2026-04-08] Workflow Onboarding — Starter Workflows

- feat: add starter workflows to module manifests (CRM 3, HRM 2, Helpdesk 2, Marketing 2)
- feat: auto-create starter workflows on module install (Phase 3b in registry)
- feat: add StarterWorkflowDef type to module manifest schema
- ui: improve WorkflowListPage empty state with guidance and CTA
- ui: add "Starter" badge on module-created workflows
- i18n: add workflow onboarding keys (en + vi)

## [053] Platform Super Admin Dashboard — 2026-04-07

### Added
- Platform admin dashboard at `/platform` with KPI cards (workspaces, users, records, storage)
- Workspace management: list, search, detail view, suspend/activate
- User management: list, search, detail with workspace memberships, disable/enable, promote/demote admin
- Platform settings: platform name, signup toggle, allowed email domains, default modules
- `is_platform_admin` and `is_disabled` columns on `core."user"` (migration 023)
- `core.platform_setting` key-value table for global config
- `isPlatformAdmin` JWT claim for access control
- Platform admin middleware (401/403 enforcement)
- `PlatformRoute` frontend guard, lazy-loaded platform pages
- 62 i18n keys (EN + VI) for all platform admin pages
- Platform-specific CSS classes using existing CSS variable system

### Changed
- Auth service: checks `is_disabled` on login, `subscription_status` on workspace access
- Signup flow: respects `signup_enabled`, `allowed_email_domains`, `default_modules` settings
- `GenerateTokenPair` now accepts `isPlatformAdmin` parameter
- Main sidebar shows "Platform Admin" link for platform admins

## [2026-04-06] zalo channels + full channel config

- add 3 zalo channel adapters (oa, zns, personal) with webhook signature verification
- expand channel-types discovery api from 6 to 30 supported types
- embed required/optional config fields per channel type in frontend fallback
- show grouped channel dropdown (popular, asia, social, collaboration, messaging, integration)
- mark required fields with asterisk, optional in collapsible section
- add zalo channels to workflow builder channel picker

## [2026-04-06] channels-gateway integration

- integrate channels-gateway (rust) as bpms sidecar for omnichannel messaging
- add webhook forward mode to gateway (forward_mode=webhook, forward_url config)
- add SendChannelAction workflow handler routing through gateway /internal/send
- add channel CRUD proxy in /metadata endpoint (6 operations)
- add POST /webhooks/channel-message inbound receiver + ChannelMessageReceived event
- add Settings > Channels page (list, add, delete, test health)
- add sendChannel action node + channelMessage trigger node in workflow builder
- add property editors for channel nodes (channel picker, recipient, message template)
- add 9 i18n keys (en + vi) for channel settings
- deploy to production (app.isobpms.com)

---

## 2026-04-06 — AI Chatbot Side Panel + TTS-1 Voice
- Converted AI chatbot from floating popup to docked right side panel (380px)
- Added topbar toggle button + FAB button with AI robot icon
- Fixed mobile input overlap (100dvh + safe-area-inset-bottom)
- Added server-side TTS-1 voice via aiproxies.win with browser SpeechSynthesis fallback
- Added backend proxy route for /ai/v1/audio/speech

---

## [2026-04-06] AI Chat Voice & Speech

### Added
- Voice input (speech-to-text) — mic button in AI chatbot using browser SpeechRecognition API
- Voice output (text-to-speech) — speaker icon on assistant messages using browser SpeechSynthesis API
- Auto-speak toggle — automatically reads new AI responses aloud
- 5 B2B-style SVG icon components (mic, mic-off, speaker, speaker-mute, auto-speak)
- CSS pulse animation for active recording indicator
- Speaking bar with wave animation replaces input when AI talks
- TTS reads table data as natural speech (Row N: header is value)
- Branded QR code on login page with center logo + save as PNG button

### Fixed
- Voice input/output now uses app locale (vi, ja, ko, etc.) instead of hardcoded English
- TTS stops at numbered lists — convert "1." to "Point 1,"
- Voice input duplicate text (separate final vs interim SpeechRecognition results)
- Clear voice transcript and stop mic when message sent
- Google login white page on mobile (FedCM + ITP support)

### Technical
- `useSpeechRecognition()` hook — continuous mode, interim results, graceful degradation
- `speakText()` helper — strips markdown before TTS, configurable language/rate
- Zero backend changes — entirely browser-native Web Speech APIs
- Verified in both light and dark themes via e2e testing

---

## [2026-04-05] AI Navigate + UX Improvements + Vietnam Seed Data

### Added
- AI chatbot navigate_ui tool — chatbot can navigate user to any page
- Relation picker component for record forms
- Type-aware form inputs (date, select, currency, rating stars)
- Toast notifications for save/create operations
- Empty state illustrations for record lists
- Seed data: 471 records, Vietnam 2026 (15 companies, 25 contacts, VND currency)

### Changed  
- Seed data theme from US generic to Vietnam market 2026 (VietTech Solutions)
- Record forms use smart field type detection

### Fixed
- Stale metadata context in AI chatbot
- Various UX issues for non-technical users

---

## 2026-04-05 — UX Improvements for Non-Technical Users

### Added
- **RelationPicker**: Searchable autocomplete for relation fields — shows "KMS Technology" instead of `a3f2c1`
- **Toast notifications**: Success/error feedback on save/create operations via `useToast()` hook
- **Type-aware RecordForm**: SELECT dropdown, DATE picker, BOOLEAN toggle, NUMBER input, EMAIL/LINK typed inputs
- **MULTI_SELECT**: Chip-based multi-select input with search and colored tags
- **RATING stars**: Clickable 1-5 star display and editor (replaces plain number input)
- **Rich empty states**: Icon + title + subtitle + CTA button when no records exist
- **Shared utilities**: `camelToSnake()`, `capitalize()` in `utils/strings.ts`

### Fixed
- Backend `in` filter for UUID arrays — `[]interface{}` → `[]string` conversion for pgx
- Relation name resolution race condition — simplified from batch to individual lookups with cache
- useEffect dependency bug in RelationDisplayName
- Fragile `:hover` querySelector blur in RelationPicker → ref-based `relatedTarget` check
- Removed dead `formatCell` function
- Hoisted `Intl.NumberFormat` to module level (was created per render)
- Memoized field metadata maps in RecordListPage

### Changed
- `metadata_handler.go`: resolveListObjects now enriches RELATION fields with `relationDefinition` and exposes `labelField` on objects
- `RecordForm.tsx`: Rewritten from all-text-inputs to field-type-aware rendering
- `EditableCell.tsx`: Relation display shows resolved names, RATING shows stars, MULTI_SELECT shows chips
- `SidePanel.tsx`: Shows relation names, toast on save success/failure
- `RecordListPage.tsx`: Relation target map, toast feedback, rich empty states
- i18n: 12 new EN/VI translation keys each
- CSS: 315 new lines for Toast, RelationPicker, MultiSelect, Rating, empty states, form toggle

---

## [2026-04-04] Sidebar UX + Navigation Editor + Module Permissions

### Added
- Avatar dropdown in header: theme toggle, language switch, workspace switcher, profile, logout
- Navigation editor (Settings > Navigation) with @dnd-kit drag-drop and show/hide toggles
- Workspace logo upload + display in sidebar brand
- Module permissions auto-register: 35 permissions across 11 modules in roles matrix
- Migration 022: metadata.permission_definition table
- Real-time sidebar refresh via bpms-nav-updated custom event

### Changed
- Sidebar restructured: Dashboard + Inbox top, modules middle, Workflows/Settings as orderable items
- Nav items use COALESCE upsert to repair empty labels/routes
- super_admin bypasses all permission checks

### Fixed
- Module objects deactivated during migration now reactivate on upsert (is_active = true)
- Task Lists nav item had empty label and route
- Sidebar-section CSS uppercase leaked to inbox items
- Hidden nav items disappeared from editor (now uses navigationItemsAll query)

---

## [2026-04-04] Notes Module + i18n + Installer Fix

### Added
- Notes as standalone universal module (11th builtin) — note (7 fields), noteComment, cross-module linking via linkedRecordId/linkedObjectName
- 87 new en+vi translation keys for workflow editors, onboarding, modules pages
- crm.quotes navigation item in CRM module

### Changed
- Module installer uses UPSERT for object/field metadata — handles module migration gracefully
- AddColumn after CreateTable for existing tables with new fields
- Relation metadata insert is non-fatal (warning on duplicate)
- All 8 industry templates now include notes module

### Removed
- Note object from CRM module (migrated to standalone notes module)
- crm.notes navigation item and translations from CRM

---

## [0.12.0] - 2026-04-04 — AI Chat Persistence

### Added
- Conversation persistence — hybrid in-memory cache + PostgreSQL storage
- Migration 019: `core.conversation` and `core.conversation_message` tables with indexes
- Every message (user, assistant, tool_call, tool_result) persisted after SSE streaming
- GET /ai/conversations — list 20 most recent conversations per user
- GET /ai/conversations/recent — auto-load most recent conversation within 24 hours
- GET /ai/conversations/{id} — load specific conversation with all messages
- Conversation history dropdown (☰ button) in chat panel header
- Auto-resume last conversation when chat panel opens
- Conversation titles auto-generated from first user message
- Cache-miss recovery: LoadFromDB() rebuilds in-memory session after server restart
- Tool execution audit trail stored per message (tool name, input, output, success, duration)

### Fixed
- Conversation history click not loading — JSONB content types (objects vs strings) caused silent JSON.parse failure
- Added parseDBMessages() helper with proper type handling for all message roles

---

## [rbac-field-perms-i18n] - 2026-04-04

### Added
- Configurable RBAC: 21 permissions x 4 roles, Settings > Roles & Permissions page
- Field-level permissions: per-field canView/canEdit per role with checkbox UI
- Tasks standalone module: 10th builtin with task, taskList, taskComment objects
- 60 new i18n keys in en.json + vi.json

### Fixed
- 94 hardcoded English strings wrapped with t()
- Write-side field permission enforcement (UpdateWithRole)
- Double metadata_version bump in installModuleFromManifest
- Silent permission query errors now logged

### Changed
- requireAdmin() replaced with DB-backed requirePermission()
- FindMany/FindOne delegate to WithRole variants
- Tasks extracted from CRM to standalone module
- All 8 industry templates include tasks module

---

## [010-dynamic-modules] - 2026-04-04

### Added
- Complete module uninstall flow — drops workspace tables, cleans relations, nav items, translations, settings, workflow node types
- Cross-module dependency check before uninstall — warns if other modules have FK relations targeting this module's objects, supports `force=true` override
- Navigation arrays for all 9 module manifests — 64 total nav items (4 core + 60 from modules)
- Vietnamese translations for all module object labels across 8 new manifests (HRM, Project, Finance, Inventory, Document, Helpdesk, Procurement, Marketing)
- `generateModulePreview` mutation — calls LLM to generate manifest, returns objects/fields/relations preview without installing
- `installModuleFromManifest` mutation — takes manifest JSON directly and installs
- Two-step module creation UI in SettingsModulesPage: describe -> preview -> install
- `SyncModuleExtras()` auto-sync on startup — checks installed modules for missing nav items and translations
- TypeScript interfaces for module preview types (`ModulePreview`, `PreviewObject`, etc.)

### Fixed
- Uninstall querying object names AFTER metadata deletion (tables were never dropped)
- Double `metadata_version` bump — Install() already bumps, callers no longer double-bump
- Ignored `rows.Err()` after iteration in uninstall cleanup queries
- `SeedBuiltins()` now upserts so manifest changes (nav, translations) sync to DB on restart

### Changed
- `Install()` phases 4b/4c deduplicated — now calls shared `RegisterNavItems()` and `RegisterTranslations()`
- Removed duplicate `camelToSnake` from `metadata_handler.go` — uses exported `module.CamelToSnake`
- Exported `GenerateManifest()` from `tool_create_module.go` for reuse by preview endpoint
- Replaced stringly-typed error detection with proper patterns in frontend

---

## [0.10.0] - 2026-04-04

### Added
- Dynamic navigation from metadata — sidebar renders from DB, not hardcoded arrays
- Dynamic i18n — translations stored in DB with AI auto-translate for new languages
- Language settings page — add/remove languages, set default
- Translation manager — browse/edit/verify translations with source badges
- AI auto-translate service — batch translates UI strings via LLM
- 6 new AI tools: ai_add_field, ai_undo_schema_change, ai_configure_setting, ai_get_system_status, ai_bulk_update, ai_aggregate_query
- Dynamic module definitions — modules stored in DB, not compiled into binary
- ai_create_module tool — AI generates complete business modules from natural language
- Enhanced Modules page with source badges (Builtin/AI), Create Module button, uninstall
- AI onboarding wizard — describe business or pick industry template
- 8 industry templates: Consulting, SaaS, E-commerce, Agency, Manufacturing, Healthcare, Education, NGO
- Auto-redirect to onboarding for new workspaces with no modules
- Schema change log with rollback capability for AI operations
- Setting definitions and values as metadata (workspace-scoped)

### Changed
- Module installer now processes navigation, translations, and settings from manifests
- Module relation errors are non-fatal (graceful skip instead of abort)
- System prompt updated with 17 AI tools listed by domain
- CRM manifest extended with navigation items and en/vi translations
- useLocale hook fetches from metadata API with localStorage cache
- 9 builtin modules auto-seeded to DB on startup

### Fixed
- Navigation label keys showing raw "core.nav.*" format
- SettingsLayout double-wrapping on Language/Translation pages
- Custom module group showing "module__custom" instead of "Custom"

---

## [0.9.0] - 2026-04-04 — Real Business Data Models

### Added
- CRM: Quote object (13 fields) with line items, cross-module links to Opportunity/Invoice
- CRM: 6 new Person fields (source, phone, linkedIn, leadScore, lastContacted), 5 Company fields (industry, revenue, website), 4 Opportunity fields (quoteId, expectedRevenue, lostReason)
- HRM: PerformanceReview object (9 fields), 8 new Employee fields (managerId, employmentType, emergencyContact, skills, termination)
- Project: Issue object (8 fields), 3 new WorkPackage fields (estimatedHours, actualHours, completionPercent)
- Finance: JournalEntry object (10 fields) for double-entry accounting, 8 new Invoice fields (lineItems, subtotal, balanceDue, paymentTerms, quoteId)
- Inventory: 7 new Product fields (costPrice, reorderPoint, safetyStock, barcode, weight), 5 PO fields (lineItems, subtotal, purchaseRequestId)
- Document: 5 new Document fields (retention, confidentiality, review dates), 3 DocumentApproval fields (signedAt, signatureMethod)
- Helpdesk: TicketComment object (5 fields), 5 new Ticket fields (channel, category, resolvedAt, satisfaction)
- Procurement: 6 new Vendor fields (taxId, category, quality metrics), 4 PR fields (lineItems, totalAmount, urgency), 4 Contract fields (totalValue, renewalDate)
- Marketing: LeadActivity object (5 fields), 5 Campaign fields (channel, spend, ROI), 5 Lead fields (budget, industry, convertedOpportunityId)

### Stats
- 6 new objects added across modules (Quote, PerformanceReview, Issue, JournalEntry, TicketComment, LeadActivity)
- ~95 new fields added across 9 modules
- Cross-module relations: Opportunity→Quote→Invoice, PurchaseRequest→PurchaseOrder, Lead→Opportunity

---

## [0.8.0] - 2026-04-04 — Complete Workflow Engine (26/26 Nodes)

### Added
- Signal action — emits events via pg_notify for inter-process communication
- Compensation action — rollback operations (delete/restore/revert fields) using target node output
- ChildWorkflow action — triggers sub-workflow execution by name or ID
- Parallel gateway handling in executor — passthrough with branch tracking
- Timer/wait node handling — pauses execution, SLA monitor auto-resumes on timeout
- Real notify/sendNotification/sendEmail actions — create in-app notifications (no SMTP)
- HttpCall action — real HTTP requests with headers and body
- Transform action — field mapping via template resolution
- Validate action — rule evaluation that fails workflow on invalid data
- PassthroughAction for activity and loop nodes

### Changed
- Cleaned up duplicate action registrations in actions.go
- sendEmail now creates in-app notification instead of being a stub

### Stats
- 26/26 DuraDX + BPMS node types fully functional
- Zero stubs remaining

---

## [0.7.0] - 2026-04-03 — AI Chatbot & Module Workflows

### Added
- AI chatbot assistant with 7 tools (query data, create objects, build workflows, automations, translations, process analysis)
- Workflows grouped by module — section headers, module badges, per-module sidebar links
- Module filter dropdown on workflows page
- `module_name` column on workflow_definition table (migration 015)
- 17 workflow templates across all 9 modules (2 per module, seed data)
- AI chat panel, button, message components
- Backend AI service with in-memory session store

### Fixed
- Workflow editor empty canvas — added ReactFlow format support alongside DuraDX format
- Seed data double-encoding of workflow definitions
- AI chat empty response — handle double `data:` prefix and `reasoning_text` from Gemini proxy
- Workspace schema name — use middleware.WorkspaceSchema() (first 16 hex chars), not full UUID
- Table name mismatch — metadata service now creates tables in snake_case matching ConfigBuilder
- Go 1.26 FIPS crash on ARM64 — cross-compile with Go 1.24.4 instead
- Tool iteration limit bumped 5 → 10 for multi-object queries
- Enriched AI system prompt with full data model (modules, relations, field types)

---

## [0.6.0] - 2026-04-03 — BPMS Production Ready

### Added
- Conditional workflow branching — if/else decision nodes with field comparisons (eq, neq, gt, lt, gte, lte, contains, is_null)
- Workflow execution monitoring — Executions tab in editor, node timeline, retry/cancel buttons
- In-app notification system — bell icon with unread badge, dropdown, SSE real-time delivery
- Workspace dashboard — metric cards for active workflows, pending tasks, approvals, overdue items
- Role-based access control — admin/manager/member/viewer permission matrix enforced on all mutations
- Audit trail — field-level change logging with before/after values, filterable audit log page
- 3 new database tables (migrations 011-013): notification, audit_entry (+ notification duplicate)
- 33 new i18n keys in EN and VI
- 13 new source files, 23 modified

### Fixed
- Production deployment crash: pgcrypto extension missing, table ownership for manually-created tables
- Default landing page changed from /tasks to /dashboard

---

## 2026-04-03 — Workspace Settings Overhaul

### Backend
- 6 new GraphQL mutations: updateWorkspace, updateProfile, changePassword, linkGoogleAccount, createWorkspace, leaveWorkspace
- Migration 014: workspace timezone/default_currency/date_format columns, user google_sub with partial unique index
- Timezone validation via time.LoadLocation, currency via regex, date format allowlist
- CreateWorkspaceForUser reuses signup logic (schema + CRM module + member entity)
- LeaveWorkspace checks admin count, soft-deletes membership, reassigns default workspace

### Frontend
- Settings restructured into 3 sections: Account, Workspace, Developer
- SettingsWorkspacePage: edit name, logo URL, timezone, currency, date format (admin-only, read-only for others)
- SettingsAccountPage: profile editing, password change (handles Google-only users), Google account linking via GSI
- SettingsWorkspacesPage: list/switch/create/leave workspaces with modals and confirmations
- SettingsAppearancePage: theme cards (light/dark/system) + language cards (EN/VI)
- useTheme enhanced with system theme detection via matchMedia
- 43 new i18n keys in both EN and VI
- Sidebar footer theme/locale controls removed (moved to Appearance page)

---

## [0.4.0] - 2026-04-03 — BPM Execution Gap

### Added
- Workflow execution engine — active workflows auto-execute when trigger events fire (record created/updated/deleted)
- Task inbox (`/inbox`) — unified view of all work assigned to current user across modules
- Approval flow UI — approve/reject/request-info banner on record detail + inline actions in inbox
- Kanban drag-drop — drag cards between stage columns with undo toast (@dnd-kit)
- Process state badges — workflow status indicators on record list and detail views
- SLA monitor — background goroutine escalates timed-out human tasks
- SSE real-time hooks — sidebar badge counts update on task/approval events
- Quick Access sidebar section — Inbox, Pending Approvals, Overdue with live counts
- 4 new database tables (migration 008): workflow_execution, workflow_node_state, workflow_human_task, task_assignment
- 30 new i18n keys in EN and VI for inbox/approval/process features
- 2 sample workflow definitions in seed_data.py

### Fixed
- Kanban card click-to-navigate conflicting with drag-drop (PointerSensor distance constraint)

---

## 2026-04-03 — Brand Complete (PR #13)

### Added
- signup page branded logo (matching login page)
- PWA manifest.json with brand name and navy theme color
- meta tags: theme-color (`#132f5e`) and description

### Changed
- dark theme primary color from purple (`#7c3aed`) to brand indigo (`#4f46e5`)
- i18n strings: "BPMS" → "ISO BPMS" in welcome/signup text (EN + VI)

### Removed
- dead Vite scaffold files (`App.css`, `react.svg`, `vite.svg`)

---

## 2026-04-03 — Brand Assets & Frontend Branding

### Added
- brand assets: logo variants (full, dark, white, square, favicon), color palette, CSS, and config following NetADX AI parent brand guidelines
- migrated branding to frontend: custom favicon, sidebar logo mark, login page branding
- updated CLAUDE.md with brand assets section and fixed deploy commands (SSH credentials reference)

---

## 2026-04-03 — Google OAuth Login

### Backend
- Google ID token verification via `oauth2.googleapis.com/tokeninfo`
- Find-or-create user flow: links Google account to existing user by email, or creates new user
- New `googleLogin` GraphQL mutation
- Updated `clientConfig` query to report `google: true`

### Frontend
- Google Identity Services (GSI) "Sign in with Google" button on login page
- `googleLogin` method added to `useAuth` hook
- `/auth` redirect route for OAuth callback handling
- Auth divider CSS ("or" separator between email and Google login)
- i18n keys for Google login added to both EN and VI dictionaries

### Configuration
- Google Client ID: `619333056752-165aessufru120950on7iaqdmkckt83o.apps.googleusercontent.com`
- Redirect URL: `https://app.isobpms.com/auth`

---

## 2026-04-03

### Mobile-First UI
- Added hamburger menu + slide-in mobile sidebar overlay (< 640px)
- Side panel becomes full-screen overlay on mobile
- Settings layout stacks horizontally on mobile/tablet
- Touch-friendly targets (44px minimum) on all interactive elements
- CSS animations for modals, command palette, side panel (no Framer Motion)
- Bottom sheet pattern for modals and filter dropdowns on mobile
- Safe area inset support for notched phones
- Responsive breakpoints: 900px, 768px, 640px, 380px

### Production Deployment
- Deployed to server 135.181.46.209 (Hetzner ARM64, Debian 12)
- Frontend: https://app.isobpms.com (nginx static SPA)
- API: https://app-api.isobpms.com (nginx proxy → Go :9090)
- SSL via Cloudflare Flexible
- PostgreSQL 15 installed, all 6 migrations applied
- All 9 modules installed (CRM, HRM, Project, Finance, Inventory, Document, Helpdesk, Procurement, Marketing)
- 300 demo records seeded across all modules
- Fixed CORS duplicate header issue (nginx + backend both adding headers)
- Fixed go-chi/cors `AllowedOrigins: ["*"]` → `AllowOriginFunc` for proper credential support

---

## v0.3.0 — 2026-03-31

### AI Chatbot in Workflow Builder

- **AI Assistant panel** — toggle via "AI" button in editor toolbar, tab-switches with Property panel
- **Gemini 2.5 Flash** — configured via backend proxy (`/ai/v1/*` → `aiproxies.win`) to avoid CORS
- **7 AI tools** — add_node, connect_nodes, edit_node, delete_node, edit_workflow, validate_workflow, get_workflow_state
- **Real-time canvas updates** — AI tool calls modify the workflow graph live on the canvas
- **Backend AI proxy** — Go endpoint streams SSE responses, strips upstream CORS headers
- **Env configurable** — `VITE_AI_API_KEY`, `VITE_AI_BASE_URL`, `VITE_AI_MODEL`

---

## v0.2.1 — 2026-03-31

### E2E Fixes — Workflow Builder

- **Fix: save crash** — `serializeToJson()` now receives builder state via `useBuilderStore.getState()`
- **Fix: empty object picker** — switched from Apollo `metaClient` to raw `fetch` for `/metadata` endpoint (Apollo cache breaks on responses without `__typename`)
- **Fix: expired JWT auto-logout** — added `onError` Apollo link + client-side expiry check in `authLink`, shared `handleExpiredToken()` across all API helpers
- **New: `workflow/api.ts`** — clean raw fetch helper for workflow CRUD, replaces Apollo for `/metadata` calls
- **Cleanup** — removed Apollo dependency from WorkflowListPage and WorkflowEditorPage, all workflow operations use `workflow/api.ts`

---

## v0.2.0 — 2026-03-31

### Workflow Builder UX Overhaul — Plugin Auto-Registration Architecture

**Workflow Node Type Registry**
- New `metadata.workflow_node_type` table — centralized registry for triggers, actions, and human nodes
- 17 built-in BPMS node types seeded on migration: 7 triggers, 8 actions, 2 human-in-the-loop
- Module manifest extended with `triggers` and `actions` arrays for plugin auto-registration
- CRM module ships with 4 module-specific nodes: Deal Stage Changed, New Lead, Create Follow-Up Task, Update Deal Stage

**Backend Workflow CRUD**
- New `metadata.workflow_definition` table — replaces localStorage persistence
- New `workflow/service.go` — full CRUD + status lifecycle (draft/active/paused/archived)
- New `workflow_handler.go` — GraphQL operations: `workflowNodeTypes`, `workflows`, `workflow`, `createWorkflow`, `updateWorkflow`, `deleteWorkflow`
- Wired into `/metadata` endpoint via handler delegation pattern

**Frontend BPMS Nodes**
- `bpms-nodes.ts` — registers 3 BPMS categories (Triggers, Actions, Human Tasks) + 17 built-in node types with DuraDX builder
- `bpms-editors.tsx` — 12 metadata-aware property editors with object/field pickers, template variable hints
- `useWorkspaceObjects.ts` — hook fetches objects + fields from metadata API for editor dropdowns
- Dynamic loading: `loadAndRegisterNodeTypes()` fetches module-contributed node types from API at editor load

**Improved Workflow Pages**
- WorkflowEditorPage: backend persistence, status badge + activate/pause toggle, BPMS node palette
- WorkflowListPage: status column with colored badges, trigger type column, activate/pause/duplicate actions
- Backward-compatible: falls back to localStorage if API unavailable

---

## v0.1.1 — 2026-03-31

### Theme Polish + Seed Data

**Dark/light theme overhaul**
- Added 18 semantic CSS variables (accent, success, warning, error, info, purple, neutral, overlay, highlight, kanban)
- Replaced ~50+ hardcoded hex colors across CSS and TSX files with theme variables
- Both light and dark modes now fully readable across all pages
- Badge/tag colors adapt per theme (pastel light → saturated dark backgrounds)
- Removed redundant dark-mode CSS overrides (now handled by variables)

**Seed data**
- Added `backend/seed_data.py` — seeds 71 realistic CRM records via GraphQL API
- 12 companies, 20 people, 16 opportunities, 15 tasks, 8 notes
- Opportunities span all 6 pipeline stages ($38K–$1.2M)
- People have avatars, emails, LinkedIn, job titles, linked to companies

**Bug fixes**
- Fixed RecordListPage state persistence: viewMode/filters/sort now reset when navigating between object types (kanban state no longer leaks to non-kanban objects)
- Fixed Notes page not rendering table when navigated from Tasks kanban view

**Docs**
- Updated CLAUDE.md with CSS variable reference, theming rules, seed data, gotchas
- Updated README.md with frontend section, seed data, correct port numbers
- Updated architecture.md with frontend and theming details

---

## v0.1.0 — 2026-03-30

### Initial Release — Metadata-Driven BPMS Platform

**Backend (Go)**
- Entity engine: metadata-driven CRUD for any object type
- Process engine: state machine with Start/Transition/Cancel/GetHistory
- Automation engine: event-driven rules with conditions and actions
- Event bus: sync hooks + async subscribers + pg_notify for SSE
- View engine: saved views with filters, sorts, field ordering
- Module system: JSON manifest → metadata + real DB tables (CRM module ships with 5 objects)
- Dynamic GraphQL schema generation per workspace
- Multi-tenant PostgreSQL (schema-per-workspace)
- JWT auth with two-step token exchange
- 5 SQL migrations (core, metadata, process, automation, module)

**Frontend (React)**
- CRM dashboard with metadata-driven object cards
- Record list with inline editable cells (16 field types)
- Side panel detail view (Twenty-style)
- Kanban pipeline board with drag-drop
- Data model settings: objects, fields, relations editor
- Visual field type picker grid
- Relation editor with preview diagram
- Workflow editor using DuraDX builder (React Flow + 13 node types)
- Global search (Cmd+K) across all entities
- Table filters, sort, column drag-reorder, footer aggregations
- Settings layout with sidebar navigation
- Dark/light theme toggle (CSS custom properties)
- EN/VI language switch (i18n with JSON dictionaries)
- Breadcrumb navigation

**Infrastructure**
- Go backend: 35 files, 352KB
- React frontend: 30 files, Vite build
- PostgreSQL 14+ with pgx driver
- Zero external CSS frameworks (single index.css)
- DuraDX workflow builder integration
