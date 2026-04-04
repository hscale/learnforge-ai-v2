package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"bpms/internal/config"
	"bpms/internal/module"
)

// CreateModuleExecutor implements the ai_create_module tool.
type CreateModuleExecutor struct {
	config   config.AIConfig
	client   *http.Client
	defStore *module.DefinitionStore
	registry *module.Registry
}

func NewCreateModuleExecutor(cfg config.AIConfig, defStore *module.DefinitionStore, registry *module.Registry) *CreateModuleExecutor {
	return &CreateModuleExecutor{
		config:   cfg,
		client:   &http.Client{Timeout: 120 * time.Second},
		defStore: defStore,
		registry: registry,
	}
}

type createModuleInput struct {
	Description string `json:"description"`
	Name        string `json:"name,omitempty"`
}

func (e *CreateModuleExecutor) Execute(ctx context.Context, tc ToolContext, input json.RawMessage) (json.RawMessage, error) {
	var in createModuleInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid input: %w", err)
	}
	if in.Description == "" {
		return nil, fmt.Errorf("description is required")
	}

	// Generate the module manifest using LLM
	manifest, err := e.GenerateManifest(ctx, in.Description, in.Name)
	if err != nil {
		return nil, fmt.Errorf("generate module: %w", err)
	}

	// Validate limits
	if len(manifest.Objects) > 10 {
		return nil, fmt.Errorf("module has %d objects (max 10). Please split into multiple modules", len(manifest.Objects))
	}

	// Save definition to DB
	if err := e.defStore.SaveDefinition(ctx, manifest.Name, manifest.Version, manifest.Description, manifest.Icon, manifest, "ai"); err != nil {
		return nil, fmt.Errorf("save module definition: %w", err)
	}

	// Install the module
	if err := e.registry.Install(ctx, tc.WorkspaceID, tc.Schema, manifest); err != nil {
		// Clean up definition on install failure
		e.defStore.DeleteDefinition(ctx, manifest.Name)
		return nil, fmt.Errorf("install module: %w", err)
	}

	// Build result summary
	objectNames := make([]string, len(manifest.Objects))
	for i, obj := range manifest.Objects {
		objectNames[i] = fmt.Sprintf("%s (%d fields)", obj.LabelPlural, len(obj.Fields))
	}

	return json.Marshal(map[string]any{
		"module":  manifest.Name,
		"version": manifest.Version,
		"objects": objectNames,
		"message": fmt.Sprintf("Created and installed module '%s' with %d objects: %s. The module is ready to use — you can see it in the sidebar and start creating records.",
			manifest.Name, len(manifest.Objects), strings.Join(objectNames, ", ")),
	})
}

