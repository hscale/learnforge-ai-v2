package graphql

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"bpms/internal/core/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SchemaGenerator generates GraphQL SDL from entity metadata.
// SDL is cached per workspace metadata version.
type SchemaGenerator struct {
	pool  *pgxpool.Pool
	cache sync.Map // key: "wsID:version" → string (SDL)
}

// NewSchemaGenerator creates a new schema generator.
func NewSchemaGenerator(pool *pgxpool.Pool) *SchemaGenerator {
	return &SchemaGenerator{pool: pool}
}

// GenerateSDL generates the complete GraphQL SDL for a workspace.
func (sg *SchemaGenerator) GenerateSDL(ctx context.Context, workspaceID uuid.UUID, version int) (string, error) {
	key := fmt.Sprintf("%s:%d", workspaceID, version)
	if cached, ok := sg.cache.Load(key); ok {
		return cached.(string), nil
	}

	sdl, err := sg.buildSDL(ctx, workspaceID)
	if err != nil {
		return "", err
	}

	sg.cache.Store(key, sdl)
	return sdl, nil
}

// InvalidateCache removes cached SDL for a workspace.
func (sg *SchemaGenerator) InvalidateCache(workspaceID uuid.UUID) {
	prefix := workspaceID.String() + ":"
	sg.cache.Range(func(key, _ interface{}) bool {
		if k, ok := key.(string); ok && strings.HasPrefix(k, prefix) {
			sg.cache.Delete(key)
		}
		return true
	})
}

func (sg *SchemaGenerator) buildSDL(ctx context.Context, workspaceID uuid.UUID) (string, error) {
	// Load all active objects
	objects, err := sg.loadObjects(ctx, workspaceID)
	if err != nil {
		return "", err
	}

	var b strings.Builder

	// Static types (always present)
	b.WriteString(staticSDL)
	b.WriteString("\n\n")

	// Generate types for each entity
	var queryExtensions []string
	var mutationExtensions []string

	for _, obj := range objects {
		fields, err := sg.loadFields(ctx, obj.ID)
		if err != nil {
			return "", err
		}

		typeName := ucFirst(obj.NameSingular)
		pluralName := obj.NamePlural

		// Type definition
		b.WriteString(sg.generateType(typeName, fields))
		b.WriteString("\n\n")

		// Connection + Edge
		b.WriteString(sg.generateConnection(typeName))
		b.WriteString("\n\n")

		// Filter input
		b.WriteString(sg.generateFilterInput(typeName, fields))
		b.WriteString("\n\n")

		// OrderBy input
		b.WriteString(sg.generateOrderByInput(typeName, fields))
		b.WriteString("\n\n")

		// Create/Update inputs
		b.WriteString(sg.generateCreateInput(typeName, fields))
		b.WriteString("\n\n")
		b.WriteString(sg.generateUpdateInput(typeName, fields))
		b.WriteString("\n\n")

		// Query extensions
		queryExtensions = append(queryExtensions,
			fmt.Sprintf("  findMany%s(filter: %sFilterInput, orderBy: [%sOrderByInput!], first: Int, after: Cursor): %sConnection!",
				ucFirst(pluralName), typeName, typeName, typeName),
			fmt.Sprintf("  findOne%s(filter: %sFilterInput!): %s", typeName, typeName, typeName),
		)

		// Mutation extensions
		mutationExtensions = append(mutationExtensions,
			fmt.Sprintf("  create%s(data: %sCreateInput!): %s!", typeName, typeName, typeName),
			fmt.Sprintf("  update%s(id: UUID!, data: %sUpdateInput!): %s!", typeName, typeName, typeName),
			fmt.Sprintf("  delete%s(id: UUID!): %s!", typeName, typeName),
			fmt.Sprintf("  destroy%s(id: UUID!): %s!", typeName, typeName),
			fmt.Sprintf("  restore%s(id: UUID!): %s!", typeName, typeName),
		)
	}

	// Extend Query
	if len(queryExtensions) > 0 {
		b.WriteString("extend type Query {\n")
		b.WriteString(strings.Join(queryExtensions, "\n"))
		b.WriteString("\n}\n\n")
	}

	// Extend Mutation
	if len(mutationExtensions) > 0 {
		b.WriteString("extend type Mutation {\n")
		b.WriteString(strings.Join(mutationExtensions, "\n"))
		b.WriteString("\n}\n")
	}

	return b.String(), nil
}

