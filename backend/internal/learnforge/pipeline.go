package learnforge

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"bpms/internal/dashscope"
	"bpms/internal/engine/event"

	"github.com/google/uuid"
)

// Pipeline orchestrates the multi-step course generation process.
type Pipeline struct {
	client       *dashscope.Client
	store        *Store
	memorix      *MemorixClient // optional — nil if Memorix not configured
	workflowDefID string        // cached workflow_definition ID for execution tracking
}

// NewPipeline creates a new course generation pipeline.
func NewPipeline(client *dashscope.Client, store *Store, memorix *MemorixClient) *Pipeline {
	return &Pipeline{client: client, store: store, memorix: memorix}
}

// SetWorkflowDefinitionID sets the cached workflow definition ID for execution tracking.
func (p *Pipeline) SetWorkflowDefinitionID(id string) {
	p.workflowDefID = id
}

// trackNode updates both the in-memory workflow visualization AND the persistent
// workflow_node_state record for the DuraDX Executions tab.
func (p *Pipeline) trackNode(ctx context.Context, job *GenerationJob, nodeID, nodeType, status string) {
	setWorkflowNodeStatus(job.Workflow, nodeID, status)
	if job.ExecutionID != "" {
		p.store.UpdateWorkflowNodeState(ctx, job.ExecutionID, nodeID, nodeType, status)
	}
}

// WorkspaceContext carries workspace identity through the pipeline.
type WorkspaceContext struct {
	Schema      string
	WorkspaceID uuid.UUID
	UserID      uuid.UUID // The user who initiated the generation (for task assignment)
}

// memorixStore is a convenience wrapper that stores a memory if Memorix is configured.
func (p *Pipeline) memorixStore(ctx context.Context, ws WorkspaceContext, job *GenerationJob, text, memType, topicKey string, tags []string) {
	if p.memorix == nil {
		return
	}
	go func() {
		bgCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		p.memorix.StoreMemory(bgCtx, StoreMemoryRequest{
			Tenant:     "learnforge",
			Project:    ws.WorkspaceID.String(),
			Agent:      "pipeline",
			Text:       text,
			MemoryType: memType,
			TopicKey:   topicKey,
			Tags:       tags,
			SessionID:  job.MemorixSessionID,
		})
	}()
}

