package learnforge

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"bpms/internal/engine/entity"
	"bpms/internal/engine/event"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store handles persistence for jobs, courses, lessons, and review tasks.
// Uses the ISOBPMS entity engine for CRUD (metadata-driven), which
// automatically emits events on the bus and supports GraphQL queries.
type Store struct {
	engine *entity.Engine
	bus    *event.Bus
	pool   *pgxpool.Pool // kept for direct queries when entity engine not available
}

// NewStore creates a new Store backed by the entity engine and event bus.
func NewStore(engine *entity.Engine, bus *event.Bus, pool *pgxpool.Pool) *Store {
	return &Store{engine: engine, bus: bus, pool: pool}
}

// --- Generation Jobs ---

// CreateJob inserts a new generation job via the entity engine.
func (s *Store) CreateJob(ctx context.Context, schema string, workspaceID uuid.UUID, job *GenerationJob) error {
	job.ID = uuid.New().String()
	job.CreatedAt = time.Now().UTC()
	if job.Status == "" {
		job.Status = "pending"
	}

	data := map[string]interface{}{
		"id":        job.ID,
		"status":    jobStatusToSelect(job.Status),
		"inputType": inputTypeToSelect(job.InputType),
		"audience":  job.Audience,
	}
	if job.InputFile != "" {
		data["inputFile"] = job.InputFile
	}
	if job.InputTopic != "" {
		data["inputTopic"] = job.InputTopic
	}
	if len(job.Steps) > 0 {
		stepsJSON, _ := json.Marshal(job.Steps)
		data["steps"] = string(stepsJSON)
	}
	if job.Workflow != nil {
		wfJSON, _ := json.Marshal(job.Workflow)
		data["workflow"] = string(wfJSON)
	}

	_, err := s.engine.Create(ctx, schema, workspaceID, "generationJob", data)
	return err
}

