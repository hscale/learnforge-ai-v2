// Package vertex provides a thin Google Cloud / Vertex AI client used by the
// LearnForge pipeline for image, video, and TTS generation. Authentication
// uses a service-account JSON key (JWT-bearer grant against oauth2.googleapis.com).
package vertex

import (
	"bytes"
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	defaultLocation = "us-central1"
	scopeCloud      = "https://www.googleapis.com/auth/cloud-platform"
	httpTimeout     = 5 * time.Minute
)

// Client talks to Vertex AI (Imagen / Veo) and Google Cloud Text-to-Speech
// using OAuth2 access tokens minted from a service-account key.
type Client struct {
	ProjectID string
	Location  string

	saFile string
	sa     *serviceAccount
	http   *http.Client

	mu          sync.Mutex
	cachedToken string
	tokenExpiry time.Time
}

type serviceAccount struct {
	Type         string `json:"type"`
	ProjectID    string `json:"project_id"`
	PrivateKeyID string `json:"private_key_id"`
	PrivateKey   string `json:"private_key"`
	ClientEmail  string `json:"client_email"`
	TokenURI     string `json:"token_uri"`
}

// NewClient loads the given service-account JSON file and returns a configured
// client. If location is empty, "us-central1" is used.
func NewClient(saFilePath, location string) (*Client, error) {
	raw, err := os.ReadFile(saFilePath)
	if err != nil {
		return nil, fmt.Errorf("vertex: read sa file: %w", err)
	}
	var sa serviceAccount
	if err := json.Unmarshal(raw, &sa); err != nil {
		return nil, fmt.Errorf("vertex: parse sa file: %w", err)
	}
	if sa.ClientEmail == "" || sa.PrivateKey == "" || sa.ProjectID == "" {
		return nil, errors.New("vertex: sa file missing required fields")
	}
	if sa.TokenURI == "" {
		sa.TokenURI = "https://oauth2.googleapis.com/token"
	}
	if location == "" {
		location = defaultLocation
	}
	return &Client{
		ProjectID: sa.ProjectID,
		Location:  location,
		saFile:    saFilePath,
		sa:        &sa,
		http:      &http.Client{Timeout: httpTimeout},
	}, nil
}

// accessToken returns a cached OAuth2 access token, refreshing when within
// 5 minutes of expiry.
func (c *Client) accessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cachedToken != "" && time.Until(c.tokenExpiry) > 5*time.Minute {
		return c.cachedToken, nil
	}

	key, err := parseRSAPrivateKey(c.sa.PrivateKey)
	if err != nil {
		return "", err
	}

	now := time.Now()
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iss":   c.sa.ClientEmail,
		"scope": scopeCloud,
		"aud":   c.sa.TokenURI,
		"iat":   now.Unix(),
		"exp":   now.Add(time.Hour).Unix(),
	})
	if c.sa.PrivateKeyID != "" {
		tok.Header["kid"] = c.sa.PrivateKeyID
	}
	signed, err := tok.SignedString(key)
	if err != nil {
		return "", fmt.Errorf("vertex: sign jwt: %w", err)
	}

	form := url.Values{}
	form.Set("grant_type", "urn:ietf:params:oauth:grant-type:jwt-bearer")
	form.Set("assertion", signed)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.sa.TokenURI, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("vertex: build token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("vertex: token request: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("vertex: token exchange %d: %s", resp.StatusCode, string(body))
	}

	var tokResp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		TokenType   string `json:"token_type"`
	}
	if err := json.Unmarshal(body, &tokResp); err != nil {
		return "", fmt.Errorf("vertex: parse token response: %w", err)
	}
	if tokResp.AccessToken == "" {
		return "", fmt.Errorf("vertex: empty access token (body: %s)", string(body))
	}

	c.cachedToken = tokResp.AccessToken
	if tokResp.ExpiresIn > 0 {
		c.tokenExpiry = time.Now().Add(time.Duration(tokResp.ExpiresIn) * time.Second)
	} else {
		c.tokenExpiry = time.Now().Add(55 * time.Minute)
	}
	return c.cachedToken, nil
}

func parseRSAPrivateKey(pemKey string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemKey))
	if block == nil {
		return nil, errors.New("vertex: invalid private key PEM")
	}
	if k, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return k, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("vertex: parse private key: %w", err)
	}
	rsaKey, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("vertex: private key is not RSA")
	}
	return rsaKey, nil
}

// doJSON runs an authorized JSON POST and decodes the response body.
func (c *Client) doJSON(ctx context.Context, endpoint string, payload, out any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("vertex: marshal body: %w", err)
	}
	token, err := c.accessToken(ctx)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("vertex: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("vertex: http: %w", err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("vertex: %s -> %d: %s", endpoint, resp.StatusCode, truncate(string(respBody), 800))
	}
	if out != nil {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("vertex: decode response: %w (body: %s)", err, truncate(string(respBody), 400))
		}
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
