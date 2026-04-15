package learnforge

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store handles PostgreSQL persistence for jobs, courses, and review tasks.
type Store struct {
	pool *pgxpool.Pool
}

// NewStore creates a new Store backed by the given pgx connection pool.
// Tables are NOT auto-created — call EnsureTables or use migrations.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// EnsureTables creates the learnforge tables in the metadata schema if they don't exist.
func (s *Store) EnsureTables(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE SCHEMA IF NOT EXISTS metadata;

		CREATE TABLE IF NOT EXISTS metadata.learnforge_jobs (
			id TEXT PRIMARY KEY,
			status TEXT NOT NULL DEFAULT 'pending',
			input_type TEXT NOT NULL,
			input_file TEXT,
			input_topic TEXT,
			audience TEXT DEFAULT 'all employees',
			steps JSONB NOT NULL DEFAULT '[]',
			workflow JSONB,
			course_id TEXT,
			error_message TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			completed_at TIMESTAMPTZ
		);

		CREATE TABLE IF NOT EXISTS metadata.learnforge_courses (
			id TEXT PRIMARY KEY,
			job_id TEXT NOT NULL,
			title TEXT NOT NULL,
			course_json JSONB NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);

		CREATE TABLE IF NOT EXISTS metadata.learnforge_reviews (
			id TEXT PRIMARY KEY,
			job_id TEXT NOT NULL,
			node_id TEXT NOT NULL,
			type TEXT NOT NULL,
			title TEXT NOT NULL,
			description TEXT,
			status TEXT NOT NULL DEFAULT 'pending',
			data JSONB,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			completed_at TIMESTAMPTZ
		);
	`)
	if err != nil {
		return fmt.Errorf("ensure tables: %w", err)
	}
	return nil
}

// CreateJob inserts a new generation job.
func (s *Store) CreateJob(ctx context.Context, job *GenerationJob) error {
	job.ID = uuid.New().String()
	job.CreatedAt = time.Now().UTC()
	if job.Status == "" {
		job.Status = "pending"
	}

	stepsJSON, err := json.Marshal(job.Steps)
	if err != nil {
		return fmt.Errorf("marshal steps: %w", err)
	}

	var workflowJSON []byte
	if job.Workflow != nil {
		workflowJSON, err = json.Marshal(job.Workflow)
		if err != nil {
			return fmt.Errorf("marshal workflow: %w", err)
		}
	}

	_, err = s.pool.Exec(ctx, `
		INSERT INTO metadata.learnforge_jobs (id, status, input_type, input_file, input_topic, audience, steps, workflow, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		job.ID, job.Status, job.InputType,
		nullableString(job.InputFile), nullableString(job.InputTopic),
		job.Audience, stepsJSON, workflowJSON, job.CreatedAt,
	)
	return err
}

// UpdateJob updates a job's status, steps, workflow, course_id, and error.
func (s *Store) UpdateJob(ctx context.Context, job *GenerationJob) error {
	stepsJSON, err := json.Marshal(job.Steps)
	if err != nil {
		return fmt.Errorf("marshal steps: %w", err)
	}

	var workflowJSON []byte
	if job.Workflow != nil {
		workflowJSON, err = json.Marshal(job.Workflow)
		if err != nil {
			return fmt.Errorf("marshal workflow: %w", err)
		}
	}

	_, err = s.pool.Exec(ctx, `
		UPDATE metadata.learnforge_jobs
		SET status = $1, steps = $2, workflow = $3, course_id = $4, error_message = $5, completed_at = $6
		WHERE id = $7`,
		job.Status, stepsJSON, workflowJSON,
		nullableString(job.CourseID), nullableString(job.ErrorMessage),
		job.CompletedAt, job.ID,
	)
	return err
}

// GetJob retrieves a job by ID.
func (s *Store) GetJob(ctx context.Context, id string) (*GenerationJob, error) {
	var job GenerationJob
	var stepsJSON []byte
	var workflowJSON []byte
	var inputFile, inputTopic, courseID, errorMsg *string

	err := s.pool.QueryRow(ctx, `
		SELECT id, status, input_type, input_file, input_topic, audience, steps, workflow,
		       course_id, error_message, created_at, completed_at
		FROM metadata.learnforge_jobs WHERE id = $1`, id,
	).Scan(
		&job.ID, &job.Status, &job.InputType, &inputFile, &inputTopic,
		&job.Audience, &stepsJSON, &workflowJSON, &courseID, &errorMsg,
		&job.CreatedAt, &job.CompletedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("job not found: %s", id)
		}
		return nil, err
	}

	if inputFile != nil {
		job.InputFile = *inputFile
	}
	if inputTopic != nil {
		job.InputTopic = *inputTopic
	}
	if courseID != nil {
		job.CourseID = *courseID
	}
	if errorMsg != nil {
		job.ErrorMessage = *errorMsg
	}

	if len(workflowJSON) > 0 {
		var wf WorkflowExecution
		if err := json.Unmarshal(workflowJSON, &wf); err == nil {
			job.Workflow = &wf
		}
	}

	if len(stepsJSON) > 0 {
		json.Unmarshal(stepsJSON, &job.Steps)
	}

	return &job, nil
}