// UpdateJob updates a job's status, steps, workflow, course_id, and error.
func (s *Store) UpdateJob(ctx context.Context, schema string, workspaceID uuid.UUID, job *GenerationJob) error {
	id, err := uuid.Parse(job.ID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	data := map[string]interface{}{
		"status": jobStatusToSelect(job.Status),
	}

	if len(job.Steps) > 0 {
		stepsJSON, _ := json.Marshal(job.Steps)
		data["steps"] = string(stepsJSON)
	}
	if job.Workflow != nil {
		wfJSON, _ := json.Marshal(job.Workflow)
		data["workflow"] = string(wfJSON)
	}
	if job.CourseID != "" {
		data["courseId"] = job.CourseID
	}
	if job.ErrorMessage != "" {
		data["errorMessage"] = job.ErrorMessage
	}
	if job.CompletedAt != nil {
		data["completedAt"] = job.CompletedAt.Format(time.RFC3339)
	}

	_, err = s.engine.Update(ctx, schema, workspaceID, "generationJob", id, data)
	return err
}

// GetJob retrieves a job by ID.
func (s *Store) GetJob(ctx context.Context, schema string, workspaceID uuid.UUID, id string) (*GenerationJob, error) {
	record, err := s.engine.FindOne(ctx, schema, workspaceID, "generationJob", map[string]interface{}{
		"id": map[string]interface{}{"eq": id},
	})
	if err != nil {
		return nil, fmt.Errorf("job not found: %s", id)
	}
	if record == nil {
		return nil, fmt.Errorf("job not found: %s", id)
	}

	return recordToJob(record), nil
}

// --- Review Tasks ---

// CreateReviewTask creates a human review task in the inbox.
// Also inserts into metadata.task_assignment so it appears in the unified Task Inbox (/tasks).
func (s *Store) CreateReviewTask(ctx context.Context, schema string, workspaceID uuid.UUID, assigneeID uuid.UUID, task *ReviewTask) error {
	task.ID = uuid.New().String()
	task.CreatedAt = time.Now().UTC()
	task.Status = "pending"

	data := map[string]interface{}{
		"id":         task.ID,
		"jobId":      task.JobID,
		"nodeId":     task.NodeID,
		"reviewType": reviewTypeToSelect(task.Type),
		"title":      task.Title,
		"status":     "PENDING",
	}
	if task.Description != "" {
		data["description"] = task.Description
	}
	if task.Data != "" {
		data["data"] = task.Data
	}

	if _, err := s.engine.Create(ctx, schema, workspaceID, "reviewTask", data); err != nil {
		return err
	}

	// Also insert into unified task inbox (metadata.task_assignment)
	// so LearnForge reviews appear alongside workflow approval tasks.
	jobUUID, _ := uuid.Parse(task.JobID)
	taskUUID, _ := uuid.Parse(task.ID)
	if assigneeID != uuid.Nil {
		_, err := s.pool.Exec(ctx, `
			INSERT INTO metadata.task_assignment
			(id, workspace_id, assignee_id, source_type, source_id, title, description,
			 record_id, object_name, module_name, priority, status, created_at)
			VALUES ($1, $2, $3, 'approval', $4, $5, $6,
			 $7, 'generationJob', 'learnforge', 'high', 'pending', now())
		`, uuid.New(), workspaceID, assigneeID, taskUUID,
			task.Title, task.Description, jobUUID)
		if err != nil {
			// Log but don't fail — the LearnForge review task was already created
			fmt.Printf("Warning: failed to create task_assignment for LearnForge review: %v\n", err)
		}
	}

	return nil
}

// CompleteReviewTaskAssignment marks the corresponding task_assignment as completed
// when a LearnForge review is processed (from either the progress page or the inbox).
func (s *Store) CompleteReviewTaskAssignment(ctx context.Context, workspaceID uuid.UUID, jobID string) {
	jobUUID, err := uuid.Parse(jobID)
	if err != nil {
		return
	}
	_, _ = s.pool.Exec(ctx, `
		UPDATE metadata.task_assignment
		SET status = 'completed', completed_at = now()
		WHERE module_name = 'learnforge' AND record_id = $1 AND workspace_id = $2 AND status = 'pending'
	`, jobUUID, workspaceID)
}

// GetPendingReviews returns all pending review tasks.
func (s *Store) GetPendingReviews(ctx context.Context, schema string, workspaceID uuid.UUID) ([]ReviewTask, error) {
	conn, err := s.engine.FindMany(ctx, schema, workspaceID, "reviewTask",
		map[string]interface{}{
			"status": map[string]interface{}{"eq": "PENDING"},
		},
		[]map[string]string{{"createdAt": "DescNullsLast"}},
		nil, nil,
	)
	if err != nil {
		return nil, err
	}

	var tasks []ReviewTask
	for _, node := range conn.Edges {
		tasks = append(tasks, recordToReviewTask(node.Node))
	}
	return tasks, nil
}

// CompleteReviewTask marks a review task as completed.
func (s *Store) CompleteReviewTask(ctx context.Context, schema string, workspaceID uuid.UUID, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return fmt.Errorf("invalid review task ID: %w", err)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err = s.engine.Update(ctx, schema, workspaceID, "reviewTask", uid, map[string]interface{}{
		"status":      "COMPLETED",
		"completedAt": now,
	})
	return err
}

// GetReviewTaskByJobAndNode finds a pending review task by job ID and node ID.
func (s *Store) GetReviewTaskByJobAndNode(ctx context.Context, schema string, workspaceID uuid.UUID, jobID, nodeID string) (*ReviewTask, error) {
	record, err := s.engine.FindOne(ctx, schema, workspaceID, "reviewTask", map[string]interface{}{
		"jobId":  map[string]interface{}{"eq": jobID},
		"nodeId": map[string]interface{}{"eq": nodeID},
		"status": map[string]interface{}{"eq": "PENDING"},
	})
	if err != nil {
		return nil, fmt.Errorf("review task not found for job %s node %s", jobID, nodeID)
	}
	if record == nil {
		return nil, fmt.Errorf("review task not found for job %s node %s", jobID, nodeID)
	}

	task := recordToReviewTask(record)
	return &task, nil
}

// --- Courses ---

// SaveCourse stores a completed course and its lessons via entity engine.
func (s *Store) SaveCourse(ctx context.Context, schema string, workspaceID uuid.UUID, c *Course) error {
	c.ID = uuid.New().String()

	courseJSON, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("marshal course: %w", err)
	}

	data := map[string]interface{}{
		"id":                       c.ID,
		"title":                    c.Title,
		"description":              c.Description,
		"language":                 "VI",
		"sourceDocument":           c.SourceDocument,
		"totalLessons":             c.TotalLessons,
		"estimatedDurationMinutes": c.EstimatedDurationMinutes,
		"courseJson":               string(courseJSON),
		"jobId":                    c.JobID,
		"status":                   "DRAFT",
	}

	_, err = s.engine.Create(ctx, schema, workspaceID, "course", data)
	if err != nil {
		return err
	}

	// Create individual lesson records
	for _, lesson := range c.Lessons {
		lessonData := map[string]interface{}{
			"title":       lesson.Title,
			"lessonIndex": lesson.Index,
			"content":     lesson.Content,
			"courseId":     c.ID,
		}
		if lesson.PracticalTip != "" {
			lessonData["practicalTip"] = lesson.PracticalTip
		}
		if lesson.Summary != "" {
			lessonData["summary"] = lesson.Summary
		}
		if len(lesson.Objectives) > 0 {
			objJSON, _ := json.Marshal(lesson.Objectives)
			lessonData["objectives"] = string(objJSON)
		}
		if len(lesson.KeyTakeaways) > 0 {
			ktJSON, _ := json.Marshal(lesson.KeyTakeaways)
			lessonData["keyTakeaways"] = string(ktJSON)
		}
		if lesson.Quiz.MCQ != nil || lesson.Quiz.TrueFalse != nil || lesson.Quiz.FillBlank != nil {
			quizJSON, _ := json.Marshal(lesson.Quiz)
			lessonData["quizJson"] = string(quizJSON)
		}
		if lesson.AudioURL != "" {
			lessonData["audioUrl"] = lesson.AudioURL
		}

		if _, err := s.engine.Create(ctx, schema, workspaceID, "lesson", lessonData); err != nil {
			// Log but don't fail the whole course save
			fmt.Printf("Warning: failed to create lesson record %d: %v\n", lesson.Index, err)
		}
	}

	return nil
}

