package learnforge

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"bpms/internal/auth"
	"bpms/internal/graphql/middleware"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// AIConfig holds AI chatbot configuration for integration status reporting.
type AIConfig struct {
	BaseURL string
	Model   string
	Enabled bool
}

// Handler handles LearnForge course generation HTTP endpoints.
type Handler struct {
	pipeline    *Pipeline
	store       *Store
	memorix     *MemorixClient
	aiConfig    AIConfig
	storagePath string
}

// NewHandler creates a new LearnForge handler.
func NewHandler(store *Store, pipeline *Pipeline, memorix *MemorixClient, aiConfig AIConfig, storagePath string) *Handler {
	return &Handler{
		pipeline:    pipeline,
		store:       store,
		memorix:     memorix,
		aiConfig:    aiConfig,
		storagePath: storagePath,
	}
}

// EnsureWorkflowSetup registers LearnForge node types and starter workflow for a workspace.
// Called lazily on first Generate or IntegrationStatus request.
func (h *Handler) EnsureWorkflowSetup(ctx context.Context, workspaceID uuid.UUID) {
	defID, err := h.store.EnsureWorkflowSetup(ctx, workspaceID)
	if err != nil {
		log.Printf("Warning: workflow setup failed: %v", err)
		return
	}
	if h.pipeline != nil && defID != "" {
		h.pipeline.SetWorkflowDefinitionID(defID)
	}
}

// RegisterRoutes registers all /learnforge/* routes on the given chi router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/learnforge/generate", h.Generate)
	r.Get("/learnforge/jobs/{id}", h.GetJob)
	r.Get("/learnforge/jobs/{id}/events", h.JobEvents)
	r.Post("/learnforge/jobs/{id}/review", h.ReviewAction)
	r.Get("/learnforge/reviews/pending", h.PendingReviews)
	r.Get("/learnforge/courses/{id}", h.GetCourse)
	r.Post("/learnforge/courses/{id}/edit", h.EditCourse)
	r.Get("/learnforge/export/{id}", h.Export)
	r.Get("/learnforge/stats", h.Stats)
	r.Get("/learnforge/integration/status", h.IntegrationStatus)
	r.Post("/learnforge/memory/search", h.MemorySearch)
}

// workspaceContext extracts workspace identity from the JWT-authenticated request context.
func workspaceContext(ctx context.Context) WorkspaceContext {
	wsIDStr := auth.WorkspaceIDFromCtx(ctx)
	wsID, _ := uuid.Parse(wsIDStr)
	userIDStr := auth.UserIDFromCtx(ctx)
	userID, _ := uuid.Parse(userIDStr)
	schema := middleware.WorkspaceSchema(wsIDStr)
	return WorkspaceContext{
		Schema:      schema,
		WorkspaceID: wsID,
		UserID:      userID,
	}
}