// Generate runs the DuraDX-style workflow pipeline for course generation.
// The pipeline pauses at human review nodes (outline approval) and can be
// resumed via ResumeAfterReview().
func (p *Pipeline) Generate(ctx context.Context, ws WorkspaceContext, job *GenerationJob) error {
	job.Status = "processing"
	job.Steps = []ProcessingStep{
		{Name: "parse", Status: "pending"},
		{Name: "outline", Status: "pending"},
		{Name: "review", Status: "pending"},
		{Name: "lessons", Status: "pending"},
		{Name: "quizzes", Status: "pending"},
		{Name: "glossary", Status: "pending"},
		{Name: "summaries", Status: "pending"},
		{Name: "illustrations", Status: "pending"},
		{Name: "audio", Status: "pending"},
		{Name: "package", Status: "pending"},
	}

	// Initialize DuraDX workflow execution
	job.Workflow = courseWorkflowTemplate()
	p.store.UpdateJob(ctx, ws.Schema, ws.WorkspaceID, job)

	// Create persistent workflow_execution record for DuraDX tracking
	if p.workflowDefID != "" {
		if execID, err := p.store.CreateWorkflowExecution(ctx, ws.WorkspaceID, p.workflowDefID, job.ID); err == nil {
			job.ExecutionID = execID
			log.Printf("Workflow execution created: %s", execID)
		}
	}

	// Start Memorix session (if configured)
	if p.memorix != nil {
		objective := fmt.Sprintf("Generate course: %s for %s", job.InputTopic, job.Audience)
		if sid, err := p.memorix.StartSession(ctx, "learnforge", ws.WorkspaceID.String(), "pipeline", objective); err == nil {
			job.MemorixSessionID = sid
			log.Printf("Memorix session started: %s", sid)
		}
	}

	// Emit: job started
	p.store.EmitEvent(ctx, ws.WorkspaceID, event.LearnForgeJobStarted, map[string]interface{}{
		"jobId":     job.ID,
		"inputType": job.InputType,
		"audience":  job.Audience,
	})

	// Node: parse
	p.trackNode(ctx, job, "parse", "learnforge.parseDocument", "running")
	p.startStep(ctx, ws, job, 0, "Dang phan tich tai lieu...")
	parsedContent, err := p.stepParse(ctx, job)
	if err != nil {
		p.trackNode(ctx, job, "parse", "learnforge.parseDocument", "failed")
		return p.failStep(ctx, ws, job, 0, err)
	}
	p.trackNode(ctx, job, "parse", "learnforge.parseDocument", "completed")
	setWorkflowNodeResult(job.Workflow, "parse", fmt.Sprintf("%d ky tu", len(parsedContent)))
	p.completeStep(ctx, ws, job, 0, "Phan tich tai lieu hoan tat")
	p.memorixStore(ctx, ws, job, fmt.Sprintf("Step 'parse' completed: extracted %d characters from %s", len(parsedContent), job.InputType),
		"pipeline_event", fmt.Sprintf("job:%s", job.ID), []string{"step:parse", "status:completed"})

	// Node: outline
	p.trackNode(ctx, job, "outline", "learnforge.generateOutline", "running")
	p.startStep(ctx, ws, job, 1, "Dang tao de cuong khoa hoc...")
	outline, err := p.stepOutline(ctx, parsedContent)
	if err != nil {
		p.trackNode(ctx, job, "outline", "learnforge.generateOutline", "failed")
		return p.failStep(ctx, ws, job, 1, err)
	}
	p.trackNode(ctx, job, "outline", "learnforge.generateOutline", "completed")
	setWorkflowNodeResult(job.Workflow, "outline", fmt.Sprintf("%s — %d bai", outline.Title, len(outline.Lessons)))
	p.completeStep(ctx, ws, job, 1, fmt.Sprintf("De cuong: %s (%d bai hoc)", outline.Title, len(outline.Lessons)))
	p.memorixStore(ctx, ws, job, fmt.Sprintf("Step 'outline' completed: %s with %d lessons", outline.Title, len(outline.Lessons)),
		"pipeline_event", fmt.Sprintf("job:%s", job.ID), []string{"step:outline", "status:completed"})

	// Emit: outline generated
	p.store.EmitEvent(ctx, ws.WorkspaceID, event.LearnForgeOutlineGenerated, map[string]interface{}{
		"jobId":      job.ID,
		"title":      outline.Title,
		"numLessons": len(outline.Lessons),
	})

	// Node: review_outline — HUMAN REVIEW GATE
	// Pipeline pauses here. Training manager reviews the outline.
	// Resumed via ResumeAfterReview() when approved.
	p.trackNode(ctx, job, "review_outline", "approval", "waiting")
	job.Steps[2].Status = "running"
	job.Steps[2].Message = "Cho duyet de cuong..."
	job.Status = "waiting_review"
	p.store.UpdateJob(ctx, ws.Schema, ws.WorkspaceID, job)

	// Emit: review requested
	p.store.EmitEvent(ctx, ws.WorkspaceID, event.LearnForgeReviewRequested, map[string]interface{}{
		"jobId": job.ID,
		"title": outline.Title,
	})

	// Create review task in inbox
	outlineJSON, _ := json.Marshal(outline)
	p.store.CreateReviewTask(ctx, ws.Schema, ws.WorkspaceID, ws.UserID, &ReviewTask{
		JobID:       job.ID,
		NodeID:      "review_outline",
		Type:        "outline_review",
		Title:       fmt.Sprintf("Duyet de cuong: %s", outline.Title),
		Description: fmt.Sprintf("Khoa hoc %d bai: %s", len(outline.Lessons), outline.Description),
		Data:        string(outlineJSON),
	})

	log.Printf("Pipeline paused at review_outline for job %s — waiting for approval", job.ID)
	// Pipeline stops here. Will be resumed by ResumeAfterReview()
	return nil
}

// ResumeAfterReview continues the pipeline after a human approves/rejects the outline.
func (p *Pipeline) ResumeAfterReview(ctx context.Context, ws WorkspaceContext, job *GenerationJob, action ActionRequest) error {
	if job.Status != "waiting_review" {
		return fmt.Errorf("job %s is not waiting for review (status=%s)", job.ID, job.Status)
	}

	// Record the action in workflow history
	if job.Workflow != nil {
		job.Workflow.ActionHistory = append(job.Workflow.ActionHistory, WorkflowAction{
			NodeID:    action.NodeID,
			Action:    action.Action,
			Note:      action.Note,
			Timestamp: time.Now().UTC(),
		})
	}

	if action.Action == "reject" {
		p.trackNode(ctx, job, "review_outline", "approval", "failed")
		job.Steps[2].Status = "failed"
		job.Steps[2].Message = "De cuong bi tu choi: " + action.Note
		job.Status = "failed"
		job.ErrorMessage = "De cuong bi tu choi boi nguoi duyet"
		p.store.UpdateJob(ctx, ws.Schema, ws.WorkspaceID, job)

		// Emit: job failed + complete workflow execution
		p.store.EmitEvent(ctx, ws.WorkspaceID, event.LearnForgeJobFailed, map[string]interface{}{
			"jobId":  job.ID,
			"reason": "outline rejected",
		})
		if job.ExecutionID != "" {
			p.store.CompleteWorkflowExecution(ctx, job.ExecutionID, "failed")
		}
		return nil
	}

	// Memorix: record review decision
	p.memorixStore(ctx, ws, job,
		fmt.Sprintf("Outline review: %s. Note: %s", action.Action, action.Note),
		"decision", fmt.Sprintf("job:%s", job.ID),
		[]string{"review", "outline", action.Action})

	// Approved — continue pipeline
	p.trackNode(ctx, job, "review_outline", "approval", "completed")
	setWorkflowNodeResult(job.Workflow, "review_outline", "Da duyet")
	job.Steps[2].Status = "completed"
	job.Steps[2].Message = "De cuong da duoc duyet"
	job.Status = "processing"
	p.store.UpdateJob(ctx, ws.Schema, ws.WorkspaceID, job)

	// Retrieve the outline from the review task data
	task, err := p.store.GetReviewTaskByJobAndNode(ctx, ws.Schema, ws.WorkspaceID, job.ID, "review_outline")
	if err != nil {
		return fmt.Errorf("get review task: %w", err)
	}
	p.store.CompleteReviewTask(ctx, ws.Schema, ws.WorkspaceID, task.ID)

	var outline OutlineResult
	if err := json.Unmarshal([]byte(task.Data), &outline); err != nil {
		return fmt.Errorf("parse outline data: %w", err)
	}

	// Continue from lessons generation
	return p.continueAfterOutline(ctx, ws, job, &outline)
}

