package ai

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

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

	// Get or create session
	var session *Session
	if req.SessionID != "" {
		sid, err := uuid.Parse(req.SessionID)
		if err == nil {
			session = h.service.sessionStore.Get(sid)
		}
	}
	if session == nil {
		session = h.service.sessionStore.Create(wsID, userID)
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

	// Stream events
	for evt := range events {
		writeSSE(w, evt.Event, evt.Data)
		if canFlush {
			flusher.Flush()
		}
	}

	// Send done event
	writeSSE(w, "done", map[string]any{})
	if canFlush {
		flusher.Flush()
	}
}

func writeSSE(w http.ResponseWriter, event string, data any) {
	dataBytes, err := json.Marshal(data)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, string(dataBytes))
}