// GetCourse retrieves a course by ID. Queries the workspace schema directly
// because the entity-engine FindOne historically returned nil for UUID id
// lookups even when the row existed (GraphQL on the same data worked fine);
// using pgx avoids that whole code path for this hot read.
func (s *Store) GetCourse(ctx context.Context, schema string, workspaceID uuid.UUID, id string) (*Course, error) {
	if s.pool == nil {
		return nil, fmt.Errorf("course store: pool unavailable")
	}
	q := fmt.Sprintf(`SELECT course_json FROM %q.course WHERE id = $1::uuid AND deleted_at IS NULL LIMIT 1`, schema)
	var courseJSON []byte
	if err := s.pool.QueryRow(ctx, q, id).Scan(&courseJSON); err != nil {
		return nil, fmt.Errorf("course not found: %s", id)
	}
	if len(courseJSON) == 0 {
		return nil, fmt.Errorf("course data missing for: %s", id)
	}
	var c Course
	if err := json.Unmarshal(courseJSON, &c); err != nil {
		return nil, fmt.Errorf("unmarshal course: %w", err)
	}
	return &c, nil
}

// UpdateCourse updates a course's JSON content.
func (s *Store) UpdateCourse(ctx context.Context, schema string, workspaceID uuid.UUID, c *Course) error {
	uid, err := uuid.Parse(c.ID)
	if err != nil {
		return fmt.Errorf("invalid course ID: %w", err)
	}

	courseJSON, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("marshal course: %w", err)
	}

	_, err = s.engine.Update(ctx, schema, workspaceID, "course", uid, map[string]interface{}{
		"courseJson":               string(courseJSON),
		"title":                    c.Title,
		"description":              c.Description,
		"totalLessons":             c.TotalLessons,
		"estimatedDurationMinutes": c.EstimatedDurationMinutes,
	})
	return err
}

