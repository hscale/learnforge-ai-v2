package dashscope

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	// DashScope OpenAI-compatible endpoint for non-chat APIs
	dashscopeOpenAIEndpoint = "https://dashscope-intl.aliyuncs.com/compatible-mode"

	ModelWanxTurbo = "wanx2.1-t2i-turbo" // Fast image generation
)

// ImageGenRequest is the OpenAI-compatible image generation request.
type ImageGenRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	N      int    `json:"n"`
	Size   string `json:"size"`
}

// ImageGenResponse is the OpenAI-compatible image generation response.
type ImageGenResponse struct {
	Data []struct {
		URL string `json:"url"`
	} `json:"data"`
}

// GenerateImage creates an image using Wanx text-to-image model via DashScope.
func (c *Client) GenerateImage(ctx context.Context, prompt string) (string, error) {
	req := ImageGenRequest{
		Model:  ModelWanxTurbo,
		Prompt: prompt,
		N:      1,
		Size:   "1024*1024",
	}

	body, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("dashscope image: marshal: %w", err)
	}

	url := dashscopeOpenAIEndpoint + "/v1/images/generations"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("dashscope image: create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("dashscope image: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("dashscope image: read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("dashscope image: %d: %s", resp.StatusCode, string(respBody))
	}

	var imgResp ImageGenResponse
	if err := json.Unmarshal(respBody, &imgResp); err != nil {
		return "", fmt.Errorf("dashscope image: unmarshal: %w", err)
	}

	if len(imgResp.Data) == 0 {
		return "", fmt.Errorf("dashscope image: no images returned")
	}

	return imgResp.Data[0].URL, nil
}
