package graphql

import (
	"context"
	"fmt"

	"bpms/internal/auth"
	"github.com/google/uuid"
)

// Auth resolvers — extracted from handler.go for clarity.
// No logic changes, just file organization.

func (h *Handler) resolveGetLoginToken(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	email, _ := vars["email"].(string)
	password, _ := vars["password"].(string)

	token, err := h.authSvc.GetLoginTokenFromCredentials(ctx, email, password)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"getLoginTokenFromCredentials": map[string]interface{}{
			"loginToken": map[string]interface{}{
				"token":     token.Token,
				"expiresAt": token.ExpiresAt,
			},
		},
	}, nil
}

func (h *Handler) resolveGetAccessTokens(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	loginToken, _ := vars["loginToken"].(string)
	var wsID *uuid.UUID
	if wsStr, ok := vars["workspaceId"].(string); ok {
		id, err := uuid.Parse(wsStr)
		if err == nil {
			wsID = &id
		}
	}

	pair, err := h.authSvc.GetAccessTokensFromLoginToken(ctx, loginToken, wsID)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"getAccessTokensFromLoginToken": map[string]interface{}{
			"tokens": tokenPairToMap(pair),
		},
	}, nil
}

func (h *Handler) resolveRenewToken(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	appToken, _ := vars["appToken"].(string)

	pair, err := h.authSvc.RenewToken(ctx, appToken)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"renewToken": map[string]interface{}{
			"tokens": tokenPairToMap(pair),
		},
	}, nil
}

func (h *Handler) resolveSignUp(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	input, _ := vars["input"].(map[string]interface{})
	email, _ := input["email"].(string)
	password, _ := input["password"].(string)
	wsName, _ := input["workspaceDisplayName"].(string)
	firstName, _ := input["firstName"].(string)
	lastName, _ := input["lastName"].(string)

	if email == "" {
		return nil, fmt.Errorf("email is required")
	}
	if password == "" {
		return nil, fmt.Errorf("password is required")
	}

	_, ws, loginToken, err := h.authSvc.SignUp(ctx, email, password, wsName, firstName, lastName)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"signUp": map[string]interface{}{
			"loginToken": map[string]interface{}{
				"token":     loginToken.Token,
				"expiresAt": loginToken.ExpiresAt,
			},
			"workspace": map[string]interface{}{
				"id":          ws.ID,
				"displayName": ws.DisplayName,
			},
		},
	}, nil
}

func (h *Handler) resolveGoogleLogin(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	idToken, _ := vars["idToken"].(string)
	if idToken == "" {
		return nil, fmt.Errorf("idToken is required")
	}

	_, loginToken, err := h.authSvc.GoogleLogin(ctx, idToken)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"googleLogin": map[string]interface{}{
			"loginToken": map[string]interface{}{
				"token":     loginToken.Token,
				"expiresAt": loginToken.ExpiresAt,
			},
		},
	}, nil
}

func (h *Handler) resolveGenerateTransientToken(ctx context.Context) (interface{}, error) {
	userID := auth.UserIDFromCtx(ctx)
	email := auth.EmailFromCtx(ctx)

	token, err := h.tokenSvc.GenerateLoginToken(userID, email)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"generateTransientToken": map[string]interface{}{
			"token":     token.Token,
			"expiresAt": token.ExpiresAt,
		},
	}, nil
}

func (h *Handler) resolveClientConfig() (interface{}, error) {
	return map[string]interface{}{
		"clientConfig": map[string]interface{}{
			"authProviders": map[string]interface{}{
				"google":    true,
				"microsoft": false,
				"password":  true,
				"sso":       false,
			},
			"billing": map[string]interface{}{
				"isBillingEnabled": false,
			},
			"signInPrefilled": false,
			"signUpDisabled":  false,
			"debugMode":       false,
			"support": map[string]interface{}{
				"supportDriver":      "none",
				"supportFrontChatId": nil,
			},
			"captcha": map[string]interface{}{
				"provider": nil,
				"siteKey":  nil,
			},
		},
	}, nil
}

func (h *Handler) resolveCurrentUser(ctx context.Context) (interface{}, error) {
	user, err := h.authSvc.GetCurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	// Include role from JWT context so frontend can enforce RBAC
	role := auth.RoleFromCtx(ctx)
	if role == "" {
		role = "admin" // default for backward compat
	}
	return map[string]interface{}{
		"currentUser": map[string]interface{}{
			"id":        user.ID,
			"email":     user.Email,
			"firstName": user.FirstName,
			"lastName":  user.LastName,
			"role":      role,
		},
	}, nil
}