func (sg *SchemaGenerator) generateType(typeName string, fields []models.FieldMetadata) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("type %s {\n", typeName))
	b.WriteString("  id: UUID!\n")
	b.WriteString("  position: Float\n")

	for _, f := range fields {
		gqlType := fieldTypeToGraphQL(f.Type)
		if !f.IsNullable {
			gqlType += "!"
		}
		b.WriteString(fmt.Sprintf("  %s: %s\n", f.Name, gqlType))
	}

	b.WriteString("  createdAt: DateTime!\n")
	b.WriteString("  updatedAt: DateTime!\n")
	b.WriteString("  deletedAt: DateTime\n")
	b.WriteString("}")
	return b.String()
}

func (sg *SchemaGenerator) generateConnection(typeName string) string {
	return fmt.Sprintf(`type %sEdge {
  node: %s!
  cursor: Cursor!
}

type %sConnection {
  edges: [%sEdge!]!
  pageInfo: PageInfo!
  totalCount: Int!
}`, typeName, typeName, typeName, typeName)
}

func (sg *SchemaGenerator) generateFilterInput(typeName string, fields []models.FieldMetadata) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("input %sFilterInput {\n", typeName))
	b.WriteString("  id: UUIDFilterInput\n")

	for _, f := range fields {
		filterType := fieldTypeToFilterInput(f.Type)
		if filterType != "" {
			b.WriteString(fmt.Sprintf("  %s: %s\n", f.Name, filterType))
		}
	}

	b.WriteString("  and: [%sFilterInput!]\n")
	b.WriteString("  or: [%sFilterInput!]\n")
	b.WriteString("  not: %sFilterInput\n")
	b.WriteString("}")

	result := b.String()
	result = strings.ReplaceAll(result, "%s", typeName)
	return result
}

func (sg *SchemaGenerator) generateOrderByInput(typeName string, fields []models.FieldMetadata) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("input %sOrderByInput {\n", typeName))
	b.WriteString("  id: SortOrder\n")
	b.WriteString("  position: SortOrder\n")
	b.WriteString("  createdAt: SortOrder\n")
	b.WriteString("  updatedAt: SortOrder\n")

	for _, f := range fields {
		b.WriteString(fmt.Sprintf("  %s: SortOrder\n", f.Name))
	}

	b.WriteString("}")
	return b.String()
}

func (sg *SchemaGenerator) generateCreateInput(typeName string, fields []models.FieldMetadata) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("input %sCreateInput {\n", typeName))
	b.WriteString("  id: UUID\n")
	b.WriteString("  position: Float\n")

	for _, f := range fields {
		if f.IsSystem {
			continue
		}
		gqlType := fieldTypeToGraphQL(f.Type)
		// Create inputs are always nullable (user provides what they want)
		b.WriteString(fmt.Sprintf("  %s: %s\n", f.Name, gqlType))
	}

	b.WriteString("}")
	return b.String()
}

func (sg *SchemaGenerator) generateUpdateInput(typeName string, fields []models.FieldMetadata) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("input %sUpdateInput {\n", typeName))
	b.WriteString("  position: Float\n")

	for _, f := range fields {
		if f.IsSystem {
			continue
		}
		gqlType := fieldTypeToGraphQL(f.Type)
		b.WriteString(fmt.Sprintf("  %s: %s\n", f.Name, gqlType))
	}

	b.WriteString("}")
	return b.String()
}

