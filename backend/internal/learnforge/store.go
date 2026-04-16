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
func (s *Store) CreateReviewTask(ctx context.Context, schema string, workspaceID uuid.UUID, task *ReviewTask) error {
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

	_, err := s.engine.Create(ctx, schema, workspaceID, "reviewTask", data)
	return err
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

// GetCourse retrieves a course by ID.
func (s *Store) GetCourse(ctx context.Context, schema string, workspaceID uuid.UUID, id string) (*Course, error) {
	record, err := s.engine.FindOne(ctx, schema, workspaceID, "course", map[string]interface{}{
		"id": map[string]interface{}{"eq": id},
	})
	if err != nil {
		return nil, fmt.Errorf("course not found: %s", id)
	}
	if record == nil {
		return nil, fmt.Errorf("course not found: %s", id)
	}

	// The full course is stored in courseJson field — may be string or parsed JSONB
	courseBytes := toJSONBytes(record["courseJson"])
	if len(courseBytes) == 0 {
		return nil, fmt.Errorf("course data missing for: %s", id)
	}

	var c Course
	if err := json.Unmarshal(courseBytes, &c); err != nil {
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