// Generate starts a new course generation job.
func (h *Handler) Generate(w http.ResponseWriter, r *http.Request) {
	if h.pipeline == nil {
		httpError(w, "Course generation not available (DASHSCOPE_API_KEY not configured)", http.StatusServiceUnavailable)
		return
	}
	ctx := r.Context()
	ws := workspaceContext(ctx)

	// Ensure workflow node types + starter workflow are registered
	h.EnsureWorkflowSetup(ctx, ws.WorkspaceID)

	job := &GenerationJob{
		Audience: "tat ca nhan vien TASCO",
	}

	contentType := r.Header.Get("Content-Type")

	if strings.HasPrefix(contentType, "multipart/form-data") {
		if err := r.ParseMultipartForm(50 << 20); err != nil {
			httpError(w, "Invalid multipart form", http.StatusBadRequest)
			return
		}

		file, header, err := r.FormFile("file")
		if err != nil {
			topic := r.FormValue("topic")
			if topic != "" {
				job.InputType = "topic"
				job.InputTopic = topic
			} else {
				httpError(w, "File or topic required", http.StatusBadRequest)
				return
			}
		} else {
			defer file.Close()

			ext := strings.ToLower(filepath.Ext(header.Filename))
			validExts := map[string]string{
				".pdf": "pdf", ".docx": "pdf", ".pptx": "pdf", ".xlsx": "pdf",
				".jpg": "image", ".jpeg": "image",
				".png": "image", ".webp": "image",
			}
			inputType, ok := validExts[ext]
			if !ok {
				httpError(w, "Unsupported file type. Use PDF, JPG, or PNG.", http.StatusBadRequest)
				return
			}

			dir := filepath.Join(h.storagePath, "documents")
			os.MkdirAll(dir, 0755)
			filePath := filepath.Join(dir, fmt.Sprintf("%d%s", time.Now().UnixNano(), ext))
			dst, err := os.Create(filePath)
			if err != nil {
				httpError(w, "Storage error", http.StatusInternalServerError)
				return
			}
			io.Copy(dst, file)
			dst.Close()

			job.InputType = inputType
			job.InputFile = filePath
		}

		if audience := r.FormValue("audience"); audience != "" {
			job.Audience = audience
		}
	} else {
		var req struct {
			Topic    string `json:"topic"`
			Audience string `json:"audience"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httpError(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		if req.Topic == "" {
			httpError(w, "Topic is required", http.StatusBadRequest)
			return
		}
		job.InputType = "topic"
		job.InputTopic = req.Topic
		if req.Audience != "" {
			job.Audience = req.Audience
		}
	}

	if err := h.store.CreateJob(ctx, ws.Schema, ws.WorkspaceID, job); err != nil {
		httpError(w, fmt.Sprintf("Database error: %v", err), http.StatusInternalServerError)
		return
	}

	autoApprove := false
	if r.URL.Query().Get("auto_approve") == "true" || r.FormValue("auto_approve") == "true" {
		autoApprove = true
	}

	go func() {
		bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		if err := h.pipeline.Generate(bgCtx, ws, job); err != nil {
			log.Printf("Pipeline error for job %s: %v", job.ID, err)
			return
		}
		if autoApprove {
			updatedJob, err := h.store.GetJob(bgCtx, ws.Schema, ws.WorkspaceID, job.ID)
			if err == nil && updatedJob.Status == "waiting_review" {
				log.Printf("Auto-approving outline for job %s", job.ID)
				if err := h.pipeline.AutoApproveAndContinue(bgCtx, ws, updatedJob); err != nil {
					log.Printf("Auto-approve error for job %s: %v", job.ID, err)
				}
			}
		}
	}()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(job)
}

// ReviewAction handles a human review action (approve/reject).
func (h *Handler) ReviewAction(w http.ResponseWriter, r *http.Request) {
	if h.pipeline == nil {
		httpError(w, "Course generation not available", http.StatusServiceUnavailable)
		return
	}
	ctx := r.Context()
	ws := workspaceContext(ctx)
	id := chi.URLParam(r, "id")

	job, err := h.store.GetJob(ctx, ws.Schema, ws.WorkspaceID, id)
	if err != nil {
		httpError(w, "Job not found", http.StatusNotFound)
		return
	}

	if job.Status != "waiting_review" {
		httpError(w, fmt.Sprintf("Job is not waiting for review (status=%s)", job.Status), http.StatusBadRequest)
		return
	}

	var action ActionRequest
	if err := json.NewDecoder(r.Body).Decode(&action); err != nil {
		httpError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if action.Action != "approve" && action.Action != "reject" {
		httpError(w, "Action must be 'approve' or 'reject'", http.StatusBadRequest)
		return
	}
	if action.NodeID == "" {
		action.NodeID = "review_outline"
	}

	// Mark the corresponding task_assignment as completed (unified inbox)
	h.store.CompleteReviewTaskAssignment(ctx, ws.WorkspaceID, job.ID)

	go func() {
		bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		if err := h.pipeline.ResumeAfterReview(bgCtx, ws, job, action); err != nil {
			log.Printf("Resume error for job %s: %v", job.ID, err)
		}
	}()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"job_id":  job.ID,
		"action":  action.Action,
		"message": fmt.Sprintf("Action '%s' applied, pipeline resuming", action.Action),
	})
}

// PendingReviews returns all tasks waiting for human review.
func (h *Handler) PendingReviews(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ws := workspaceContext(ctx)

	tasks, err := h.store.GetPendingReviews(ctx, ws.Schema, ws.WorkspaceID)
	if err != nil {
		httpError(w, fmt.Sprintf("Error: %v", err), http.StatusInternalServerError)
		return
	}
	if tasks == nil {
		tasks = []ReviewTask{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"tasks": tasks,
		"total": len(tasks),
	})
}

// GetJob returns a job's current status and steps.
func (h *Handler) GetJob(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ws := workspaceContext(ctx)
	id := chi.URLParam(r, "id")

	job, err := h.store.GetJob(ctx, ws.Schema, ws.WorkspaceID, id)
	if err != nil {
		httpError(w, "Job not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(job)
}

// JobEvents streams Server-Sent Events for real-time pipeline progress.
func (h *Handler) JobEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		httpError(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()
	ws := workspaceContext(ctx)
	id := chi.URLParam(r, "id")

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	job, err := h.store.GetJob(ctx, ws.Schema, ws.WorkspaceID, id)
	if err != nil {
		fmt.Fprintf(w, "event: error\ndata: {\"error\":\"job not found\"}\n\n")
		flusher.Flush()
		return
	}

	data, _ := json.Marshal(job)
	fmt.Fprintf(w, "event: status\ndata: %s\n\n", data)
	flusher.Flush()

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	lastStatus := job.Status
	lastStepCount := countCompleted(job.Steps)

	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			job, err := h.store.GetJob(r.Context(), ws.Schema, ws.WorkspaceID, id)
			if err != nil {
				continue
			}

			currentSteps := countCompleted(job.Steps)
			if job.Status != lastStatus || currentSteps != lastStepCount {
				data, _ := json.Marshal(job)
				fmt.Fprintf(w, "event: status\ndata: %s\n\n", data)
				flusher.Flush()

				lastStatus = job.Status
				lastStepCount = currentSteps
			}

			fmt.Fprintf(w, ": heartbeat\n\n")
			flusher.Flush()

			if job.Status == "completed" || job.Status == "failed" {
				data, _ := json.Marshal(job)
				fmt.Fprintf(w, "event: done\ndata: %s\n\n", data)
				flusher.Flush()
				return
			}
		}
	}
}

// GetCourse returns a completed course by ID.
func (h *Handler) GetCourse(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ws := workspaceContext(ctx)
	id := chi.URLParam(r, "id")

	c, err := h.store.GetCourse(ctx, ws.Schema, ws.WorkspaceID, id)
	if err != nil {
		httpError(w, "Course not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}

// EditCourse saves edits to a course.
func (h *Handler) EditCourse(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ws := workspaceContext(ctx)
	id := chi.URLParam(r, "id")

	existing, err := h.store.GetCourse(ctx, ws.Schema, ws.WorkspaceID, id)
	if err != nil {
		httpError(w, "Course not found", http.StatusNotFound)
		return
	}

	var update Course
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		httpError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if update.Title != "" {
		existing.Title = update.Title
	}
	if update.Description != "" {
		existing.Description = update.Description
	}
	if len(update.Lessons) > 0 {
		existing.Lessons = update.Lessons
	}
	if len(update.Glossary) > 0 {
		existing.Glossary = update.Glossary
	}
	if update.OverallSummary != "" {
		existing.OverallSummary = update.OverallSummary
	}

	if err := h.store.UpdateCourse(ctx, ws.Schema, ws.WorkspaceID, existing); err != nil {
		httpError(w, fmt.Sprintf("Update error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(existing)
}

// Export downloads a course in the requested format.
func (h *Handler) Export(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ws := workspaceContext(ctx)
	id := chi.URLParam(r, "id")
	format := r.URL.Query().Get("format")
	if format == "" {
		format = "json"
	}

	c, err := h.store.GetCourse(ctx, ws.Schema, ws.WorkspaceID, id)
	if err != nil {
		httpError(w, "Course not found", http.StatusNotFound)
		return
	}

	switch format {
	case "json":
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.json"`, sanitizeFilename(c.Title)))
		json.NewEncoder(w).Encode(c)

	case "html":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.html"`, sanitizeFilename(c.Title)))
		w.Write([]byte(generateHTML(c)))

	default:
		httpError(w, "Unsupported format. Use json or html.", http.StatusBadRequest)
	}
}

