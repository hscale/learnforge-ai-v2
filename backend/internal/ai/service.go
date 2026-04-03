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
	maxToolIterations = 10
	maxTokens         = 16384
)

// SSEEvent represents an event streamed to the frontend.
type SSEEvent struct {
	Event string `json:"event"`
	Data  any    `json:"data"`
}

// MetadataLoaderFunc loads workspace metadata for the system prompt.
type MetadataLoaderFunc func(ctx context.Context, workspaceID uuid.UUID) (MetadataSnapshot, error)

// AIService manages AI API interactions via OpenAI-compatible endpoint.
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

// OpenAI-compatible request/response types

type chatCompletionRequest struct {
	Model     string       `json:"model"`
	Messages  []chatMsg    `json:"messages"`
	Tools     []openaiTool `json:"tools,omitempty"`
	Stream    bool         `json:"stream"`
	MaxTokens int          `json:"max_tokens,omitempty"`
}

type chatMsg struct {
	Role       string           `json:"role"`
	Content    any              `json:"content"`                // string or null
	ToolCalls  []openaiToolCall `json:"tool_calls,omitempty"`   // assistant tool calls
	ToolCallID string           `json:"tool_call_id,omitempty"` // for role=tool
	Name       string           `json:"name,omitempty"`         // for role=tool
}

type openaiTool struct {
	Type     string         `json:"type"`
	Function openaiFunction `json:"function"`
}

type openaiFunction struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Parameters  any    `json:"parameters"`
}

type openaiToolCall struct {
	ID       string             `json:"id"`
	Type     string             `json:"type"`
	Function openaiToolCallFunc `json:"function"`
}

type openaiToolCallFunc struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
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
		systemPrompt := BuildSystemPrompt(session.MetadataSnapshot)
		msgs := svc.buildOpenAIMessages(session, systemPrompt)
		tools := svc.buildOpenAITools()

		reqBody := chatCompletionRequest{
			Model:     svc.config.Model,
			Messages:  msgs,
			Tools:     tools,
			Stream:    true,
			MaxTokens: maxTokens,
		}

		bodyBytes, err := json.Marshal(reqBody)
		if err != nil {
			events <- SSEEvent{Event: "error", Data: map[string]any{"message": err.Error(), "recoverable": false}}
			return
		}

		apiURL := strings.TrimRight(svc.config.BaseURL, "/") + "/chat/completions"
		req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewReader(bodyBytes))
		if err != nil {
			events <- SSEEvent{Event: "error", Data: map[string]any{"message": err.Error(), "recoverable": false}}
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+svc.config.APIKey)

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

		toolCalls, textContent, err := svc.parseOpenAIStream(ctx, resp.Body, events)
		resp.Body.Close()
		if err != nil {
			events <- SSEEvent{Event: "error", Data: map[string]any{"message": err.Error(), "recoverable": true}}
			return
		}

		// Store assistant message
		assistantMsg := chatMsg{Role: "assistant", Content: nil}
		if textContent != "" {
			assistantMsg.Content = textContent
		}
		if len(toolCalls) > 0 {
			assistantMsg.ToolCalls = toolCalls
		}
		assistantJSON, _ := json.Marshal(assistantMsg)
		session.AddMessage(Message{Role: "assistant", Content: assistantJSON})

		if len(toolCalls) == 0 {
			return
		}

		// Execute tools
		for _, tc2 := range toolCalls {
			if session.ToolCallCount >= 50 {
				events <- SSEEvent{Event: "error", Data: map[string]any{
					"message":     "Tool call limit reached (50 per session)",
					"recoverable": false,
				}}
				toolMsg, _ := json.Marshal(chatMsg{
					Role: "tool", ToolCallID: tc2.ID, Name: tc2.Function.Name,
					Content: "Tool call limit reached for this session.",
				})
				session.AddMessage(Message{Role: "tool", Content: toolMsg})
				return
			}

			toolName := tc2.Function.Name
			toolInput := json.RawMessage(tc2.Function.Arguments)
			events <- SSEEvent{Event: "tool_start", Data: map[string]any{"tool": toolName, "input": toolInput}}

			result, toolErr := svc.toolRegistry.ExecuteTool(ctx, tc, toolName, toolInput)
			session.IncrementToolCalls()

			var toolContent string
			if toolErr != nil {
				toolContent = fmt.Sprintf(`{"error": %q}`, toolErr.Error())
				events <- SSEEvent{Event: "tool_result", Data: map[string]any{"tool": toolName, "success": false, "error": toolErr.Error()}}
			} else {
				toolContent = string(result)
				events <- SSEEvent{Event: "tool_result", Data: map[string]any{"tool": toolName, "success": true, "result": json.RawMessage(result)}}
			}

			toolMsg, _ := json.Marshal(chatMsg{
				Role: "tool", ToolCallID: tc2.ID, Name: toolName, Content: toolContent,
			})
			session.AddMessage(Message{Role: "tool", Content: toolMsg})
		}
	}
}

