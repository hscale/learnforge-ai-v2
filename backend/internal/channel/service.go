package channel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Service proxies channel operations to the channels-gateway admin API.
type Service struct {
	gatewayURL string
	adminToken string
	client     *http.Client
}

// NewService creates a channel service. Returns nil if gatewayURL is empty.
func NewService(gatewayURL, adminToken string) *Service {
	if gatewayURL == "" {
		return nil
	}
	return &Service{
		gatewayURL: gatewayURL,
		adminToken: adminToken,
		client:     &http.Client{Timeout: 15 * time.Second},
	}
}

// ListChannels returns all channel instances for a workspace (tenant).
func (s *Service) ListChannels(ctx context.Context, workspaceID string) ([]map[string]interface{}, error) {
	body, err := s.doRequest(ctx, "GET", "/admin/channels?tenant_id="+workspaceID, nil)
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		// Try unwrapping from { "channels": [...] }
		var wrapper struct {
			Channels []map[string]interface{} `json:"channels"`
		}
		if err2 := json.Unmarshal(body, &wrapper); err2 != nil {
			return nil, fmt.Errorf("parse channels response: %w", err)
		}
		result = wrapper.Channels
	}
	return result, nil
}

// ListChannelTypes returns supported channel types from the gateway.
func (s *Service) ListChannelTypes(ctx context.Context) ([]map[string]interface{}, error) {
	body, err := s.doRequest(ctx, "GET", "/admin/channel-types", nil)
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		var wrapper struct {
			Types []map[string]interface{} `json:"types"`
		}
		if err2 := json.Unmarshal(body, &wrapper); err2 != nil {
			return nil, fmt.Errorf("parse channel-types response: %w", err)
		}
		result = wrapper.Types
	}
	return result, nil
}

// CreateChannel creates a new channel instance.
func (s *Service) CreateChannel(ctx context.Context, workspaceID string, input map[string]interface{}) (map[string]interface{}, error) {
	input["tenant_id"] = workspaceID
	body, err := s.doRequest(ctx, "POST", "/admin/channels", input)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse create channel response: %w", err)
	}
	return result, nil
}

// UpdateChannel updates an existing channel instance.
func (s *Service) UpdateChannel(ctx context.Context, channelID string, input map[string]interface{}) (map[string]interface{}, error) {
	body, err := s.doRequest(ctx, "PUT", "/admin/channels/"+channelID, input)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse update channel response: %w", err)
	}
	return result, nil
}

// DeleteChannel removes a channel instance.
func (s *Service) DeleteChannel(ctx context.Context, channelID string) error {
	_, err := s.doRequest(ctx, "DELETE", "/admin/channels/"+channelID, nil)
	return err
}

// TestChannel checks health of a channel instance.
func (s *Service) TestChannel(ctx context.Context, channelID string) (map[string]interface{}, error) {
	body, err := s.doRequest(ctx, "GET", "/admin/channels/"+channelID+"/health", nil)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse health response: %w", err)
	}
	return result, nil
}

// SendMessage sends a message through a channel via the gateway's /internal/send endpoint.
func (s *Service) SendMessage(ctx context.Context, payload map[string]interface{}) (map[string]interface{}, error) {
	body, err := s.doRequest(ctx, "POST", "/internal/send", payload)
	if err != nil {
		return nil, err
	}
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse send response: %w", err)
	}
	return result, nil
}

// ZaloOAFollowers fetches followers from a Zalo OA channel instance with pagination.
func (s *Service) ZaloOAFollowers(ctx context.Context, instanceID string, offset, count int) (map[string]interface{}, error) {
	path := fmt.Sprintf("/admin/zalo-oa/followers/%s?offset=%d&count=%d", instanceID, offset, count)
	body, err := s.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse followers response: %w", err)
	}
	return result, nil
}

// StartZaloQR initiates a Zalo Personal QR code login session via the gateway.
func (s *Service) StartZaloQR(ctx context.Context) (map[string]interface{}, error) {
	body, err := s.doRequest(ctx, "POST", "/admin/zalo-personal/qr-start", nil)
	if err != nil {
		return nil, err
	}
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse qr-start response: %w", err)
	}
	return result, nil
}

// PollZaloQR polls the status of a Zalo Personal QR login session.
func (s *Service) PollZaloQR(ctx context.Context, sessionID string) (map[string]interface{}, error) {
	body, err := s.doRequest(ctx, "POST", "/admin/zalo-personal/qr-poll/"+sessionID, nil)
	if err != nil {
		return nil, err
	}
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse qr-poll response: %w", err)
	}
	return result, nil
}

// ZaloContacts fetches the friend list from a Zalo Personal channel instance.
func (s *Service) ZaloContacts(ctx context.Context, instanceID string) ([]map[string]interface{}, error) {
	body, err := s.doRequest(ctx, "GET", "/admin/zalo-personal/contacts/"+instanceID, nil)
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse zalo contacts response: %w", err)
	}
	return result, nil
}

func (s *Service) doRequest(ctx context.Context, method, path string, payload interface{}) ([]byte, error) {
	var bodyReader io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("marshal request: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, s.gatewayURL+path, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}

	if bodyReader != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if s.adminToken != "" {
		req.Header.Set("Authorization", "Bearer "+s.adminToken)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gateway request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("gateway returned %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}