// --- Event Emission ---

// EmitEvent publishes a custom LearnForge event on the ISOBPMS event bus.
func (s *Store) EmitEvent(ctx context.Context, workspaceID uuid.UUID, eventType event.EventType, data map[string]interface{}) {
	if s.bus == nil {
		return
	}
	s.bus.Publish(ctx, event.Event{
		Type:        eventType,
		WorkspaceID: workspaceID,
		ObjectName:  "generationJob",
		Data:        data,
	})
}

// --- DuraDX Workflow Integration ---

// EnsureWorkflowSetup registers LearnForge node types and creates the starter workflow
// if they don't exist yet. Returns the workflow definition ID for execution tracking.
// This is idempotent — safe to call on every startup or first request.
func (s *Store) EnsureWorkflowSetup(ctx context.Context, workspaceID uuid.UUID) (string, error) {
	// 1. Register node types (triggers + actions) from manifest
	nodeTypes := []struct {
		Type, Category, Label, Description, Icon, Color, ColorHex string
	}{
		// Triggers
		{"learnforge.courseRequested", "trigger", "Course Generation Requested",
			"Fires when a new course generation job is submitted",
			"M12 6.253v13m0-13C10.832 5.477 9.246 5 7.5 5S4.168 5.477 3 6.253v13C4.168 18.477 5.754 18 7.5 18s3.332.477 4.5 1.253m0-13C13.168 5.477 14.754 5 16.5 5c1.747 0 3.332.477 4.5 1.253v13C19.832 18.477 18.247 18 16.5 18c-1.746 0-3.332.477-4.5 1.253",
			"cyan", "#06b6d4"},
		{"learnforge.courseCompleted", "trigger", "Course Generation Completed",
			"Fires when a course has been fully generated and packaged",
			"M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z",
			"green", "#22c55e"},
		// Actions
		{"learnforge.parseDocument", "action", "Parse Document (AI)",
			"Extract text from uploaded document using Qwen Vision or MarkItDown",
			"M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z",
			"blue", "#3b82f6"},
		{"learnforge.generateOutline", "action", "Generate Course Outline (AI)",
			"Create course structure with 3-7 lessons from parsed content",
			"M4 6h16M4 10h16M4 14h16M4 18h16",
			"violet", "#8b5cf6"},
		{"learnforge.generateLesson", "action", "Generate Lesson Content (AI)",
			"Write detailed lesson content with objectives and takeaways",
			"M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z",
			"indigo", "#6366f1"},
		{"learnforge.generateQuiz", "action", "Generate Quiz (AI)",
			"Create assessment questions (MCQ, true/false, fill-blank) for lessons",
			"M8.228 9c.549-1.165 2.03-2 3.772-2 2.21 0 4 1.343 4 3 0 1.4-1.278 2.575-3.006 2.907-.542.104-.994.54-.994 1.093m0 3h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z",
			"amber", "#f59e0b"},
		{"learnforge.generateGlossary", "action", "Generate Glossary (AI)",
			"Extract bilingual Vietnamese/English glossary terms from course content",
			"M3 5h12M9 3v2m1.048 9.5A18.022 18.022 0 016.412 9m6.088 9h7M11 21l5-10 5 10M12.751 5C11.783 10.77 8.07 15.61 3 18.129",
			"teal", "#14b8a6"},
		{"learnforge.packageCourse", "action", "Package Course",
			"Bundle lessons, quizzes, glossary, and summaries into a complete course",
			"M20 7l-8-4-8 4m16 0l-8 4m8-4v10l-8 4m0-10L4 7m8 4v10M4 7v10l8 4",
			"emerald", "#10b981"},
	}

	for _, nt := range nodeTypes {
		_, err := s.pool.Exec(ctx, `
			INSERT INTO metadata.workflow_node_type
			(id, workspace_id, module_name, type, category, label, description, icon, color, color_hex, config_schema, is_active)
			VALUES ($1, $2, 'learnforge', $3, $4, $5, $6, $7, $8, $9, '{}', true)
			ON CONFLICT (workspace_id, type) DO NOTHING
		`, uuid.New(), workspaceID, nt.Type, nt.Category, nt.Label, nt.Description, nt.Icon, nt.Color, nt.ColorHex)
		if err != nil {
			fmt.Printf("Warning: failed to register node type %s: %v\n", nt.Type, err)
		}
	}

	// 2. Create or activate the starter workflow definition
	var defID string
	err := s.pool.QueryRow(ctx, `
		SELECT id FROM metadata.workflow_definition
		WHERE workspace_id = $1 AND module_name = 'learnforge' LIMIT 1
	`, workspaceID).Scan(&defID)

	if err != nil {
		// Doesn't exist — create it with ReactFlow-compatible definition
		defID = uuid.New().String()
		definition := courseWorkflowDefinitionJSON()
		_, err = s.pool.Exec(ctx, `
			INSERT INTO metadata.workflow_definition
			(id, workspace_id, name, description, status, trigger_type, trigger_config, definition, version, module_name)
			VALUES ($1, $2, 'Course Generation Pipeline',
				'Full AI-powered course generation: parse document, create outline, human review, generate lessons, quizzes, glossary, and package',
				'active', 'learnforge.courseRequested', '{}', $3, 1, 'learnforge')
		`, defID, workspaceID, definition)
		if err != nil {
			return "", fmt.Errorf("create starter workflow: %w", err)
		}
		fmt.Printf("Created LearnForge starter workflow: %s\n", defID)
	} else {
		// Exists — ensure it's active and has proper DuraDX definition
		definition := courseWorkflowDefinitionJSON()
		_, _ = s.pool.Exec(ctx, `
			UPDATE metadata.workflow_definition
			SET status = 'active', definition = $1, updated_at = now()
			WHERE id = $2
		`, definition, defID)
	}

	return defID, nil
}