func (h *Handler) resolveCurrentWorkspace(ctx context.Context) (interface{}, error) {
	ws, err := h.authSvc.GetCurrentWorkspace(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"currentWorkspace": map[string]interface{}{
			"id":                  ws.ID,
			"displayName":        ws.DisplayName,
			"logo":               ws.Logo,
			"subdomain":          ws.Subdomain,
			"allowImpersonation": ws.AllowImpersonation,
			"timezone":           ws.Timezone,
			"defaultCurrency":    ws.DefaultCurrency,
			"dateFormat":         ws.DateFormat,
			"createdAt":          ws.CreatedAt,
			"updatedAt":          ws.UpdatedAt,
		},
	}, nil
}

func (h *Handler) resolveCurrentWorkspaceMember(ctx context.Context) (interface{}, error) {
	m, err := h.authSvc.GetCurrentWorkspaceMember(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"currentWorkspaceMember": map[string]interface{}{
			"id":          m.ID,
			"userId":      m.UserID,
			"workspaceId": m.WorkspaceID,
			"name": map[string]interface{}{
				"firstName": strOr(m.NameFirstName, ""),
				"lastName":  strOr(m.NameLastName, ""),
			},
			"locale":    m.Locale,
			"avatarUrl": m.AvatarUrl,
			"role":      m.Role,
			"createdAt": m.CreatedAt,
			"updatedAt": m.UpdatedAt,
		},
	}, nil
}

func (h *Handler) resolveListUserWorkspaces(ctx context.Context) (interface{}, error) {
	userIDStr := auth.UserIDFromCtx(ctx)
	if userIDStr == "" {
		return nil, fmt.Errorf("authentication required")
	}

	rows, err := h.pool.Query(ctx, `
		SELECT w.id, w.display_name, w.logo, uw.role
		FROM core.user_workspace uw
		JOIN core.workspace w ON w.id = uw.workspace_id
		WHERE uw.user_id = $1 AND uw.deleted_at IS NULL AND w.deleted_at IS NULL
		ORDER BY w.created_at
	`, userIDStr)
	if err != nil {
		return nil, fmt.Errorf("list workspaces: %w", err)
	}
	defer rows.Close()

	var workspaces []map[string]interface{}
	for rows.Next() {
		var (
			id   uuid.UUID
			name string
			logo *string
			role string
		)
		if err := rows.Scan(&id, &name, &logo, &role); err != nil {
			return nil, fmt.Errorf("scan workspace: %w", err)
		}
		workspaces = append(workspaces, map[string]interface{}{
			"id":          id,
			"displayName": name,
			"logo":        logo,
			"role":        role,
		})
	}
	if workspaces == nil {
		workspaces = []map[string]interface{}{}
	}

	return map[string]interface{}{
		"listUserWorkspaces": workspaces,
	}, nil
}

func (h *Handler) resolveSwitchWorkspace(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	userIDStr := auth.UserIDFromCtx(ctx)
	if userIDStr == "" {
		return nil, fmt.Errorf("authentication required")
	}

	wsIDStr, _ := vars["workspaceId"].(string)
	if wsIDStr == "" {
		return nil, fmt.Errorf("workspaceId is required")
	}
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID")
	}

	// Verify membership
	var memberID uuid.UUID
	err = h.pool.QueryRow(ctx,
		`SELECT id FROM core.user_workspace WHERE user_id = $1 AND workspace_id = $2 AND deleted_at IS NULL`,
		userIDStr, wsID,
	).Scan(&memberID)
	if err != nil {
		return nil, fmt.Errorf("not a member of this workspace")
	}

	// Update default workspace
	_, err = h.pool.Exec(ctx,
		`UPDATE core."user" SET default_workspace_id = $1, updated_at = now() WHERE id = $2`,
		wsID, userIDStr,
	)
	if err != nil {
		return nil, fmt.Errorf("switch workspace: %w", err)
	}

	// Generate new login token for re-auth with new workspace
	email := auth.EmailFromCtx(ctx)
	loginToken, err := h.tokenSvc.GenerateLoginToken(userIDStr, email)
	if err != nil {
		return nil, fmt.Errorf("generate login token: %w", err)
	}

	return map[string]interface{}{
		"switchWorkspace": map[string]interface{}{
			"loginToken": map[string]interface{}{
				"token":     loginToken.Token,
				"expiresAt": loginToken.ExpiresAt,
			},
		},
	}, nil
}