// GenerateManifest generates a module manifest from a natural language description using LLM.
func (e *CreateModuleExecutor) GenerateManifest(ctx context.Context, description, suggestedName string) (*module.ModuleManifest, error) {
	prompt := fmt.Sprintf(`Generate a BPMS module manifest JSON for the following business domain:

"%s"

%sReturn a valid JSON object with this EXACT structure (no markdown, no explanation, ONLY JSON):

{
  "name": "module_name_lowercase",
  "version": "1.0.0",
  "description": "Brief description",
  "icon": "IconName",
  "objects": [
    {
      "nameSingular": "camelCase",
      "namePlural": "camelCasePlural",
      "labelSingular": "Human Label",
      "labelPlural": "Human Labels",
      "description": "What this object represents",
      "icon": "IconName",
      "isSearchable": true,
      "fields": [
        {"name": "camelCaseFieldName", "label": "Human Label", "type": "TEXT|NUMBER|BOOLEAN|DATE_TIME|EMAIL|PHONE|LINK|SELECT|MULTI_SELECT|CURRENCY|RATING|PERCENT|INTEGER|JSON", "isNullable": true, "isUnique": false, "isSystem": false}
      ]
    }
  ],
  "relations": [
    {"type": "MANY_TO_ONE", "sourceObject": "objectSingular", "sourceField": "targetObjectId", "targetObject": "targetSingular"}
  ],
  "navigation": [
    {"key": "module_name", "label": "module_name", "icon": "M..svg path..", "route": "", "order": 200},
    {"key": "module_name.objects", "label": "module_name.label", "icon": "M..svg path..", "route": "/objects/plural", "parent": "module_name", "order": 1}
  ],
  "translations": {
    "en": {"module_name": "Module Name", "nav_label_key": "Nav Label", "object.singular": "Label", "object.plural": "Labels"},
    "vi": {"module_name": "Tên Module", "nav_label_key": "Nhãn Nav", "object.singular": "Vietnamese Label", "object.plural": "Vietnamese Labels"}
  }
}

Rules:
- Use camelCase for field names (e.g., plateNumber, startDate, totalAmount)
- Use appropriate field types (email→EMAIL, phone→PHONE, date→DATE_TIME, money→CURRENCY, status→SELECT with options)
- For SELECT fields, add "options": {"values": ["OPTION1", "OPTION2"]}
- Create meaningful relations between objects (MANY_TO_ONE with sourceField ending in "Id")
- Include 5-12 fields per object (not counting system fields)
- Icon names should be valid Tabler icon names (e.g., IconCar, IconUser, IconBuilding)
- Navigation items: first one is the module group (no route), children have routes to /objects/{plural}
- Navigation icons should be simple SVG path strings (d attribute only)
- Include translations for both English and Vietnamese
- Translations MUST include nav keys: "module_{name}" for the group header, plus one key per nav item matching its labelKey (e.g., if labelKey is "core.vehicles", add key "vehicles")
- Maximum 10 objects per module
- Module name should be lowercase, no spaces (use underscore if needed)`, description,
		func() string {
			if suggestedName != "" {
				return fmt.Sprintf("Use '%s' as the module name.\n\n", suggestedName)
			}
			return ""
		}())

	// Call LLM
	reqBody := map[string]any{
		"model": e.config.Model,
		"messages": []map[string]any{
			{"role": "user", "content": prompt},
		},
		"max_tokens":  8192,
		"temperature": 0.2,
	}

	bodyBytes, _ := json.Marshal(reqBody)
	apiURL := strings.TrimRight(e.config.BaseURL, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+e.config.APIKey)

	resp, err := e.client.Do(req)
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

	// Parse the manifest JSON from response
	content := strings.TrimSpace(result.Choices[0].Message.Content)
	// Strip markdown code block if present
	if strings.HasPrefix(content, "```") {
		lines := strings.Split(content, "\n")
		if len(lines) > 2 {
			content = strings.Join(lines[1:len(lines)-1], "\n")
		}
	}

	var manifest module.ModuleManifest
	if err := json.Unmarshal([]byte(content), &manifest); err != nil {
		return nil, fmt.Errorf("parse generated manifest: %w (content length: %d)", err, len(content))
	}

	// Validate basics
	if manifest.Name == "" {
		return nil, fmt.Errorf("generated manifest has no name")
	}
	if len(manifest.Objects) == 0 {
		return nil, fmt.Errorf("generated manifest has no objects")
	}

	return &manifest, nil
}

func CreateModuleDefinition() map[string]any {
	return map[string]any{
		"name":        "ai_create_module",
		"description": "Create a complete business module from a natural language description. Generates objects, fields, relations, navigation, and translations — then installs immediately. Use when the user asks to create a new module, track something new, or add a business domain.",
		"input_schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"description": map[string]any{
					"type":        "string",
					"description": "Natural language description of the module (e.g., 'Fleet management with vehicles, drivers, trips, and maintenance logs')",
				},
				"name": map[string]any{
					"type":        "string",
					"description": "Optional module name (lowercase, no spaces). Auto-generated if omitted.",
				},
			},
			"required": []string{"description"},
		},
	}
}
