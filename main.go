package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"time"

	"gokeeper/auth"
	"gokeeper/config"
	"gokeeper/web"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.New()

	// Print startup information
	fmt.Println("🔐 Starting GoKeeper Authentication Service...")
	fmt.Printf("   Server: http://%s:%s\n", cfg.ServerHost, cfg.ServerPort)
	fmt.Printf("   Keycloak: %s (Realm: %s)\n", cfg.KeycloakURL, cfg.KeycloakRealm)
	fmt.Printf("   Debug Mode: %t\n", cfg.Debug)
	fmt.Println()

	// Set Gin mode based on debug setting
	if !cfg.Debug {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize authentication service
	var authService auth.AuthService

	// Check if we should use real Keycloak or mock service
	if cfg.KeycloakURL != "" && cfg.KeycloakClientID != "" {
		fmt.Println("🔗 Using Keycloak authentication service")
		authService = auth.NewKeycloakService(
			cfg.KeycloakURL,
			cfg.KeycloakRealm,
			cfg.KeycloakClientID,
			cfg.KeycloakSecret,
			cfg.JWTSecret,
		)
	} else {
		fmt.Println("🧪 Using mock authentication service for development")
		fmt.Println("   Available test users: admin/password, user/password")
		authService = auth.NewMockKeycloakService()
	}

	// Initialize cookie manager
	cookieManager := auth.NewCookieManager(
		cfg.CookieDomain,
		cfg.CookieSecure,
		cfg.CookieMaxAge,
		cfg.CookieChunkSize,
	)

	// Initialize HTTP handler
	handler := web.NewHandler(authService, cookieManager, cfg)

	// Create Gin router
	r := gin.New()

	// Add middleware
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(handler.EnableCORS())

	// Load HTML templates
	setupTemplates(r)

	// Add health check route
	r.GET("/health", handler.HealthCheck)

	// Setup all routes
	handler.SetupRoutes(r)

	// Add some example protected routes to demonstrate usage
	setupExampleRoutes(r, handler)

	// Start server
	address := fmt.Sprintf("%s:%s", cfg.ServerHost, cfg.ServerPort)

	fmt.Printf("🚀 GoKeeper is running on http://%s\n", address)
	fmt.Println("   Visit http://localhost:8081 to see the demo")
	fmt.Println()

	if err := r.Run(address); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

// setupTemplates loads HTML templates
func setupTemplates(r *gin.Engine) {
	// Create a custom template with functions
	tmpl := template.Must(template.New("").Funcs(template.FuncMap{
		"year": func() int {
			return time.Now().Year()
		},
	}).ParseGlob("static/*.html"))

	r.SetHTMLTemplate(tmpl)
}

// setupExampleRoutes adds some example protected routes
func setupExampleRoutes(r *gin.Engine, handler *web.Handler) {
	// Example API routes that require authentication
	protected := r.Group("/api/protected")
	protected.Use(handler.AuthRequired())
	{
		protected.GET("/profile", handler.GetCurrentUser)

		protected.GET("/dashboard", func(c *gin.Context) {
			user, _ := c.Get("user")
			c.JSON(http.StatusOK, gin.H{
				"message": "Welcome to your dashboard!",
				"user":    user,
				"data":    "This is protected data that only authenticated users can see",
			})
		})
	}

	// Example admin-only routes
	admin := r.Group("/api/admin")
	admin.Use(handler.AuthRequired())
	admin.Use(handler.RequireRole("admin"))
	{
		admin.GET("/users", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Admin users endpoint",
				"users": []map[string]interface{}{
					{"id": 1, "username": "admin", "role": "admin"},
					{"id": 2, "username": "user", "role": "user"},
				},
			})
		})

		admin.GET("/settings", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Admin settings endpoint",
				"settings": map[string]interface{}{
					"max_users":       100,
					"session_timeout": 3600,
					"debug_mode":      true,
				},
			})
		})
	}

	// Example routes for different resource types
	r.GET("/api/public/info", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "This is public information",
			"service": "GoKeeper",
			"version": "1.0.0",
		})
	})

	// Middleware example: check resource access
	r.GET("/api/resource/:resource", handler.AuthRequired(), func(c *gin.Context) {
		resource := c.Param("resource")
		user, _ := c.Get("user")

		authUser := user.(*auth.User)

		// Check if user can access this resource
		hasAccess, err := handler.ResourceAuthenticate(authUser, resource, "read")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to check resource access",
			})
			return
		}

		if !hasAccess {
			c.JSON(http.StatusForbidden, gin.H{
				"error": fmt.Sprintf("Access denied to resource: %s", resource),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message":  fmt.Sprintf("Access granted to resource: %s", resource),
			"resource": resource,
			"user":     authUser.Username,
		})
	})
}

// printEnvironmentInfo prints helpful environment information
func printEnvironmentInfo() {
	fmt.Println("📋 Environment Configuration:")
	fmt.Printf("   KEYCLOAK_URL: %s\n", getEnvOrDefault("KEYCLOAK_URL", "not set"))
	fmt.Printf("   KEYCLOAK_REALM: %s\n", getEnvOrDefault("KEYCLOAK_REALM", "not set"))
	fmt.Printf("   KEYCLOAK_CLIENT_ID: %s\n", getEnvOrDefault("KEYCLOAK_CLIENT_ID", "not set"))
	fmt.Printf("   SERVER_PORT: %s\n", getEnvOrDefault("SERVER_PORT", "not set"))
	fmt.Printf("   COOKIE_SECURE: %s\n", getEnvOrDefault("COOKIE_SECURE", "not set"))
	fmt.Printf("   DEBUG: %s\n", getEnvOrDefault("DEBUG", "not set"))
	fmt.Println()
}

// getEnvOrDefault gets environment variable or returns default
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// Helper function to create AuthService based on configuration
func CreateAuthService(cfg *config.Config) auth.AuthService {
	if cfg.KeycloakURL != "" && cfg.KeycloakClientID != "" {
		return auth.NewKeycloakService(
			cfg.KeycloakURL,
			cfg.KeycloakRealm,
			cfg.KeycloakClientID,
			cfg.KeycloakSecret,
			cfg.JWTSecret,
		)
	}
	return auth.NewMockKeycloakService()
}

// Helper function to create CookieManager
func CreateCookieManager(cfg *config.Config) *auth.CookieManager {
	return auth.NewCookieManager(
		cfg.CookieDomain,
		cfg.CookieSecure,
		cfg.CookieMaxAge,
		cfg.CookieChunkSize,
	)
}