// =========================================================================
// Workspace Member Management
// =========================================================================

func (h *Handler) resolveInviteMember(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	wsIDStr := auth.WorkspaceIDFromCtx(ctx)
	userIDStr := auth.UserIDFromCtx(ctx)
	if wsIDStr == "" || userIDStr == "" {
		return nil, fmt.Errorf("authentication required")
	}
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID")
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}

	email, _ := vars["email"].(string)
	if email == "" {
		return nil, fmt.Errorf("email is required")
	}
	role, _ := vars["role"].(string)
	if role == "" {
		role = "member"
	}

	validRoles := map[string]bool{"admin": true, "editor": true, "viewer": true, "member": true}
	if !validRoles[role] {
		return nil, fmt.Errorf("invalid role: %s", role)
	}

	id := uuid.New()
	_, err = h.pool.Exec(ctx, `
		INSERT INTO core.workspace_invitation (id, workspace_id, email, role, invited_by)
		VALUES ($1, $2, $3, $4, $5)
	`, id, wsID, email, role, userID)
	if err != nil {
		return nil, fmt.Errorf("invite member: %w", err)
	}

	return map[string]interface{}{
		"inviteMember": map[string]interface{}{
			"id":     id,
			"email":  email,
			"role":   role,
			"status": "PENDING",
		},
	}, nil
}

func (h *Handler) resolveRemoveMember(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	wsIDStr := auth.WorkspaceIDFromCtx(ctx)
	if wsIDStr == "" {
		return nil, fmt.Errorf("authentication required")
	}
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID")
	}

	memberIDStr, _ := vars["memberId"].(string)
	if memberIDStr == "" {
		return nil, fmt.Errorf("memberId is required")
	}
	memberID, err := uuid.Parse(memberIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid member ID")
	}

	_, err = h.pool.Exec(ctx, `
		UPDATE core.user_workspace SET deleted_at = now(), updated_at = now()
		WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
	`, memberID, wsID)
	if err != nil {
		return nil, fmt.Errorf("remove member: %w", err)
	}

	return map[string]interface{}{
		"removeMember": map[string]interface{}{
			"success": true,
		},
	}, nil
}

func (h *Handler) resolveUpdateMemberRole(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	wsIDStr := auth.WorkspaceIDFromCtx(ctx)
	if wsIDStr == "" {
		return nil, fmt.Errorf("authentication required")
	}
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID")
	}

	memberIDStr, _ := vars["memberId"].(string)
	if memberIDStr == "" {
		return nil, fmt.Errorf("memberId is required")
	}
	memberID, err := uuid.Parse(memberIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid member ID")
	}

	role, _ := vars["role"].(string)
	validRoles := map[string]bool{"admin": true, "editor": true, "viewer": true, "member": true}
	if !validRoles[role] {
		return nil, fmt.Errorf("invalid role: %s", role)
	}

	_, err = h.pool.Exec(ctx, `
		UPDATE core.user_workspace SET role = $1, updated_at = now()
		WHERE id = $2 AND workspace_id = $3 AND deleted_at IS NULL
	`, role, memberID, wsID)
	if err != nil {
		return nil, fmt.Errorf("update member role: %w", err)
	}

	return map[string]interface{}{
		"updateMemberRole": map[string]interface{}{
			"id":   memberID,
			"role": role,
		},
	}, nil
}

