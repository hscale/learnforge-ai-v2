package vertex

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
)

// Default Google Cloud TTS voices per BCP-47 language. Vietnamese narration
// uses vi-VN-Neural2-A (female) which the LearnForge pipeline targets.
var defaultVoiceByLang = map[string]string{
	"vi-VN": "vi-VN-Neural2-A",
	"en-US": "en-US-Neural2-F",
	"ja-JP": "ja-JP-Neural2-B",
	"ko-KR": "ko-KR-Neural2-A",
	"zh-CN": "cmn-CN-Neural2-A",
	"fr-FR": "fr-FR-Neural2-A",
	"de-DE": "de-DE-Neural2-A",
	"es-ES": "es-ES-Neural2-A",
}

// TextToSpeech synthesises speech via Google Cloud TTS using the Vertex SA
// access token. Returns raw MP3 bytes. languageCode is BCP-47 (e.g. "vi-VN").
// voiceName overrides the per-language default (e.g. "vi-VN-Neural2-D").
func (c *Client) TextToSpeech(ctx context.Context, text, languageCode, voiceName string) ([]byte, error) {
	if strings.TrimSpace(text) == "" {
		return nil, fmt.Errorf("vertex tts: empty input")
	}
	if languageCode == "" {
		languageCode = "vi-VN"
	}
	if voiceName == "" {
		if v, ok := defaultVoiceByLang[languageCode]; ok {
			voiceName = v
		}
	}

	voice := map[string]any{"languageCode": languageCode}
	if voiceName != "" {
		voice["name"] = voiceName
	}

	body := map[string]any{
		"input": map[string]any{"text": text},
		"voice": voice,
		"audioConfig": map[string]any{
			"audioEncoding": "MP3",
			"speakingRate":  1.0,
		},
	}

	var resp struct {
		AudioContent string `json:"audioContent"`
	}
	if err := c.doJSON(ctx, "https://texttospeech.googleapis.com/v1/text:synthesize", body, &resp); err != nil {
		return nil, err
	}
	if resp.AudioContent == "" {
		return nil, fmt.Errorf("vertex tts: empty audioContent")
	}
	audio, err := base64.StdEncoding.DecodeString(resp.AudioContent)
	if err != nil {
		return nil, fmt.Errorf("vertex tts: decode audio: %w", err)
	}
	return audio, nil
}
