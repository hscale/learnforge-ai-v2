package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"bpms/internal/channel"
)

// --- Send Channel Message Tool ---

// SendChannelMessageExecutor sends a message through a configured channel via the gateway.
type SendChannelMessageExecutor struct {
	channelSvc *channel.Service
}

func NewSendChannelMessageExecutor(channelSvc *channel.Service) *SendChannelMessageExecutor {
	return &SendChannelMessageExecutor{channelSvc: channelSvc}
}

type sendChannelInput struct {
	ChannelType string `json:"channel_type"`
	Recipient   string `json:"recipient"`
	Message     string `json:"message"`
	Subject     string `json:"subject,omitempty"`
}

func (e *SendChannelMessageExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	if e.channelSvc == nil {
		return json.Marshal(map[string]any{
			"error": "Channels gateway is not configured. Ask the admin to set CHANNELS_GATEWAY_URL.",
		})
	}

	var in sendChannelInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("parse send_channel_message input: %w", err)
	}

	if in.ChannelType == "" {
		return json.Marshal(map[string]any{"error": "channel_type is required"})
	}
	if in.Recipient == "" {
		return json.Marshal(map[string]any{"error": "recipient is required"})
	}
	if in.Message == "" {
		return json.Marshal(map[string]any{"error": "message is required"})
	}

	// Send via the gateway's /internal/send endpoint
	payload := map[string]any{
		"channel_type": in.ChannelType,
		"tenant_id":    tc.WorkspaceID.String(),
		"message": map[string]any{
			"content":   in.Message,
			"recipient": in.Recipient,
			"subject":   in.Subject,
		},
	}

	result, err := e.channelSvc.SendMessage(ctx, payload)
	if err != nil {
		return json.Marshal(map[string]any{
			"error":   fmt.Sprintf("Failed to send message: %s", err),
			"channel": in.ChannelType,
		})
	}

	return json.Marshal(map[string]any{
		"success":   true,
		"channel":   in.ChannelType,
		"recipient": in.Recipient,
		"result":    result,
	})
}

// --- List Channels Tool ---

// ListChannelsExecutor lists configured channel instances for the workspace.
type ListChannelsExecutor struct {
	channelSvc *channel.Service
}

func NewListChannelsExecutor(channelSvc *channel.Service) *ListChannelsExecutor {
	return &ListChannelsExecutor{channelSvc: channelSvc}
}

func (e *ListChannelsExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	if e.channelSvc == nil {
		return json.Marshal(map[string]any{
			"error":    "Channels gateway is not configured.",
			"channels": []any{},
		})
	}

	channels, err := e.channelSvc.ListChannels(ctx, tc.WorkspaceID.String())
	if err != nil {
		return json.Marshal(map[string]any{
			"error":    fmt.Sprintf("Failed to list channels: %s", err),
			"channels": []any{},
		})
	}

	// Simplify output for AI consumption
	simplified := make([]map[string]any, 0, len(channels))
	for _, ch := range channels {
		simplified = append(simplified, map[string]any{
			"name":          ch["name"],
			"channel_type":  ch["channel_type"],
			"enabled":       ch["enabled"],
			"health_status": ch["health_status"],
		})
	}

	return json.Marshal(map[string]any{
		"channels": simplified,
		"count":    len(simplified),
	})
}