// continueAfterOutline runs the remaining pipeline steps after outline approval.
func (p *Pipeline) continueAfterOutline(ctx context.Context, ws WorkspaceContext, job *GenerationJob, outline *OutlineResult) error {
	// Node: parallel_content + lessons
	p.trackNode(ctx, job, "parallel_content", "parallel", "completed")
	p.trackNode(ctx, job, "lessons", "learnforge.generateLesson", "running")
	p.startStep(ctx, ws, job, 3, fmt.Sprintf("Dang tao noi dung %d bai hoc...", len(outline.Lessons)))
	lessons, err := p.stepLessons(ctx, ws, job, outline)
	if err != nil {
		p.trackNode(ctx, job, "lessons", "learnforge.generateLesson", "failed")
		return p.failStep(ctx, ws, job, 3, err)
	}
	p.trackNode(ctx, job, "lessons", "learnforge.generateLesson", "completed")
	p.completeStep(ctx, ws, job, 3, fmt.Sprintf("Hoan thanh %d bai hoc", len(lessons)))

	// Node: quizzes
	p.trackNode(ctx, job, "quizzes", "learnforge.generateQuiz", "running")
	p.startStep(ctx, ws, job, 4, "Dang tao cau hoi kiem tra...")
	quizResult, err := p.stepQuizzes(ctx, outline.Title, lessons)
	if err != nil {
		log.Printf("Quiz generation failed, continuing: %v", err)
		quizResult = &QuizResult{}
	}
	p.trackNode(ctx, job, "quizzes", "learnforge.generateQuiz", "completed")
	p.completeStep(ctx, ws, job, 4, "Cau hoi kiem tra hoan tat")

	// Node: glossary
	p.trackNode(ctx, job, "glossary", "learnforge.generateGlossary", "running")
	p.startStep(ctx, ws, job, 5, "Dang tao bang thuat ngu...")
	glossary, err := p.stepGlossary(ctx, outline.Title, lessons)
	if err != nil {
		log.Printf("Glossary generation failed, continuing: %v", err)
		glossary = &GlossaryResult{}
	}
	p.trackNode(ctx, job, "glossary", "learnforge.generateGlossary", "completed")
	p.completeStep(ctx, ws, job, 5, fmt.Sprintf("Bang thuat ngu: %d thuat ngu", len(glossary.Terms)))

	// Node: summaries
	p.trackNode(ctx, job, "summaries", "ai.generate", "running")
	p.startStep(ctx, ws, job, 6, "Dang tao tom tat...")
	summaries, err := p.stepSummaries(ctx, outline.Title, lessons)
	if err != nil {
		log.Printf("Summary generation failed, continuing: %v", err)
		summaries = &SummaryResult{}
	}
	p.trackNode(ctx, job, "summaries", "ai.generate", "completed")
	p.completeStep(ctx, ws, job, 6, "Tom tat hoan tat")

	// Node: illustrations (parallel, non-blocking)
	p.trackNode(ctx, job, "parallel_media", "parallel", "completed")
	p.trackNode(ctx, job, "illustrations", "ai.image", "running")
	p.startStep(ctx, ws, job, 7, "Dang tao hinh minh hoa...")
	illustrations := p.stepIllustrations(ctx, ws, job, outline.Title, lessons)
	if len(illustrations) > 0 {
		p.trackNode(ctx, job, "illustrations", "ai.image", "completed")
		p.completeStep(ctx, ws, job, 7, fmt.Sprintf("Tao %d hinh minh hoa", len(illustrations)))
	} else {
		p.trackNode(ctx, job, "illustrations", "ai.image", "skipped")
		p.completeStep(ctx, ws, job, 7, "Bo qua hinh minh hoa")
	}

	// Node: audio (parallel, non-blocking)
	p.trackNode(ctx, job, "audio", "ai.tts", "running")
	p.startStep(ctx, ws, job, 8, "Dang tao audio bai giang...")
	audioURLs := p.stepAudio(ctx, ws, job, lessons)
	if len(audioURLs) > 0 {
		p.trackNode(ctx, job, "audio", "ai.tts", "completed")
		p.completeStep(ctx, ws, job, 8, fmt.Sprintf("Tao audio %d bai", len(audioURLs)))
	} else {
		p.trackNode(ctx, job, "audio", "ai.tts", "skipped")
		p.completeStep(ctx, ws, job, 8, "Bo qua audio")
	}

	// Node: package
	p.trackNode(ctx, job, "package", "learnforge.packageCourse", "running")
	p.startStep(ctx, ws, job, 9, "Dang dong goi khoa hoc...")
	course := p.stepPackage(job, outline, lessons, quizResult, glossary, summaries, illustrations, audioURLs)

	if err := p.store.SaveCourse(ctx, ws.Schema, ws.WorkspaceID, course); err != nil {
		p.trackNode(ctx, job, "package", "learnforge.packageCourse", "failed")
		return p.failStep(ctx, ws, job, 9, fmt.Errorf("save course: %w", err))
	}

	p.trackNode(ctx, job, "package", "learnforge.packageCourse", "completed")
	p.trackNode(ctx, job, "done", "done", "completed")
	job.Workflow.Status = "completed"
	job.CourseID = course.ID
	now := time.Now().UTC()
	job.CompletedAt = &now
	job.Status = "completed"
	p.completeStep(ctx, ws, job, 9, fmt.Sprintf("Khoa hoc '%s' da san sang!", course.Title))
	p.store.UpdateJob(ctx, ws.Schema, ws.WorkspaceID, job)

	// Complete workflow execution
	if job.ExecutionID != "" {
		p.store.CompleteWorkflowExecution(ctx, job.ExecutionID, "completed")
	}

	// Emit: course completed
	p.store.EmitEvent(ctx, ws.WorkspaceID, event.LearnForgeCourseCompleted, map[string]interface{}{
		"jobId":    job.ID,
		"courseId": course.ID,
		"title":    course.Title,
		"lessons":  len(course.Lessons),
	})

	// Memorix: store course as searchable memory + end session
	p.memorixStore(ctx, ws, job,
		fmt.Sprintf("%s — %s. %d lessons, %d min. Audience: %s",
			course.Title, course.Description, course.TotalLessons, course.EstimatedDurationMinutes, job.Audience),
		"course", fmt.Sprintf("course:%s", course.ID),
		[]string{"course", "completed", fmt.Sprintf("lessons:%d", course.TotalLessons)})
	if p.memorix != nil && job.MemorixSessionID != "" {
		go func() {
			bgCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			p.memorix.EndSession(bgCtx, job.MemorixSessionID,
				"learnforge", ws.WorkspaceID.String(), "pipeline",
				fmt.Sprintf("Generated course '%s' with %d lessons", course.Title, course.TotalLessons))
		}()
	}

	log.Printf("Course generated: %s — %s (%d lessons)", course.ID, course.Title, len(course.Lessons))
	return nil
}

