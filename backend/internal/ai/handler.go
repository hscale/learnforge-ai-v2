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
	}

	// Always refresh metadata snapshot so the AI sees the latest installed modules/objects
	if loader := h.service.metadataLoader; loader != nil {
		snapshot, err := loader(ctx, wsID)
		if err != nil {
			log.Printf("ai: failed to load metadata snapshot: %v", err)
		} else {
			session.MetadataSnapshot = snapshot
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

// ServeListConversations handles GET /ai/conversations.
func (h *Handler) ServeListConversations(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, _ := uuid.Parse(auth.UserIDFromCtx(ctx))
	wsID, _ := uuid.Parse(auth.WorkspaceIDFromCtx(ctx))
	convDB := h.service.sessionStore.ConversationStore()
	if convDB == nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"conversations": []any{}})
		return
	}
	convs, err := convDB.ListConversations(ctx, wsID, userID, 20)
	if err != nil {
		http.Error(w, `{"error":"failed to list conversations"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"conversations": convs})
}

// ServeGetConversation handles GET /ai/conversations/{id}.
func (h *Handler) ServeGetConversation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, _ := uuid.Parse(auth.UserIDFromCtx(ctx))
	wsID, _ := uuid.Parse(auth.WorkspaceIDFromCtx(ctx))
	parts := strings.Split(r.URL.Path, "/")
	convID, err := uuid.Parse(parts[len(parts)-1])
	if err != nil {
		http.Error(w, `{"error":"invalid conversation id"}`, http.StatusBadRequest)
		return
	}
	convDB := h.service.sessionStore.ConversationStore()
	if convDB == nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	conv, err := convDB.GetConversation(ctx, convID, wsID, userID)
	if err != nil {
		http.Error(w, `{"error":"conversation not found"}`, http.StatusNotFound)
		return
	}
	msgs, _ := convDB.LoadMessages(ctx, convID, 200)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"conversation": conv, "messages": msgs})
}

// ServeMostRecent handles GET /ai/conversations/recent.
func (h *Handler) ServeMostRecent(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, _ := uuid.Parse(auth.UserIDFromCtx(ctx))
	wsID, _ := uuid.Parse(auth.WorkspaceIDFromCtx(ctx))
	convDB := h.service.sessionStore.ConversationStore()
	if convDB == nil {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"conversation":null}`))
		return
	}
	conv, err := convDB.GetMostRecentConversation(ctx, wsID, userID, 24*time.Hour)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"conversation":null}`))
		return
	}
	msgs, _ := convDB.LoadMessages(ctx, conv.ID, 200)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"conversation": conv, "messages": msgs})
}

// ServeDeleteConversation handles DELETE /ai/conversations/{id}.
func (h *Handler) ServeDeleteConversation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, _ := uuid.Parse(auth.UserIDFromCtx(ctx))
	wsID, _ := uuid.Parse(auth.WorkspaceIDFromCtx(ctx))
	parts := strings.Split(r.URL.Path, "/")
	convID, err := uuid.Parse(parts[len(parts)-1])
	if err != nil {
		http.Error(w, `{"error":"invalid conversation id"}`, http.StatusBadRequest)
		return
	}
	convDB := h.service.sessionStore.ConversationStore()
	if convDB == nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	if err := convDB.DeleteConversation(ctx, convID, wsID, userID); err != nil {
		http.Error(w, `{"error":"failed to delete"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"ok":true}`))
}

// ServeRenameConversation handles PATCH /ai/conversations/{id}.
func (h *Handler) ServeRenameConversation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, _ := uuid.Parse(auth.UserIDFromCtx(ctx))
	wsID, _ := uuid.Parse(auth.WorkspaceIDFromCtx(ctx))
	parts := strings.Split(r.URL.Path, "/")
	convID, err := uuid.Parse(parts[len(parts)-1])
	if err != nil {
		http.Error(w, `{"error":"invalid conversation id"}`, http.StatusBadRequest)
		return
	}
	var body struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Title == "" {
		http.Error(w, `{"error":"title is required"}`, http.StatusBadRequest)
		return
	}
	convDB := h.service.sessionStore.ConversationStore()
	if convDB == nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	if err := convDB.RenameConversation(ctx, convID, wsID, userID, body.Title); err != nil {
		http.Error(w, `{"error":"failed to rename"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"ok":true}`))
}

func writeSSE(w http.ResponseWriter, event string, data any) {
	dataBytes, err := json.Marshal(data)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, string(dataBytes))
}
