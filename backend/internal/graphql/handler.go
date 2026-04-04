package graphql

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"bpms/internal/auth"
	"bpms/internal/core/service"
	"bpms/internal/engine/entity"
	"bpms/internal/graphql/middleware"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Request is the incoming GraphQL request body.
type Request struct {
	Query         string                 `json:"query"`
	OperationName string                 `json:"operationName"`
	Variables     map[string]interface{} `json:"variables"`
}

// Response is the outgoing GraphQL response body.
type Response struct {
	Data   interface{}    `json:"data"`
	Errors []GraphQLError `json:"errors,omitempty"`
}

// GraphQLError represents a GraphQL error.
type GraphQLError struct {
	Message    string                 `json:"message"`
	Extensions map[string]interface{} `json:"extensions,omitempty"`
}

// Handler serves the main /graphql endpoint.
// Two-phase routing: static auth routes + dynamic entity matching.
type Handler struct {
	pool            *pgxpool.Pool
	authSvc         *service.AuthService
	tokenSvc        *auth.TokenService
	entityResolver  *EntityResolver
	processResolver   *ProcessResolver
	executionResolver *ExecutionResolver
	schemaGen         *SchemaGenerator

	// objectLookup maps namePlural → nameSingular for dynamic routing.
	// Loaded from metadata.object_metadata on first request per workspace.
	objectCache objectCacheLookup
}

type objectCacheLookup struct {
	pool *pgxpool.Pool
}

// NewHandler creates a new GraphQL handler.
func NewHandler(pool *pgxpool.Pool, engine *entity.Engine, authSvc *service.AuthService, tokenSvc *auth.TokenService) *Handler {
	return &Handler{
		pool:           pool,
		authSvc:        authSvc,
		tokenSvc:       tokenSvc,
		entityResolver: NewEntityResolver(pool, engine),
		schemaGen:      NewSchemaGenerator(pool),
		objectCache:    objectCacheLookup{pool: pool},
	}
}

// SetProcessResolver sets the process resolver (optional, set after construction).
func (h *Handler) SetProcessResolver(pr *ProcessResolver) {
	h.processResolver = pr
}

// SetExecutionResolver sets the workflow execution resolver (optional, set after construction).
func (h *Handler) SetExecutionResolver(er *ExecutionResolver) {
	h.executionResolver = er
}

// SchemaGenerator returns the schema generator (used by main.go for schema endpoint).
func (h *Handler) SchemaGenerator() *SchemaGenerator {
	return h.schemaGen
}

// ServeHTTP handles GraphQL requests.
// The /graphql endpoint is public (auth mutations don't need JWT),
// but entity operations require JWT. We optionally parse JWT when present.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// Optionally parse JWT from Authorization header (sets user/workspace context if valid)
	ctx := r.Context()
	if authHeader := r.Header.Get("Authorization"); authHeader != "" {
		if claims, err := h.tokenSvc.ValidateToken(authHeader); err == nil && claims.Type == auth.TokenTypeAccess {
			ctx = auth.WithClaims(ctx, claims)
		}
	}

	result, err := h.execute(ctx, &req)
	if err != nil {
		writeResponse(w, &Response{
			Errors: []GraphQLError{{
				Message:    err.Error(),
				Extensions: map[string]interface{}{"code": "INTERNAL_SERVER_ERROR"},
			}},
		})
		return
	}

	writeResponse(w, &Response{Data: result})
}

// Static auth routes.
var authRoutes = map[string]bool{
	"getLoginTokenFromCredentials":  true,
	"getAccessTokensFromLoginToken": true,
	"renewToken":                    true,
	"signUp":                        true,
	"googleLogin":                   true,
	"generateTransientToken":        true,
	"clientConfig":                  true,
	"currentUser":                   true,
	"currentWorkspace":              true,
	"currentWorkspaceMember":        true,
	"inviteMember":                  true,
	"removeMember":                  true,
	"updateMemberRole":              true,
	"listWorkspaceMembers":          true,
	"listUserWorkspaces":            true,
	"switchWorkspace":               true,
	"updateWorkspace":               true,
	"updateProfile":                 true,
	"changePassword":                true,
	"linkGoogleAccount":             true,
	"createWorkspace":               true,
	"leaveWorkspace":                true,
}