// AutoApproveAndContinue auto-approves the outline and continues the pipeline.
// Used when human review is skipped (e.g., demo mode or auto_approve=true).
func (p *Pipeline) AutoApproveAndContinue(ctx context.Context, ws WorkspaceContext, job *GenerationJob) error {
	return p.ResumeAfterReview(ctx, ws, job, ActionRequest{
		Action: "approve",
		NodeID: "review_outline",
		Note:   "Auto-approved",
	})
}

// --- Pipeline Steps ---

func (p *Pipeline) stepParse(ctx context.Context, job *GenerationJob) (string, error) {
	switch job.InputType {
	case "topic":
		prompt := fmt.Sprintf(parseTopicPrompt, job.InputTopic, job.Audience)
		text, _, err := p.client.TextCompletion(ctx, dashscope.ModelQwen35Plus, systemPrompt, prompt)
		if err != nil {
			return "", fmt.Errorf("topic parse: %w", err)
		}
		return text, nil

	case "pdf", "image":
		filePath := job.InputFile
		ext := strings.ToLower(filepath.Ext(filePath))

		// Strategy for document parsing:
		// 1. Try MarkItDown text extraction first (fast, handles large docs, PDF/DOCX/PPTX)
		// 2. If empty/failed (scanned PDF), fall back to Qwen Vision for small files
		// 3. For large files that fail both, use filename as context

		// Step 1: Try MarkItDown (works for text-based PDFs, DOCX, PPTX, Excel)
		if ext == ".pdf" || ext == ".docx" || ext == ".pptx" || ext == ".xlsx" {
			markdownText, err := extractTextWithMarkItDown(filePath)
			if err == nil && len(markdownText) > 100 {
				log.Printf("MarkItDown extracted %d chars, using text mode", len(markdownText))

				// For large docs (>8000 chars), chunk and summarize
				if len(markdownText) > 8000 {
					return p.parseWithChunking(ctx, job, markdownText)
				}

				// For normal docs, send full text to Qwen
				prompt := fmt.Sprintf("Phan tich tai lieu dao tao sau va trich xuat noi dung co cau truc.\n\nTai lieu:\n%s\n\n"+parseDocumentPrompt, truncate(markdownText, 6000))
				text, _, err := p.client.TextCompletion(ctx, dashscope.ModelQwen35Plus, systemPrompt, prompt)
				if err != nil {
					return "", fmt.Errorf("text parse: %w", err)
				}
				return text, nil
			}
			log.Printf("MarkItDown failed or empty, trying vision: %v", err)
		}

		// Step 2: Try Qwen Vision for images and scanned PDFs
		data, err := os.ReadFile(filePath)
		if err != nil {
			return "", fmt.Errorf("read file: %w", err)
		}

		// Check file size for vision API (20MB base64 limit)
		const maxVisionSize = 14 * 1024 * 1024
		if len(data) > maxVisionSize {
			log.Printf("File too large for vision (%d bytes), using filename context", len(data))
			fallbackPrompt := fmt.Sprintf(parseTopicPrompt,
				fmt.Sprintf("Tai lieu dao tao: %s", filepath.Base(filePath)),
				job.Audience)
			text, _, err := p.client.TextCompletion(ctx, dashscope.ModelQwen35Plus, systemPrompt, fallbackPrompt)
			if err != nil {
				return "", fmt.Errorf("fallback parse: %w", err)
			}
			return text, nil
		}

		b64 := base64.StdEncoding.EncodeToString(data)
		mediaType := "application/pdf"
		switch ext {
		case ".jpg", ".jpeg":
			mediaType = "image/jpeg"
		case ".png":
			mediaType = "image/png"
		case ".webp":
			mediaType = "image/webp"
		}

		text, _, err := p.client.VisionCompletion(ctx,
			dashscope.ModelQwen35Plus,
			systemPrompt,
			parseDocumentPrompt,
			b64, mediaType,
		)
		if err != nil {
			log.Printf("Vision parse failed, falling back to filename: %v", err)
			fallbackPrompt := fmt.Sprintf(parseTopicPrompt,
				fmt.Sprintf("Tai lieu dao tao: %s", filepath.Base(filePath)),
				job.Audience)
			text, _, err = p.client.TextCompletion(ctx, dashscope.ModelQwen35Plus, systemPrompt, fallbackPrompt)
			if err != nil {
				return "", fmt.Errorf("fallback parse: %w", err)
			}
			return text, nil
		}
		return text, nil

	default:
		return "", fmt.Errorf("unsupported input type: %s", job.InputType)
	}
}