// courseWorkflowDefinitionJSON returns the DuraDX-native workflow definition for the
// LearnForge course generation pipeline. Uses the `steps+next` format that the
// DuraDX deserializer properly handles (auto-layout, edge creation, node styling).
func courseWorkflowDefinitionJSON() string {
	// DuraDX WorkflowDefinition format:
	//   steps[].next = "stepId"          → sequential edge
	//   steps[].next = [{target: "a"}, {target: "b"}] → branching edges
	type conditionalNext struct {
		Target    string `json:"target"`
		Condition string `json:"condition,omitempty"`
		Label     string `json:"label,omitempty"`
	}
	type step struct {
		ID          string      `json:"id"`
		Type        string      `json:"type"`
		Label       string      `json:"label"`
		Description string      `json:"description,omitempty"`
		Config      interface{} `json:"config,omitempty"`
		Next        interface{} `json:"next,omitempty"` // string or []conditionalNext
	}
	type def struct {
		Name  string `json:"name"`
		Steps []step `json:"steps"`
	}

	d := def{
		Name: "Course Generation Pipeline",
		Steps: []step{
			{ID: "trigger-1", Type: "learnforge.courseRequested", Label: "Course Requested",
				Description: "Fires when a new course generation job is submitted",
				Next:        "action-1"},
			{ID: "action-1", Type: "learnforge.parseDocument", Label: "Parse Document (Qwen VL)",
				Description: "Extract text from uploaded document using Qwen Vision",
				Config:      map[string]interface{}{"model": "qwen3.5-plus"},
				Next:        "action-2"},
			{ID: "action-2", Type: "learnforge.generateOutline", Label: "Generate Outline",
				Description: "Create course structure with 3-7 lessons",
				Config:      map[string]interface{}{"minLessons": 3, "maxLessons": 7},
				Next:        "review-1"},
			{ID: "review-1", Type: "approval", Label: "Review Outline",
				Description: "Training manager reviews the AI-generated course outline",
				Config:      map[string]interface{}{"title": "Approve course outline before generating content"},
				Next:        "action-3"},
			{ID: "action-3", Type: "learnforge.generateLesson", Label: "Generate Lessons (parallel)",
				Description: "Write detailed lesson content with objectives",
				Config:      map[string]interface{}{"maxConcurrent": 3},
				Next: []conditionalNext{
					{Target: "action-4", Label: "Quizzes"},
					{Target: "action-5", Label: "Glossary"},
				}},
			{ID: "action-4", Type: "learnforge.generateQuiz", Label: "Generate Quizzes",
				Description: "Create MCQ, true/false, fill-blank assessments",
				Config:      map[string]interface{}{"mcqPerLesson": 3},
				Next:        "action-6"},
			{ID: "action-5", Type: "learnforge.generateGlossary", Label: "Generate Glossary",
				Description: "Extract bilingual Vietnamese/English glossary",
				Next:        "action-6"},
			{ID: "action-6", Type: "learnforge.packageCourse", Label: "Package Course",
				Description: "Bundle all content into a complete course",
				Config:      map[string]interface{}{"includeIllustrations": true, "includeAudio": true},
				Next:        "action-7"},
			{ID: "action-7", Type: "sendNotification", Label: "Notify Course Ready",
				Description: "Send notification that the course is ready for review",
				Config:      map[string]interface{}{"channel": "team", "message": "Course '{{record.title}}' is ready"}},
		},
	}

	b, _ := json.Marshal(d)
	return string(b)
}