// Stats returns dashboard statistics.
func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"message": "LearnForge AI — Course Generation Platform",
		"status":  "operational",
	})
}

// --- Helpers ---

func httpError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func countCompleted(steps []ProcessingStep) int {
	count := 0
	for _, s := range steps {
		if s.Status == "completed" || s.Status == "failed" {
			count++
		}
	}
	return count
}

func sanitizeFilename(s string) string {
	s = strings.ReplaceAll(s, " ", "_")
	s = strings.ReplaceAll(s, "/", "_")
	if len(s) > 50 {
		s = s[:50]
	}
	return s
}

func generateHTML(c *Course) string {
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html lang="vi"><head><meta charset="UTF-8">`)
	b.WriteString(fmt.Sprintf(`<title>%s</title>`, c.Title))
	b.WriteString(`<style>
body{font-family:'Segoe UI',sans-serif;max-width:800px;margin:0 auto;padding:20px;color:#333}
h1{color:#1a56db}h2{color:#1e40af;border-bottom:2px solid #dbeafe;padding-bottom:8px}
h3{color:#374151}.lesson{margin:30px 0;padding:20px;border:1px solid #e5e7eb;border-radius:8px}
.quiz{background:#f0f9ff;padding:15px;border-radius:6px;margin:10px 0}
.tip{background:#ecfdf5;padding:12px;border-left:4px solid #10b981;margin:10px 0}
.glossary{width:100%;border-collapse:collapse}
.glossary td,.glossary th{border:1px solid #d1d5db;padding:8px;text-align:left}
.glossary th{background:#f3f4f6}
</style></head><body>`)

	b.WriteString(fmt.Sprintf(`<h1>%s</h1><p>%s</p>`, c.Title, c.Description))
	b.WriteString(fmt.Sprintf(`<p><strong>Bai hoc:</strong> %d | <strong>Thoi luong:</strong> ~%d phut</p>`, c.TotalLessons, c.EstimatedDurationMinutes))

	for _, l := range c.Lessons {
		b.WriteString(fmt.Sprintf(`<div class="lesson"><h2>Bai %d: %s</h2>`, l.Index, l.Title))
		if len(l.Objectives) > 0 {
			b.WriteString(`<h3>Muc tieu</h3><ul>`)
			for _, o := range l.Objectives {
				b.WriteString(fmt.Sprintf(`<li>%s</li>`, o))
			}
			b.WriteString(`</ul>`)
		}
		b.WriteString(fmt.Sprintf(`<div>%s</div>`, l.Content))
		if l.PracticalTip != "" {
			b.WriteString(fmt.Sprintf(`<div class="tip"><strong>Meo thuc hanh:</strong> %s</div>`, l.PracticalTip))
		}
		if len(l.Quiz.MCQ) > 0 {
			b.WriteString(`<div class="quiz"><h3>Kiem tra</h3>`)
			for _, q := range l.Quiz.MCQ {
				b.WriteString(fmt.Sprintf(`<p><strong>%s</strong></p>`, q.Question))
				for _, opt := range q.Options {
					b.WriteString(fmt.Sprintf(`<p>%s</p>`, opt))
				}
				b.WriteString(fmt.Sprintf(`<p><em>Dap an: %s — %s</em></p>`, q.Answer, q.Explanation))
			}
			b.WriteString(`</div>`)
		}
		b.WriteString(`</div>`)
	}

	if len(c.Glossary) > 0 {
		b.WriteString(`<h2>Bang thuat ngu</h2><table class="glossary"><tr><th>Tieng Viet</th><th>English</th><th>Dinh nghia</th></tr>`)
		for _, t := range c.Glossary {
			b.WriteString(fmt.Sprintf(`<tr><td>%s</td><td>%s</td><td>%s</td></tr>`, t.TermVN, t.TermEN, t.Definition))
		}
		b.WriteString(`</table>`)
	}

	if c.OverallSummary != "" {
		b.WriteString(fmt.Sprintf(`<h2>Tom tat</h2><p>%s</p>`, c.OverallSummary))
	}

	b.WriteString(`<footer><p style="color:#9ca3af;margin-top:40px">Tao boi LearnForge AI — Powered by Qwen</p></footer></body></html>`)
	return b.String()
}

// IntegrationStatus returns a W5H overview of all connected services for the dashboard.
func (h *Handler) IntegrationStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ws := workspaceContext(ctx)

	// Ensure workflow node types + starter workflow are registered
	h.EnsureWorkflowSetup(ctx, ws.WorkspaceID)

	// WHO
	userIDStr := auth.UserIDFromCtx(ctx)
	var userName, userEmail, userRole string
	h.store.pool.QueryRow(ctx,
		`SELECT COALESCE(first_name||' '||last_name, email), email FROM core."user" WHERE id = $1`,
		userIDStr).Scan(&userName, &userEmail)
	h.store.pool.QueryRow(ctx,
		`SELECT COALESCE(role, 'member') FROM core.workspace_member WHERE workspace_id = $1 AND user_id = $2`,
		ws.WorkspaceID, userIDStr).Scan(&userRole)

	var wsName string
	h.store.pool.QueryRow(ctx,
		`SELECT COALESCE(display_name, 'Workspace') FROM core.workspace WHERE id = $1`,
		ws.WorkspaceID).Scan(&wsName)

	// WHAT
	var activeJobs, completedCourses, pendingReviews int
	h.store.pool.QueryRow(ctx,
		fmt.Sprintf(`SELECT COUNT(*) FROM %s.learnforge_generation_job WHERE status IN ('PROCESSING','WAITING_REVIEW')`, ws.Schema),
	).Scan(&activeJobs)
	h.store.pool.QueryRow(ctx,
		fmt.Sprintf(`SELECT COUNT(*) FROM %s.learnforge_course`, ws.Schema),
	).Scan(&completedCourses)
	h.store.pool.QueryRow(ctx,
		fmt.Sprintf(`SELECT COUNT(*) FROM %s.learnforge_review_task WHERE status = 'PENDING'`, ws.Schema),
	).Scan(&pendingReviews)

	// WHEN — recent events from task_assignment
	type recentEvent struct {
		Event     string `json:"event"`
		Timestamp string `json:"timestamp"`
		Type      string `json:"type"`
	}
	var events []recentEvent
	rows, err := h.store.pool.Query(ctx,
		`SELECT title, created_at, source_type FROM metadata.task_assignment
		 WHERE workspace_id = $1 ORDER BY created_at DESC LIMIT 10`, ws.WorkspaceID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var e recentEvent
			var t time.Time
			if rows.Scan(&e.Event, &t, &e.Type) == nil {
				e.Timestamp = t.Format(time.RFC3339)
				events = append(events, e)
			}
		}
	}

	// WHERE — service health
	type serviceStatus struct {
		Name     string `json:"name"`
		Status   string `json:"status"`
		Detail   string `json:"detail,omitempty"`
		Endpoint string `json:"endpoint,omitempty"`
	}
	var services []serviceStatus

	// PostgreSQL
	if err := h.store.pool.Ping(ctx); err == nil {
		services = append(services, serviceStatus{Name: "PostgreSQL", Status: "up", Detail: "Multi-tenant"})
	} else {
		services = append(services, serviceStatus{Name: "PostgreSQL", Status: "down"})
	}

	// Qwen AI (DashScope)
	services = append(services, serviceStatus{
		Name: "Qwen AI (DashScope)", Status: "configured", Detail: "qwen-3.5-plus",
	})

	// DuraDX Workflows — count executions
	var wfExecCount int
	h.store.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM metadata.workflow_execution WHERE workspace_id = $1`,
		ws.WorkspaceID).Scan(&wfExecCount)
	var wfNodeTypeCount int
	h.store.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM metadata.workflow_node_type WHERE workspace_id = $1`,
		ws.WorkspaceID).Scan(&wfNodeTypeCount)
	services = append(services, serviceStatus{
		Name: "DuraDX Workflows", Status: "up",
		Detail: fmt.Sprintf("%d node types, %d executions", wfNodeTypeCount, wfExecCount),
	})

	// AI Chatbot (separate from Qwen course generation — uses Gemini/Claude for conversational AI)
	if h.aiConfig.Enabled {
		services = append(services, serviceStatus{
			Name: "AI Chatbot", Status: "up", Detail: h.aiConfig.Model, Endpoint: h.aiConfig.BaseURL,
		})
	} else {
		services = append(services, serviceStatus{
			Name: "AI Chatbot", Status: "not_configured", Detail: "AI_API_KEY not set",
		})
	}

	// Task Engine
	var pendingTasks int
	h.store.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM metadata.task_assignment WHERE workspace_id = $1 AND status = 'pending'`,
		ws.WorkspaceID).Scan(&pendingTasks)
	services = append(services, serviceStatus{
		Name: "Task Engine", Status: "up", Detail: fmt.Sprintf("%d pending", pendingTasks),
	})

	// Memorix
	if h.memorix != nil {
		health, err := h.memorix.Health(ctx)
		if err == nil {
			services = append(services, serviceStatus{
				Name: "Memorix Memory", Status: "up", Detail: health.Version, Endpoint: h.memorix.baseURL,
			})
		} else {
			services = append(services, serviceStatus{
				Name: "Memorix Memory", Status: "down", Detail: err.Error(),
			})
		}
	} else {
		services = append(services, serviceStatus{
			Name: "Memorix Memory", Status: "not_configured",
		})
	}

	// WHY — metrics
	var avgTimeSec float64
	h.store.pool.QueryRow(ctx,
		fmt.Sprintf(`SELECT COALESCE(EXTRACT(EPOCH FROM AVG(completed_at - created_at)), 0)
		 FROM %s.learnforge_generation_job WHERE status = 'COMPLETED' AND completed_at IS NOT NULL`, ws.Schema),
	).Scan(&avgTimeSec)

	var approvalRate float64
	var totalReviews, approvedReviews int
	h.store.pool.QueryRow(ctx,
		fmt.Sprintf(`SELECT COUNT(*) FROM %s.learnforge_review_task`, ws.Schema),
	).Scan(&totalReviews)
	h.store.pool.QueryRow(ctx,
		fmt.Sprintf(`SELECT COUNT(*) FROM %s.learnforge_review_task WHERE status = 'COMPLETED'`, ws.Schema),
	).Scan(&approvedReviews)
	if totalReviews > 0 {
		approvalRate = float64(approvedReviews) / float64(totalReviews)
	}

	result := map[string]interface{}{
		"who": map[string]interface{}{
			"user":      userName,
			"email":     userEmail,
			"role":      userRole,
			"workspace": wsName,
		},
		"what": map[string]interface{}{
			"activeJobs":       activeJobs,
			"completedCourses": completedCourses,
			"pendingReviews":   pendingReviews,
		},
		"when": events,
		"where": map[string]interface{}{
			"services": services,
		},
		"why": map[string]interface{}{
			"coursesGenerated":   completedCourses,
			"avgGenerationTimeSec": int(avgTimeSec),
			"approvalRate":       approvalRate,
			"totalReviews":       totalReviews,
		},
		"how": map[string]interface{}{
			"qwenModel": "qwen-3.5-plus",
			"goVersion": "1.25",
			"platform":  "isobpms",
			"frontend":  "React 18 + Vite",
			"database":  "PostgreSQL 15",
			"workflow":  "DuraDX + ReactFlow",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// MemorySearch proxies semantic search to Memorix.
func (h *Handler) MemorySearch(w http.ResponseWriter, r *http.Request) {
	if h.memorix == nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"results": []interface{}{},
			"message": "Memorix not configured",
		})
		return
	}

	ctx := r.Context()
	ws := workspaceContext(ctx)

	var req struct {
		Query string `json:"query"`
		Type  string `json:"type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Query == "" {
		httpError(w, "Query is required", http.StatusBadRequest)
		return
	}

	results, err := h.memorix.Search(ctx, SearchRequest{
		Query:      req.Query,
		Tenant:     "learnforge",
		Project:    ws.WorkspaceID.String(),
		Agent:      "pipeline",
		TopK:       10,
		MemoryType: req.Type,
	})
	if err != nil {
		httpError(w, fmt.Sprintf("Search error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"results": results,
	})
}
