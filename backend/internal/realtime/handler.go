package realtime

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"bpms/internal/auth"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Handler serves Server-Sent Events for realtime updates.
type Handler struct {
	pool *pgxpool.Pool
}

// NewHandler creates a new SSE handler.
func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{pool: pool}
}

// ServeHTTP streams events to the client via SSE.
// Filters events to the authenticated user's workspace.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	wsID := auth.WorkspaceIDFromCtx(r.Context())
	if wsID == "" {
		http.Error(w, "workspace context required", http.StatusUnauthorized)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	// CORS headers come from the chi cors middleware on the parent router.
	// Setting Access-Control-Allow-Origin here would overwrite the middleware's
	// origin-specific value with "*", which the browser rejects when the chi
	// middleware also sends Access-Control-Allow-Credentials: true.

	// Acquire a dedicated connection for LISTEN
	conn, err := h.pool.Acquire(r.Context())
	if err != nil {
		http.Error(w, "failed to acquire connection", http.StatusInternalServerError)
		return
	}
	defer conn.Release()

	_, err = conn.Exec(r.Context(), "LISTEN bpms_events")
	if err != nil {
		http.Error(w, "failed to listen", http.StatusInternalServerError)
		return
	}

	log.Printf("SSE client connected for workspace %s", wsID)

	ctx := r.Context()
	for {
		notification, err := conn.Conn().WaitForNotification(ctx)
		if err != nil {
			if ctx.Err() != nil {
				// Client disconnected
				return
			}
			log.Printf("SSE notification error: %v", err)
			return
		}

		// Filter: only send events for this workspace
		// The payload is JSON with a workspaceId field
		if !containsWorkspace(notification.Payload, wsID) {
			continue
		}

		fmt.Fprintf(w, "data: %s\n\n", notification.Payload)
		flusher.Flush()
	}
}

// containsWorkspace checks if the JSON payload contains the given workspace ID.
// Simple string check to avoid JSON parsing overhead on every event.
func containsWorkspace(payload, wsID string) bool {
	return len(payload) > 0 && (wsID == "" || contains(payload, wsID))
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr) >= 0
}

func searchString(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// ListenAndForward starts a background goroutine that listens for pg_notify
// and could forward to other systems (webhook, etc.). Optional.
func ListenAndForward(ctx context.Context, pool *pgxpool.Pool) {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		log.Printf("realtime listener: failed to acquire connection: %v", err)
		return
	}

	_, err = conn.Exec(ctx, "LISTEN bpms_events")
	if err != nil {
		conn.Release()
		log.Printf("realtime listener: failed to listen: %v", err)
		return
	}

	go func() {
		defer conn.Release()
		for {
			_, err := conn.Conn().WaitForNotification(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				log.Printf("realtime listener error: %v", err)
				return
			}
			// Events are logged/forwarded as needed
		}
	}()
}
