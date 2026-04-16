package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"bpms/internal/auth"
	"bpms/internal/core/models"
	"bpms/internal/graphql/middleware"
	"bpms/internal/migration"
	"bpms/internal/module"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// AuthService handles user authentication and workspace management.
type AuthService struct {
	pool     *pgxpool.Pool
	token    *auth.TokenService
	migrator *migration.Migrator
	registry *module.Registry
}

// NewAuthService creates a new auth service.
func NewAuthService(pool *pgxpool.Pool, token *auth.TokenService, migrator *migration.Migrator, registry *module.Registry) *AuthService {
	return &AuthService{pool: pool, token: token, migrator: migrator, registry: registry}
}

// SignUp creates a new user + workspace and returns a login token.
func (s *AuthService) SignUp(ctx context.Context, email, password, workspaceName, firstName, lastName string) (*models.User, *models.Workspace, auth.Token, error) {
	// Check platform settings: signup enabled?
	var signupEnabled bool
	err := s.pool.QueryRow(ctx, `SELECT COALESCE((SELECT value::boolean FROM core.platform_setting WHERE key = 'signup_enabled'), true)`).Scan(&signupEnabled)
	if err == nil && !signupEnabled {
		return nil, nil, auth.Token{}, fmt.Errorf("signup is currently disabled")
	}

	// Check platform settings: allowed email domains?
	var domainsJSON []byte
	s.pool.QueryRow(ctx, `SELECT value FROM core.platform_setting WHERE key = 'allowed_email_domains'`).Scan(&domainsJSON)
	if len(domainsJSON) > 0 {
		var allowedDomains []string
		if json.Unmarshal(domainsJSON, &allowedDomains) == nil && len(allowedDomains) > 0 {
			emailDomain := email[strings.LastIndex(email, "@")+1:]
			allowed := false
			for _, d := range allowedDomains {
				if strings.EqualFold(d, emailDomain) {
					allowed = true
					break
				}
			}
			if !allowed {
				return nil, nil, auth.Token{}, fmt.Errorf("email domain not allowed")
			}
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, nil, auth.Token{}, fmt.Errorf("hash password: %w", err)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, nil, auth.Token{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// Create user
	userID := uuid.New()
	hashStr := string(hash)
	user := &models.User{
		ID:           userID,
		Email:        email,
		PasswordHash: &hashStr,
		FirstName:    strPtr(firstName),
		LastName:     strPtr(lastName),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO core."user" (id, email, password_hash, first_name, last_name, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, user.ID, user.Email, user.PasswordHash, user.FirstName, user.LastName, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return nil, nil, auth.Token{}, fmt.Errorf("insert user: %w", err)
	}

	// Create workspace
	wsID := uuid.New()
	schema := middleware.WorkspaceSchema(wsID.String())
	if workspaceName == "" {
		workspaceName = firstName + "'s Workspace"
	}
	ws := &models.Workspace{
		ID:                 wsID,
		DisplayName:        workspaceName,
		DatabaseSchema:     schema,
		AllowImpersonation: false,
		SubscriptionStatus: "active",
		MetadataVersion:    1,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO core.workspace (id, display_name, database_schema, allow_impersonation, subscription_status, metadata_version, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, ws.ID, ws.DisplayName, ws.DatabaseSchema, ws.AllowImpersonation, ws.SubscriptionStatus, ws.MetadataVersion, ws.CreatedAt, ws.UpdatedAt)
	if err != nil {
		return nil, nil, auth.Token{}, fmt.Errorf("insert workspace: %w", err)
	}

	// Set default workspace
	_, err = tx.Exec(ctx, `UPDATE core."user" SET default_workspace_id = $1 WHERE id = $2`, ws.ID, user.ID)
	if err != nil {
		return nil, nil, auth.Token{}, fmt.Errorf("set default workspace: %w", err)
	}

	// Create workspace membership
	memberID := uuid.New()
	_, err = tx.Exec(ctx, `
		INSERT INTO core.user_workspace (id, user_id, workspace_id, role, locale, name_first_name, name_last_name, created_at, updated_at)
		VALUES ($1, $2, $3, 'admin', 'en', $4, $5, $6, $7)
	`, memberID, user.ID, ws.ID, user.FirstName, user.LastName, time.Now(), time.Now())
	if err != nil {
		return nil, nil, auth.Token{}, fmt.Errorf("insert workspace member: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, auth.Token{}, fmt.Errorf("commit: %w", err)
	}

	// Create workspace schema (outside tx since it creates schemas)
	if err := s.migrator.CreateWorkspaceSchema(ctx, schema); err != nil {
		return nil, nil, auth.Token{}, fmt.Errorf("create workspace schema: %w", err)
	}

	// Seed core navigation items (Dashboard, My Tasks, Pending Approvals, Workflows, Settings)
	s.seedCoreNavItems(ctx, ws.ID)

	// Install default modules from platform settings (fallback: CRM only)
	defaultModules := []string{"crm", "learnforge"}
	var modulesJSON []byte
	s.pool.QueryRow(ctx, `SELECT value FROM core.platform_setting WHERE key = 'default_modules'`).Scan(&modulesJSON)
	if len(modulesJSON) > 0 {
		var parsed []string
		if json.Unmarshal(modulesJSON, &parsed) == nil && len(parsed) > 0 {
			defaultModules = parsed
		}
	}
	for _, modName := range defaultModules {
		manifest, err := module.LoadBuiltinModule(modName)
		if err != nil {
			continue // skip modules that don't exist
		}
		if err := s.registry.Install(ctx, ws.ID, schema, manifest); err != nil {
			continue // skip failed installs
		}
	}

	// Create core Member entity (metadata + table + initial record)
	if err := s.createMemberEntity(ctx, ws.ID, schema, memberID, firstName, lastName, email); err != nil {
		return nil, nil, auth.Token{}, fmt.Errorf("create member entity: %w", err)
	}

	// Generate login token
	loginToken, err := s.token.GenerateLoginToken(user.ID.String(), user.Email)
	if err != nil {
		return nil, nil, auth.Token{}, fmt.Errorf("generate login token: %w", err)
	}

	return user, ws, loginToken, nil
}

// GetLoginTokenFromCredentials verifies email/password and returns a login token.
func (s *AuthService) GetLoginTokenFromCredentials(ctx context.Context, email, password string) (auth.Token, error) {
	var user models.User
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, password_hash, is_disabled FROM core."user" WHERE email = $1 AND deleted_at IS NULL
	`, email).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.IsDisabled)
	if err != nil {
		if err == pgx.ErrNoRows {
			return auth.Token{}, fmt.Errorf("invalid credentials")
		}
		return auth.Token{}, fmt.Errorf("query user: %w", err)
	}

	if user.IsDisabled {
		return auth.Token{}, fmt.Errorf("account disabled")
	}

	if user.PasswordHash == nil {
		return auth.Token{}, fmt.Errorf("password login not configured for this account")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(password)); err != nil {
		return auth.Token{}, fmt.Errorf("invalid credentials")
	}

	return s.token.GenerateLoginToken(user.ID.String(), user.Email)
}

// GetAccessTokensFromLoginToken exchanges a login token for access + refresh tokens.
func (s *AuthService) GetAccessTokensFromLoginToken(ctx context.Context, loginTokenStr string, workspaceID *uuid.UUID) (auth.TokenPair, error) {
	claims, err := s.token.ValidateToken(loginTokenStr)
	if err != nil {
		return auth.TokenPair{}, fmt.Errorf("invalid login token: %w", err)
	}
	if claims.Type != auth.TokenTypeLogin {
		return auth.TokenPair{}, fmt.Errorf("expected login token, got %s", claims.Type)
	}

	userID := claims.Subject

	// Find workspace
	var wsID uuid.UUID
	var memberID uuid.UUID

	if workspaceID != nil {
		wsID = *workspaceID
	} else {
		// Use default workspace
		var defaultWsID *uuid.UUID
		err := s.pool.QueryRow(ctx, `SELECT default_workspace_id FROM core."user" WHERE id = $1`, userID).Scan(&defaultWsID)
		if err != nil {
			return auth.TokenPair{}, fmt.Errorf("query default workspace: %w", err)
		}
		if defaultWsID == nil {
			return auth.TokenPair{}, fmt.Errorf("no default workspace")
		}
		wsID = *defaultWsID
	}

	// Check if workspace is suspended
	var wsStatus string
	s.pool.QueryRow(ctx, `SELECT subscription_status FROM core.workspace WHERE id = $1`, wsID).Scan(&wsStatus)
	if wsStatus == "suspended" {
		return auth.TokenPair{}, fmt.Errorf("workspace is suspended")
	}

	// Get member ID and role
	var memberRole string
	err = s.pool.QueryRow(ctx,
		`SELECT id, role FROM core.user_workspace WHERE user_id = $1 AND workspace_id = $2 AND deleted_at IS NULL`,
		userID, wsID,
	).Scan(&memberID, &memberRole)
	if err != nil {
		return auth.TokenPair{}, fmt.Errorf("not a member of workspace: %w", err)
	}

	// Auto-accept pending invitations for this user's email
	var userEmail string
	s.pool.QueryRow(ctx, `SELECT email FROM core."user" WHERE id = $1`, userID).Scan(&userEmail)
	if userEmail != "" {
		invRows, _ := s.pool.Query(ctx,
			`SELECT id, workspace_id, role FROM core.workspace_invitation WHERE email = $1 AND status = 'PENDING' AND expires_at > now()`,
			userEmail)
		if invRows != nil {
			defer invRows.Close()
			for invRows.Next() {
				var invID, invWsID uuid.UUID
				var invRole string
				if err := invRows.Scan(&invID, &invWsID, &invRole); err != nil {
					continue
				}
				// Create membership
				s.pool.Exec(ctx, `
					INSERT INTO core.user_workspace (id, user_id, workspace_id, role, locale, created_at, updated_at)
					VALUES ($1, $2, $3, $4, 'en', now(), now())
					ON CONFLICT (user_id, workspace_id) DO NOTHING
				`, uuid.New(), userID, invWsID, invRole)
				// Update invitation status
				s.pool.Exec(ctx, `UPDATE core.workspace_invitation SET status = 'ACCEPTED', updated_at = now() WHERE id = $1`, invID)
			}
		}
	}

	// Check if user is platform admin
	var isPlatformAdmin bool
	s.pool.QueryRow(ctx, `SELECT is_platform_admin FROM core."user" WHERE id = $1`, userID).Scan(&isPlatformAdmin)

	// Generate token pair (with role and platform admin flag)
	pair, err := s.token.GenerateTokenPair(userID, claims.Email, wsID.String(), memberID.String(), isPlatformAdmin, memberRole)
	if err != nil {
		return auth.TokenPair{}, err
	}

	// Store refresh token
	refreshValue := generateTokenValue(32)
	_, err = s.pool.Exec(ctx, `
		INSERT INTO core.app_token (id, user_id, workspace_id, type, value, expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, 'REFRESH', $4, $5, now(), now())
	`, uuid.New(), userID, wsID, refreshValue, pair.RefreshToken.ExpiresAt)
	if err != nil {
		return auth.TokenPair{}, fmt.Errorf("store refresh token: %w", err)
	}

	return pair, nil
}

// RenewToken validates a refresh token and returns a new token pair.
func (s *AuthService) RenewToken(ctx context.Context, refreshTokenStr string) (auth.TokenPair, error) {
	claims, err := s.token.ValidateToken(refreshTokenStr)
	if err != nil {
		return auth.TokenPair{}, fmt.Errorf("invalid refresh token: %w", err)
	}
	if claims.Type != auth.TokenTypeRefresh {
		return auth.TokenPair{}, fmt.Errorf("expected refresh token, got %s", claims.Type)
	}

	return s.token.GenerateTokenPair(
		claims.Subject,
		claims.Email,
		claims.WorkspaceID,
		claims.WorkspaceMemberID,
		claims.IsPlatformAdmin,
		claims.Role,
	)
}

// GetCurrentUser returns the user for the given context.
func (s *AuthService) GetCurrentUser(ctx context.Context) (*models.User, error) {
	userID := auth.UserIDFromCtx(ctx)
	if userID == "" {
		return nil, fmt.Errorf("not authenticated")
	}

	var user models.User
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, first_name, last_name, is_email_verified, default_workspace_id, created_at, updated_at
		FROM core."user" WHERE id = $1 AND deleted_at IS NULL
	`, userID).Scan(
		&user.ID, &user.Email, &user.FirstName, &user.LastName,
		&user.IsEmailVerified, &user.DefaultWorkspaceID, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("query user: %w", err)
	}
	return &user, nil
}

// GetCurrentWorkspace returns the workspace for the given context.
func (s *AuthService) GetCurrentWorkspace(ctx context.Context) (*models.Workspace, error) {
	wsID := auth.WorkspaceIDFromCtx(ctx)
	if wsID == "" {
		return nil, fmt.Errorf("no workspace in context")
	}

	var ws models.Workspace
	err := s.pool.QueryRow(ctx, `
		SELECT id, display_name, subdomain, logo, database_schema, allow_impersonation,
		       subscription_status, metadata_version, timezone, default_currency, date_format,
		       created_at, updated_at
		FROM core.workspace WHERE id = $1 AND deleted_at IS NULL
	`, wsID).Scan(
		&ws.ID, &ws.DisplayName, &ws.Subdomain, &ws.Logo, &ws.DatabaseSchema,
		&ws.AllowImpersonation, &ws.SubscriptionStatus, &ws.MetadataVersion,
		&ws.Timezone, &ws.DefaultCurrency, &ws.DateFormat,
		&ws.CreatedAt, &ws.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("query workspace: %w", err)
	}
	return &ws, nil
}

// GetCurrentWorkspaceMember returns the workspace member for the given context.
func (s *AuthService) GetCurrentWorkspaceMember(ctx context.Context) (*models.WorkspaceMember, error) {
	memberID := auth.WorkspaceMemberIDFromCtx(ctx)
	if memberID == "" {
		return nil, fmt.Errorf("no workspace member in context")
	}

	var m models.WorkspaceMember
	err := s.pool.QueryRow(ctx, `
		SELECT id, user_id, workspace_id, role, locale, avatar_url, name_first_name, name_last_name, created_at, updated_at
		FROM core.user_workspace WHERE id = $1 AND deleted_at IS NULL
	`, memberID).Scan(
		&m.ID, &m.UserID, &m.WorkspaceID, &m.Role, &m.Locale,
		&m.AvatarUrl, &m.NameFirstName, &m.NameLastName, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("query member: %w", err)
	}
	return &m, nil
}

// GoogleLogin verifies a Google ID token, finds or creates the user, and returns a login token.
// If the user doesn't exist, a new user + workspace is created (same as signup).
func (s *AuthService) GoogleLogin(ctx context.Context, idToken string) (*models.User, auth.Token, error) {
	// Verify the ID token with Google
	resp, err := http.Get("https://oauth2.googleapis.com/tokeninfo?id_token=" + idToken)
	if err != nil {
		return nil, auth.Token{}, fmt.Errorf("verify google token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, auth.Token{}, fmt.Errorf("invalid google token")
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, auth.Token{}, fmt.Errorf("read google response: %w", err)
	}

	var googleUser struct {
		Email         string `json:"email"`
		EmailVerified string `json:"email_verified"`
		GivenName     string `json:"given_name"`
		FamilyName    string `json:"family_name"`
		Picture       string `json:"picture"`
		Sub           string `json:"sub"`
	}
	if err := json.Unmarshal(body, &googleUser); err != nil {
		return nil, auth.Token{}, fmt.Errorf("parse google response: %w", err)
	}

	if googleUser.Email == "" {
		return nil, auth.Token{}, fmt.Errorf("google token missing email")
	}

	// Check if user already exists
	var user models.User
	err = s.pool.QueryRow(ctx, `
		SELECT id, email, first_name, last_name FROM core."user" WHERE email = $1 AND deleted_at IS NULL
	`, googleUser.Email).Scan(&user.ID, &user.Email, &user.FirstName, &user.LastName)

	if err == pgx.ErrNoRows {
		// New user — create via signup flow (no password)
		firstName := googleUser.GivenName
		lastName := googleUser.FamilyName
		if firstName == "" {
			firstName = googleUser.Email
		}

		user, loginToken, err := s.googleSignUp(ctx, googleUser.Email, firstName, lastName)
		if err != nil {
			return nil, auth.Token{}, fmt.Errorf("google signup: %w", err)
		}
		return user, loginToken, nil
	} else if err != nil {
		return nil, auth.Token{}, fmt.Errorf("query user: %w", err)
	}

	// Existing user — generate login token
	loginToken, err := s.token.GenerateLoginToken(user.ID.String(), user.Email)
	if err != nil {
		return nil, auth.Token{}, fmt.Errorf("generate login token: %w", err)
	}

	return &user, loginToken, nil
}

// googleSignUp creates a new user + workspace without a password (for OAuth users).
func (s *AuthService) googleSignUp(ctx context.Context, email, firstName, lastName string) (*models.User, auth.Token, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, auth.Token{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// Create user (no password hash)
	userID := uuid.New()
	user := &models.User{
		ID:        userID,
		Email:     email,
		FirstName: strPtr(firstName),
		LastName:  strPtr(lastName),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO core."user" (id, email, password_hash, first_name, last_name, created_at, updated_at)
		VALUES ($1, $2, NULL, $3, $4, $5, $6)
	`, user.ID, user.Email, user.FirstName, user.LastName, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return nil, auth.Token{}, fmt.Errorf("insert user: %w", err)
	}

	// Create workspace
	wsID := uuid.New()
	schema := middleware.WorkspaceSchema(wsID.String())
	wsName := firstName + "'s Workspace"
	ws := &models.Workspace{
		ID:                 wsID,
		DisplayName:        wsName,
		DatabaseSchema:     schema,
		AllowImpersonation: false,
		SubscriptionStatus: "active",
		MetadataVersion:    1,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO core.workspace (id, display_name, database_schema, allow_impersonation, subscription_status, metadata_version, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, ws.ID, ws.DisplayName, ws.DatabaseSchema, ws.AllowImpersonation, ws.SubscriptionStatus, ws.MetadataVersion, ws.CreatedAt, ws.UpdatedAt)
	if err != nil {
		return nil, auth.Token{}, fmt.Errorf("insert workspace: %w", err)
	}

	// Set default workspace
	_, err = tx.Exec(ctx, `UPDATE core."user" SET default_workspace_id = $1 WHERE id = $2`, ws.ID, user.ID)
	if err != nil {
		return nil, auth.Token{}, fmt.Errorf("set default workspace: %w", err)
	}

	// Create workspace membership
	memberID := uuid.New()
	_, err = tx.Exec(ctx, `
		INSERT INTO core.user_workspace (id, user_id, workspace_id, role, locale, name_first_name, name_last_name, created_at, updated_at)
		VALUES ($1, $2, $3, 'admin', 'en', $4, $5, $6, $7)
	`, memberID, user.ID, ws.ID, user.FirstName, user.LastName, time.Now(), time.Now())
	if err != nil {
		return nil, auth.Token{}, fmt.Errorf("insert workspace member: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, auth.Token{}, fmt.Errorf("commit: %w", err)
	}

	// Create workspace schema
	if err := s.migrator.CreateWorkspaceSchema(ctx, schema); err != nil {
		return nil, auth.Token{}, fmt.Errorf("create workspace schema: %w", err)
	}

	// Install CRM module
	crmManifest, err := module.LoadBuiltinModule("crm")
	if err != nil {
		return nil, auth.Token{}, fmt.Errorf("load CRM module: %w", err)
	}
	if err := s.registry.Install(ctx, ws.ID, schema, crmManifest); err != nil {
		return nil, auth.Token{}, fmt.Errorf("install CRM module: %w", err)
	}

	// Create core Member entity
	if err := s.createMemberEntity(ctx, ws.ID, schema, memberID, firstName, lastName, email); err != nil {
		return nil, auth.Token{}, fmt.Errorf("create member entity: %w", err)
	}

	// Generate login token
	loginToken, err := s.token.GenerateLoginToken(user.ID.String(), user.Email)
	if err != nil {
		return nil, auth.Token{}, fmt.Errorf("generate login token: %w", err)
	}

	return user, loginToken, nil
}

// UpdateWorkspace updates workspace settings (displayName, logo, timezone, defaultCurrency, dateFormat).
func (s *AuthService) UpdateWorkspace(ctx context.Context, input map[string]interface{}) (*models.Workspace, error) {
	wsID := auth.WorkspaceIDFromCtx(ctx)
	if wsID == "" {
		return nil, fmt.Errorf("no workspace in context")
	}

	setClauses := []string{}
	args := []interface{}{}
	argIdx := 1

	if v, ok := input["displayName"].(string); ok {
		setClauses = append(setClauses, fmt.Sprintf("display_name = $%d", argIdx))
		args = append(args, v)
		argIdx++
	}
	if v, ok := input["logo"].(string); ok {
		setClauses = append(setClauses, fmt.Sprintf("logo = $%d", argIdx))
		args = append(args, v)
		argIdx++
	}
	if v, ok := input["timezone"].(string); ok {
		if _, err := time.LoadLocation(v); err != nil {
			return nil, fmt.Errorf("invalid timezone: %s", v)
		}
		setClauses = append(setClauses, fmt.Sprintf("timezone = $%d", argIdx))
		args = append(args, v)
		argIdx++
	}
	if v, ok := input["defaultCurrency"].(string); ok {
		matched, _ := regexp.MatchString(`^[A-Z]{3}$`, v)
		if !matched {
			return nil, fmt.Errorf("invalid currency: must be 3 uppercase letters")
		}
		setClauses = append(setClauses, fmt.Sprintf("default_currency = $%d", argIdx))
		args = append(args, v)
		argIdx++
	}
	if v, ok := input["dateFormat"].(string); ok {
		validFormats := map[string]bool{"YYYY-MM-DD": true, "DD/MM/YYYY": true, "MM/DD/YYYY": true}
		if !validFormats[v] {
			return nil, fmt.Errorf("invalid dateFormat: must be one of YYYY-MM-DD, DD/MM/YYYY, MM/DD/YYYY")
		}
		setClauses = append(setClauses, fmt.Sprintf("date_format = $%d", argIdx))
		args = append(args, v)
		argIdx++
	}

	if len(setClauses) == 0 {
		return s.GetCurrentWorkspace(ctx)
	}

	setClauses = append(setClauses, "updated_at = now()")
	args = append(args, wsID)

	query := fmt.Sprintf("UPDATE core.workspace SET %s WHERE id = $%d AND deleted_at IS NULL",
		strings.Join(setClauses, ", "), argIdx)

	if _, err := s.pool.Exec(ctx, query, args...); err != nil {
		return nil, fmt.Errorf("update workspace: %w", err)
	}

	return s.GetCurrentWorkspace(ctx)
}

// UpdateProfile updates user first/last name and syncs to all workspace memberships.
func (s *AuthService) UpdateProfile(ctx context.Context, firstName, lastName string) (*models.User, error) {
	userID := auth.UserIDFromCtx(ctx)
	if userID == "" {
		return nil, fmt.Errorf("not authenticated")
	}

	_, err := s.pool.Exec(ctx, `
		UPDATE core."user" SET first_name = $1, last_name = $2, updated_at = now()
		WHERE id = $3 AND deleted_at IS NULL
	`, strPtr(firstName), strPtr(lastName), userID)
	if err != nil {
		return nil, fmt.Errorf("update user: %w", err)
	}

	// Sync to all workspace memberships
	_, err = s.pool.Exec(ctx, `
		UPDATE core.user_workspace SET name_first_name = $1, name_last_name = $2, updated_at = now()
		WHERE user_id = $3 AND deleted_at IS NULL
	`, strPtr(firstName), strPtr(lastName), userID)
	if err != nil {
		return nil, fmt.Errorf("sync workspace memberships: %w", err)
	}

	return s.GetCurrentUser(ctx)
}

// ChangePassword changes the user's password. If the user has no password (Google-only), currentPassword is not checked.
func (s *AuthService) ChangePassword(ctx context.Context, currentPassword, newPassword string) (bool, error) {
	userID := auth.UserIDFromCtx(ctx)
	if userID == "" {
		return false, fmt.Errorf("not authenticated")
	}

	if len(newPassword) < 8 {
		return false, fmt.Errorf("new password must be at least 8 characters")
	}

	var passwordHash *string
	err := s.pool.QueryRow(ctx, `
		SELECT password_hash FROM core."user" WHERE id = $1 AND deleted_at IS NULL
	`, userID).Scan(&passwordHash)
	if err != nil {
		return false, fmt.Errorf("query user: %w", err)
	}

	// If user has a password, verify current password
	if passwordHash != nil {
		if err := bcrypt.CompareHashAndPassword([]byte(*passwordHash), []byte(currentPassword)); err != nil {
			return false, fmt.Errorf("current password is incorrect")
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return false, fmt.Errorf("hash password: %w", err)
	}

	_, err = s.pool.Exec(ctx, `
		UPDATE core."user" SET password_hash = $1, updated_at = now() WHERE id = $2
	`, string(hash), userID)
	if err != nil {
		return false, fmt.Errorf("update password: %w", err)
	}

	return true, nil
}

// LinkGoogleAccount links a Google account to the current user by verifying the ID token.
func (s *AuthService) LinkGoogleAccount(ctx context.Context, idToken string) (bool, error) {
	userID := auth.UserIDFromCtx(ctx)
	userEmail := auth.EmailFromCtx(ctx)
	if userID == "" {
		return false, fmt.Errorf("not authenticated")
	}

	// Verify the ID token with Google
	resp, err := http.Get("https://oauth2.googleapis.com/tokeninfo?id_token=" + idToken)
	if err != nil {
		return false, fmt.Errorf("verify google token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return false, fmt.Errorf("invalid google token")
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, fmt.Errorf("read google response: %w", err)
	}

	var googleUser struct {
		Email string `json:"email"`
		Sub   string `json:"sub"`
	}
	if err := json.Unmarshal(body, &googleUser); err != nil {
		return false, fmt.Errorf("parse google response: %w", err)
	}

	if googleUser.Email == "" || googleUser.Sub == "" {
		return false, fmt.Errorf("google token missing email or sub")
	}

	// Check that the Google email matches the user's email
	if googleUser.Email != userEmail {
		return false, fmt.Errorf("google account email does not match your account email")
	}

	_, err = s.pool.Exec(ctx, `
		UPDATE core."user" SET google_sub = $1, updated_at = now() WHERE id = $2
	`, googleUser.Sub, userID)
	if err != nil {
		return false, fmt.Errorf("link google account: %w", err)
	}

	return true, nil
}

// CreateWorkspaceForUser creates a new workspace for the current user (without creating a new user).
func (s *AuthService) CreateWorkspaceForUser(ctx context.Context, displayName string) (auth.Token, error) {
	userID := auth.UserIDFromCtx(ctx)
	userEmail := auth.EmailFromCtx(ctx)
	if userID == "" {
		return auth.Token{}, fmt.Errorf("not authenticated")
	}

	// Get user info for member entity
	var firstName, lastName *string
	err := s.pool.QueryRow(ctx, `
		SELECT first_name, last_name FROM core."user" WHERE id = $1 AND deleted_at IS NULL
	`, userID).Scan(&firstName, &lastName)
	if err != nil {
		return auth.Token{}, fmt.Errorf("query user: %w", err)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return auth.Token{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// Create workspace
	wsID := uuid.New()
	schema := middleware.WorkspaceSchema(wsID.String())
	if displayName == "" {
		name := ""
		if firstName != nil {
			name = *firstName
		}
		displayName = name + "'s Workspace"
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO core.workspace (id, display_name, database_schema, allow_impersonation, subscription_status, metadata_version, created_at, updated_at)
		VALUES ($1, $2, $3, false, 'active', 1, now(), now())
	`, wsID, displayName, schema)
	if err != nil {
		return auth.Token{}, fmt.Errorf("insert workspace: %w", err)
	}

	// Create workspace membership as super_admin
	memberID := uuid.New()
	_, err = tx.Exec(ctx, `
		INSERT INTO core.user_workspace (id, user_id, workspace_id, role, locale, name_first_name, name_last_name, created_at, updated_at)
		VALUES ($1, $2, $3, 'super_admin', 'en', $4, $5, now(), now())
	`, memberID, userID, wsID, firstName, lastName)
	if err != nil {
		return auth.Token{}, fmt.Errorf("insert workspace member: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return auth.Token{}, fmt.Errorf("commit: %w", err)
	}

	// Create workspace schema (outside tx since it creates schemas)
	if err := s.migrator.CreateWorkspaceSchema(ctx, schema); err != nil {
		return auth.Token{}, fmt.Errorf("create workspace schema: %w", err)
	}

	// Seed core navigation items (Dashboard, My Tasks, Pending Approvals, Workflows, Settings)
	s.seedCoreNavItems(ctx, wsID)

	// Install CRM module
	crmManifest, err := module.LoadBuiltinModule("crm")
	if err != nil {
		return auth.Token{}, fmt.Errorf("load CRM module: %w", err)
	}
	if err := s.registry.Install(ctx, wsID, schema, crmManifest); err != nil {
		return auth.Token{}, fmt.Errorf("install CRM module: %w", err)
	}

	// Create core Member entity
	fn := ""
	ln := ""
	if firstName != nil {
		fn = *firstName
	}
	if lastName != nil {
		ln = *lastName
	}
	if err := s.createMemberEntity(ctx, wsID, schema, memberID, fn, ln, userEmail); err != nil {
		return auth.Token{}, fmt.Errorf("create member entity: %w", err)
	}

	// Generate login token for new workspace
	loginToken, err := s.token.GenerateLoginToken(userID, userEmail)
	if err != nil {
		return auth.Token{}, fmt.Errorf("generate login token: %w", err)
	}

	return loginToken, nil
}

// LeaveWorkspace removes the current user from a workspace.
func (s *AuthService) LeaveWorkspace(ctx context.Context, workspaceID string) (bool, error) {
	userID := auth.UserIDFromCtx(ctx)
	if userID == "" {
		return false, fmt.Errorf("not authenticated")
	}

	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return false, fmt.Errorf("invalid workspace ID")
	}

	// Check membership
	var memberID uuid.UUID
	var role string
	err = s.pool.QueryRow(ctx, `
		SELECT id, role FROM core.user_workspace
		WHERE user_id = $1 AND workspace_id = $2 AND deleted_at IS NULL
	`, userID, wsID).Scan(&memberID, &role)
	if err != nil {
		if err == pgx.ErrNoRows {
			return false, fmt.Errorf("not a member of this workspace")
		}
		return false, fmt.Errorf("query membership: %w", err)
	}

	// If user is admin/super_admin, check there's at least one other admin
	if role == "admin" || role == "super_admin" {
		var adminCount int
		err = s.pool.QueryRow(ctx, `
			SELECT COUNT(*) FROM core.user_workspace
			WHERE workspace_id = $1 AND role IN ('admin', 'super_admin') AND deleted_at IS NULL
		`, wsID).Scan(&adminCount)
		if err != nil {
			return false, fmt.Errorf("count admins: %w", err)
		}
		if adminCount <= 1 {
			return false, fmt.Errorf("cannot leave: you are the only admin in this workspace")
		}
	}

	// Soft-delete membership
	_, err = s.pool.Exec(ctx, `
		UPDATE core.user_workspace SET deleted_at = now(), updated_at = now()
		WHERE id = $1
	`, memberID)
	if err != nil {
		return false, fmt.Errorf("leave workspace: %w", err)
	}

	// If this was default workspace, set to another or NULL
	var defaultWsID *uuid.UUID
	s.pool.QueryRow(ctx, `SELECT default_workspace_id FROM core."user" WHERE id = $1`, userID).Scan(&defaultWsID)
	if defaultWsID != nil && *defaultWsID == wsID {
		var otherWsID *uuid.UUID
		s.pool.QueryRow(ctx, `
			SELECT workspace_id FROM core.user_workspace
			WHERE user_id = $1 AND deleted_at IS NULL
			ORDER BY created_at LIMIT 1
		`, userID).Scan(&otherWsID)

		s.pool.Exec(ctx, `UPDATE core."user" SET default_workspace_id = $1, updated_at = now() WHERE id = $2`,
			otherWsID, userID)
	}

	return true, nil
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func generateTokenValue(length int) string {
	b := make([]byte, length)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// createMemberEntity creates the core "member" metadata object and table in a workspace.
// This is NOT a module — it's a platform entity that all modules can RELATION to.
func (s *AuthService) createMemberEntity(ctx context.Context, workspaceID uuid.UUID, schema string, initialMemberID uuid.UUID, firstName, lastName, email string) error {
	objID := uuid.New()

	// Insert object_metadata for "member"
	_, err := s.pool.Exec(ctx, `
		INSERT INTO metadata.object_metadata
			(id, workspace_id, name_singular, name_plural, label_singular, label_plural,
			 description, icon, is_custom, is_active, is_system, is_searchable,
			 module_name, created_at, updated_at)
		VALUES ($1, $2, 'member', 'members', 'Member', 'Members',
			'Workspace member (core entity for assignments and audit trails)',
			'IconUser', false, true, true, true, '_core', now(), now())
	`, objID, workspaceID)
	if err != nil {
		return fmt.Errorf("insert member object metadata: %w", err)
	}

	// Insert system "id" field (needed as relation target)
	_, err = s.pool.Exec(ctx, `
		INSERT INTO metadata.field_metadata
			(id, workspace_id, object_metadata_id, name, label, type,
			 is_custom, is_active, is_system, is_nullable, is_unique,
			 module_name, created_at, updated_at)
		VALUES ($1, $2, $3, 'id', 'ID', 'UUID', false, true, true, false, true, '_core', now(), now())
	`, uuid.New(), workspaceID, objID)
	if err != nil {
		return fmt.Errorf("insert member id field: %w", err)
	}

	// Define member fields
	type fieldDef struct {
		name    string
		label   string
		ftype   string
		options map[string]interface{}
	}
	fields := []fieldDef{
		{name: "name", label: "Name", ftype: "TEXT"},
		{name: "email", label: "Email", ftype: "EMAIL"},
		{name: "avatarUrl", label: "Avatar", ftype: "LINK"},
		{name: "role", label: "Role", ftype: "TEXT"},
		{name: "status", label: "Status", ftype: "SELECT", options: map[string]interface{}{"values": []string{"ACTIVE", "INACTIVE"}}},
	}

	for _, f := range fields {
		var opts interface{}
		if f.options != nil {
			opts = f.options
		}
		_, err := s.pool.Exec(ctx, `
			INSERT INTO metadata.field_metadata
				(id, workspace_id, object_metadata_id, name, label, type,
				 is_custom, is_active, is_system, is_nullable, is_unique,
				 options, module_name, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, false, true, true, true, false, $7, '_core', now(), now())
		`, uuid.New(), workspaceID, objID, f.name, f.label, f.ftype, opts)
		if err != nil {
			return fmt.Errorf("insert member field %s: %w", f.name, err)
		}
	}

	// Create the member table in workspace schema
	memberTable := fmt.Sprintf("%q.%q", schema, "member")
	createSQL := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name TEXT,
		email TEXT,
		avatar_url TEXT,
		role TEXT,
		status TEXT DEFAULT 'ACTIVE',
		position FLOAT DEFAULT 0,
		created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
		deleted_at TIMESTAMPTZ
	)`, memberTable)
	if _, err := s.pool.Exec(ctx, createSQL); err != nil {
		return fmt.Errorf("create member table: %w", err)
	}

	// Sync the initial workspace member
	displayName := ""
	if firstName != "" {
		displayName = firstName
		if lastName != "" {
			displayName += " " + lastName
		}
	}
	insertSQL := fmt.Sprintf(`INSERT INTO %s (id, name, email, role, status) VALUES ($1, $2, $3, 'admin', 'ACTIVE')`, memberTable)
	if _, err := s.pool.Exec(ctx, insertSQL, initialMemberID, displayName, email); err != nil {
		return fmt.Errorf("insert initial member: %w", err)
	}

	// Bump metadata version
	_, err = s.pool.Exec(ctx,
		"UPDATE core.workspace SET metadata_version = metadata_version + 1, updated_at = now() WHERE id = $1",
		workspaceID)
	if err != nil {
		return fmt.Errorf("bump metadata version: %w", err)
	}

	return nil
}

// seedCoreNavItems inserts navigation items that every workspace needs but are NOT
// hardcoded in Layout.tsx (Dashboard, My Tasks, Pending Approvals are hardcoded).
// Only Workflows and Settings come from the dynamic nav tree.
// Uses ON CONFLICT DO NOTHING so it's safe to call on existing workspaces.
func (s *AuthService) seedCoreNavItems(ctx context.Context, workspaceID uuid.UUID) {
	coreItems := []struct {
		key, label, icon, route, role string
		order                        int
	}{
		{"workflows", "workflows", "M4 5a1 1 0 011-1h14a1 1 0 011 1v2a1 1 0 01-1 1H5a1 1 0 01-1-1V5zm0 8a1 1 0 011-1h6a1 1 0 011 1v2a1 1 0 01-1 1H5a1 1 0 01-1-1v-2zm12 0a1 1 0 011-1h2a1 1 0 011 1v6a1 1 0 01-1 1h-2a1 1 0 01-1-1v-6z", "/workflows", "member", 900},
		{"settings", "settings", "M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.066 2.573c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.573 1.066c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.066-2.573c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z", "/settings/data-model", "member", 950},
	}
	for _, item := range coreItems {
		s.pool.Exec(ctx, `
			INSERT INTO metadata.navigation_item
				(id, workspace_id, key, label_key, icon, route, display_order, role_filter)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (workspace_id, key) DO NOTHING`,
			uuid.New(), workspaceID, item.key, item.label, item.icon, item.route, item.order, item.role)
	}
}