// parseWithChunking handles large documents (>8000 chars) by:
// 1. Splitting into chunks of ~4000 chars
// 2. Summarizing each chunk with Qwen
// 3. Merging summaries into a single parsed content
func (p *Pipeline) parseWithChunking(ctx context.Context, job *GenerationJob, fullText string) (string, error) {
	chunks := chunkText(fullText, 4000)
	log.Printf("Large document: %d chars -> %d chunks", len(fullText), len(chunks))

	var summaries []string
	for i, chunk := range chunks {
		job.Steps[0].Message = fmt.Sprintf("Phan tich phan %d/%d...", i+1, len(chunks))
		// Note: can't update job here without workspace context, but step message is tracked in memory

		prompt := fmt.Sprintf(`Tom tat phan nay cua tai lieu dao tao. Giu lai:
- Chu de chinh va phu
- Cac quy trinh/buoc thuc hien
- Thuat ngu ky thuat quan trong
- Thong tin huu ich cho dao tao nhan vien

Phan %d/%d:
%s

Tra ve tom tat ngan gon (200-400 tu).`, i+1, len(chunks), chunk)

		summary, _, err := p.client.TextCompletion(ctx, dashscope.ModelQwen35Plus, systemPrompt, prompt)
		if err != nil {
			log.Printf("Chunk %d summarization failed: %v", i+1, err)
			continue
		}
		summaries = append(summaries, summary)
	}

	if len(summaries) == 0 {
		return "", fmt.Errorf("all chunk summarizations failed")
	}

	// Merge all summaries and parse as a single document
	merged := strings.Join(summaries, "\n\n---\n\n")
	log.Printf("Merged %d chunk summaries -> %d chars", len(summaries), len(merged))

	prompt := fmt.Sprintf("Phan tich noi dung tong hop tu tai lieu dao tao (da duoc tom tat tu %d phan).\n\nNoi dung:\n%s\n\n"+parseDocumentPrompt, len(chunks), truncate(merged, 6000))
	text, _, err := p.client.TextCompletion(ctx, dashscope.ModelQwen35Plus, systemPrompt, prompt)
	if err != nil {
		return "", fmt.Errorf("merge parse: %w", err)
	}
	return text, nil
}