func (h *Handler) execute(ctx context.Context, req *Request) (interface{}, error) {
	op := extractOperation(req.Query, req.OperationName)

	// Phase 1: Static auth routes
	if authRoutes[op] {
		return h.executeAuth(ctx, op, req.Variables)
	}

	// Phase 2: Process operations
	if h.processResolver != nil {
		switch op {
		case "startProcess":
			return h.processResolver.ResolveStartProcess(ctx, req.Variables)
		case "transitionProcess":
			return h.processResolver.ResolveTransition(ctx, req.Variables)
		case "processInstance":
			return h.processResolver.ResolveGetInstance(ctx, req.Variables)
		case "processHistory":
			return h.processResolver.ResolveGetHistory(ctx, req.Variables)
		}
	}

	// Phase 2.5: Workflow execution operations
	if h.executionResolver != nil && IsExecutionOp(op) {
		return h.executionResolver.Resolve(ctx, op, req.Variables)
	}

	// Phase 3: Dynamic entity matching
	return h.executeEntity(ctx, op, req.Variables)
}

func (h *Handler) executeAuth(ctx context.Context, op string, vars map[string]interface{}) (interface{}, error) {
	switch op {
	case "getLoginTokenFromCredentials":
		return h.resolveGetLoginToken(ctx, vars)
	case "getAccessTokensFromLoginToken":
		return h.resolveGetAccessTokens(ctx, vars)
	case "renewToken":
		return h.resolveRenewToken(ctx, vars)
	case "signUp":
		return h.resolveSignUp(ctx, vars)
	case "googleLogin":
		return h.resolveGoogleLogin(ctx, vars)
	case "generateTransientToken":
		return h.resolveGenerateTransientToken(ctx)
	case "clientConfig":
		return h.resolveClientConfig()
	case "currentUser":
		return h.resolveCurrentUser(ctx)
	case "currentWorkspace":
		return h.resolveCurrentWorkspace(ctx)
	case "currentWorkspaceMember":
		return h.resolveCurrentWorkspaceMember(ctx)
	case "inviteMember":
		if err := requireAdminRole(ctx); err != nil {
			return nil, err
		}
		return h.resolveInviteMember(ctx, vars)
	case "removeMember":
		if err := requireAdminRole(ctx); err != nil {
			return nil, err
		}
		return h.resolveRemoveMember(ctx, vars)
	case "updateMemberRole":
		if err := requireAdminRole(ctx); err != nil {
			return nil, err
		}
		return h.resolveUpdateMemberRole(ctx, vars)
	case "listWorkspaceMembers":
		return h.resolveListWorkspaceMembers(ctx)
	case "listUserWorkspaces":
		return h.resolveListUserWorkspaces(ctx)
	case "switchWorkspace":
		return h.resolveSwitchWorkspace(ctx, vars)
	case "updateWorkspace":
		if err := requireAdminRole(ctx); err != nil {
			return nil, err
		}
		return h.resolveUpdateWorkspace(ctx, vars)
	case "updateProfile":
		return h.resolveUpdateProfile(ctx, vars)
	case "changePassword":
		return h.resolveChangePassword(ctx, vars)
	case "linkGoogleAccount":
		return h.resolveLinkGoogleAccount(ctx, vars)
	case "createWorkspace":
		return h.resolveCreateWorkspace(ctx, vars)
	case "leaveWorkspace":
		return h.resolveLeaveWorkspace(ctx, vars)
	default:
		return nil, fmt.Errorf("unknown auth operation: %s", op)
	}
}

