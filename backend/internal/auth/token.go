package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type contextKey string

const (
	ctxUserID            contextKey = "user_id"
	ctxEmail             contextKey = "email"
	ctxWorkspaceID       contextKey = "workspace_id"
	ctxWorkspaceMemberID contextKey = "workspace_member_id"
	ctxRole              contextKey = "role"
	ctxIsPlatformAdmin   contextKey = "is_platform_admin"
)

// TokenType distinguishes token purposes.
type TokenType string

const (
	TokenTypeAccess  TokenType = "ACCESS"
	TokenTypeRefresh TokenType = "REFRESH"
	TokenTypeLogin   TokenType = "LOGIN"
)

// Claims for the bpms JWT.
type Claims struct {
	jwt.RegisteredClaims
	Type              TokenType `json:"type"`
	Email             string    `json:"email,omitempty"`
	WorkspaceID       string    `json:"workspaceId,omitempty"`
	WorkspaceMemberID string    `json:"workspaceMemberId,omitempty"`
	Role              string    `json:"role,omitempty"`
	IsPlatformAdmin   bool      `json:"isPlatformAdmin,omitempty"`
}

// TokenPair holds access + refresh tokens as returned to the client.
type TokenPair struct {
	AccessToken  Token `json:"accessToken"`
	RefreshToken Token `json:"refreshToken"`
}

// Token is a single token with its expiry.
type Token struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// TokenService creates and validates JWT tokens.
type TokenService struct {
	secret             []byte
	accessTokenExpiry  time.Duration
	refreshTokenExpiry time.Duration
	loginTokenExpiry   time.Duration
}

// NewTokenService creates a new token service.
func NewTokenService(secret string, accessExpiry, refreshExpiry, loginExpiry time.Duration) *TokenService {
	return &TokenService{
		secret:             []byte(secret),
		accessTokenExpiry:  accessExpiry,
		refreshTokenExpiry: refreshExpiry,
		loginTokenExpiry:   loginExpiry,
	}
}

// GenerateLoginToken creates a short-lived login token (used after credential verification).
func (s *TokenService) GenerateLoginToken(userID string, email string) (Token, error) {
	now := time.Now()
	expiresAt := now.Add(s.loginTokenExpiry)

	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			ID:        generateJTI(),
		},
		Type:  TokenTypeLogin,
		Email: email,
	}

	tokenStr, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
	if err != nil {
		return Token{}, fmt.Errorf("sign login token: %w", err)
	}

	return Token{Token: tokenStr, ExpiresAt: expiresAt}, nil
}

// GenerateTokenPair creates an access + refresh token pair for an authenticated workspace session.
// extras: isPlatformAdmin (bool), role (string)
func (s *TokenService) GenerateTokenPair(userID, email, workspaceID, workspaceMemberID string, isPlatformAdmin bool, extras ...string) (TokenPair, error) {
	now := time.Now()

	// Optional role from extras
	role := ""
	if len(extras) > 0 {
		role = extras[0]
	}

	// Access token
	accessExp := now.Add(s.accessTokenExpiry)
	accessClaims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(accessExp),
			ID:        generateJTI(),
		},
		Type:              TokenTypeAccess,
		Email:             email,
		WorkspaceID:       workspaceID,
		WorkspaceMemberID: workspaceMemberID,
		Role:              role,
		IsPlatformAdmin:   isPlatformAdmin,
	}
	accessStr, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString(s.secret)
	if err != nil {
		return TokenPair{}, fmt.Errorf("sign access token: %w", err)
	}

	// Refresh token
	refreshExp := now.Add(s.refreshTokenExpiry)
	refreshClaims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(refreshExp),
			ID:        generateJTI(),
		},
		Type:              TokenTypeRefresh,
		Email:             email,
		WorkspaceID:       workspaceID,
		WorkspaceMemberID: workspaceMemberID,
		Role:              role,
	}
	refreshStr, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString(s.secret)
	if err != nil {
		return TokenPair{}, fmt.Errorf("sign refresh token: %w", err)
	}

	return TokenPair{
		AccessToken:  Token{Token: accessStr, ExpiresAt: accessExp},
		RefreshToken: Token{Token: refreshStr, ExpiresAt: refreshExp},
	}, nil
}