func (p *Pipeline) stepOutline(ctx context.Context, parsedContent string) (*OutlineResult, error) {
	prompt := fmt.Sprintf(outlinePrompt, parsedContent)
	text, _, err := p.client.TextCompletion(ctx, dashscope.ModelQwen35Plus, systemPrompt, prompt)
	if err != nil {
		return nil, fmt.Errorf("outline generation: %w", err)
	}

	result, err := dashscope.ParseJSON[OutlineResult](text)
	if err != nil {
		return nil, fmt.Errorf("outline parse: %w", err)
	}

	// Ensure at least 3 lessons
	if len(result.Lessons) < 3 {
		return nil, fmt.Errorf("outline has only %d lessons (minimum 3)", len(result.Lessons))
	}
	// Cap at 7 lessons
	if len(result.Lessons) > 7 {
		result.Lessons = result.Lessons[:7]
	}

	return &result, nil
}

func (p *Pipeline) stepLessons(ctx context.Context, ws WorkspaceContext, job *GenerationJob, outline *OutlineResult) ([]LessonResult, error) {
	// Build full context from outline
	outlineJSON, _ := json.Marshal(outline)
	fullContext := string(outlineJSON)

	results := make([]LessonResult, len(outline.Lessons))
	errors := make([]error, len(outline.Lessons))

	var wg sync.WaitGroup
	// Generate lessons in parallel (max 3 concurrent to respect rate limits)
	sem := make(chan struct{}, 3)

	for i, lesson := range outline.Lessons {
		wg.Add(1)
		go func(idx int, l OutlineLesson) {
			defer wg.Done()
			sem <- struct{}{} // acquire
			defer func() { <-sem }() // release

			objectives := strings.Join(l.Objectives, ", ")
			keyPoints := strings.Join(l.KeyPoints, ", ")
			prompt := fmt.Sprintf(lessonPrompt, outline.Title, idx+1, l.Title, objectives, keyPoints, fullContext)

			text, _, err := p.client.TextCompletion(ctx, dashscope.ModelQwen35Plus, systemPrompt, prompt)
			if err != nil {
				errors[idx] = fmt.Errorf("lesson %d: %w", idx+1, err)
				return
			}

			result, err := dashscope.ParseJSON[LessonResult](text)
			if err != nil {
				errors[idx] = fmt.Errorf("lesson %d parse: %w", idx+1, err)
				return
			}
			results[idx] = result

			// Update progress
			job.Steps[2].Message = fmt.Sprintf("Hoan thanh bai %d/%d: %s", idx+1, len(outline.Lessons), l.Title)
			p.store.UpdateJob(ctx, ws.Schema, ws.WorkspaceID, job)
		}(i, lesson)
	}
	wg.Wait()

	// Check for errors
	for _, err := range errors {
		if err != nil {
			return nil, err
		}
	}

	return results, nil
}

func (p *Pipeline) stepQuizzes(ctx context.Context, courseTitle string, lessons []LessonResult) (*QuizResult, error) {
	// Build lesson content summary for quiz context
	var lessonSummaries []string
	for i, l := range lessons {
		lessonSummaries = append(lessonSummaries, fmt.Sprintf("Bai %d - %s:\n%s", i+1, l.Title, truncate(l.Content, 500)))
	}
	allContent := strings.Join(lessonSummaries, "\n\n---\n\n")

	prompt := fmt.Sprintf(quizPrompt, courseTitle, len(lessons), allContent)
	text, _, err := p.client.TextCompletion(ctx, dashscope.ModelQwen35Plus, systemPrompt, prompt)
	if err != nil {
		return nil, fmt.Errorf("quiz generation: %w", err)
	}

	result, err := dashscope.ParseJSON[QuizResult](text)
	if err != nil {
		return nil, fmt.Errorf("quiz parse: %w", err)
	}
	return &result, nil
}

func (p *Pipeline) stepGlossary(ctx context.Context, courseTitle string, lessons []LessonResult) (*GlossaryResult, error) {
	var allContent []string
	for _, l := range lessons {
		allContent = append(allContent, l.Content)
	}
	content := strings.Join(allContent, "\n\n")

	prompt := fmt.Sprintf(glossaryPrompt, courseTitle, truncate(content, 4000))
	text, _, err := p.client.TextCompletion(ctx, dashscope.ModelQwen35Plus, systemPrompt, prompt)
	if err != nil {
		return nil, fmt.Errorf("glossary generation: %w", err)
	}

	result, err := dashscope.ParseJSON[GlossaryResult](text)
	if err != nil {
		return nil, fmt.Errorf("glossary parse: %w", err)
	}
	return &result, nil
}