func (h *Handler) resolveListWorkspaceMembers(ctx context.Context) (interface{}, error) {
	wsIDStr := auth.WorkspaceIDFromCtx(ctx)
	if wsIDStr == "" {
		return nil, fmt.Errorf("authentication required")
	}
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID")
	}

	rows, err := h.pool.Query(ctx, `
		SELECT uw.id, uw.user_id, uw.role, uw.locale, uw.avatar_url,
		       uw.name_first_name, uw.name_last_name, uw.created_at, uw.updated_at,
		       u.email
		FROM core.user_workspace uw
		JOIN core."user" u ON u.id = uw.user_id
		WHERE uw.workspace_id = $1 AND uw.deleted_at IS NULL AND u.deleted_at IS NULL
		ORDER BY uw.created_at
	`, wsID)
	if err != nil {
		return nil, fmt.Errorf("list members: %w", err)
	}
	defer rows.Close()

	var members []map[string]interface{}
	for rows.Next() {
		var (
			id                          uuid.UUID
			userID                      uuid.UUID
			role, locale                string
			avatarUrl                   *string
			nameFirst, nameLast, email  *string
			createdAt, updatedAt        interface{}
		)
		if err := rows.Scan(&id, &userID, &role, &locale, &avatarUrl, &nameFirst, &nameLast, &createdAt, &updatedAt, &email); err != nil {
			return nil, fmt.Errorf("scan member: %w", err)
		}
		members = append(members, map[string]interface{}{
			"id":     id,
			"userId": userID,
			"email":  email,
			"name": map[string]interface{}{
				"firstName": strOr(nameFirst, ""),
				"lastName":  strOr(nameLast, ""),
			},
			"role":      role,
			"locale":    locale,
			"avatarUrl": avatarUrl,
			"createdAt": createdAt,
			"updatedAt": updatedAt,
		})
	}

	if members == nil {
		members = []map[string]interface{}{}
	}

	return map[string]interface{}{
		"listWorkspaceMembers": members,
	}, nil
}

// =========================================================================
// Workspace Settings Resolvers
// =========================================================================

func (h *Handler) resolveUpdateWorkspace(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	input, _ := vars["input"].(map[string]interface{})
	if input == nil {
		return nil, fmt.Errorf("input is required")
	}

	ws, err := h.authSvc.UpdateWorkspace(ctx, input)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"updateWorkspace": map[string]interface{}{
			"id":              ws.ID,
			"displayName":    ws.DisplayName,
			"logo":           ws.Logo,
			"timezone":       ws.Timezone,
			"defaultCurrency": ws.DefaultCurrency,
			"dateFormat":     ws.DateFormat,
			"updatedAt":      ws.UpdatedAt,
		},
	}, nil
}

func (h *Handler) resolveUpdateProfile(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	input, _ := vars["input"].(map[string]interface{})
	if input == nil {
		return nil, fmt.Errorf("input is required")
	}

	firstName, _ := input["firstName"].(string)
	lastName, _ := input["lastName"].(string)

	user, err := h.authSvc.UpdateProfile(ctx, firstName, lastName)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"updateProfile": map[string]interface{}{
			"id":        user.ID,
			"email":     user.Email,
			"firstName": user.FirstName,
			"lastName":  user.LastName,
		},
	}, nil
}

func (h *Handler) resolveChangePassword(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	input, _ := vars["input"].(map[string]interface{})
	if input == nil {
		return nil, fmt.Errorf("input is required")
	}

	currentPassword, _ := input["currentPassword"].(string)
	newPassword, _ := input["newPassword"].(string)

	success, err := h.authSvc.ChangePassword(ctx, currentPassword, newPassword)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"changePassword": map[string]interface{}{
			"success": success,
		},
	}, nil
}

func (h *Handler) resolveLinkGoogleAccount(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	idToken, _ := vars["idToken"].(string)
	if idToken == "" {
		return nil, fmt.Errorf("idToken is required")
	}

	success, err := h.authSvc.LinkGoogleAccount(ctx, idToken)
	if err != nil {
		return nil, err
	}

	email := auth.EmailFromCtx(ctx)

	return map[string]interface{}{
		"linkGoogleAccount": map[string]interface{}{
			"success": success,
			"email":   email,
		},
	}, nil
}

func (h *Handler) resolveCreateWorkspace(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	displayName, _ := vars["displayName"].(string)

	loginToken, err := h.authSvc.CreateWorkspaceForUser(ctx, displayName)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"createWorkspace": map[string]interface{}{
			"loginToken": map[string]interface{}{
				"token":     loginToken.Token,
				"expiresAt": loginToken.ExpiresAt,
			},
		},
	}, nil
}

func (h *Handler) resolveLeaveWorkspace(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	workspaceId, _ := vars["workspaceId"].(string)
	if workspaceId == "" {
		return nil, fmt.Errorf("workspaceId is required")
	}

	success, err := h.authSvc.LeaveWorkspace(ctx, workspaceId)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"leaveWorkspace": map[string]interface{}{
			"success": success,
		},
	}, nil
}