// ValidateToken parses and validates a JWT, returning claims.
func (s *TokenService) ValidateToken(tokenStr string) (*Claims, error) {
	tokenStr = strings.TrimPrefix(tokenStr, "Bearer ")
	tokenStr = strings.TrimSpace(tokenStr)

	if tokenStr == "" {
		return nil, errors.New("empty token")
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("parse token: %w", err)
	}
	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

// Middleware validates JWT from Authorization header or ?token= query param.
// Only accepts ACCESS tokens; returns GraphQL-compatible UNAUTHENTICATED error.
func (s *TokenService) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenStr := r.Header.Get("Authorization")
		if tokenStr == "" {
			if q := r.URL.Query().Get("token"); q != "" {
				tokenStr = "Bearer " + q
			}
		}

		if tokenStr == "" {
			writeGraphQLError(w, "UNAUTHENTICATED", "Missing authorization", http.StatusUnauthorized)
			return
		}

		claims, err := s.ValidateToken(tokenStr)
		if err != nil {
			writeGraphQLError(w, "UNAUTHENTICATED", err.Error(), http.StatusUnauthorized)
			return
		}

		if claims.Type != TokenTypeAccess {
			writeGraphQLError(w, "UNAUTHENTICATED", "Invalid token type", http.StatusUnauthorized)
			return
		}

		ctx := r.Context()
		ctx = context.WithValue(ctx, ctxUserID, claims.Subject)
		ctx = context.WithValue(ctx, ctxEmail, claims.Email)
		ctx = context.WithValue(ctx, ctxWorkspaceID, claims.WorkspaceID)
		ctx = context.WithValue(ctx, ctxWorkspaceMemberID, claims.WorkspaceMemberID)
		ctx = context.WithValue(ctx, ctxRole, claims.Role)
		ctx = context.WithValue(ctx, ctxIsPlatformAdmin, claims.IsPlatformAdmin)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Context helpers

func UserIDFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(ctxUserID).(string)
	return v
}

func EmailFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(ctxEmail).(string)
	return v
}

func WorkspaceIDFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(ctxWorkspaceID).(string)
	return v
}

func WorkspaceMemberIDFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(ctxWorkspaceMemberID).(string)
	return v
}

func RoleFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(ctxRole).(string)
	return v
}

func IsPlatformAdminFromCtx(ctx context.Context) bool {
	v, _ := ctx.Value(ctxIsPlatformAdmin).(bool)
	return v
}

// WithClaims injects JWT claims into the context (used by the GraphQL handler
// for optional auth on the public /graphql endpoint).
func WithClaims(ctx context.Context, claims *Claims) context.Context {
	ctx = context.WithValue(ctx, ctxUserID, claims.Subject)
	ctx = context.WithValue(ctx, ctxEmail, claims.Email)
	ctx = context.WithValue(ctx, ctxWorkspaceID, claims.WorkspaceID)
	ctx = context.WithValue(ctx, ctxWorkspaceMemberID, claims.WorkspaceMemberID)
	ctx = context.WithValue(ctx, ctxRole, claims.Role)
	ctx = context.WithValue(ctx, ctxIsPlatformAdmin, claims.IsPlatformAdmin)
	return ctx
}

func generateJTI() string {
	return uuid.New().String()
}

func generateRandomToken(length int) string {
	b := make([]byte, length)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func writeGraphQLError(w http.ResponseWriter, code, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	fmt.Fprintf(w, `{"errors":[{"message":"%s","extensions":{"code":"%s"}}]}`, message, code)
}
