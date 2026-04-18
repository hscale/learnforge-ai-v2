package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration.
type Config struct {
	Port      string
	Database  DatabaseConfig
	JWT       JWTConfig
	Redis     RedisConfig
	DuraDX    DuraDXConfig
	Storage   StorageConfig
	AI        AIConfig
	Channels  ChannelsConfig
	DashScope DashScopeConfig
	Vertex    VertexConfig
	Memorix   MemorixConfig
}

// VertexConfig holds Google Cloud / Vertex AI settings used for image (Imagen),
// video (Veo), and TTS (Cloud Text-to-Speech). Auth is via a service-account
// JSON key file. ProjectID is read from the key file at load time.
type VertexConfig struct {
	CredentialsFile string // VERTEX_CREDENTIALS_FILE or GOOGLE_APPLICATION_CREDENTIALS
	Location        string // VERTEX_LOCATION, default "us-central1"
}

// MemorixConfig holds Memorix semantic memory engine settings.
type MemorixConfig struct {
	URL string // MEMORIX_URL env var, default empty (disabled)
}

// DashScopeConfig holds Alibaba Cloud DashScope API settings for Qwen models.
type DashScopeConfig struct {
	APIKey   string
	Endpoint string
}

// ChannelsConfig holds channels gateway integration settings.
type ChannelsConfig struct {
	GatewayURL string // Base URL of channels-gateway (e.g. http://localhost:3200)
	AdminToken string // Bearer token for gateway admin API
}

type AIConfig struct {
	BaseURL string
	APIKey  string
	Model   string
}

type DatabaseConfig struct {
	URL             string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
}

type JWTConfig struct {
	Secret              string
	AccessTokenExpiry   time.Duration
	RefreshTokenExpiry  time.Duration
	LoginTokenExpiry    time.Duration
}

type RedisConfig struct {
	URL string
}

type DuraDXConfig struct {
	URL string
}

type StorageConfig struct {
	Backend string // "local" or "s3"
	Path    string // local storage path
	Bucket  string // S3 bucket
	Region  string // S3 region
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	return &Config{
		Port: envOr("PORT", "9093"),
		Database: DatabaseConfig{
			URL:             dbURL,
			MaxConns:        int32(envInt("DB_MAX_CONNS", 25)),
			MinConns:        int32(envInt("DB_MIN_CONNS", 5)),
			MaxConnLifetime: time.Duration(envInt("DB_MAX_CONN_LIFETIME_MIN", 30)) * time.Minute,
		},
		JWT: JWTConfig{
			Secret:             jwtSecret,
			AccessTokenExpiry:  time.Duration(envInt("JWT_ACCESS_TOKEN_EXPIRY_MIN", 30)) * time.Minute,
			RefreshTokenExpiry: time.Duration(envInt("JWT_REFRESH_TOKEN_EXPIRY_DAYS", 90)) * 24 * time.Hour,
			LoginTokenExpiry:   time.Duration(envInt("JWT_LOGIN_TOKEN_EXPIRY_MIN", 10)) * time.Minute,
		},
		Redis: RedisConfig{
			URL: envOr("REDIS_URL", "redis://localhost:6379"),
		},
		DuraDX: DuraDXConfig{
			URL: envOr("DURADX_URL", "http://localhost:3001"),
		},
		Storage: StorageConfig{
			Backend: envOr("STORAGE_BACKEND", "local"),
			Path:    envOr("LOCAL_STORAGE_PATH", "/var/bpms/storage"),
			Bucket:  os.Getenv("S3_BUCKET"),
			Region:  os.Getenv("S3_REGION"),
		},
		AI: AIConfig{
			// Chatbot talks to DashScope's OpenAI-compatible endpoint directly.
			// AI_API_KEY falls back to DASHSCOPE_API_KEY so a single Qwen key
			// powers both the chatbot and the course-generation pipeline.
			BaseURL: envOr("AI_BASE_URL", "https://coding-intl.dashscope.aliyuncs.com/v1"),
			APIKey:  envOr("AI_API_KEY", os.Getenv("DASHSCOPE_API_KEY")),
			Model:   envOr("AI_MODEL", "qwen3.5-plus"),
		},
		Channels: ChannelsConfig{
			GatewayURL: os.Getenv("CHANNELS_GATEWAY_URL"),
			AdminToken: os.Getenv("CHANNELS_ADMIN_TOKEN"),
		},
		DashScope: DashScopeConfig{
			APIKey:   os.Getenv("DASHSCOPE_API_KEY"),
			Endpoint: envOr("DASHSCOPE_ENDPOINT", "https://coding-intl.dashscope.aliyuncs.com/apps/anthropic"),
		},
		Vertex: VertexConfig{
			CredentialsFile: envOr("VERTEX_CREDENTIALS_FILE",
				envOr("GOOGLE_APPLICATION_CREDENTIALS",
					"/Volumes/T7Shield/Work2026/CLIProxyAPI/meralzubaricanzub23539-vertex-canvas-syntax-492106-f4-d5a5fce5078b.json")),
			Location: envOr("VERTEX_LOCATION", "us-central1"),
		},
		Memorix: MemorixConfig{
			URL: os.Getenv("MEMORIX_URL"),
		},
	}, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
