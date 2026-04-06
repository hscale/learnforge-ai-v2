package graphql

import (
	"encoding/json"
	"log"
	"net/http"

	"bpms/internal/engine/event"

	"github.com/google/uuid"
)

// ChannelWebhookHandler receives inbound messages from channels-gateway.
type ChannelWebhookHandler struct {
	eventBus *event.Bus
}

// NewChannelWebhookHandler creates a handler for channel webhook messages.
func NewChannelWebhookHandler(eventBus *event.Bus) *ChannelWebhookHandler {
	return &ChannelWebhookHandler{eventBus: eventBus}
}

// channelWebhookPayload matches the JSON posted by channels-gateway in webhook mode.
type channelWebhookPayload struct {
	TenantID          string                 `json:"tenant_id"`
	ChannelType       string                 `json:"channel_type"`
	ChannelInstanceID string                 `json:"channel_instance_id"`
	Sender            map[string]interface{} `json:"sender"`
	Message           map[string]interface{} `json:"message"`
	Metadata          map[string]interface{} `json:"metadata"`
}

// ServeHTTP handles POST /webhooks/channel-message from channels-gateway.
func (h *ChannelWebhookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var payload channelWebhookPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if payload.ChannelType == "" {
		http.Error(w, `{"error":"channel_type is required"}`, http.StatusBadRequest)
		return
	}

	// Parse workspace ID from tenant_id
	wsID, _ := uuid.Parse(payload.TenantID)

	// Publish to event bus
	h.eventBus.Publish(r.Context(), event.Event{
		Type:        event.ChannelMessageReceived,
		WorkspaceID: wsID,
		ObjectName:  "channel_message",
		Data: map[string]interface{}{
			"channel_type":        payload.ChannelType,
			"channel_instance_id": payload.ChannelInstanceID,
			"sender":              payload.Sender,
			"message":             payload.Message,
			"metadata":            payload.Metadata,
		},
	})

	log.Printf("channel webhook: received %s message from %v (workspace: %s)",
		payload.ChannelType, payload.Sender, payload.TenantID)

	// Respond with optional reply — if a workflow produces a reply,
	// it would need to be async. For now, acknowledge receipt.
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"received":true}`))
}
