package vertex

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// DefaultVeoModel — Veo 3.1 preview (`veo-3.1-generate-preview`) generates
// synchronized audio (ambient + music) natively and supports reference
// images, with higher visual quality than Veo 3.0. Override with
// VERTEX_VEO_MODEL if the preview model is not enabled on the project.
const DefaultVeoModel = "veo-3.1-generate-preview"

type veoInstance struct {
	Prompt string `json:"prompt"`
}

type veoParameters struct {
	SampleCount      int    `json:"sampleCount"`
	DurationSeconds  int    `json:"durationSeconds"`
	AspectRatio      string `json:"aspectRatio,omitempty"`
	GenerateAudio    bool   `json:"generateAudio,omitempty"`
	PersonGeneration string `json:"personGeneration,omitempty"`
}

type veoRequest struct {
	Instances  []veoInstance `json:"instances"`
	Parameters veoParameters `json:"parameters"`
}

type veoStartResponse struct {
	Name string `json:"name"`
}

type veoOperation struct {
	Name  string `json:"name"`
	Done  bool   `json:"done"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
	Response *struct {
		Videos []struct {
			BytesBase64Encoded string `json:"bytesBase64Encoded,omitempty"`
			GcsURI             string `json:"gcsUri,omitempty"`
			MimeType           string `json:"mimeType,omitempty"`
		} `json:"videos"`
	} `json:"response,omitempty"`
}

// GenerateVideo runs Vertex Veo via :predictLongRunning, polls the operation,
// and returns the first video as raw bytes plus its MIME type. durationSec
// defaults to 5 seconds when <= 0.
//
// This helper is intentionally not wired into the pipeline yet — the
// LearnForge pipeline ships image+audio per lesson today, but the function is
// available for callers that want to add a video step.
func (c *Client) GenerateVideo(ctx context.Context, prompt string, durationSec int) ([]byte, string, error) {
	model := os.Getenv("VERTEX_VEO_MODEL")
	if model == "" {
		model = DefaultVeoModel
	}
	if durationSec <= 0 {
		// Veo 3 produces 8-second clips by default; that also matches the
		// usual length of a course intro narration.
		durationSec = 8
	}

	startEndpoint := fmt.Sprintf(
		"https://%s-aiplatform.googleapis.com/v1/projects/%s/locations/%s/publishers/google/models/%s:predictLongRunning",
		c.Location, c.ProjectID, c.Location, model,
	)
	pollEndpoint := fmt.Sprintf(
		"https://%s-aiplatform.googleapis.com/v1/projects/%s/locations/%s/publishers/google/models/%s:fetchPredictOperation",
		c.Location, c.ProjectID, c.Location, model,
	)

	req := veoRequest{
		Instances: []veoInstance{{Prompt: prompt}},
		Parameters: veoParameters{
			SampleCount:      1,
			DurationSeconds:  durationSec,
			AspectRatio:      "16:9",
			GenerateAudio:    true,
			PersonGeneration: "allow_adult",
		},
	}
	var start veoStartResponse
	if err := c.doJSON(ctx, startEndpoint, req, &start); err != nil {
		return nil, "", err
	}
	if start.Name == "" {
		return nil, "", errors.New("vertex veo: missing operation name")
	}

	deadline := time.Now().Add(10 * time.Minute)
	for {
		if ctx.Err() != nil {
			return nil, "", ctx.Err()
		}
		if time.Now().After(deadline) {
			return nil, "", errors.New("vertex veo: poll timed out after 10m")
		}

		op, err := c.fetchVeoOp(ctx, pollEndpoint, start.Name)
		if err != nil {
			return nil, "", err
		}
		if !op.Done {
			time.Sleep(10 * time.Second)
			continue
		}
		if op.Error != nil {
			return nil, "", fmt.Errorf("vertex veo: op error %d: %s", op.Error.Code, op.Error.Message)
		}
		if op.Response == nil || len(op.Response.Videos) == 0 {
			return nil, "", errors.New("vertex veo: no videos in response")
		}
		v := op.Response.Videos[0]
		mime := v.MimeType
		if mime == "" {
			mime = "video/mp4"
		}
		if v.BytesBase64Encoded == "" {
			if v.GcsURI != "" {
				return nil, "", fmt.Errorf("vertex veo: result stored in GCS (%s) — set inline output mode", v.GcsURI)
			}
			return nil, "", errors.New("vertex veo: empty video bytes")
		}
		data, err := base64.StdEncoding.DecodeString(v.BytesBase64Encoded)
		if err != nil {
			return nil, "", fmt.Errorf("vertex veo: decode base64: %w", err)
		}
		return data, mime, nil
	}
}

func (c *Client) fetchVeoOp(ctx context.Context, endpoint, opName string) (*veoOperation, error) {
	body, err := json.Marshal(map[string]string{"operationName": opName})
	if err != nil {
		return nil, err
	}
	token, err := c.accessToken(ctx)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("vertex veo: poll http: %w", err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("vertex veo: poll %d: %s", resp.StatusCode, truncate(string(respBody), 600))
	}
	var op veoOperation
	if err := json.Unmarshal(respBody, &op); err != nil {
		return nil, fmt.Errorf("vertex veo: parse op: %w", err)
	}
	return &op, nil
}