func (sg *SchemaGenerator) loadObjects(ctx context.Context, workspaceID uuid.UUID) ([]models.ObjectMetadata, error) {
	rows, err := sg.pool.Query(ctx, `
		SELECT id, workspace_id, name_singular, name_plural, label_singular, label_plural,
		       description, icon, is_custom, is_active, is_system, is_remote, is_searchable,
		       is_label_synced_with_name, label_identifier_field_metadata_id,
		       image_identifier_field_metadata_id, module_name, created_at, updated_at
		FROM metadata.object_metadata
		WHERE workspace_id = $1 AND is_active = true
		ORDER BY name_singular
	`, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("load objects: %w", err)
	}
	defer rows.Close()

	var objects []models.ObjectMetadata
	for rows.Next() {
		var o models.ObjectMetadata
		err := rows.Scan(
			&o.ID, &o.WorkspaceID, &o.NameSingular, &o.NamePlural,
			&o.LabelSingular, &o.LabelPlural, &o.Description, &o.Icon,
			&o.IsCustom, &o.IsActive, &o.IsSystem, &o.IsRemote, &o.IsSearchable,
			&o.IsLabelSyncedWithName, &o.LabelIdentifierFieldMetadataID,
			&o.ImageIdentifierFieldMetadataID, &o.ModuleName, &o.CreatedAt, &o.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan object: %w", err)
		}
		objects = append(objects, o)
	}
	return objects, rows.Err()
}

func (sg *SchemaGenerator) loadFields(ctx context.Context, objectMetadataID uuid.UUID) ([]models.FieldMetadata, error) {
	rows, err := sg.pool.Query(ctx, `
		SELECT id, workspace_id, object_metadata_id, name, label, type,
		       description, icon, is_custom, is_active, is_system, is_nullable, is_unique,
		       default_value, options, settings, module_name, created_at, updated_at
		FROM metadata.field_metadata
		WHERE object_metadata_id = $1 AND is_active = true
		ORDER BY name
	`, objectMetadataID)
	if err != nil {
		return nil, fmt.Errorf("load fields: %w", err)
	}
	defer rows.Close()

	var fields []models.FieldMetadata
	for rows.Next() {
		var f models.FieldMetadata
		err := rows.Scan(
			&f.ID, &f.WorkspaceID, &f.ObjectMetadataID, &f.Name, &f.Label, &f.Type,
			&f.Description, &f.Icon, &f.IsCustom, &f.IsActive, &f.IsSystem,
			&f.IsNullable, &f.IsUnique, &f.DefaultValue, &f.Options, &f.Settings,
			&f.ModuleName, &f.CreatedAt, &f.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan field: %w", err)
		}
		fields = append(fields, f)
	}
	return fields, rows.Err()
}

// Type mapping helpers

func fieldTypeToGraphQL(fieldType string) string {
	switch strings.ToUpper(fieldType) {
	case "TEXT", "EMAIL", "PHONE", "LINK", "SELECT":
		return "String"
	case "NUMBER", "PERCENT", "RATING":
		return "Float"
	case "BOOLEAN":
		return "Boolean"
	case "DATE_TIME", "DATE":
		return "DateTime"
	case "UUID", "RELATION":
		return "UUID"
	case "CURRENCY":
		return "BigFloat"
	case "JSON", "MULTI_SELECT":
		return "JSON"
	case "INTEGER":
		return "Int"
	default:
		return "String"
	}
}

func fieldTypeToFilterInput(fieldType string) string {
	switch strings.ToUpper(fieldType) {
	case "TEXT", "EMAIL", "PHONE", "LINK", "SELECT":
		return "StringFilterInput"
	case "NUMBER", "PERCENT", "RATING", "CURRENCY":
		return "FloatFilterInput"
	case "BOOLEAN":
		return "BooleanFilterInput"
	case "DATE_TIME", "DATE":
		return "DateTimeFilterInput"
	case "UUID", "RELATION":
		return "UUIDFilterInput"
	case "INTEGER":
		return "IntFilterInput"
	default:
		return "StringFilterInput"
	}
}

