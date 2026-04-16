package learnforge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// MemorixClient is a lightweight HTTP client for the Memorix semantic memory API.
type MemorixClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewMemorixClient creates a new client for the Memorix REST API.
func NewMemorixClient(baseURL string) *MemorixClient {
	return &MemorixClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// --- Types ---

// StoreMemoryRequest is the payload for POST /memory.
type StoreMemoryRequest struct {
	Tenant     string   `json:"tenant"`
	Project    string   `json:"project"`
	Agent      string   `json:"agent"`
	Text       string   `json:"text"`
	MemoryType string   `json:"memory_type,omitempty"`
	Scope      string   `json:"scope,omitempty"`
	TopicKey   string   `json:"topic_key,omitempty"`
	Tags       []string `json:"tags,omitempty"`
	Title      string   `json:"title,omitempty"`
	SessionID  string   `json:"session_id,omitempty"`
}

// SearchRequest is the payload for POST /search.
type SearchRequest struct {
	Query      string   `json:"query"`
	Tenant     string   `json:"tenant"`
	Project    string   `json:"project"`
	Agent      string   `json:"agent,omitempty"`
	TopK       int      `json:"top_k,omitempty"`
	MemoryType string   `json:"memory_type,omitempty"`
	Tags       []string `json:"tags,omitempty"`
}

// SearchResult is a single result from semantic search.
type SearchResult struct {
	ID       string  `json:"id"`
	Text     string  `json:"text"`
	Score    float64 `json:"score"`
	Title    string  `json:"title,omitempty"`
	Type     string  `json:"memory_type,omitempty"`
	Tags     []string `json:"tags,omitempty"`
	TopicKey string  `json:"topic_key,omitempty"`
}

// MemorixHealth is the response from GET /health.
type MemorixHealth struct {
	Status  string `json:"status"`
	Version string `json:"version,omitempty"`
}

// SessionResponse is the response from POST /session.
type SessionResponse struct {
	ID string `json:"id"`
}

// --- Methods ---

// Health checks if Memorix is reachable.
func (c *MemorixClient) Health(ctx context.Context) (*MemorixHealth, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/health", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("memorix health: status %d", resp.StatusCode)
	}
	var h MemorixHealth
	json.NewDecoder(resp.Body).Decode(&h)
	return &h, nil
}

// StartSession creates a new Memorix session.
func (c *MemorixClient) StartSession(ctx context.Context, tenant, project, agent, objective string) (string, error) {
	body := map[string]string{
		"tenant":    tenant,
		"project":   project,
		"agent":     agent,
		"objective": objective,
	}
	data, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/session", bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("start session: status %d", resp.StatusCode)
	}
	var sr SessionResponse
	json.NewDecoder(resp.Body).Decode(&sr)
	return sr.ID, nil
}

// EndSession ends a Memorix session with a summary.
func (c *MemorixClient) EndSession(ctx context.Context, sessionID, tenant, project, agent, summary string) error {
	body := map[string]string{
		"tenant":  tenant,
		"project": project,
		"agent":   agent,
		"summary": summary,
	}
	data, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, "PATCH", c.baseURL+"/session/"+sessionID, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

// StoreMemory stores a memory in Memorix.
func (c *MemorixClient) StoreMemory(ctx context.Context, mem StoreMemoryRequest) (string, error) {
	data, _ := json.Marshal(mem)
	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/memory", bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("store memory: status %d: %s", resp.StatusCode, string(body))
	}
	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	id, _ := result["id"].(string)
	return id, nil
}

// Search performs semantic search across stored memories.
func (c *MemorixClient) Search(ctx context.Context, sr SearchRequest) ([]SearchResult, error) {
	if sr.TopK == 0 {
		sr.TopK = 10
	}
	data, _ := json.Marshal(sr)
	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/search", bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("search: status %d", resp.StatusCode)
	}
	var results struct {
		Results []SearchResult `json:"results"`
	}
	json.NewDecoder(resp.Body).Decode(&results)
	return results.Results, nil
}
