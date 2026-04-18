package learnforge

import "time"

// GenerationJob tracks a course generation request through the workflow pipeline.
type GenerationJob struct {
	ID                string             `json:"id"`
	Status            string             `json:"status"` // pending, processing, waiting_review, completed, failed
	InputType         string             `json:"input_type"` // pdf, image, topic
	InputFile         string             `json:"input_file,omitempty"`
	InputTopic        string             `json:"input_topic,omitempty"`
	Audience          string             `json:"audience"`
	Steps             []ProcessingStep   `json:"steps"`
	Workflow          *WorkflowExecution `json:"workflow,omitempty"`
	CourseID          string             `json:"course_id,omitempty"`
	ErrorMessage      string             `json:"error_message,omitempty"`
	CreatedAt         time.Time          `json:"created_at"`
	CompletedAt       *time.Time         `json:"completed_at,omitempty"`
	MemorixSessionID  string             `json:"-"` // Memorix session ID (not persisted to DB)
	ExecutionID       string             `json:"-"` // workflow_execution ID for DuraDX tracking (not persisted)
}

// --- DuraDX-style Workflow Execution ---

// WorkflowExecution tracks a workflow instance running for a job.
// Mirrors DuraDX workflow execution model: nodes, edges, current position.
type WorkflowExecution struct {
	WorkflowName string         `json:"workflow_name"`
	Status       string         `json:"status"` // running, paused, completed, failed
	Nodes        []WorkflowNode `json:"nodes"`
	Edges        []WorkflowEdge `json:"edges"`
	CurrentNode  string         `json:"current_node"`
	ActionHistory []WorkflowAction `json:"action_history,omitempty"`
}

// WorkflowNode is a single step in the workflow graph.
type WorkflowNode struct {
	ID             string   `json:"id"`
	Type           string   `json:"type"` // ai.generate, ai.vision, human.review, parallel, condition, done
	Label          string   `json:"label"`
	Status         string   `json:"status"` // pending, running, completed, waiting, skipped, failed
	Duration       string   `json:"duration,omitempty"`
	ActionRequired bool     `json:"action_required,omitempty"`
	ActionOptions  []string `json:"action_options,omitempty"`
	Result         string      `json:"result,omitempty"`
	Position       NodePosition `json:"position"`
}

// NodePosition is a 2D coordinate for workflow visualization.
type NodePosition struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// WorkflowEdge connects two workflow nodes.
type WorkflowEdge struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Target string `json:"target"`
	Label  string `json:"label,omitempty"`
}

