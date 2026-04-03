package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"bpms/internal/config"

	"github.com/google/uuid"
)

const (
	anthropicAPIURL    = "https://api.anthropic.com/v1/messages"
	anthropicVersion   = "2023-06-01"
	maxToolIterations  = 5
	maxTokens          = 4096
)

// SSEEvent represents an event streamed to the frontend.
type SSEEvent struct {
	Event string `json:"event"`
	Data  any    `json:"data"`
}

// MetadataLoaderFunc loads workspace metadata for the system prompt.
type MetadataLoaderFunc func(ctx context.Context, workspaceID uuid.UUID) (MetadataSnapshot, error)

// AIService manages Claude API interactions.
type AIService struct {
	client         *http.Client
	config         config.AIConfig
	sessionStore   *SessionStore
	toolRegistry   *ToolRegistry
	metadataLoader MetadataLoaderFunc
}

// NewAIService creates a new AI service.
func NewAIService(cfg config.AIConfig, store *SessionStore, registry *ToolRegistry) *AIService {
	return &AIService{
		client: &http.Client{
			Timeout: 120 * time.Second,
		},
		config:       cfg,
		sessionStore: store,
		toolRegistry: registry,
	}
}

// SetMetadataLoader sets the function used to load workspace metadata for sessions.
func (svc *AIService) SetMetadataLoader(loader MetadataLoaderFunc) {
	svc.metadataLoader = loader
}

// anthropicRequest is the request body for the Anthropic Messages API.
type anthropicRequest struct {
	Model     string           `json:"model"`
	MaxTokens int              `json:"max_tokens"`
	System    string           `json:"system"`
	Messages  []anthropicMsg   `json:"messages"`
	Tools     []map[string]any `json:"tools,omitempty"`
	Stream    bool             `json:"stream"`
}

type anthropicMsg struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

// SendMessage processes a user message and streams events to the channel.
func (svc *AIService) SendMessage(ctx context.Context, session *Session, userMessage string, tc ToolContext) (<-chan SSEEvent, error) {
	events := make(chan SSEEvent, 64)

	// Add user message to session
	userContent, _ := json.Marshal(userMessage)
	session.AddMessage(Message{Role: "user", Content: userContent})

	go func() {
		defer close(events)
		svc.processLoop(ctx, session, tc, events)
	}()

	return events, nil
}

