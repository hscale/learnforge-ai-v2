package main

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	aipkg "bpms/internal/ai"
	"bpms/internal/audit"
	"bpms/internal/auth"
	"bpms/internal/channel"
	"bpms/internal/config"
	"bpms/internal/dashscope"
	"bpms/internal/core/repository"
	"bpms/internal/core/service"
	"bpms/internal/engine/automation"
	"bpms/internal/engine/entity"
	"bpms/internal/engine/event"
	"bpms/internal/engine/process"
	wfengine "bpms/internal/engine/workflow"
	mailpkg "bpms/internal/mail"
	viewpkg "bpms/internal/engine/view"
	gql "bpms/internal/graphql"
	i18npkg "bpms/internal/i18n"
	"bpms/internal/learnforge"
	"bpms/internal/metadata"
	"bpms/internal/migration"
	"bpms/internal/module"
	navpkg "bpms/internal/navigation"
	"bpms/internal/notification"
	permpkg "bpms/internal/permission"
	platformpkg "bpms/internal/platform"
	"bpms/internal/realtime"
	settingpkg "bpms/internal/setting"
	"bpms/internal/vertex"
	"bpms/internal/workflow"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/google/uuid"
)

func main() {
	ctx := context.Background()

	// Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Database pool
	pool, err := config.NewDatabasePool(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	// Run core migrations
	migrator := migration.NewMigrator(pool)
	if err := migrator.RunCoreMigrations(ctx); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Token service
	tokenSvc := auth.NewTokenService(
		cfg.JWT.Secret,
		cfg.JWT.AccessTokenExpiry,
		cfg.JWT.RefreshTokenExpiry,
		cfg.JWT.LoginTokenExpiry,
	)

	// Core engines
	eventBus := event.NewBus()
	eventBus.SetPool(pool)
	repo := repository.NewGenericRepo(pool)
	entityEngine := entity.NewEngine(pool, repo, eventBus)

	// Module registry and definition store
	registry := module.NewRegistry(pool, entityEngine.TableManager())
	defStore := module.NewDefinitionStore(pool)
	defStore.SeedBuiltins(ctx)                  // Ensure builtin modules are in DB with latest manifests
	defStore.SyncModuleExtras(ctx, registry)     // Register nav items + translations for installed modules

	// Process engine
	processEngine := process.NewEngine(pool, eventBus)

	// Automation engine (subscribes to entity events)
	automationEngine := automation.NewEngine(pool)
	automationEngine.RegisterWithBus(eventBus)

	// Mail ingest: subscribes to ChannelMessageReceived and persists email
	// messages into the workspace email_thread / email_message / email_attachment tables.
	mailIngester := mailpkg.NewIngester(pool, eventBus)
	mailIngester.Register()
	mailSender := mailpkg.NewSender(pool, eventBus, nil) // channelSvc wired below once it exists

	// View engine
	viewEngine := viewpkg.NewEngine(pool)

	// Services
	authSvc := service.NewAuthService(pool, tokenSvc, migrator, registry)
	metaSvc := metadata.NewService(pool, entityEngine.TableManager())

	// Navigation, i18n, and setting services
	navSvc := navpkg.NewService(pool)
	i18nSvc := i18npkg.NewService(pool)
	settingSvc := settingpkg.NewService(pool)
	permSvc := permpkg.NewService(pool)
	autoTranslateSvc := i18npkg.NewAutoTranslateService(cfg.AI, i18nSvc)

	// Workflow service
	workflowSvc := workflow.NewService(pool)

	// Channel service (proxy to channels-gateway)
	channelSvc := channel.NewService(cfg.Channels.GatewayURL, cfg.Channels.AdminToken)
	mailSender.SetChannelService(channelSvc)

	// Notification service
	notifSvc := notification.NewService(pool)

	// Workflow execution engine
	actionRegistry := wfengine.NewActionRegistry(pool, cfg.Channels.GatewayURL)
	wfExecutor := wfengine.NewExecutor(pool, eventBus, actionRegistry, workflowSvc)
	wfExecutor.SetNotificationService(notifSvc)
	wfExecutor.RegisterWithBus(eventBus)

	// Audit service (subscribes to entity events for automatic auditing)
	auditSvc := audit.NewService(pool)
	auditSvc.RegisterWithBus(eventBus)

	// SLA monitor (background goroutine)
	slaMonitor := wfengine.NewSLAMonitor(pool, eventBus)
	slaMonitor.SetExecutor(wfExecutor)
	go slaMonitor.Start(ctx)

	// AI Chatbot service
	var aiHandler *aipkg.Handler
	var moduleCreator *aipkg.CreateModuleExecutor
	if cfg.AI.APIKey != "" {
		sessionStore := aipkg.NewSessionStore(30 * time.Minute)
		convStore := aipkg.NewConversationStore(pool)
		sessionStore.SetConversationStore(convStore)
		toolRegistry := aipkg.NewToolRegistry()
		toolRegistry.Register("query_data", aipkg.NewQueryDataExecutor(entityEngine, pool), aipkg.QueryDataDefinition())
		toolRegistry.Register("create_objects", aipkg.NewCreateObjectsExecutor(metaSvc), aipkg.CreateObjectsDefinition())
		toolRegistry.Register("create_workflow", aipkg.NewCreateWorkflowExecutor(workflowSvc), aipkg.CreateWorkflowDefinition())
		toolRegistry.Register("create_automation", aipkg.NewCreateAutomationExecutor(entityEngine), aipkg.CreateAutomationDefinition())
		toolRegistry.Register("manage_translations", aipkg.NewManageTranslationsExecutor(metaSvc), aipkg.ManageTranslationsDefinition())
		toolRegistry.Register("analyze_processes", aipkg.NewAnalyzeProcessesExecutor(pool), aipkg.AnalyzeProcessesDefinition())
		toolRegistry.Register("create_record", aipkg.NewCreateRecordExecutor(entityEngine), aipkg.CreateRecordDefinition())
		toolRegistry.Register("update_record", aipkg.NewUpdateRecordExecutor(entityEngine), aipkg.UpdateRecordDefinition())
		toolRegistry.Register("delete_record", aipkg.NewDeleteRecordExecutor(entityEngine), aipkg.DeleteRecordDefinition())
		toolRegistry.Register("get_current_time", aipkg.NewGetCurrentTimeExecutor(), aipkg.GetCurrentTimeDefinition())

		// AI-core tools: schema, settings, data, system
		schemaChangeLog := aipkg.NewSchemaChangeLog(pool)
		toolRegistry.Register("ai_add_field", aipkg.NewAddFieldExecutor(metaSvc, schemaChangeLog), aipkg.AddFieldDefinition())
		toolRegistry.Register("ai_undo_schema_change", aipkg.NewUndoSchemaChangeExecutor(schemaChangeLog), aipkg.UndoSchemaChangeDefinition())
		toolRegistry.Register("ai_configure_setting", aipkg.NewConfigureSettingExecutor(settingSvc), aipkg.ConfigureSettingDefinition())
		toolRegistry.Register("ai_get_system_status", aipkg.NewGetSystemStatusExecutor(pool), aipkg.GetSystemStatusDefinition())
		toolRegistry.Register("ai_bulk_update", aipkg.NewBulkUpdateExecutor(pool), aipkg.BulkUpdateDefinition())
		toolRegistry.Register("ai_aggregate_query", aipkg.NewAggregateQueryExecutor(pool), aipkg.AggregateQueryDefinition())
		toolRegistry.Register("navigate_ui", aipkg.NewNavigateUIExecutor(), aipkg.NavigateUIDefinition())
		toolRegistry.Register("send_channel_message", aipkg.NewSendChannelMessageExecutor(channelSvc), aipkg.SendChannelMessageDefinition())
		toolRegistry.Register("list_channels", aipkg.NewListChannelsExecutor(channelSvc), aipkg.ListChannelsDefinition())
		toolRegistry.Register("zalo_contacts", aipkg.NewZaloContactsExecutor(channelSvc), aipkg.ZaloContactsDefinition())
		toolRegistry.Register("zalo_oa_followers", aipkg.NewZaloOAFollowersExecutor(channelSvc), aipkg.ZaloOAFollowersDefinition())
		moduleCreator = aipkg.NewCreateModuleExecutor(cfg.AI, defStore, registry)
		toolRegistry.Register("ai_create_module", moduleCreator, aipkg.CreateModuleDefinition())

		aiSvc := aipkg.NewAIService(cfg.AI, sessionStore, toolRegistry)
		aiSvc.SetMetadataLoader(func(ctx context.Context, wsID uuid.UUID) (aipkg.MetadataSnapshot, error) {
			return aipkg.LoadMetadataSnapshot(ctx, metaSvc, wsID)
		})
		aiHandler = aipkg.NewHandler(aiSvc)
		log.Printf("AI chatbot enabled (model: %s, api: %s)", cfg.AI.Model, cfg.AI.BaseURL)
	} else {
		log.Println("AI chatbot disabled (AI_API_KEY not set)")
	}

	// Memorix semantic memory engine (optional)
	var memorixClient *learnforge.MemorixClient
	if cfg.Memorix.URL != "" {
		memorixClient = learnforge.NewMemorixClient(cfg.Memorix.URL)
		log.Printf("Memorix integration enabled (%s)", cfg.Memorix.URL)
	} else {
		log.Println("Memorix integration disabled (MEMORIX_URL not set)")
	}

	// LearnForge AI course generation module (wired into ISOBPMS entity engine + event bus)
	// Handler is always created (for dashboard/status endpoints). Pipeline requires DashScope.
	lfStore := learnforge.NewStore(entityEngine, eventBus, pool)
	aiCfg := learnforge.AIConfig{
		BaseURL: cfg.AI.BaseURL,
		Model:   cfg.AI.Model,
		Enabled: cfg.AI.APIKey != "",
	}
	// Vertex AI client (Imagen for images, Cloud TTS for audio, Veo for video).
	// Optional: if the SA file is missing or unreadable, image/audio steps fall
	// back to no-op and the pipeline still produces a course skeleton.
	var vertexClient *vertex.Client
	if cfg.Vertex.CredentialsFile != "" {
		vc, err := vertex.NewClient(cfg.Vertex.CredentialsFile, cfg.Vertex.Location)
		if err != nil {
			log.Printf("Vertex AI disabled: %v", err)
		} else {
			vertexClient = vc
			log.Printf("Vertex AI enabled (project=%s location=%s)", vc.ProjectID, vc.Location)
		}
	}

	var lfPipeline *learnforge.Pipeline
	if cfg.DashScope.APIKey != "" {
		dsClient := dashscope.NewClient(cfg.DashScope.APIKey, cfg.DashScope.Endpoint)
		lfPipeline = learnforge.NewPipeline(dsClient, vertexClient, lfStore, memorixClient)
		log.Printf("LearnForge AI pipeline enabled (DashScope endpoint: %s)", cfg.DashScope.Endpoint)
	} else {
		log.Println("LearnForge AI pipeline disabled (DASHSCOPE_API_KEY not set) — dashboard/status endpoints still active")
	}
	learnforgeHandler := learnforge.NewHandler(lfStore, lfPipeline, memorixClient, aiCfg, cfg.Storage.Path)

	// GraphQL handlers
	graphqlHandler := gql.NewHandler(pool, entityEngine, authSvc, tokenSvc)
	graphqlHandler.SetProcessResolver(gql.NewProcessResolver(processEngine))
	execResolver := gql.NewExecutionResolver(pool, wfExecutor, notifSvc)
	execResolver.SetAuditService(auditSvc)
	graphqlHandler.SetExecutionResolver(execResolver)
	metadataHandler := gql.NewMetadataHandler(metaSvc, viewEngine)
	metadataHandler.SetRegistry(registry)
	metadataHandler.SetDefinitionStore(defStore)
	metadataHandler.SetNavService(navSvc)
	metadataHandler.SetI18nService(i18nSvc)
	metadataHandler.SetSettingService(settingSvc)
	metadataHandler.SetAutoTranslateService(autoTranslateSvc)
	metadataHandler.SetPermissionService(permSvc)
	if moduleCreator != nil {
		metadataHandler.SetModuleCreator(moduleCreator)
	}
	workflowHandler := gql.NewWorkflowHandler(workflowSvc)
	metadataHandler.SetWorkflowHandler(workflowHandler)
	if channelSvc != nil {
		metadataHandler.SetChannelService(channelSvc)
	}
	sseHandler := realtime.NewHandler(pool)

	_ = automationEngine // self-registers via event bus

	// Router
	r := chi.NewRouter()

	// Global middleware
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.RealIP)
	r.Use(cors.Handler(cors.Options{
		AllowOriginFunc: func(r *http.Request, origin string) bool { return true },
		AllowedMethods:  []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:  []string{"*"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// AI proxy — forwards /ai/* to external AI API to avoid CORS
	aiProxy := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		aiBaseURL := cfg.AI.BaseURL
		if aiBaseURL == "" {
			aiBaseURL = "https://aiproxies.win/v1"
		}
		// Strip /ai/v1 prefix to get the path after /v1
		targetURL := strings.TrimSuffix(aiBaseURL, "/") + r.URL.Path[6:] // strip "/ai/v1" → keep "/chat/completions" etc.
		if r.URL.RawQuery != "" {
			targetURL += "?" + r.URL.RawQuery
		}

		proxyReq, err := http.NewRequestWithContext(r.Context(), r.Method, targetURL, r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		// Forward headers (skip hop-by-hop headers that break HTTP/2)
		for k, vv := range r.Header {
			kl := strings.ToLower(k)
			if kl == "connection" || kl == "upgrade" || kl == "host" {
				continue
			}
			for _, v := range vv {
				proxyReq.Header.Add(k, v)
			}
		}
		// Inject AI API key
		proxyReq.Header.Set("Authorization", "Bearer "+cfg.AI.APIKey)

		// Support streaming — flush chunks as they arrive
		resp, err := http.DefaultClient.Do(proxyReq)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		for k, vv := range resp.Header {
			// Skip upstream CORS headers — our Chi CORS middleware handles these
			if len(k) > 14 && k[:14] == "Access-Control" {
				continue
			}
			for _, v := range vv {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(resp.StatusCode)

		// Stream response body (supports SSE)
		flusher, canFlush := w.(http.Flusher)
		buf := make([]byte, 4096)
		for {
			n, err := resp.Body.Read(buf)
			if n > 0 {
				w.Write(buf[:n])
				if canFlush {
					flusher.Flush()
				}
			}
			if err != nil {
				break
			}
		}
	})
	r.Post("/ai/v1/chat/completions", aiProxy)
	r.Options("/ai/v1/chat/completions", aiProxy)
	r.Post("/ai/v1/audio/speech", aiProxy)
	r.Options("/ai/v1/audio/speech", aiProxy)
	r.Get("/ai/v1/audio/voices", aiProxy)

	// Serve LearnForge generated assets (lesson illustrations, audio narration).
	// Pipeline writes to ./uploads/{audio,images}/<job_id>/...
	r.Handle("/uploads/*", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))

	// Channel webhook receiver (from channels-gateway, internal only)
	if cfg.Channels.GatewayURL != "" {
		channelWebhook := gql.NewChannelWebhookHandler(eventBus)
		r.Post("/webhooks/channel-message", channelWebhook.ServeHTTP)
	}

	// Health check
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			http.Error(w, "database unhealthy", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok","service":"learnforge-ai"}`))
	})

	// API info
	r.Get("/api", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"service":"learnforge-ai","version":"2.0.0","platform":"isobpms"}`))
	})

	// GraphQL Playground (GET /graphql serves a UI)
	r.Get("/graphql", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(playgroundHTML))
	})

	// Public GraphQL endpoint (auth mutations don't require JWT)
	r.Post("/graphql", graphqlHandler.ServeHTTP)

	// Protected endpoints (require valid access token)
	r.Group(func(r chi.Router) {
		r.Use(tokenSvc.Middleware)
		r.Post("/metadata", metadataHandler.ServeHTTP)

		// AI chat endpoint
		if aiHandler != nil {
			r.Post("/ai/chat", aiHandler.ServeHTTP)
			r.Get("/ai/conversations", aiHandler.ServeListConversations)
			r.Get("/ai/conversations/recent", aiHandler.ServeMostRecent)
			r.Get("/ai/conversations/*", aiHandler.ServeGetConversation)
			r.Delete("/ai/conversations/*", aiHandler.ServeDeleteConversation)
			r.Patch("/ai/conversations/*", aiHandler.ServeRenameConversation)
		}

		// SSE realtime events endpoint
		r.Get("/events", sseHandler.ServeHTTP)

		// Mail module outbound send
		r.Post("/mail/send", mailSender.ServeHTTP)

		// LearnForge AI course generation endpoints
		if learnforgeHandler != nil {
			learnforgeHandler.RegisterRoutes(r)
		}

		// Dynamic GraphQL schema endpoint
		r.Get("/graphql/schema", func(w http.ResponseWriter, r *http.Request) {
			wsIDStr := auth.WorkspaceIDFromCtx(r.Context())
			if wsIDStr == "" {
				http.Error(w, "workspace context required", http.StatusUnauthorized)
				return
			}
			wsID, _ := uuid.Parse(wsIDStr)

			var version int
			pool.QueryRow(r.Context(), "SELECT metadata_version FROM core.workspace WHERE id = $1", wsID).Scan(&version)

			sdl, err := graphqlHandler.SchemaGenerator().GenerateSDL(r.Context(), wsID, version)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/plain")
			w.Write([]byte(sdl))
		})
	})

	// Platform admin endpoints (require auth + platform admin role)
	platformSvc := platformpkg.NewService(pool)
	platformHandler := platformpkg.NewHandler(platformSvc)
	r.Route("/platform/api", func(r chi.Router) {
		r.Use(tokenSvc.Middleware)
		r.Use(platformpkg.RequirePlatformAdmin)
		platformHandler.RegisterRoutes(r)
	})

	if cfg.Channels.GatewayURL != "" {
		log.Printf("Channels gateway enabled (%s)", cfg.Channels.GatewayURL)
	}
	log.Printf("LearnForge AI v2 (isobpms) listening on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}

const playgroundHTML = `<!DOCTYPE html>
<html>
<head>
  <title>bpms GraphQL Playground</title>
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/graphql-playground-react/build/static/css/index.css" />
  <script src="https://cdn.jsdelivr.net/npm/graphql-playground-react/build/static/js/middleware.js"></script>
</head>
<body>
  <div id="root"></div>
  <script>
    window.addEventListener('load', function() {
      GraphQLPlayground.init(document.getElementById('root'), {
        endpoint: '/graphql',
        settings: { 'request.credentials': 'include' }
      });
    });
  </script>
</body>
</html>`