func (h *Handler) executeEntity(ctx context.Context, op string, vars map[string]interface{}) (interface{}, error) {
	// Get workspace ID for object lookup
	wsIDStr := auth.WorkspaceIDFromCtx(ctx)
	if wsIDStr == "" {
		var err error
		ctx, err = middleware.SetSearchPath(ctx, h.pool)
		if err != nil {
			return nil, fmt.Errorf("workspace context required for entity operations")
		}
		wsIDStr = auth.WorkspaceIDFromCtx(ctx)
	}

	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID")
	}

	// Load object lookup for this workspace
	pluralMap, singularSet, err := h.objectCache.load(ctx, wsID)
	if err != nil {
		return nil, fmt.Errorf("load object metadata: %w", err)
	}

	action, objectName := parseEntityOp(op, pluralMap, singularSet)
	if objectName == "" {
		return nil, fmt.Errorf("unknown operation: %s", op)
	}

	// Permission enforcement based on role
	// Matrix:
	//   admin/manager: all actions
	//   editor/member: create, read, update — no delete
	//   viewer: read only
	if err := checkPermission(auth.RoleFromCtx(ctx), action); err != nil {
		return nil, err
	}

	switch action {
	case "findMany":
		return h.entityResolver.ResolveFindMany(ctx, objectName, vars)
	case "findOne":
		return h.entityResolver.ResolveFindOne(ctx, objectName, vars)
	case "create":
		return h.entityResolver.ResolveCreate(ctx, objectName, vars)
	case "update":
		return h.entityResolver.ResolveUpdate(ctx, objectName, vars)
	case "delete":
		return h.entityResolver.ResolveDelete(ctx, objectName, vars)
	case "destroy":
		return h.entityResolver.ResolveDestroy(ctx, objectName, vars)
	case "restore":
		return h.entityResolver.ResolveRestore(ctx, objectName, vars)
	default:
		return nil, fmt.Errorf("unknown action: %s", action)
	}
}

// parseEntityOp extracts (action, objectName) from operations like:
// "findManyPeople" → ("findMany", "person")
// "createPerson" → ("create", "person")
// "people" → ("findMany", "person")
func parseEntityOp(op string, pluralMap map[string]string, singularSet map[string]bool) (string, string) {
	// Direct plural name → findMany (e.g., "people" → findMany person)
	if singular, ok := pluralMap[op]; ok {
		return "findMany", singular
	}

	// findMany{Plural} (e.g., "findManyPeople" → findMany person)
	if strings.HasPrefix(op, "findMany") {
		plural := lcFirst(strings.TrimPrefix(op, "findMany"))
		if singular, ok := pluralMap[plural]; ok {
			return "findMany", singular
		}
	}

	// findOne{Singular} (e.g., "findOnePerson" → findOne person)
	if strings.HasPrefix(op, "findOne") {
		singular := lcFirst(strings.TrimPrefix(op, "findOne"))
		if singularSet[singular] {
			return "findOne", singular
		}
	}

	// Mutation prefixes: create/update/delete/destroy/restore
	for _, prefix := range []string{"create", "update", "delete", "destroy", "restore"} {
		if strings.HasPrefix(op, prefix) {
			singular := lcFirst(strings.TrimPrefix(op, prefix))
			if singular != "" && singularSet[singular] {
				return prefix, singular
			}
		}
	}

	// Direct singular → findOne (e.g., "person")
	if singularSet[op] {
		return "findOne", op
	}

	return "", ""
}