func ucFirst(s string) string {
	if len(s) == 0 {
		return s
	}
	if s[0] >= 'a' && s[0] <= 'z' {
		return string(s[0]-32) + s[1:]
	}
	return s
}

// staticSDL contains the base GraphQL schema that's always present.
const staticSDL = `scalar UUID
scalar DateTime
scalar JSON
scalar Cursor
scalar BigFloat

enum SortOrder {
  AscNullsFirst
  AscNullsLast
  DescNullsFirst
  DescNullsLast
}

type PageInfo {
  hasNextPage: Boolean!
  hasPreviousPage: Boolean!
  startCursor: Cursor
  endCursor: Cursor
}

input UUIDFilterInput {
  eq: UUID
  neq: UUID
  in: [UUID!]
  is: FilterIs
}

input StringFilterInput {
  eq: String
  neq: String
  like: String
  ilike: String
  in: [String!]
  is: FilterIs
}

input FloatFilterInput {
  eq: Float
  neq: Float
  gt: Float
  gte: Float
  lt: Float
  lte: Float
  is: FilterIs
}

input IntFilterInput {
  eq: Int
  neq: Int
  gt: Int
  gte: Int
  lt: Int
  lte: Int
  is: FilterIs
}

input BooleanFilterInput {
  eq: Boolean
  is: FilterIs
}

input DateTimeFilterInput {
  eq: DateTime
  gt: DateTime
  gte: DateTime
  lt: DateTime
  lte: DateTime
  is: FilterIs
}

enum FilterIs {
  NULL
  NOT_NULL
}

type Query {
  currentUser: UserInfo
  currentWorkspace: Workspace
  currentWorkspaceMember: WorkspaceMember
  clientConfig: ClientConfig
}

type Mutation {
  getLoginTokenFromCredentials(email: String!, password: String!): LoginTokenResult!
  getAccessTokensFromLoginToken(loginToken: String!, workspaceId: UUID): AccessTokenResult!
  renewToken(appToken: String!): AccessTokenResult!
  signUp(input: SignUpInput!): SignUpResult!
  generateTransientToken: TransientTokenResult!
}

type LoginTokenResult {
  loginToken: AuthToken!
}

type AccessTokenResult {
  tokens: AuthTokenPair!
}

type SignUpResult {
  loginToken: AuthToken!
  workspace: WorkspaceBasic!
}

type TransientTokenResult {
  token: String!
  expiresAt: DateTime!
}

input SignUpInput {
  email: String!
  password: String!
  workspaceDisplayName: String
  firstName: String
  lastName: String
}

type AuthToken {
  token: String!
  expiresAt: DateTime!
}

type AuthTokenPair {
  accessToken: AuthToken!
  refreshToken: AuthToken!
}

type UserInfo {
  id: UUID!
  email: String!
  firstName: String
  lastName: String
}

type Workspace {
  id: UUID!
  displayName: String!
  logo: String
  subdomain: String
  allowImpersonation: Boolean!
  createdAt: DateTime!
  updatedAt: DateTime!
}

type WorkspaceBasic {
  id: UUID!
  displayName: String!
}

type WorkspaceMember {
  id: UUID!
  userId: UUID!
  workspaceId: UUID!
  name: MemberName!
  locale: String!
  avatarUrl: String
  role: String!
  createdAt: DateTime!
  updatedAt: DateTime!
}

type MemberName {
  firstName: String!
  lastName: String!
}

type ClientConfig {
  authProviders: AuthProviders!
  billing: BillingConfig!
  signInPrefilled: Boolean!
  signUpDisabled: Boolean!
  debugMode: Boolean!
  support: SupportConfig!
  captcha: CaptchaConfig!
}

type AuthProviders {
  google: Boolean!
  microsoft: Boolean!
  password: Boolean!
  sso: Boolean!
}

type BillingConfig {
  isBillingEnabled: Boolean!
}

type SupportConfig {
  supportDriver: String!
  supportFrontChatId: String
}

type CaptchaConfig {
  provider: String
  siteKey: String
}`
