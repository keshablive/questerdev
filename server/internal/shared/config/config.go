package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration
type Config struct {
	// Server
	Port        string
	Environment string
	LogLevel    string

	// Database
	DatabaseURL string

	// Redis
	RedisURL string

	// JWT
	JWTSecret        string
	JWTExpiry        time.Duration
	JWTRefreshExpiry time.Duration

	// Multi-tenancy
	DefaultTenantID string

	// Frontend
	FrontendURL string

	// Email (Resend)
	ResendAPIKey      string
	ResendFromAddress string
	ResendFromName    string

	// OAuth - Google
	GoogleClientID string

	// OAuth - Apple
	AppleClientID string
	AppleTeamID   string
	AppleKeyID    string
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	cfg := &Config{
		Port:              getEnv("PORT", "8080"),
		Environment:       getEnv("ENVIRONMENT", "development"),
		LogLevel:          getEnv("LOG_LEVEL", "info"),
		DatabaseURL:       getEnv("DATABASE_URL", ""),
		RedisURL:          getEnv("REDIS_URL", "redis://localhost:6379"),
		JWTSecret:         getEnv("JWT_SECRET", ""),
		JWTExpiry:         getDurationEnv("JWT_EXPIRY", 24*time.Hour),
		JWTRefreshExpiry:  getDurationEnv("JWT_REFRESH_EXPIRY", 168*time.Hour), // 7 days
		DefaultTenantID:   getEnv("DEFAULT_TENANT_ID", ""),
		FrontendURL:       getEnv("FRONTEND_URL", "http://localhost:3000"),
		ResendAPIKey:      getEnv("RESEND_API_KEY", ""),
		ResendFromAddress: getEnv("RESEND_FROM_ADDRESS", "noreply@quester.app"),
		ResendFromName:    getEnv("RESEND_FROM_NAME", "Quester"),
		GoogleClientID:    getEnv("GOOGLE_CLIENT_ID", ""),
		AppleClientID:     getEnv("APPLE_CLIENT_ID", ""),
		AppleTeamID:       getEnv("APPLE_TEAM_ID", ""),
		AppleKeyID:        getEnv("APPLE_KEY_ID", ""),
	}

	// Validate required fields
	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}
	if len(cfg.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}

	return cfg, nil
}

// LoadWithDefaults loads configuration with defaults for development
func LoadWithDefaults() *Config {
	return &Config{
		Port:              getEnv("PORT", "8080"),
		Environment:       getEnv("ENVIRONMENT", "development"),
		LogLevel:          getEnv("LOG_LEVEL", "info"),
		DatabaseURL:       getEnv("DATABASE_URL", "postgres://postgres:password@localhost:5432/quester?sslmode=disable"),
		RedisURL:          getEnv("REDIS_URL", "redis://localhost:6379"),
		JWTSecret:         getEnv("JWT_SECRET", "development-secret-key-min-32-chars!!"),
		JWTExpiry:         getDurationEnv("JWT_EXPIRY", 24*time.Hour),
		JWTRefreshExpiry:  getDurationEnv("JWT_REFRESH_EXPIRY", 168*time.Hour),
		DefaultTenantID:   getEnv("DEFAULT_TENANT_ID", "00000000-0000-0000-0000-000000000001"),
		FrontendURL:       getEnv("FRONTEND_URL", "http://localhost:3000"),
		ResendAPIKey:      getEnv("RESEND_API_KEY", ""),
		ResendFromAddress: getEnv("RESEND_FROM_ADDRESS", "noreply@quester.app"),
		ResendFromName:    getEnv("RESEND_FROM_NAME", "Quester"),
		GoogleClientID:    getEnv("GOOGLE_CLIENT_ID", ""),
		AppleClientID:     getEnv("APPLE_CLIENT_ID", ""),
		AppleTeamID:       getEnv("APPLE_TEAM_ID", ""),
		AppleKeyID:        getEnv("APPLE_KEY_ID", ""),
	}
}

// IsDevelopment returns true if running in development mode
func (c *Config) IsDevelopment() bool {
	return c.Environment == "development"
}

// IsProduction returns true if running in production mode
func (c *Config) IsProduction() bool {
	return c.Environment == "production"
}

// getEnv gets an environment variable with a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getDurationEnv gets a duration from environment variable
func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		// Try parsing as duration (e.g., "24h", "30m")
		if d, err := time.ParseDuration(value); err == nil {
			return d
		}
		// Try parsing as hours (e.g., "24")
		if hours, err := strconv.Atoi(value); err == nil {
			return time.Duration(hours) * time.Hour
		}
	}
	return defaultValue
}

// getIntEnv gets an integer from environment variable
func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}
	return defaultValue
}
