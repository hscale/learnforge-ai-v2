package ai

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"bpms/internal/auth"
	"bpms/internal/graphql/middleware"

	"github.com/google/uuid"
)

// Handler handles POST /ai/chat requests.
type Handler struct {
	service *AIService
}

// NewHandler creates the AI chat HTTP handler.
func NewHandler(service *AIService) *Handler {
	return &Handler{service: service}
}

type chatRequest struct {
	Message   string `json:"message"`
	SessionID string `json:"session_id,omitempty"`
}

// ServeHTTP handles the chat endpoint with SSE streaming.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Auth context
	userIDStr := auth.UserIDFromCtx(ctx)
	wsIDStr := auth.WorkspaceIDFromCtx(ctx)
	if userIDStr == "" || wsIDStr == "" {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	userID, _ := uuid.Parse(userIDStr)
	wsID, _ := uuid.Parse(wsIDStr)

	// Parse request
	var req chatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Message) == "" {
		http.Error(w, `{"error":"message required"}`, http.StatusBadRequest)
		return
	}

	// Get or create session (memory cache → DB fallback → new)
	var session *Session
	if req.SessionID != "" {
		sid, err := uuid.Parse(req.SessionID)
		if err == nil {
			session = h.service.sessionStore.Get(sid)
			if session == nil {
				// Cache miss — try loading from DB (e.g., after server restart)
				session = h.service.sessionStore.LoadFromDB(ctx, sid, wsID, userID)
			}
		}
	}
	if session == nil {
		title := strings.TrimSpace(req.Message)
		if len(title) > 100 {
			title = title[:100]
		}
		session = h.service.sessionStore.Create(ctx, wsID, userID, title)
		// Load metadata snapshot for new sessions
		if loader := h.service.metadataLoader; loader != nil {
			snapshot, err := loader(ctx, wsID)
			if err != nil {
				log.Printf("ai: failed to load metadata snapshot: %v", err)
			} else {
				session.MetadataSnapshot = snapshot
			}
		}
	}

	// Check tool call limit
	if session.ToolCallCount >= 50 {
		http.Error(w, `{"error":"session tool limit reached"}`, http.StatusTooManyRequests)
		return
	}

	// Build tool context
	tc := ToolContext{
		WorkspaceID: wsID,
		UserID:      userID,
		Schema:      middleware.WorkspaceSchema(wsID.String()),
		Session:     session,
	}

	// Start processing
	events, err := h.service.SendMessage(ctx, session, req.Message, tc)
	if err != nil {
		http.Error(w, `{"error":"AI service unavailable"}`, http.StatusInternalServerError)
		return
	}

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, canFlush := w.(http.Flusher)

	// Send session ID first
	writeSSE(w, "session", map[string]any{"session_id": session.ID.String()})
	if canFlush {
		flusher.Flush()
	}

	// Persist user message
	userSeq := len(session.Messages) - 1 // already added by SendMessage
	userContent, _ := json.Marshal(req.Message)
	h.service.sessionStore.PersistMessage(ctx, session.ID, SaveMessageInput{
		Seq: userSeq, Role: "user", Content: userContent,
	})

	// Stream events and collect for persistence
	var assistantText strings.Builder
	var toolEvents []SSEEvent

	for evt := range events {
		writeSSE(w, evt.Event, evt.Data)
		if canFlush {
			flusher.Flush()
		}
		switch evt.Event {
		case "text_delta":
			if d, ok := evt.Data.(map[string]any); ok {
				if t, ok := d["text"].(string); ok {
					assistantText.WriteString(t)
				}
			}
		case "tool_start", "tool_result":
			toolEvents = append(toolEvents, evt)
		}
	}

	writeSSE(w, "done", map[string]any{})
	if canFlush {
		flusher.Flush()
	}

	// Persist tool calls and assistant response
	seq := userSeq + 1
	for _, te := range toolEvents {
		d, _ := te.Data.(map[string]any)
		toolName, _ := d["tool"].(string)
		if te.Event == "tool_start" {
			inputJSON, _ := json.Marshal(d["input"])
			h.service.sessionStore.PersistMessage(ctx, session.ID, SaveMessageInput{
				Seq: seq, Role: "tool_call", Content: json.RawMessage(`{}`),
				ToolName: &toolName, ToolInput: inputJSON,
			})
		} else {
			success, _ := d["success"].(bool)
			outputJSON, _ := json.Marshal(d)
			h.service.sessionStore.PersistMessage(ctx, session.ID, SaveMessageInput{
				Seq: seq, Role: "tool_result", Content: json.RawMessage(`{}`),
				ToolName: &toolName, ToolOutput: outputJSON, ToolSuccess: &success,
			})
		}
		seq++
	}
	if assistantText.Len() > 0 {
		textJSON, _ := json.Marshal(assistantText.String())
		h.service.sessionStore.PersistMessage(ctx, session.ID, SaveMessageInput{
			Seq: seq, Role: "assistant", Content: textJSON,
		})
	}
}

func writeSSE(w http.ResponseWriter, event string, data any) {
	dataBytes, err := json.Marshal(data)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, string(dataBytes))
}