// WorkflowAction records a human action on a workflow node.
type WorkflowAction struct {
	NodeID    string    `json:"node_id"`
	Action    string    `json:"action"` // approve, reject, modify
	Note      string    `json:"note,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// ActionRequest is the payload for a human review action.
type ActionRequest struct {
	Action string `json:"action"` // approve, reject
	Note   string `json:"note,omitempty"`
	NodeID string `json:"node_id,omitempty"`
}

// ReviewTask represents a pending human review task (inbox item).
type ReviewTask struct {
	ID          string    `json:"id"`
	JobID       string    `json:"job_id"`
	NodeID      string    `json:"node_id"`
	Type        string    `json:"type"` // outline_review, content_review
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"` // pending, completed
	Data        string    `json:"data,omitempty"` // JSON payload (e.g., outline to review)
	CreatedAt   time.Time `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// ProcessingStep tracks a single pipeline step.
type ProcessingStep struct {
	Name      string `json:"name"`
	Status    string `json:"status"` // pending, running, completed, failed
	Message   string `json:"message,omitempty"`
	StartedAt string `json:"started_at,omitempty"`
	EndedAt   string `json:"ended_at,omitempty"`
	Duration  string `json:"duration,omitempty"`
	Error     string `json:"error,omitempty"`
}

// Course is the complete generated course output.
type Course struct {
	ID                       string    `json:"id"`
	JobID                    string    `json:"job_id"`
	Title                    string    `json:"title"`
	Description              string    `json:"description"`
	Language                 string    `json:"language"`
	SourceDocument           string    `json:"source_document,omitempty"`
	GeneratedAt              time.Time `json:"generated_at"`
	TotalLessons             int       `json:"total_lessons"`
	EstimatedDurationMinutes int       `json:"estimated_duration_minutes"`
	Lessons                  []Lesson  `json:"lessons"`
	Glossary                 []Term    `json:"glossary"`
	OverallSummary           string    `json:"overall_summary"`
	IntroVideoURL            string    `json:"intro_video_url,omitempty"` // Vertex Veo cinematic intro
	IntroVideoPrompt         string    `json:"intro_video_prompt,omitempty"`
}

// Lesson is a single micro-learning lesson within a course.
type Lesson struct {
	Index         int          `json:"index"`
	Title         string       `json:"title"`
	Objectives    []string     `json:"objectives"`
	Content       string       `json:"content"` // Markdown
	KeyTakeaways  []string     `json:"key_takeaways"`
	PracticalTip  string       `json:"practical_tip"`
	Quiz          Quiz         `json:"quiz"`
	Summary       string       `json:"summary"`
	Illustration  *Illustration `json:"illustration,omitempty"`
	AudioURL      string       `json:"audio_url,omitempty"`
}

// Quiz contains assessment questions for a lesson.
type Quiz struct {
	MCQ       []MCQuestion       `json:"mcq"`
	TrueFalse []TrueFalseQuestion `json:"true_false"`
	FillBlank []FillBlankQuestion `json:"fill_blank"`
}

// MCQuestion is a multiple-choice question.
type MCQuestion struct {
	Question    string   `json:"question"`
	Options     []string `json:"options"`
	Answer      string   `json:"answer"`
	Explanation string   `json:"explanation"`
}

// TrueFalseQuestion is a true/false question.
type TrueFalseQuestion struct {
	Statement   string `json:"statement"`
	Answer      bool   `json:"answer"`
	Explanation string `json:"explanation"`
}

// FillBlankQuestion is a fill-in-the-blank question.
type FillBlankQuestion struct {
	Sentence string `json:"sentence"`
	Answer   string `json:"answer"`
}

// Term is a glossary entry with bilingual Vietnamese/English.
type Term struct {
	TermVN     string `json:"term"`
	TermEN     string `json:"term_en"`
	Definition string `json:"definition"`
}

// Illustration holds an AI-generated image for a lesson.
type Illustration struct {
	URL     string `json:"url"`
	AltText string `json:"alt_text"`
	Prompt  string `json:"prompt,omitempty"`
}

// --- Pipeline internal types ---

// OutlineResult is the Qwen output for course structure generation.
type OutlineResult struct {
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Lessons     []OutlineLesson `json:"lessons"`
}

// OutlineLesson is a lesson in the outline.
type OutlineLesson struct {
	Title      string   `json:"title"`
	Objectives []string `json:"objectives"`
	KeyPoints  []string `json:"key_points"`
}

// LessonResult is the Qwen output for a single lesson.
type LessonResult struct {
	Title        string   `json:"title"`
	Content      string   `json:"content"`
	KeyTakeaways []string `json:"key_takeaways"`
	PracticalTip string   `json:"practical_tip"`
}

// QuizResult is the Qwen output for quiz generation.
type QuizResult struct {
	Lessons []LessonQuiz `json:"lessons"`
}

// LessonQuiz holds quiz questions for one lesson.
type LessonQuiz struct {
	LessonIndex int                 `json:"lesson_index"`
	MCQ         []MCQuestion        `json:"mcq"`
	TrueFalse   []TrueFalseQuestion `json:"true_false"`
	FillBlank   []FillBlankQuestion `json:"fill_blank"`
}

// GlossaryResult is the Qwen output for glossary generation.
type GlossaryResult struct {
	Terms []Term `json:"terms"`
}

// SummaryResult is the Qwen output for summary generation.
type SummaryResult struct {
	LessonSummaries []string `json:"lesson_summaries"`
	OverallSummary  string   `json:"overall_summary"`
}
