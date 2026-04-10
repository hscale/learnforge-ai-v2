package module

// ModuleManifest defines a BPMS module (e.g., CRM, HRM, Project).
type ModuleManifest struct {
	Name             string                       `json:"name"`
	Version          string                       `json:"version"`
	Description      string                       `json:"description"`
	Icon             string                       `json:"icon"`
	Objects          []ObjectDef                  `json:"objects"`
	Relations        []RelationDef                `json:"relations"`
	Triggers         []WorkflowNodeDef            `json:"triggers,omitempty"`
	Actions          []WorkflowNodeDef            `json:"actions,omitempty"`
	StarterWorkflows []StarterWorkflowDef         `json:"starterWorkflows,omitempty"`
	SeedRows         []SeedRowsDef                `json:"seedRows,omitempty"`
	PostInstallSQL   []string                     `json:"postInstallSql,omitempty"`
	Navigation       []NavigationDef              `json:"navigation,omitempty"`
	Translations     map[string]map[string]string `json:"translations,omitempty"` // lang → key → value
	Settings         []SettingDef                 `json:"settings,omitempty"`
	Permissions      []ManifestPermission         `json:"permissions,omitempty"`
}

// SeedRowsDef seeds data rows into a module object's table on install.
// The registry inserts each row into the workspace schema's table matching the camelCase object name.
// Existing rows matched by uniqueBy are updated; otherwise inserted. Use sparingly — this is
// for ship-in-box content like starter templates, not for user data.
type SeedRowsDef struct {
	ObjectName string                   `json:"objectName"`
	UniqueBy   string                   `json:"uniqueBy,omitempty"`
	Rows       []map[string]interface{} `json:"rows"`
}

// StarterWorkflowDef defines a pre-built workflow that ships with a module.
// Created as "draft" on install so users can review and activate.
type StarterWorkflowDef struct {
	Name          string                 `json:"name"`
	Description   string                 `json:"description"`
	TriggerType   string                 `json:"triggerType"`
	TriggerConfig map[string]interface{} `json:"triggerConfig,omitempty"`
	Definition    map[string]interface{} `json:"definition"`
}

// ManifestPermission defines a permission contributed by a module.
type ManifestPermission struct {
	Key         string `json:"key"`         // e.g., "crm.view_pipeline"
	Label       string `json:"label"`       // e.g., "View Pipeline"
	Description string `json:"description"` // e.g., "Can view the sales pipeline board"
	Category    string `json:"category"`    // e.g., "CRM"
}

// NavigationDef defines a sidebar menu item contributed by a module.
type NavigationDef struct {
	Key       string `json:"key"`
	Label     string `json:"label"`
	Icon      string `json:"icon"`
	Route     string `json:"route"`
	Parent    string `json:"parent,omitempty"`
	Order     int    `json:"order"`
	Role      string `json:"role,omitempty"`
}

// SettingDef defines a workspace setting contributed by a module.
type SettingDef struct {
	Key          string                 `json:"key"`
	Label        string                 `json:"label"`
	Category     string                 `json:"category"`
	InputType    string                 `json:"inputType"`
	Options      map[string]interface{} `json:"options,omitempty"`
	DefaultValue string                 `json:"defaultValue,omitempty"`
	Order        int                    `json:"order"`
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