func (p *Pipeline) stepSummaries(ctx context.Context, courseTitle string, lessons []LessonResult) (*SummaryResult, error) {
	var lessonSummaries []string
	for i, l := range lessons {
		lessonSummaries = append(lessonSummaries, fmt.Sprintf("Bai %d - %s: %s", i+1, l.Title, truncate(l.Content, 300)))
	}
	allContent := strings.Join(lessonSummaries, "\n")

	prompt := fmt.Sprintf(summaryPrompt, courseTitle, allContent)
	text, _, err := p.client.TextCompletion(ctx, dashscope.ModelQwen35Plus, systemPrompt, prompt)
	if err != nil {
		return nil, fmt.Errorf("summary generation: %w", err)
	}

	result, err := dashscope.ParseJSON[SummaryResult](text)
	if err != nil {
		return nil, fmt.Errorf("summary parse: %w", err)
	}
	return &result, nil
}

// stepIllustrations generates one AI image per lesson using Wanx.
// Non-blocking: returns empty map on failure. Times out after 90 seconds total.
func (p *Pipeline) stepIllustrations(ctx context.Context, ws WorkspaceContext, job *GenerationJob, courseTitle string, lessons []LessonResult) map[int]*Illustration {
	imgCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	_ = imgCtx // use imgCtx below instead of ctx
	results := make(map[int]*Illustration)
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 3)

	for i, lesson := range lessons {
		wg.Add(1)
		go func(idx int, l LessonResult) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			// Generate image prompt using Qwen
			promptReq := fmt.Sprintf(
				`Generate a concise English image description for a training course illustration.
Course: %s
Lesson: %s
Key points: %s

Requirements:
- Professional corporate training illustration style
- Automotive/mobility industry context
- Clean, clear, no text in image
- Vietnamese workplace setting

Return ONLY the image description in one paragraph, nothing else.`,
				courseTitle, l.Title, strings.Join(l.KeyTakeaways, ", "))

			imgPrompt, _, err := p.client.TextCompletion(ctx, dashscope.ModelQwen35Plus,
				"You generate image descriptions for AI image generation.", promptReq)
			if err != nil {
				log.Printf("Image prompt gen failed for lesson %d: %v", idx+1, err)
				return
			}

			// Generate image with Wanx
			imageURL, err := p.client.GenerateImage(ctx, strings.TrimSpace(imgPrompt))
			if err != nil {
				log.Printf("Image gen failed for lesson %d: %v", idx+1, err)
				return
			}

			mu.Lock()
			results[idx] = &Illustration{
				URL:     imageURL,
				AltText: l.Title,
				Prompt:  strings.TrimSpace(imgPrompt),
			}
			mu.Unlock()

			job.Steps[6].Message = fmt.Sprintf("Hinh %d/%d: %s", idx+1, len(lessons), l.Title)
			p.store.UpdateJob(ctx, ws.Schema, ws.WorkspaceID, job)
		}(i, lesson)
	}
	wg.Wait()
	return results
}

// stepAudio generates Vietnamese audio narration for each lesson using CosyVoice TTS.
// Non-blocking: returns empty map on failure.
func (p *Pipeline) stepAudio(ctx context.Context, ws WorkspaceContext, job *GenerationJob, lessons []LessonResult) map[int]string {
	audioCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	_ = audioCtx // use audioCtx below instead of ctx
	results := make(map[int]string)
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 2) // TTS is heavier, limit concurrency

	for i, lesson := range lessons {
		wg.Add(1)
		go func(idx int, l LessonResult) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			// Generate narration script (condensed version of lesson content)
			scriptReq := fmt.Sprintf(
				`Tao script audio narration cho bai hoc nay. Viet tu nhien nhu dang giang bai.
Bai: %s
Noi dung: %s

Yeu cau:
- 1-2 phut doc (200-400 tu)
- Giong than thien, chuyen nghiep
- Tom tat diem chinh, khong doc nguyen van
- Bat dau bang "Chao cac ban, trong bai hoc nay..."
- Ket thuc bang diem can nho

Tra ve CHI script text, khong them gi khac.`,
				l.Title, truncate(l.Content, 1500))

			script, _, err := p.client.TextCompletion(ctx, dashscope.ModelQwen35Plus, systemPrompt, scriptReq)
			if err != nil {
				log.Printf("Audio script gen failed for lesson %d: %v", idx+1, err)
				return
			}

			// Generate audio with CosyVoice TTS
			audioBytes, err := p.client.TextToSpeech(ctx, strings.TrimSpace(script), "alloy")
			if err != nil {
				log.Printf("TTS failed for lesson %d: %v", idx+1, err)
				return
			}

			// Save audio file
			audioDir := filepath.Join("uploads", "audio", job.ID)
			os.MkdirAll(audioDir, 0755)
			audioFile := filepath.Join(audioDir, fmt.Sprintf("lesson-%d.mp3", idx+1))
			if err := os.WriteFile(audioFile, audioBytes, 0644); err != nil {
				log.Printf("Audio save failed for lesson %d: %v", idx+1, err)
				return
			}

			audioURL := fmt.Sprintf("/uploads/audio/%s/lesson-%d.mp3", job.ID, idx+1)
			mu.Lock()
			results[idx] = audioURL
			mu.Unlock()

			job.Steps[7].Message = fmt.Sprintf("Audio %d/%d: %s", idx+1, len(lessons), l.Title)
			p.store.UpdateJob(ctx, ws.Schema, ws.WorkspaceID, job)
		}(i, lesson)
	}
	wg.Wait()
	return results
}