// objectCacheLookup loads plural→singular mapping from metadata.
func (ol *objectCacheLookup) load(ctx context.Context, wsID uuid.UUID) (map[string]string, map[string]bool, error) {
	rows, err := ol.pool.Query(ctx,
		"SELECT name_singular, name_plural FROM metadata.object_metadata WHERE workspace_id = $1 AND is_active = true",
		wsID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	pluralMap := make(map[string]string)
	singularSet := make(map[string]bool)

	for rows.Next() {
		var singular, plural string
		if err := rows.Scan(&singular, &plural); err != nil {
			return nil, nil, err
		}
		pluralMap[plural] = singular
		singularSet[singular] = true
	}

	return pluralMap, singularSet, rows.Err()
}

// Permission helpers

// checkPermission enforces RBAC at the GraphQL entity level.
//
//	admin/manager: all actions allowed
//	editor/member: create, read, update — delete/destroy blocked
//	viewer: read only (findMany, findOne)
//	unknown/"": allow (backward compat for unauthenticated auth routes)
func requireAdminRole(ctx context.Context) error {
	role := auth.RoleFromCtx(ctx)
	if role != "admin" && role != "owner" && role != "" {
		return fmt.Errorf("permission denied: this operation requires admin role")
	}
	return nil
}

func checkPermission(role string, action string) error {
	switch role {
	case "admin", "manager", "":
		return nil
	case "editor", "member":
		if action == "delete" || action == "destroy" {
			return fmt.Errorf("permission denied: %ss cannot delete records", role)
		}
		return nil
	case "viewer":
		if action == "findMany" || action == "findOne" {
			return nil
		}
		return fmt.Errorf("permission denied: viewers cannot %s records", action)
	default:
		return nil
	}
}

func isMutationAction(action string) bool {
	switch action {
	case "create", "update", "delete", "destroy", "restore":
		return true
	}
	return false
}

func isDeleteAction(action string) bool {
	return action == "delete" || action == "destroy"
}

// Helpers shared across handler files

func lcFirst(s string) string {
	if len(s) == 0 {
		return s
	}
	if s[0] >= 'A' && s[0] <= 'Z' {
		return string(s[0]+32) + s[1:]
	}
	return s
}

func tokenPairToMap(pair auth.TokenPair) map[string]interface{} {
	return map[string]interface{}{
		"accessToken": map[string]interface{}{
			"token":     pair.AccessToken.Token,
			"expiresAt": pair.AccessToken.ExpiresAt,
		},
		"refreshToken": map[string]interface{}{
			"token":     pair.RefreshToken.Token,
			"expiresAt": pair.RefreshToken.ExpiresAt,
		},
	}
}

func intPtr(vars map[string]interface{}, key string) *int {
	if v, ok := vars[key]; ok {
		switch n := v.(type) {
		case float64:
			i := int(n)
			return &i
		case int:
			return &n
		}
	}
	return nil
}

func strPtrVar(vars map[string]interface{}, key string) *string {
	if v, ok := vars[key].(string); ok {
		return &v
	}
	return nil
}

func strOr(s *string, def string) string {
	if s != nil {
		return *s
	}
	return def
}

func writeError(w http.ResponseWriter, msg string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(Response{
		Errors: []GraphQLError{{Message: msg}},
	})
}

func writeResponse(w http.ResponseWriter, resp *Response) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("JSON encode error: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, `{"errors":[{"message":"response serialization failed: %s"}]}`, err.Error())
	}
}

// extractOperation parses the GraphQL query to find the operation name.
func extractOperation(query, operationName string) string {
	if operationName != "" {
		return operationName
	}

	for _, prefix := range []string{"mutation", "query"} {
		idx := findWord(query, prefix)
		if idx >= 0 {
			rest := query[idx+len(prefix):]
			return extractFirstField(rest)
		}
	}

	return extractFirstField(query)
}

func findWord(s, word string) int {
	for i := 0; i <= len(s)-len(word); i++ {
		if s[i:i+len(word)] == word {
			if i > 0 && isAlpha(s[i-1]) {
				continue
			}
			if i+len(word) < len(s) && isAlpha(s[i+len(word)]) {
				continue
			}
			return i
		}
	}
	return -1
}

func extractFirstField(s string) string {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	if i < len(s) && isAlpha(s[i]) {
		for i < len(s) && isAlpha(s[i]) {
			i++
		}
		j := i
		for j < len(s) && (s[j] == ' ' || s[j] == '\t' || s[j] == '\n' || s[j] == '\r') {
			j++
		}
		if j < len(s) && s[j] == '(' {
			depth := 1
			j++
			for j < len(s) && depth > 0 {
				if s[j] == '(' {
					depth++
				} else if s[j] == ')' {
					depth--
				}
				j++
			}
			i = j
		}
	}
	for i < len(s) && s[i] != '{' {
		i++
	}
	i++
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	start := i
	for i < len(s) && (isAlpha(s[i]) || s[i] == '_') {
		i++
	}
	if start == i {
		return ""
	}
	return s[start:i]
}

func isAlpha(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
}