// CreateWorkflowExecution creates a workflow execution record when a pipeline run starts.
// Links the run to the LearnForge workflow definition for visibility in the Executions tab.
func (s *Store) CreateWorkflowExecution(ctx context.Context, workspaceID uuid.UUID, definitionID, jobID string) (string, error) {
	execID := uuid.New()
	jobUUID, _ := uuid.Parse(jobID)
	defUUID, _ := uuid.Parse(definitionID)

	_, err := s.pool.Exec(ctx, `
		INSERT INTO metadata.workflow_execution
		(id, workspace_id, definition_id, trigger_record_id, trigger_object_name, status, context, started_at)
		VALUES ($1, $2, $3, $4, 'generationJob', 'running', $5, now())
	`, execID, workspaceID, defUUID, jobUUID,
		fmt.Sprintf(`{"jobId":"%s","source":"learnforge_pipeline"}`, jobID))
	if err != nil {
		return "", fmt.Errorf("create workflow execution: %w", err)
	}

	return execID.String(), nil
}

// UpdateWorkflowNodeState creates or updates a node state in a running workflow execution.
func (s *Store) UpdateWorkflowNodeState(ctx context.Context, executionID, nodeID, nodeType, status string) {
	execUUID, err := uuid.Parse(executionID)
	if err != nil {
		return
	}
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO metadata.workflow_node_state
		(id, execution_id, node_id, node_type, status, started_at)
		VALUES ($1, $2, $3, $4, $5, now())
		ON CONFLICT (execution_id, node_id) DO UPDATE
		SET status = EXCLUDED.status,
			completed_at = CASE WHEN EXCLUDED.status IN ('completed','failed','skipped') THEN now() ELSE NULL END
	`, uuid.New(), execUUID, nodeID, nodeType, status)
}

// CompleteWorkflowExecution marks a workflow execution as completed or failed.
func (s *Store) CompleteWorkflowExecution(ctx context.Context, executionID, status string) {
	execUUID, err := uuid.Parse(executionID)
	if err != nil {
		return
	}
	_, _ = s.pool.Exec(ctx, `
		UPDATE metadata.workflow_execution
		SET status = $1, completed_at = now(), updated_at = now()
		WHERE id = $2
	`, status, execUUID)
}

// --- Mapping helpers ---

func jobStatusToSelect(status string) string {
	switch status {
	case "pending":
		return "PENDING"
	case "processing":
		return "PROCESSING"
	case "waiting_review":
		return "WAITING_REVIEW"
	case "completed":
		return "COMPLETED"
	case "failed":
		return "FAILED"
	default:
		return "PENDING"
	}
}

func selectToJobStatus(sel interface{}) string {
	s, _ := sel.(string)
	switch s {
	case "PENDING":
		return "pending"
	case "PROCESSING":
		return "processing"
	case "WAITING_REVIEW":
		return "waiting_review"
	case "COMPLETED":
		return "completed"
	case "FAILED":
		return "failed"
	default:
		return "pending"
	}
}

func inputTypeToSelect(t string) string {
	switch t {
	case "pdf":
		return "PDF"
	case "image":
		return "IMAGE"
	case "topic":
		return "TOPIC"
	default:
		return "TOPIC"
	}
}

func selectToInputType(sel interface{}) string {
	s, _ := sel.(string)
	switch s {
	case "PDF":
		return "pdf"
	case "IMAGE":
		return "image"
	case "TOPIC":
		return "topic"
	default:
		return "topic"
	}
}

func reviewTypeToSelect(t string) string {
	switch t {
	case "outline_review":
		return "OUTLINE_REVIEW"
	case "content_review":
		return "CONTENT_REVIEW"
	default:
		return "OUTLINE_REVIEW"
	}
}

func recordToJob(r map[string]interface{}) *GenerationJob {
	job := &GenerationJob{
		ID:        stringVal(r["id"]),
		Status:    selectToJobStatus(r["status"]),
		InputType: selectToInputType(r["inputType"]),
		InputFile: stringVal(r["inputFile"]),
		InputTopic: stringVal(r["inputTopic"]),
		Audience:  stringVal(r["audience"]),
		CourseID:  stringVal(r["courseId"]),
		ErrorMessage: stringVal(r["errorMessage"]),
	}

	if t, ok := r["createdAt"].(time.Time); ok {
		job.CreatedAt = t
	}
	if t, ok := r["completedAt"].(time.Time); ok {
		job.CompletedAt = &t
	}

	// Parse JSON fields — entity engine returns JSONB as parsed Go types, not strings
	if stepsData := r["steps"]; stepsData != nil {
		if b := toJSONBytes(stepsData); len(b) > 0 {
			json.Unmarshal(b, &job.Steps)
		}
	}
	if wfData := r["workflow"]; wfData != nil {
		if b := toJSONBytes(wfData); len(b) > 0 {
			var wf WorkflowExecution
			if json.Unmarshal(b, &wf) == nil {
				job.Workflow = &wf
			}
		}
	}

	return job
}

func recordToReviewTask(r map[string]interface{}) ReviewTask {
	t := ReviewTask{
		ID:          stringVal(r["id"]),
		JobID:       stringVal(r["jobId"]),
		NodeID:      stringVal(r["nodeId"]),
		Type:        stringVal(r["reviewType"]),
		Title:       stringVal(r["title"]),
		Description: stringVal(r["description"]),
		Status:      stringVal(r["status"]),
	}
	// Data is a JSON field — handle both string and parsed types
	if dataVal := r["data"]; dataVal != nil {
		if b := toJSONBytes(dataVal); len(b) > 0 {
			t.Data = string(b)
		}
	}
	if ct, ok := r["createdAt"].(time.Time); ok {
		t.CreatedAt = ct
	}
	return t
}

func stringVal(v interface{}) string {
	if v == nil {
		return ""
	}
	s, ok := v.(string)
	if ok {
		return s
	}
	// Handle UUID type from pgx
	if u, ok := v.(uuid.UUID); ok {
		return u.String()
	}
	return fmt.Sprintf("%v", v)
}

// toJSONBytes converts a value to JSON bytes. Handles both string (raw JSON)
// and parsed Go types (map/slice from pgx JSONB scanning).
func toJSONBytes(v interface{}) []byte {
	if v == nil {
		return nil
	}
	// Already a string (raw JSON stored as TEXT)
	if s, ok := v.(string); ok {
		return []byte(s)
	}
	// Already bytes
	if b, ok := v.([]byte); ok {
		return b
	}
	// Parsed Go type from pgx JSONB — re-marshal to JSON
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return b
}
