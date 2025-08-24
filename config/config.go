package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds the configuration for GoKeeper
type Config struct {
	// Keycloak configuration
	KeycloakURL      string
	KeycloakRealm    string
	KeycloakClientID string
	KeycloakSecret   string

	// Server configuration
	ServerPort string
	ServerHost string

	// Cookie configuration
	CookieDomain    string
	CookieSecure    bool
	CookieMaxAge    time.Duration
	CookieChunkSize int // Maximum size per cookie chunk

	// JWT configuration
	JWTSecret string

	// Debug mode
	Debug bool
}

// New creates a new configuration with defaults and environment variable overrides
func New() *Config {
	config := &Config{
		// Defaults
		KeycloakURL:      getEnv("KEYCLOAK_URL", "http://localhost:8080"),
		KeycloakRealm:    getEnv("KEYCLOAK_REALM", "master"),
		KeycloakClientID: getEnv("KEYCLOAK_CLIENT_ID", "gokeeper"),
		KeycloakSecret:   getEnv("KEYCLOAK_CLIENT_SECRET", ""),

		ServerPort: getEnv("SERVER_PORT", "8081"),
		ServerHost: getEnv("SERVER_HOST", "localhost"),

		CookieDomain:    getEnv("COOKIE_DOMAIN", "localhost"),
		CookieSecure:    getEnvBool("COOKIE_SECURE", false),
		CookieMaxAge:    time.Duration(getEnvInt("COOKIE_MAX_AGE", 3600)) * time.Second,
		CookieChunkSize: getEnvInt("COOKIE_CHUNK_SIZE", 4000), // 4KB chunks (browsers typically allow 4KB per cookie)

		JWTSecret: getEnv("JWT_SECRET", "your-secret-key-change-in-production"),

		Debug: getEnvBool("DEBUG", false),
	}

	return config
}

// getEnv gets an environment variable with a fallback default
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvBool gets a boolean environment variable with a fallback default
func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseBool(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}

// getEnvInt gets an integer environment variable with a fallback default
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}
