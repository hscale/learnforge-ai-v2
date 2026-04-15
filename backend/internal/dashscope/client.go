package dashscope

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

const (
	// Available models on DashScope
	ModelQwen35Plus    = "qwen3.5-plus"    // Text + Vision + Deep Thinking (slow, best quality)
	ModelQwenPlus      = "qwen-plus"       // Text (fast, good quality, no thinking overhead)
	ModelQwenCoderPlus = "qwen3-coder-plus" // Text (code-optimized)

	defaultTimeout = 180 * time.Second
)

// Client communicates with DashScope via the Anthropic Messages API protocol.
type Client struct {
	apiKey   string
	endpoint string
	http     *http.Client
}

// NewClient creates a DashScope client using Anthropic Messages API format.
func NewClient(apiKey, endpoint string) *Client {
	return &Client{
		apiKey:   apiKey,
		endpoint: endpoint,
		http:     &http.Client{Timeout: defaultTimeout},
	}
}

// --- Anthropic Messages API types ---

// ContentBlock is a single content block in a message (text or image).
type ContentBlock struct {
	Type   string       `json:"type"`
	Text   string       `json:"text,omitempty"`
	Source *ImageSource `json:"source,omitempty"`
}

// ImageSource holds base64 image data (Anthropic format).
type ImageSource struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type"`
	Data      string `json:"data"`
}

// Message represents a chat message.
type Message struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

// MessagesRequest is the Anthropic Messages API request.
type MessagesRequest struct {
	Model       string    `json:"model"`
	MaxTokens   int       `json:"max_tokens"`
	Messages    []Message `json:"messages"`
	System      string    `json:"system,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
}

// MessagesResponse is the Anthropic Messages API response.
type MessagesResponse struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Role       string         `json:"role"`
	Model      string         `json:"model"`
	Content    []ContentBlock `json:"content"`
	StopReason string         `json:"stop_reason"`
	Usage      Usage          `json:"usage"`
}

// Usage holds token usage information.
type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// APIError represents an API error.
type APIError struct {
	StatusCode int
	Code       string `json:"code"`
	Message    string `json:"message"`
	RetryAfter int
}

func (e *APIError) Error() string {
	return fmt.Sprintf("dashscope: %d %s: %s", e.StatusCode, e.Code, e.Message)
}

// CreateMessage sends a message to the Anthropic Messages API.
func (c *Client) CreateMessage(ctx context.Context, req *MessagesRequest) (*MessagesResponse, error) {
	if req.MaxTokens == 0 {
		req.MaxTokens = 8192
	}

	url := c.endpoint + "/v1/messages"

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("dashscope: marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("dashscope: create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.apiKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("dashscope: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("dashscope: read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		apiErr := &APIError{StatusCode: resp.StatusCode}
		var errResp struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(respBody, &errResp) == nil {
			apiErr.Code = errResp.Error.Code
			apiErr.Message = errResp.Error.Message
		} else {
			apiErr.Message = string(respBody)
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			if ra := resp.Header.Get("Retry-After"); ra != "" {
				apiErr.RetryAfter, _ = strconv.Atoi(ra)
			}
		}
		return nil, apiErr
	}

	var msgResp MessagesResponse
	if err := json.Unmarshal(respBody, &msgResp); err != nil {
		return nil, fmt.Errorf("dashscope: unmarshal response: %w (body: %s)", err, string(respBody))
	}
	return &msgResp, nil
}

// GetTextContent extracts the text content from a response.
func (r *MessagesResponse) GetTextContent() string {
	for _, block := range r.Content {
		if block.Type == "text" {
			return block.Text
		}
	}
	return ""
}

// TextCompletion sends a simple text prompt and returns the response text.
func (c *Client) TextCompletion(ctx context.Context, model, systemPrompt, userPrompt string) (string, *Usage, error) {
	resp, err := c.CreateMessage(ctx, &MessagesRequest{
		Model:     model,
		MaxTokens: 8192,
		System:    systemPrompt,
		Messages:  []Message{{Role: "user", Content: userPrompt}},
	})
	if err != nil {
		return "", nil, err
	}
	return resp.GetTextContent(), &resp.Usage, nil
}

// VisionCompletion sends an image + text prompt to a vision-capable model.
func (c *Client) VisionCompletion(ctx context.Context, model, systemPrompt, userPrompt, base64Data, mediaType string) (string, *Usage, error) {
	content := []ContentBlock{
		{Type: "image", Source: &ImageSource{Type: "base64", MediaType: mediaType, Data: base64Data}},
		{Type: "text", Text: userPrompt},
	}

	resp, err := c.CreateMessage(ctx, &MessagesRequest{
		Model:     model,
		MaxTokens: 8192,
		System:    systemPrompt,
		Messages:  []Message{{Role: "user", Content: content}},
	})
	if err != nil {
		return "", nil, err
	}
	return resp.GetTextContent(), &resp.Usage, nil
}
