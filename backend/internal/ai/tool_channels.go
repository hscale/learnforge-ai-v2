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

// --- Zalo Contacts Tool ---

// ZaloContactsExecutor fetches the friend list from the connected Zalo Personal account.
type ZaloContactsExecutor struct {
	channelSvc *channel.Service
}

func NewZaloContactsExecutor(channelSvc *channel.Service) *ZaloContactsExecutor {
	return &ZaloContactsExecutor{channelSvc: channelSvc}
}

func (e *ZaloContactsExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	if e.channelSvc == nil {
		return json.Marshal(map[string]any{
			"error": "Channels gateway is not configured. Ask the admin to set CHANNELS_GATEWAY_URL.",
		})
	}

	// Find the first zalo_personal channel instance in this workspace
	channels, err := e.channelSvc.ListChannels(ctx, tc.WorkspaceID.String())
	if err != nil {
		return json.Marshal(map[string]any{
			"error": fmt.Sprintf("Failed to list channels: %s", err),
		})
	}

	var instanceID string
	for _, ch := range channels {
		if ch["channel_type"] == "zalo_personal" {
			if id, ok := ch["id"].(string); ok {
				instanceID = id
				break
			}
		}
	}

	if instanceID == "" {
		return json.Marshal(map[string]any{
			"error": "No Zalo Personal channel is configured in this workspace. Set one up in Settings > Channels first.",
		})
	}

	contacts, err := e.channelSvc.ZaloContacts(ctx, instanceID)
	if err != nil {
		return json.Marshal(map[string]any{
			"error": fmt.Sprintf("Failed to fetch Zalo contacts: %s", err),
		})
	}

	// Simplify for AI consumption
	simplified := make([]map[string]any, 0, len(contacts))
	for _, c := range contacts {
		simplified = append(simplified, map[string]any{
			"user_id":      c["userId"],
			"display_name": c["displayName"],
			"zalo_name":    c["zaloName"],
		})
	}

	return json.Marshal(map[string]any{
		"contacts": simplified,
		"count":    len(simplified),
	})
}

// --- Zalo OA Followers Tool ---

type ZaloOAFollowersExecutor struct {
	channelSvc *channel.Service
}

func NewZaloOAFollowersExecutor(channelSvc *channel.Service) *ZaloOAFollowersExecutor {
	return &ZaloOAFollowersExecutor{channelSvc: channelSvc}
}

type zaloOAFollowersInput struct {
	Offset int `json:"offset"`
	Count  int `json:"count"`
}

func (e *ZaloOAFollowersExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	if e.channelSvc == nil {
		return json.Marshal(map[string]any{"error": "Channels gateway is not configured."})
	}

	var in zaloOAFollowersInput
	_ = json.Unmarshal(input, &in)
	if in.Count <= 0 {
		in.Count = 50
	}

	channels, err := e.channelSvc.ListChannels(ctx, tc.WorkspaceID.String())
	if err != nil {
		return json.Marshal(map[string]any{"error": fmt.Sprintf("Failed to list channels: %s", err)})
	}

	var instanceID string
	for _, ch := range channels {
		if ch["channel_type"] == "zalo_oa" {
			if id, ok := ch["id"].(string); ok {
				instanceID = id
				break
			}
		}
	}

	if instanceID == "" {
		return json.Marshal(map[string]any{"error": "No Zalo OA channel configured. Set one up in Settings > Channels first."})
	}

	result, err := e.channelSvc.ZaloOAFollowers(ctx, instanceID, in.Offset, in.Count)
	if err != nil {
		return json.Marshal(map[string]any{"error": fmt.Sprintf("Failed to fetch OA followers: %s", err)})
	}

	// Add pagination hints for the AI
	total, _ := result["total"].(float64)
	nextOffset := in.Offset + in.Count
	hasMore := nextOffset < int(total)
	result["offset"] = in.Offset
	result["has_more"] = hasMore
	if hasMore {
		result["next_offset"] = nextOffset
		result["hint"] = fmt.Sprintf("Showing %d-%d of %d. Call again with offset=%d to see more.", in.Offset, nextOffset, int(total), nextOffset)
	}

	return json.Marshal(result)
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