// parseOpenAIStream reads the OpenAI SSE stream.
func (svc *AIService) parseOpenAIStream(ctx context.Context, body io.Reader, events chan<- SSEEvent) ([]openaiToolCall, string, error) {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	var (
		textContent strings.Builder
		toolCalls   = make(map[int]*openaiToolCall)
		argBuilders = make(map[int]*strings.Builder)
	)

	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := line[6:]
		// Some proxies (aiproxies.win) send "data: data: {...}" — strip extra prefix
		if strings.HasPrefix(data, "data: ") {
			data = data[6:]
		}
		if data == "[DONE]" || data == "" {
			break
		}

		var chunk struct {
			Choices []struct {
				Delta struct {
					Content       *string `json:"content"`
					ReasoningText *string `json:"reasoning_text"`
					ToolCalls     []struct {
						Index    int    `json:"index"`
						ID       string `json:"id,omitempty"`
						Type     string `json:"type,omitempty"`
						Function *struct {
							Name      string `json:"name,omitempty"`
							Arguments string `json:"arguments,omitempty"`
						} `json:"function,omitempty"`
					} `json:"tool_calls,omitempty"`
				} `json:"delta"`
				FinishReason *string `json:"finish_reason"`
			} `json:"choices"`
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}

		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}
		if chunk.Error != nil {
			return nil, "", fmt.Errorf("API error: %s", chunk.Error.Message)
		}
		if len(chunk.Choices) == 0 {
			continue
		}

		delta := chunk.Choices[0].Delta

		if delta.Content != nil && *delta.Content != "" {
			textContent.WriteString(*delta.Content)
			events <- SSEEvent{Event: "text_delta", Data: map[string]any{"text": *delta.Content}}
		}

		for _, tcDelta := range delta.ToolCalls {
			idx := tcDelta.Index
			if tcDelta.ID != "" {
				toolCalls[idx] = &openaiToolCall{ID: tcDelta.ID, Type: "function"}
				argBuilders[idx] = &strings.Builder{}
			}
			tc, ok := toolCalls[idx]
			if !ok {
				continue
			}
			if tcDelta.Function != nil {
				if tcDelta.Function.Name != "" {
					tc.Function.Name = tcDelta.Function.Name
				}
				if tcDelta.Function.Arguments != "" {
					argBuilders[idx].WriteString(tcDelta.Function.Arguments)
				}
			}
		}

		select {
		case <-ctx.Done():
			return nil, "", ctx.Err()
		default:
		}
	}

	var result []openaiToolCall
	for i := 0; ; i++ {
		tc, ok := toolCalls[i]
		if !ok {
			break
		}
		args := "{}"
		if ab, ok := argBuilders[i]; ok && ab.Len() > 0 {
			args = ab.String()
		}
		tc.Function.Arguments = args
		result = append(result, *tc)
	}

	return result, textContent.String(), scanner.Err()
}

func (svc *AIService) buildOpenAIMessages(session *Session, systemPrompt string) []chatMsg {
	session.mu.Lock()
	msgs := make([]Message, len(session.Messages))
	copy(msgs, session.Messages)
	session.mu.Unlock()

	result := []chatMsg{{Role: "system", Content: systemPrompt}}

	for _, m := range msgs {
		switch m.Role {
		case "user":
			var text string
			if err := json.Unmarshal(m.Content, &text); err == nil {
				result = append(result, chatMsg{Role: "user", Content: text})
			}
		case "assistant", "tool":
			var stored chatMsg
			if err := json.Unmarshal(m.Content, &stored); err == nil {
				result = append(result, stored)
			}
		}
	}
	return result
}

func (svc *AIService) buildOpenAITools() []openaiTool {
	defs := svc.toolRegistry.GetToolDefinitions()
	tools := make([]openaiTool, 0, len(defs))
	for _, def := range defs {
		name, _ := def["name"].(string)
		desc, _ := def["description"].(string)
		tools = append(tools, openaiTool{
			Type:     "function",
			Function: openaiFunction{Name: name, Description: desc, Parameters: def["input_schema"]},
		})
	}
	return tools
}
