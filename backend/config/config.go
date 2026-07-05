package config

import (
	"errors"
	"os"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	// DBDSN is the PostgreSQL connection string (DB_DSN).
	DBDSN string
	// JWTSecret is the secret key used to sign and verify JWT tokens (JWT_SECRET).
	JWTSecret string
	// OMDbAPIKey is the API key/token for the external movie service (TMDB_API_KEY or OMDB_API_KEY).
	OMDbAPIKey string
	// Port is the HTTP port the server listens on (PORT). Defaults to "8080" if not set.
	Port string
}

// Load reads configuration from environment variables and returns a Config.
// It returns an error if DB_DSN or JWT_SECRET are empty.
func Load() (*Config, error) {
	// Prefer TMDB_API_KEY, fall back to OMDB_API_KEY for backward compat.
	apiKey := os.Getenv("TMDB_API_KEY")
	if apiKey == "" {
		apiKey = os.Getenv("OMDB_API_KEY")
	}

	cfg := &Config{
		DBDSN:      os.Getenv("DB_DSN"),
		JWTSecret:  os.Getenv("JWT_SECRET"),
		OMDbAPIKey: apiKey,
		Port:       os.Getenv("PORT"),
	}

	if cfg.DBDSN == "" {
		return nil, errors.New("DB_DSN environment variable is required")
	}

	if cfg.JWTSecret == "" {
		return nil, errors.New("JWT_SECRET environment variable is required")
	}

	if cfg.Port == "" {
		cfg.Port = "8080"
	}

	return cfg, nil
}
