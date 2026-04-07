package models

import (
	"time"

	"github.com/google/uuid"
)

// =============================================================================
// Auth & Workspace Models (kept as-is)
// =============================================================================

// User represents an authenticated user.
type User struct {
	ID                 uuid.UUID  `json:"id" db:"id"`
	Email              string     `json:"email" db:"email"`
	PasswordHash       *string    `json:"-" db:"password_hash"`
	FirstName          *string    `json:"firstName" db:"first_name"`
	LastName           *string    `json:"lastName" db:"last_name"`
	IsEmailVerified    bool       `json:"isEmailVerified" db:"is_email_verified"`
	DefaultWorkspaceID *uuid.UUID `json:"defaultWorkspaceId" db:"default_workspace_id"`
	GoogleSub          *string    `json:"googleSub" db:"google_sub"`
	IsPlatformAdmin    bool       `json:"isPlatformAdmin" db:"is_platform_admin"`
	IsDisabled         bool       `json:"isDisabled" db:"is_disabled"`
	CreatedAt          time.Time  `json:"createdAt" db:"created_at"`
	UpdatedAt          time.Time  `json:"updatedAt" db:"updated_at"`
	DeletedAt          *time.Time `json:"deletedAt" db:"deleted_at"`
}

// Workspace represents a BPMS workspace/tenant.
type Workspace struct {
	ID                 uuid.UUID  `json:"id" db:"id"`
	DisplayName        string     `json:"displayName" db:"display_name"`
	Subdomain          *string    `json:"subdomain" db:"subdomain"`
	Logo               *string    `json:"logo" db:"logo"`
	DatabaseSchema     string     `json:"databaseSchema" db:"database_schema"`
	AllowImpersonation bool       `json:"allowImpersonation" db:"allow_impersonation"`
	SubscriptionStatus string     `json:"subscriptionStatus" db:"subscription_status"`
	MetadataVersion    int        `json:"metadataVersion" db:"metadata_version"`
	Timezone           string     `json:"timezone" db:"timezone"`
	DefaultCurrency    string     `json:"defaultCurrency" db:"default_currency"`
	DateFormat         string     `json:"dateFormat" db:"date_format"`
	CreatedAt          time.Time  `json:"createdAt" db:"created_at"`
	UpdatedAt          time.Time  `json:"updatedAt" db:"updated_at"`
	DeletedAt          *time.Time `json:"deletedAt" db:"deleted_at"`
}

// WorkspaceMember represents a user's membership in a workspace.
type WorkspaceMember struct {
	ID            uuid.UUID  `json:"id" db:"id"`
	UserID        uuid.UUID  `json:"userId" db:"user_id"`
	WorkspaceID   uuid.UUID  `json:"workspaceId" db:"workspace_id"`
	Role          string     `json:"role" db:"role"`
	Locale        string     `json:"locale" db:"locale"`
	AvatarUrl     *string    `json:"avatarUrl" db:"avatar_url"`
	NameFirstName *string    `json:"nameFirstName" db:"name_first_name"`
	NameLastName  *string    `json:"nameLastName" db:"name_last_name"`
	CreatedAt     time.Time  `json:"createdAt" db:"created_at"`
	UpdatedAt     time.Time  `json:"updatedAt" db:"updated_at"`
	DeletedAt     *time.Time `json:"deletedAt" db:"deleted_at"`
}

