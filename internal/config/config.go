// Package config loads and validates all runtime configuration from environment
// variables. The server exits immediately if any required value is absent.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	ServerPort  string
	LogLevel    string
	DatabaseURL string
	RedisURL    string

	// RS256 asymmetric signing uses JWTPublicKey; HMAC (single-node) only needs JWTSecretKey.
	JWTSecretKey string
	JWTPublicKey string // optional — only needed for RS256 verification

	StorageBucket     string
	StorageEndpoint   string
	MaxMessageSize    int64
	MaxAttachmentSize int64
	CORSOrigins       []string
	OTLPEndpoint      string
	AccessTokenTTL    time.Duration
	RefreshTokenTTL   time.Duration
}

func Load() (*Config, error) {
	c := &Config{
		ServerPort:        envOr("SERVER_PORT", "8080"),
		LogLevel:          envOr("LOG_LEVEL", "info"),
		OTLPEndpoint:      envOr("OTLP_ENDPOINT", "localhost:4317"),
		AccessTokenTTL:    24 * time.Hour,
		RefreshTokenTTL:   30 * 24 * time.Hour,
		MaxMessageSize:    4096,
		MaxAttachmentSize: 10 * 1024 * 1024,
	}

	var missing []string

	c.DatabaseURL = requireEnv("DATABASE_URL", &missing)
	c.RedisURL = requireEnv("REDIS_URL", &missing)
	c.JWTSecretKey = requireEnv("JWT_SECRET_KEY", &missing)
	c.StorageBucket = requireEnv("STORAGE_BUCKET", &missing)
	c.StorageEndpoint = requireEnv("STORAGE_ENDPOINT", &missing)

	c.JWTPublicKey = os.Getenv("JWT_PUBLIC_KEY")

	if raw := os.Getenv("MAX_MESSAGE_SIZE"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("config: invalid MAX_MESSAGE_SIZE: %w", err)
		}
		c.MaxMessageSize = v
	}

	if raw := os.Getenv("MAX_ATTACHMENT_SIZE"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("config: invalid MAX_ATTACHMENT_SIZE: %w", err)
		}
		c.MaxAttachmentSize = v
	}

	if raw := os.Getenv("CORS_ORIGINS"); raw != "" {
		c.CORSOrigins = strings.Split(raw, ",")
	} else {
		c.CORSOrigins = []string{"*"}
	}

	if len(missing) > 0 {
		return nil, fmt.Errorf("config: missing required environment variables: %s",
			strings.Join(missing, ", "))
	}

	return c, nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func requireEnv(key string, missing *[]string) string {
	v := os.Getenv(key)
	if v == "" {
		*missing = append(*missing, key)
	}
	return v
}
