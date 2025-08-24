package main

import (
	"log"
	"net/http"

	"gokeeper/auth"
	"gokeeper/config"
	"gokeeper/web"

	"github.com/gin-gonic/gin"
)

// This example shows how to integrate GoKeeper into an existing Gin application

func main() {
	// Initialize GoKeeper components
	cfg := config.New()

	// Choose authentication service (Keycloak or Mock)
	var authService auth.AuthService
	if cfg.KeycloakURL != "" && cfg.KeycloakClientID != "" {
		authService = auth.NewKeycloakService(
			cfg.KeycloakURL,
			cfg.KeycloakRealm,
			cfg.KeycloakClientID,
			cfg.KeycloakSecret,
			cfg.JWTSecret,
		)
	} else {
		authService = auth.NewMockKeycloakService()
	}

	cookieManager := auth.NewCookieManager(
		cfg.CookieDomain,
		cfg.CookieSecure,
		cfg.CookieMaxAge,
		cfg.CookieChunkSize,
	)

	handler := web.NewHandler(authService, cookieManager, cfg)

	// Create Gin router
	r := gin.Default()

	// Add CORS middleware
	r.Use(handler.EnableCORS())

	// Add GoKeeper authentication routes
	handler.SetupRoutes(r)

	// Your existing application routes
	setupMyAppRoutes(r, handler)

	log.Printf("Server running on :%s", cfg.ServerPort)
	r.Run(":" + cfg.ServerPort)
}

