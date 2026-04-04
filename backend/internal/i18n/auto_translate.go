package i18n

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"bpms/internal/config"

	"github.com/google/uuid"
)

// AutoTranslateService handles batch AI translation of UI strings.
type AutoTranslateService struct {
	config  config.AIConfig
	client  *http.Client
	i18nSvc *Service
}

// NewAutoTranslateService creates a new auto-translate service.
func NewAutoTranslateService(cfg config.AIConfig, i18nSvc *Service) *AutoTranslateService {
	return &AutoTranslateService{
		config: cfg,
		client: &http.Client{Timeout: 60 * time.Second},
		i18nSvc: i18nSvc,
	}
}

// TranslateAllForLanguage translates all English strings to the target language.
// Runs in background (goroutine-safe).
func (s *AutoTranslateService) TranslateAllForLanguage(ctx context.Context, workspaceID uuid.UUID, targetLangCode string) error {
	if s.config.APIKey == "" {
		return fmt.Errorf("AI API key not configured")
	}

	// Get all English keys grouped by namespace
	allKeys, err := s.i18nSvc.GetAllEnglishKeys(ctx, workspaceID)
	if err != nil {
		return fmt.Errorf("get english keys: %w", err)
	}

	totalTranslated := 0
	for namespace, keys := range allKeys {
		// Batch translate 50 keys at a time
		batch := make(map[string]string)
		for key, value := range keys {
			batch[key] = value
			if len(batch) >= 50 {
				translated, err := s.translateBatch(ctx, batch, targetLangCode)
				if err != nil {
					log.Printf("Auto-translate batch error for %s/%s: %v", namespace, targetLangCode, err)
					batch = make(map[string]string)
					continue
				}
				inserted, _, _, _ := s.i18nSvc.BulkUpsertTranslations(ctx, workspaceID, targetLangCode, translated, namespace, "ai")
				totalTranslated += inserted
				batch = make(map[string]string)
			}
		}
		// Remaining keys
		if len(batch) > 0 {
			translated, err := s.translateBatch(ctx, batch, targetLangCode)
			if err != nil {
				log.Printf("Auto-translate final batch error for %s/%s: %v", namespace, targetLangCode, err)
				continue
			}
			inserted, _, _, _ := s.i18nSvc.BulkUpsertTranslations(ctx, workspaceID, targetLangCode, translated, namespace, "ai")
			totalTranslated += inserted
		}
	}

	log.Printf("Auto-translated %d keys to %s for workspace %s", totalTranslated, targetLangCode, workspaceID)
	return nil
}

// TranslateKeys translates specific keys to a target language.
func (s *AutoTranslateService) TranslateKeys(ctx context.Context, workspaceID uuid.UUID, targetLangCode string, namespace string, keys map[string]string) (map[string]string, error) {
	if s.config.APIKey == "" {
		return nil, fmt.Errorf("AI API key not configured")
	}
	return s.translateBatch(ctx, keys, targetLangCode)
}

// translateBatch sends a batch of English strings to the LLM for translation.
func (s *AutoTranslateService) translateBatch(ctx context.Context, englishStrings map[string]string, targetLang string) (map[string]string, error) {
	// Build the translation prompt
	keysJSON, _ := json.Marshal(englishStrings)
	prompt := fmt.Sprintf(`Translate the following UI strings from English to %s.
Context: Business process management software (CRM, HRM, Finance, Project, etc.).
Rules:
- Return ONLY valid JSON: {"key": "translated_value", ...}
- Keep the same keys, only translate the values
- Preserve placeholders like {{variable}} exactly as-is
- Keep technical terms (API, UUID, URL, etc.) in English
- Be concise — these are UI labels, not sentences
- Do NOT add any explanation, just the JSON

Strings to translate:
%s`, getLanguageName(targetLang), string(keysJSON))

	// Call LLM via OpenAI-compatible API
	reqBody := map[string]any{
		"model": s.config.Model,
		"messages": []map[string]any{
			{"role": "user", "content": prompt},
		},
		"max_tokens":  4096,
		"temperature": 0.1,
	}

	bodyBytes, _ := json.Marshal(reqBody)
	apiURL := strings.TrimRight(s.config.BaseURL, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.config.APIKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("AI API call: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("AI API error (%d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	if len(result.Choices) == 0 {
		return nil, fmt.Errorf("no response from AI")
	}

	// Parse the JSON from the response content
	content := result.Choices[0].Message.Content
	// Strip markdown code block if present
	content = strings.TrimSpace(content)
	if strings.HasPrefix(content, "```") {
		lines := strings.Split(content, "\n")
		if len(lines) > 2 {
			content = strings.Join(lines[1:len(lines)-1], "\n")
		}
	}

	translated := make(map[string]string)
	if err := json.Unmarshal([]byte(content), &translated); err != nil {
		return nil, fmt.Errorf("parse translation JSON: %w (content: %s)", err, content[:min(200, len(content))])
	}

	return translated, nil
}

func getLanguageName(code string) string {
	names := map[string]string{
		"en": "English", "vi": "Vietnamese", "ja": "Japanese",
		"ko": "Korean", "zh": "Chinese (Simplified)", "fr": "French",
		"de": "German", "es": "Spanish", "pt": "Portuguese",
		"it": "Italian", "nl": "Dutch", "ru": "Russian",
		"ar": "Arabic", "th": "Thai", "id": "Indonesian",
		"ms": "Malay", "hi": "Hindi", "tr": "Turkish",
	}
	if name, ok := names[code]; ok {
		return name
	}
	return code
}
