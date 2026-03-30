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
				"google":    false,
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
	return map[string]interface{}{
		"currentUser": map[string]interface{}{
			"id":        user.ID,
			"email":     user.Email,
			"firstName": user.FirstName,
			"lastName":  user.LastName,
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