// --- Review Tasks ---

// CreateReviewTask creates a human review task in the inbox.
func (s *Store) CreateReviewTask(ctx context.Context, task *ReviewTask) error {
	task.ID = uuid.New().String()
	task.CreatedAt = time.Now().UTC()
	task.Status = "pending"

	var dataJSON []byte
	if task.Data != "" {
		// Store the data string as a JSON value; if it's already valid JSON, use it directly.
		// Otherwise wrap it as a JSON string.
		if json.Valid([]byte(task.Data)) {
			dataJSON = []byte(task.Data)
		} else {
			dataJSON, _ = json.Marshal(task.Data)
		}
	}

	_, err := s.pool.Exec(ctx, `
		INSERT INTO metadata.learnforge_reviews (id, job_id, node_id, type, title, description, status, data, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		task.ID, task.JobID, task.NodeID, task.Type, task.Title,
		nullableString(task.Description), task.Status, dataJSON, task.CreatedAt,
	)
	return err
}

// GetPendingReviews returns all pending review tasks.
func (s *Store) GetPendingReviews(ctx context.Context) ([]ReviewTask, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, job_id, node_id, type, title, description, status, data, created_at
		FROM metadata.learnforge_reviews WHERE status = 'pending'
		ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []ReviewTask
	for rows.Next() {
		var t ReviewTask
		var desc *string
		var dataJSON []byte

		if err := rows.Scan(&t.ID, &t.JobID, &t.NodeID, &t.Type, &t.Title,
			&desc, &t.Status, &dataJSON, &t.CreatedAt); err != nil {
			continue
		}
		if desc != nil {
			t.Description = *desc
		}
		if len(dataJSON) > 0 {
			// Try to unmarshal as a plain string first; if that fails, use raw JSON string.
			var s string
			if err := json.Unmarshal(dataJSON, &s); err == nil {
				t.Data = s
			} else {
				t.Data = string(dataJSON)
			}
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

// CompleteReviewTask marks a review task as completed.
func (s *Store) CompleteReviewTask(ctx context.Context, id string) error {
	now := time.Now().UTC()
	_, err := s.pool.Exec(ctx,
		`UPDATE metadata.learnforge_reviews SET status = 'completed', completed_at = $1 WHERE id = $2`,
		now, id,
	)
	return err
}

// GetReviewTaskByJobAndNode finds a pending review task by job ID and node ID.
func (s *Store) GetReviewTaskByJobAndNode(ctx context.Context, jobID, nodeID string) (*ReviewTask, error) {
	var t ReviewTask
	var desc *string
	var dataJSON []byte

	err := s.pool.QueryRow(ctx, `
		SELECT id, job_id, node_id, type, title, description, status, data, created_at
		FROM metadata.learnforge_reviews WHERE job_id = $1 AND node_id = $2 AND status = 'pending'`,
		jobID, nodeID,
	).Scan(&t.ID, &t.JobID, &t.NodeID, &t.Type, &t.Title, &desc, &t.Status, &dataJSON, &t.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("review task not found for job %s node %s", jobID, nodeID)
		}
		return nil, err
	}

	if desc != nil {
		t.Description = *desc
	}
	if len(dataJSON) > 0 {
		var s string
		if err := json.Unmarshal(dataJSON, &s); err == nil {
			t.Data = s
		} else {
			t.Data = string(dataJSON)
		}
	}
	return &t, nil
}

// --- Courses ---

// SaveCourse stores a completed course.
func (s *Store) SaveCourse(ctx context.Context, c *Course) error {
	c.ID = uuid.New().String()
	courseJSON, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("marshal course: %w", err)
	}

	now := time.Now().UTC()
	_, err = s.pool.Exec(ctx, `
		INSERT INTO metadata.learnforge_courses (id, job_id, title, course_json, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		c.ID, c.JobID, c.Title, courseJSON, now, now,
	)
	return err
}

// GetCourse retrieves a course by ID.
func (s *Store) GetCourse(ctx context.Context, id string) (*Course, error) {
	var courseJSON []byte
	err := s.pool.QueryRow(ctx,
		`SELECT course_json FROM metadata.learnforge_courses WHERE id = $1`, id,
	).Scan(&courseJSON)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("course not found: %s", id)
		}
		return nil, err
	}

	var c Course
	if err := json.Unmarshal(courseJSON, &c); err != nil {
		return nil, fmt.Errorf("unmarshal course: %w", err)
	}
	return &c, nil
}

// UpdateCourse updates a course's JSON content.
func (s *Store) UpdateCourse(ctx context.Context, c *Course) error {
	courseJSON, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("marshal course: %w", err)
	}
	now := time.Now().UTC()
	_, err = s.pool.Exec(ctx,
		`UPDATE metadata.learnforge_courses SET course_json = $1, updated_at = $2 WHERE id = $3`,
		courseJSON, now, c.ID,
	)
	return err
}

// nullableString returns nil for empty strings, or a pointer to the string value.
func nullableString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