// setupMyAppRoutes demonstrates how to integrate GoKeeper with your existing routes
func setupMyAppRoutes(r *gin.Engine, handler *web.Handler) {

	// Public routes (no authentication required)
	public := r.Group("/api/public")
	{
		public.GET("/status", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":  "healthy",
				"service": "My Application with GoKeeper",
			})
		})

		public.GET("/products", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"products": []map[string]interface{}{
					{"id": 1, "name": "Product 1", "price": 29.99},
					{"id": 2, "name": "Product 2", "price": 39.99},
				},
			})
		})
	}

	// Protected routes (require authentication)
	protected := r.Group("/api/protected")
	protected.Use(handler.AuthRequired()) // Apply GoKeeper authentication middleware
	{
		protected.GET("/profile", func(c *gin.Context) {
			user, _ := c.Get("user")
			authUser := user.(*auth.User)

			c.JSON(http.StatusOK, gin.H{
				"message": "This is your protected profile",
				"user": gin.H{
					"id":    authUser.ID,
					"name":  authUser.FirstName + " " + authUser.LastName,
					"email": authUser.Email,
					"roles": authUser.Roles,
				},
			})
		})

		protected.POST("/orders", func(c *gin.Context) {
			user, _ := c.Get("user")
			authUser := user.(*auth.User)

			// Your order creation logic here
			c.JSON(http.StatusCreated, gin.H{
				"message":  "Order created successfully",
				"order_id": "12345",
				"customer": authUser.Username,
			})
		})

		protected.GET("/dashboard", func(c *gin.Context) {
			user, _ := c.Get("user")
			authUser := user.(*auth.User)

			// Customize dashboard based on user roles
			var dashboardData map[string]interface{}

			if authUser.HasRole("admin") {
				dashboardData = map[string]interface{}{
					"type":        "admin",
					"widgets":     []string{"users", "orders", "analytics", "settings"},
					"permissions": []string{"read", "write", "delete"},
				}
			} else if authUser.HasRole("user") {
				dashboardData = map[string]interface{}{
					"type":        "user",
					"widgets":     []string{"profile", "orders", "support"},
					"permissions": []string{"read"},
				}
			} else {
				dashboardData = map[string]interface{}{
					"type":        "basic",
					"widgets":     []string{"profile"},
					"permissions": []string{},
				}
			}

			c.JSON(http.StatusOK, gin.H{
				"dashboard": dashboardData,
				"user":      authUser.FirstName,
			})
		})
	}

	// Admin-only routes
	admin := r.Group("/api/admin")
	admin.Use(handler.AuthRequired())
	admin.Use(handler.RequireRole("admin")) // Require admin role
	{
		admin.GET("/users", func(c *gin.Context) {
			// Mock user list - in real app, fetch from database
			users := []map[string]interface{}{
				{"id": 1, "username": "admin", "email": "admin@example.com", "role": "admin"},
				{"id": 2, "username": "user1", "email": "user1@example.com", "role": "user"},
				{"id": 3, "username": "user2", "email": "user2@example.com", "role": "user"},
			}

			c.JSON(http.StatusOK, gin.H{
				"users": users,
				"total": len(users),
			})
		})

		admin.DELETE("/users/:id", func(c *gin.Context) {
			userID := c.Param("id")

			// Your user deletion logic here
			c.JSON(http.StatusOK, gin.H{
				"message": "User deleted successfully",
				"user_id": userID,
			})
		})

		admin.GET("/analytics", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"analytics": map[string]interface{}{
					"total_users":     150,
					"active_sessions": 23,
					"daily_logins":    45,
					"failed_logins":   3,
				},
			})
		})
	}

	// Resource-based protection example
	r.GET("/api/resource/:resource", handler.AuthRequired(), func(c *gin.Context) {
		resource := c.Param("resource")
		user, _ := c.Get("user")
		authUser := user.(*auth.User)

		// Check if user can access this specific resource
		hasAccess, err := authService.ResourceAuthenticate(authUser, resource, "read")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to check resource access",
			})
			return
		}

		if !hasAccess {
			c.JSON(http.StatusForbidden, gin.H{
				"error":      "Access denied to resource: " + resource,
				"user_roles": authUser.Roles,
			})
			return
		}

		// Mock resource data
		resourceData := map[string]interface{}{
			"resource":    resource,
			"data":        "This is protected resource data for " + resource,
			"accessed_by": authUser.Username,
			"timestamp":   "2024-01-01T12:00:00Z",
		}

		c.JSON(http.StatusOK, gin.H{
			"message":       "Access granted",
			"resource_data": resourceData,
		})
	})

	// Custom middleware example: Log all authenticated requests
	loggedRoutes := r.Group("/api/logged")
	loggedRoutes.Use(handler.AuthRequired())
	loggedRoutes.Use(LogAuthenticatedRequests()) // Custom middleware
	{
		loggedRoutes.GET("/activity", func(c *gin.Context) {
			user, _ := c.Get("user")
			authUser := user.(*auth.User)

			c.JSON(http.StatusOK, gin.H{
				"message": "This request was logged",
				"user":    authUser.Username,
			})
		})
	}
}

// LogAuthenticatedRequests is a custom middleware that logs all authenticated requests
func LogAuthenticatedRequests() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, exists := c.Get("user")
		if exists {
			authUser := user.(*auth.User)
			log.Printf("Authenticated request: %s %s by user %s (roles: %v)",
				c.Request.Method, c.Request.URL.Path, authUser.Username, authUser.Roles)
		}
		c.Next()
	}
}

// Example of how to use GoKeeper's AuthService directly in your business logic
func ExampleBusinessLogic(authService auth.AuthService, cookieManager *auth.CookieManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user from cookies
		user, err := cookieManager.GetUser(c.Request)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "No valid session"})
			return
		}

		// Validate user with auth service
		validatedUser, err := authService.Validate(user.Token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
			return
		}

		// Check specific resource access
		canViewReports, _ := authService.ResourceAuthenticate(validatedUser, "reports", "read")
		canEditReports, _ := authService.ResourceAuthenticate(validatedUser, "reports", "write")

		c.JSON(http.StatusOK, gin.H{
			"user": validatedUser.Username,
			"permissions": gin.H{
				"can_view_reports": canViewReports,
				"can_edit_reports": canEditReports,
			},
		})
	}
}