// AppToken represents stored tokens (refresh, API key, login).
type AppToken struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	UserID      uuid.UUID  `json:"userId" db:"user_id"`
	WorkspaceID *uuid.UUID `json:"workspaceId" db:"workspace_id"`
	Type        string     `json:"type" db:"type"`
	Value       string     `json:"value" db:"value"`
	Name        *string    `json:"name" db:"name"`
	ExpiresAt   time.Time  `json:"expiresAt" db:"expires_at"`
	RevokedAt   *time.Time `json:"revokedAt" db:"revoked_at"`
	CreatedAt   time.Time  `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time  `json:"updatedAt" db:"updated_at"`
}

// =============================================================================
// Metadata Models
// =============================================================================

// ObjectMetadata represents an entity definition.
type ObjectMetadata struct {
	ID                             uuid.UUID  `json:"id" db:"id"`
	WorkspaceID                    uuid.UUID  `json:"workspaceId" db:"workspace_id"`
	NameSingular                   string     `json:"nameSingular" db:"name_singular"`
	NamePlural                     string     `json:"namePlural" db:"name_plural"`
	LabelSingular                  string     `json:"labelSingular" db:"label_singular"`
	LabelPlural                    string     `json:"labelPlural" db:"label_plural"`
	Description                    *string    `json:"description" db:"description"`
	Icon                           *string    `json:"icon" db:"icon"`
	IsCustom                       bool       `json:"isCustom" db:"is_custom"`
	IsActive                       bool       `json:"isActive" db:"is_active"`
	IsSystem                       bool       `json:"isSystem" db:"is_system"`
	IsRemote                       bool       `json:"isRemote" db:"is_remote"`
	IsSearchable                   bool       `json:"isSearchable" db:"is_searchable"`
	IsLabelSyncedWithName          bool       `json:"isLabelSyncedWithName" db:"is_label_synced_with_name"`
	LabelIdentifierFieldMetadataID *uuid.UUID `json:"labelIdentifierFieldMetadataId" db:"label_identifier_field_metadata_id"`
	ImageIdentifierFieldMetadataID *uuid.UUID `json:"imageIdentifierFieldMetadataId" db:"image_identifier_field_metadata_id"`
	ModuleName                     *string    `json:"moduleName" db:"module_name"`
	CreatedAt                      time.Time  `json:"createdAt" db:"created_at"`
	UpdatedAt                      time.Time  `json:"updatedAt" db:"updated_at"`
}

// FieldMetadata represents a field on an entity.
type FieldMetadata struct {
	ID               uuid.UUID              `json:"id" db:"id"`
	WorkspaceID      uuid.UUID              `json:"workspaceId" db:"workspace_id"`
	ObjectMetadataID uuid.UUID              `json:"objectMetadataId" db:"object_metadata_id"`
	Name             string                 `json:"name" db:"name"`
	Label            string                 `json:"label" db:"label"`
	Type             string                 `json:"type" db:"type"`
	Description      *string                `json:"description" db:"description"`
	Icon             *string                `json:"icon" db:"icon"`
	IsCustom         bool                   `json:"isCustom" db:"is_custom"`
	IsActive         bool                   `json:"isActive" db:"is_active"`
	IsSystem         bool                   `json:"isSystem" db:"is_system"`
	IsNullable       bool                   `json:"isNullable" db:"is_nullable"`
	IsUnique         bool                   `json:"isUnique" db:"is_unique"`
	DefaultValue     map[string]interface{} `json:"defaultValue" db:"default_value"`
	Options          map[string]interface{} `json:"options" db:"options"`
	Settings         map[string]interface{} `json:"settings" db:"settings"`
	ModuleName       *string                `json:"moduleName" db:"module_name"`
	CreatedAt        time.Time              `json:"createdAt" db:"created_at"`
	UpdatedAt        time.Time              `json:"updatedAt" db:"updated_at"`
}

// =============================================================================
// Process Engine Models
// =============================================================================

// ProcessDefinition defines a state machine for an entity type.
type ProcessDefinition struct {
	ID               uuid.UUID `json:"id" db:"id"`
	WorkspaceID      uuid.UUID `json:"workspaceId" db:"workspace_id"`
	ObjectMetadataID uuid.UUID `json:"objectMetadataId" db:"object_metadata_id"`
	Name             string    `json:"name" db:"name"`
	Description      *string   `json:"description" db:"description"`
	StateField       string    `json:"stateField" db:"state_field"`
	IsActive         bool      `json:"isActive" db:"is_active"`
	CreatedAt        time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt        time.Time `json:"updatedAt" db:"updated_at"`
}

// ProcessState represents a state in a process definition.
type ProcessState struct {
	ID                  uuid.UUID `json:"id" db:"id"`
	ProcessDefinitionID uuid.UUID `json:"processDefinitionId" db:"process_definition_id"`
	Name                string    `json:"name" db:"name"`
	Label               string    `json:"label" db:"label"`
	Color               *string   `json:"color" db:"color"`
	Position            int       `json:"position" db:"position"`
	IsInitial           bool      `json:"isInitial" db:"is_initial"`
	IsFinal             bool      `json:"isFinal" db:"is_final"`
	CreatedAt           time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt           time.Time `json:"updatedAt" db:"updated_at"`
}

// ProcessTransition represents an allowed state transition.
type ProcessTransition struct {
	ID                  uuid.UUID              `json:"id" db:"id"`
	ProcessDefinitionID uuid.UUID              `json:"processDefinitionId" db:"process_definition_id"`
	FromStateID         uuid.UUID              `json:"fromStateId" db:"from_state_id"`
	ToStateID           uuid.UUID              `json:"toStateId" db:"to_state_id"`
	Name                string                 `json:"name" db:"name"`
	Condition           map[string]interface{} `json:"condition" db:"condition"`
	CreatedAt           time.Time              `json:"createdAt" db:"created_at"`
	UpdatedAt           time.Time              `json:"updatedAt" db:"updated_at"`
}

// =============================================================================
// Automation Engine Models
// =============================================================================

// AutomationRule defines a when-X-do-Y rule.
type AutomationRule struct {
	ID            uuid.UUID              `json:"id" db:"id"`
	WorkspaceID   uuid.UUID              `json:"workspaceId" db:"workspace_id"`
	Name          string                 `json:"name" db:"name"`
	Description   *string                `json:"description" db:"description"`
	TriggerEvent  string                 `json:"triggerEvent" db:"trigger_event"`
	TriggerObject *string                `json:"triggerObject" db:"trigger_object"`
	Condition     map[string]interface{} `json:"condition" db:"condition"`
	IsActive      bool                   `json:"isActive" db:"is_active"`
	CreatedAt     time.Time              `json:"createdAt" db:"created_at"`
	UpdatedAt     time.Time              `json:"updatedAt" db:"updated_at"`
}

// =============================================================================
// Module System Models
// =============================================================================

// ModuleInstallation tracks which modules are installed in a workspace.
type ModuleInstallation struct {
	ID            uuid.UUID `json:"id" db:"id"`
	WorkspaceID   uuid.UUID `json:"workspaceId" db:"workspace_id"`
	ModuleName    string    `json:"moduleName" db:"module_name"`
	ModuleVersion string    `json:"moduleVersion" db:"module_version"`
	IsActive      bool      `json:"isActive" db:"is_active"`
	CreatedAt     time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt     time.Time `json:"updatedAt" db:"updated_at"`
}

// =============================================================================
// Generic Connection (Relay pagination)
// =============================================================================

// Connection is a generic Relay-style connection.
type Connection[T any] struct {
	Edges      []Edge[T] `json:"edges"`
	PageInfo   PageInfo  `json:"pageInfo"`
	TotalCount int       `json:"totalCount"`
}

// Edge wraps a node with a cursor.
type Edge[T any] struct {
	Node   T      `json:"node"`
	Cursor string `json:"cursor"`
}

// PageInfo for Relay pagination.
type PageInfo struct {
	HasNextPage     bool    `json:"hasNextPage"`
	HasPreviousPage bool    `json:"hasPreviousPage"`
	StartCursor     *string `json:"startCursor"`
	EndCursor       *string `json:"endCursor"`
}
