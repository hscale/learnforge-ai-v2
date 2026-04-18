package vertex

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
)

// DefaultImagenModel is the Vertex Imagen model used when VERTEX_IMAGEN_MODEL is unset.
const DefaultImagenModel = "imagen-3.0-generate-002"

type imagenInstance struct {
	Prompt string `json:"prompt"`
}

type imagenParameters struct {
	SampleCount     int    `json:"sampleCount"`
	AspectRatio     string `json:"aspectRatio,omitempty"`
	Language        string `json:"language,omitempty"`
	SafetyFilter    string `json:"safetySetting,omitempty"`
	PersonGeneration string `json:"personGeneration,omitempty"`
}

type imagenRequest struct {
	Instances  []imagenInstance `json:"instances"`
	Parameters imagenParameters `json:"parameters"`
}

type imagenResponse struct {
	Predictions []struct {
		BytesBase64Encoded string `json:"bytesBase64Encoded"`
		MimeType           string `json:"mimeType"`
		RAIFilteredReason  string `json:"raiFilteredReason,omitempty"`
	} `json:"predictions"`
}

// GenerateImage calls Vertex Imagen :predict and returns the first generated
// image as raw bytes plus its MIME type.
func (c *Client) GenerateImage(ctx context.Context, prompt string) ([]byte, string, error) {
	model := os.Getenv("VERTEX_IMAGEN_MODEL")
	if model == "" {
		model = DefaultImagenModel
	}
	endpoint := fmt.Sprintf(
		"https://%s-aiplatform.googleapis.com/v1/projects/%s/locations/%s/publishers/google/models/%s:predict",
		c.Location, c.ProjectID, c.Location, model,
	)
	req := imagenRequest{
		Instances: []imagenInstance{{Prompt: prompt}},
		Parameters: imagenParameters{
			SampleCount:      1,
			AspectRatio:      "16:9",
			Language:         "auto",
			PersonGeneration: "allow_adult",
		},
	}
	var resp imagenResponse
	if err := c.doJSON(ctx, endpoint, req, &resp); err != nil {
		return nil, "", err
	}
	if len(resp.Predictions) == 0 {
		return nil, "", errors.New("vertex imagen: no predictions returned")
	}
	p := resp.Predictions[0]
	if p.BytesBase64Encoded == "" {
		if p.RAIFilteredReason != "" {
			return nil, "", fmt.Errorf("vertex imagen: RAI filtered: %s", p.RAIFilteredReason)
		}
		return nil, "", errors.New("vertex imagen: empty image bytes")
	}
	mime := p.MimeType
	if mime == "" {
		mime = "image/png"
	}
	data, err := base64.StdEncoding.DecodeString(p.BytesBase64Encoded)
	if err != nil {
		return nil, "", fmt.Errorf("vertex imagen: decode base64: %w", err)
	}
	return data, mime, nil
}
