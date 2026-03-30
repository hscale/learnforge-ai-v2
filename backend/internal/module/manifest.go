package module

// ModuleManifest defines a BPMS module (e.g., CRM, HRM, Project).
type ModuleManifest struct {
	Name        string               `json:"name"`
	Version     string               `json:"version"`
	Description string               `json:"description"`
	Icon        string               `json:"icon"`
	Objects     []ObjectDef          `json:"objects"`
	Relations   []RelationDef        `json:"relations"`
	Triggers    []WorkflowNodeDef    `json:"triggers,omitempty"`
	Actions     []WorkflowNodeDef    `json:"actions,omitempty"`
}

// WorkflowNodeDef defines a workflow trigger or action contributed by a module.
type WorkflowNodeDef struct {
	Type         string                 `json:"type"`
	Label        string                 `json:"label"`
	Description  string                 `json:"description"`
	Icon         string                 `json:"icon"`
	Category     string                 `json:"category"`
	Color        string                 `json:"color"`
	ColorHex     string                 `json:"colorHex"`
	ConfigSchema map[string]interface{} `json:"configSchema,omitempty"`
}

// ObjectDef defines an entity within a module.
type ObjectDef struct {
	NameSingular  string     `json:"nameSingular"`
	NamePlural    string     `json:"namePlural"`
	LabelSingular string     `json:"labelSingular"`
	LabelPlural   string     `json:"labelPlural"`
	Description   string     `json:"description"`
	Icon          string     `json:"icon"`
	IsSearchable  bool       `json:"isSearchable"`
	Fields        []FieldDef `json:"fields"`
}

// FieldDef defines a field on an entity.
type FieldDef struct {
	Name        string                 `json:"name"`
	Label       string                 `json:"label"`
	Type        string                 `json:"type"`
	Description string                 `json:"description"`
	Icon        string                 `json:"icon"`
	IsNullable  bool                   `json:"isNullable"`
	IsUnique    bool                   `json:"isUnique"`
	IsSystem    bool                   `json:"isSystem"`
	Options     map[string]interface{} `json:"options,omitempty"`
	Settings    map[string]interface{} `json:"settings,omitempty"`
}

// RelationDef defines a relationship between objects.
type RelationDef struct {
	Type         string `json:"type"` // ONE_TO_MANY, MANY_TO_ONE, etc.
	SourceObject string `json:"sourceObject"`
	SourceField  string `json:"sourceField"`
	TargetObject string `json:"targetObject"`
}