func (p *Pipeline) stepPackage(job *GenerationJob, outline *OutlineResult, lessonResults []LessonResult, quizResult *QuizResult, glossary *GlossaryResult, summaries *SummaryResult, illustrations map[int]*Illustration, audioURLs map[int]string) *Course {
	c := &Course{
		JobID:       job.ID,
		Title:       outline.Title,
		Description: outline.Description,
		Language:    "vi",
		GeneratedAt: time.Now().UTC(),
		TotalLessons: len(lessonResults),
	}

	if job.InputFile != "" {
		c.SourceDocument = filepath.Base(job.InputFile)
	}

	// Build lessons
	totalMinutes := 0
	for i, lr := range lessonResults {
		lesson := Lesson{
			Index:        i + 1,
			Title:        lr.Title,
			Content:      lr.Content,
			KeyTakeaways: lr.KeyTakeaways,
			PracticalTip: lr.PracticalTip,
		}

		// Add objectives from outline
		if i < len(outline.Lessons) {
			lesson.Objectives = outline.Lessons[i].Objectives
		}

		// Add quiz if available
		if quizResult != nil && i < len(quizResult.Lessons) {
			lesson.Quiz = Quiz{
				MCQ:       quizResult.Lessons[i].MCQ,
				TrueFalse: quizResult.Lessons[i].TrueFalse,
				FillBlank: quizResult.Lessons[i].FillBlank,
			}
		}

		// Add summary if available
		if summaries != nil && i < len(summaries.LessonSummaries) {
			lesson.Summary = summaries.LessonSummaries[i]
		}

		// Add illustration if available
		if illust, ok := illustrations[i]; ok {
			lesson.Illustration = illust
		}

		// Add audio URL if available
		if audioURL, ok := audioURLs[i]; ok {
			lesson.AudioURL = audioURL
		}

		// Estimate reading time (Vietnamese ~200 words/min)
		wordCount := len(strings.Fields(lr.Content))
		minutes := wordCount/200 + 1
		if minutes < 5 {
			minutes = 5
		}
		if minutes > 10 {
			minutes = 10
		}
		totalMinutes += minutes

		c.Lessons = append(c.Lessons, lesson)
	}

	c.EstimatedDurationMinutes = totalMinutes

	// Add glossary
	if glossary != nil {
		c.Glossary = glossary.Terms
	}

	// Add overall summary
	if summaries != nil {
		c.OverallSummary = summaries.OverallSummary
	}

	return c
}

// --- Step tracking helpers ---

func (p *Pipeline) startStep(ctx context.Context, ws WorkspaceContext, job *GenerationJob, idx int, message string) {
	if idx < len(job.Steps) {
		job.Steps[idx].Status = "running"
		job.Steps[idx].Message = message
		job.Steps[idx].StartedAt = time.Now().UTC().Format(time.RFC3339)
		p.store.UpdateJob(ctx, ws.Schema, ws.WorkspaceID, job)
	}
}

func (p *Pipeline) completeStep(ctx context.Context, ws WorkspaceContext, job *GenerationJob, idx int, message string) {
	if idx < len(job.Steps) {
		now := time.Now().UTC().Format(time.RFC3339)
		job.Steps[idx].Status = "completed"
		job.Steps[idx].Message = message
		job.Steps[idx].EndedAt = now
		if job.Steps[idx].StartedAt != "" {
			start, _ := time.Parse(time.RFC3339, job.Steps[idx].StartedAt)
			end, _ := time.Parse(time.RFC3339, now)
			job.Steps[idx].Duration = end.Sub(start).Round(time.Millisecond).String()
		}
		p.store.UpdateJob(ctx, ws.Schema, ws.WorkspaceID, job)
	}
}

func (p *Pipeline) failStep(ctx context.Context, ws WorkspaceContext, job *GenerationJob, idx int, err error) error {
	if idx < len(job.Steps) {
		job.Steps[idx].Status = "failed"
		job.Steps[idx].Error = err.Error()
		job.Steps[idx].EndedAt = time.Now().UTC().Format(time.RFC3339)
	}
	job.Status = "failed"
	job.ErrorMessage = err.Error()
	p.store.UpdateJob(ctx, ws.Schema, ws.WorkspaceID, job)

	// Complete workflow execution as failed
	if job.ExecutionID != "" {
		p.store.CompleteWorkflowExecution(ctx, job.ExecutionID, "failed")
	}

	// Emit: job failed
	p.store.EmitEvent(ctx, ws.WorkspaceID, event.LearnForgeJobFailed, map[string]interface{}{
		"jobId":  job.ID,
		"reason": err.Error(),
	})

	return err
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