// processLoop runs the agentic tool-use loop.
func (svc *AIService) processLoop(ctx context.Context, session *Session, tc ToolContext, events chan<- SSEEvent) {
	for iteration := 0; iteration < maxToolIterations; iteration++ {
		// Build request
		systemPrompt := BuildSystemPrompt(session.MetadataSnapshot)
		msgs := svc.buildMessages(session)

		reqBody := anthropicRequest{
			Model:     svc.config.Model,
			MaxTokens: maxTokens,
			System:    systemPrompt,
			Messages:  msgs,
			Tools:     svc.toolRegistry.GetToolDefinitions(),
			Stream:    true,
		}

		bodyBytes, err := json.Marshal(reqBody)
		if err != nil {
			events <- SSEEvent{Event: "error", Data: map[string]any{"message": err.Error(), "recoverable": false}}
			return
		}

		req, err := http.NewRequestWithContext(ctx, "POST", anthropicAPIURL, bytes.NewReader(bodyBytes))
		if err != nil {
			events <- SSEEvent{Event: "error", Data: map[string]any{"message": err.Error(), "recoverable": false}}
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("x-api-key", svc.config.APIKey)
		req.Header.Set("anthropic-version", anthropicVersion)

		resp, err := svc.client.Do(req)
		if err != nil {
			events <- SSEEvent{Event: "error", Data: map[string]any{"message": "AI service unavailable: " + err.Error(), "recoverable": true}}
			return
		}

		if resp.StatusCode != 200 {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			events <- SSEEvent{Event: "error", Data: map[string]any{
				"message":     fmt.Sprintf("AI API error (%d): %s", resp.StatusCode, string(body)),
				"recoverable": resp.StatusCode >= 500,
			}}
			return
		}

		// Parse streaming response
		toolUses, textContent, err := svc.parseSSEStream(ctx, resp.Body, events)
		resp.Body.Close()
		if err != nil {
			events <- SSEEvent{Event: "error", Data: map[string]any{"message": err.Error(), "recoverable": true}}
			return
		}

		// Build assistant message content blocks
		var contentBlocks []any
		if textContent != "" {
			contentBlocks = append(contentBlocks, map[string]any{"type": "text", "text": textContent})
		}
		for _, tu := range toolUses {
			contentBlocks = append(contentBlocks, map[string]any{
				"type":  "tool_use",
				"id":    tu.ID,
				"name":  tu.Name,
				"input": tu.Input,
			})
		}
		if len(contentBlocks) > 0 {
			contentJSON, _ := json.Marshal(contentBlocks)
			session.AddMessage(Message{Role: "assistant", Content: contentJSON})
		}

		// If no tool calls, we're done
		if len(toolUses) == 0 {
			return
		}

		// Execute tools and add results
		for _, tu := range toolUses {
			// Check tool call limit
			if session.ToolCallCount >= 50 {
				events <- SSEEvent{Event: "error", Data: map[string]any{
					"message":     "Tool call limit reached (50 per session)",
					"recoverable": false,
				}}
				// Add tool result with error
				resultContent := []any{map[string]any{
					"type":        "tool_result",
					"tool_use_id": tu.ID,
					"is_error":    true,
					"content":     "Tool call limit reached for this session.",
				}}
				resultJSON, _ := json.Marshal(resultContent)
				session.AddMessage(Message{Role: "user", Content: resultJSON})
				return
			}

			events <- SSEEvent{Event: "tool_start", Data: map[string]any{"tool": tu.Name, "input": tu.Input}}

			result, toolErr := svc.toolRegistry.ExecuteTool(ctx, tc, tu.Name, tu.Input)
			session.IncrementToolCalls()

			if toolErr != nil {
				events <- SSEEvent{Event: "tool_result", Data: map[string]any{
					"tool":    tu.Name,
					"success": false,
					"error":   toolErr.Error(),
				}}
				resultContent := []any{map[string]any{
					"type":        "tool_result",
					"tool_use_id": tu.ID,
					"is_error":    true,
					"content":     toolErr.Error(),
				}}
				resultJSON, _ := json.Marshal(resultContent)
				session.AddMessage(Message{Role: "user", Content: resultJSON})
			} else {
				events <- SSEEvent{Event: "tool_result", Data: map[string]any{
					"tool":    tu.Name,
					"success": true,
					"result":  json.RawMessage(result),
				}}
				resultContent := []any{map[string]any{
					"type":        "tool_result",
					"tool_use_id": tu.ID,
					"content":     string(result),
				}}
				resultJSON, _ := json.Marshal(resultContent)
				session.AddMessage(Message{Role: "user", Content: resultJSON})
			}
		}
		// Loop back to call Claude again with tool results
	}
}

type toolUse struct {
	ID    string          `json:"id"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

// parseSSEStream reads the Anthropic SSE stream, forwards text deltas to events,
// and collects tool_use blocks.
func (svc *AIService) parseSSEStream(ctx context.Context, body io.Reader, events chan<- SSEEvent) ([]toolUse, string, error) {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	var (
		toolUses     []toolUse
		textContent  strings.Builder
		currentTool  *toolUse
		inputBuilder strings.Builder
	)

	for scanner.Scan() {
		line := scanner.Text()

		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := line[6:]
		if data == "[DONE]" {
			break
		}

		var evt map[string]any
		if err := json.Unmarshal([]byte(data), &evt); err != nil {
			continue
		}

		evtType, _ := evt["type"].(string)

		switch evtType {
		case "content_block_start":
			cb, _ := evt["content_block"].(map[string]any)
			if cb == nil {
				continue
			}
			blockType, _ := cb["type"].(string)
			if blockType == "tool_use" {
				id, _ := cb["id"].(string)
				name, _ := cb["name"].(string)
				currentTool = &toolUse{ID: id, Name: name}
				inputBuilder.Reset()
			}

		case "content_block_delta":
			delta, _ := evt["delta"].(map[string]any)
			if delta == nil {
				continue
			}
			deltaType, _ := delta["type"].(string)
			switch deltaType {
			case "text_delta":
				text, _ := delta["text"].(string)
				if text != "" {
					textContent.WriteString(text)
					events <- SSEEvent{Event: "text_delta", Data: map[string]any{"text": text}}
				}
			case "input_json_delta":
				partial, _ := delta["partial_json"].(string)
				if partial != "" {
					inputBuilder.WriteString(partial)
				}
			}

		case "content_block_stop":
			if currentTool != nil {
				inputStr := inputBuilder.String()
				if inputStr == "" {
					inputStr = "{}"
				}
				currentTool.Input = json.RawMessage(inputStr)
				toolUses = append(toolUses, *currentTool)
				currentTool = nil
			}

		case "message_stop":
			// End of message
			return toolUses, textContent.String(), nil

		case "error":
			errObj, _ := evt["error"].(map[string]any)
			msg, _ := errObj["message"].(string)
			return nil, "", fmt.Errorf("anthropic error: %s", msg)
		}

		// Check context cancellation
		select {
		case <-ctx.Done():
			return nil, "", ctx.Err()
		default:
		}
	}

	return toolUses, textContent.String(), scanner.Err()
}

// buildMessages converts session messages to Anthropic format.
func (svc *AIService) buildMessages(session *Session) []anthropicMsg {
	session.mu.Lock()
	defer session.mu.Unlock()

	msgs := make([]anthropicMsg, len(session.Messages))
	for i, m := range session.Messages {
		msgs[i] = anthropicMsg{
			Role:    m.Role,
			Content: m.Content,
		}
	}
	return msgs
}
