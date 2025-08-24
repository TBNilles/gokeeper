package web

import (
	"net/http"
	"strings"

	"gokeeper/auth"
	"gokeeper/config"

	"github.com/gin-gonic/gin"
)

// Handler holds the dependencies for HTTP handlers
type Handler struct {
	authService   auth.AuthService
	cookieManager *auth.CookieManager
	config        *config.Config
}

// NewHandler creates a new HTTP handler
func NewHandler(authService auth.AuthService, cookieManager *auth.CookieManager, config *config.Config) *Handler {
	return &Handler{
		authService:   authService,
		cookieManager: cookieManager,
		config:        config,
	}
}

// SetupRoutes configures all the routes
func (h *Handler) SetupRoutes(r *gin.Engine) {
	// Serve static files (JavaScript class and example)
	r.Static("/static", "./static")

	// API routes
	api := r.Group("/api/auth")
	{
		api.POST("/authenticate", h.Authenticate)
		api.GET("/validate", h.Validate)
		api.POST("/resource-authenticate", h.ResourceAuthenticate)
		api.POST("/logout", h.Logout)
	}

	// Serve the example page at root
	r.GET("/", h.ServeExample)
}

// Authenticate handles user authentication
func (h *Handler) Authenticate(c *gin.Context) {
	var req auth.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, auth.AuthResponse{
			Success: false,
			Error:   "Invalid request format",
		})
		return
	}

	// Authenticate with the auth service
	user, err := h.authService.Authenticate(req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, auth.AuthResponse{
			Success: false,
			Error:   "Invalid credentials",
		})
		return
	}

	// Set user data in cookies
	if err := h.cookieManager.SetUser(c.Writer, user); err != nil {
		c.JSON(http.StatusInternalServerError, auth.AuthResponse{
			Success: false,
			Error:   "Failed to set authentication cookies",
		})
		return
	}

	// Remove sensitive token from response
	responseUser := *user
	responseUser.Token = ""

	c.JSON(http.StatusOK, auth.AuthResponse{
		Success: true,
		Message: "Authentication successful",
		User:    &responseUser,
	})
}

// Validate validates the current user session
func (h *Handler) Validate(c *gin.Context) {
	// Try to get user from cookies first
	user, err := h.cookieManager.GetUser(c.Request)
	if err != nil {
		c.JSON(http.StatusUnauthorized, auth.ValidationResponse{
			Valid:   false,
			Message: "No valid session found",
		})
		return
	}

	// Check if token is expired
	if user.IsExpired() {
		// Clear expired cookies
		h.cookieManager.ClearUserCookies(c.Writer)

		c.JSON(http.StatusUnauthorized, auth.ValidationResponse{
			Valid:   false,
			Message: "Session expired",
		})
		return
	}

	// Validate with the auth service
	validatedUser, err := h.authService.Validate(user.Token)
	if err != nil {
		// Clear invalid cookies
		h.cookieManager.ClearUserCookies(c.Writer)

		c.JSON(http.StatusUnauthorized, auth.ValidationResponse{
			Valid:   false,
			Message: "Invalid session",
		})
		return
	}

	// Remove sensitive token from response
	responseUser := *validatedUser
	responseUser.Token = ""

	c.JSON(http.StatusOK, auth.ValidationResponse{
		Valid:   true,
		User:    &responseUser,
		Message: "Valid session",
	})
}

// ResourceAuthenticate checks if the current user can access a resource
func (h *Handler) ResourceAuthenticate(c *gin.Context) {
	var req auth.ResourceAuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, auth.ResourceAuthResponse{
			Authorized: false,
			Error:      "Invalid request format",
		})
		return
	}

	// Get user from cookies
	user, err := h.cookieManager.GetUser(c.Request)
	if err != nil {
		c.JSON(http.StatusUnauthorized, auth.ResourceAuthResponse{
			Authorized: false,
			Resource:   req.Resource,
			Action:     req.Action,
			Error:      "No valid session found",
		})
		return
	}

	// Check if token is expired
	if user.IsExpired() {
		h.cookieManager.ClearUserCookies(c.Writer)

		c.JSON(http.StatusUnauthorized, auth.ResourceAuthResponse{
			Authorized: false,
			Resource:   req.Resource,
			Action:     req.Action,
			Error:      "Session expired",
		})
		return
	}

	// Set default action if not provided
	action := req.Action
	if action == "" {
		action = "read"
	}

	// Check resource access
	authorized, err := h.authService.ResourceAuthenticate(user, req.Resource, action)
	if err != nil {
		c.JSON(http.StatusInternalServerError, auth.ResourceAuthResponse{
			Authorized: false,
			Resource:   req.Resource,
			Action:     action,
			Error:      "Authorization check failed",
		})
		return
	}

	status := http.StatusOK
	message := "Access granted"
	if !authorized {
		status = http.StatusForbidden
		message = "Access denied"
	}

	c.JSON(status, auth.ResourceAuthResponse{
		Authorized: authorized,
		Resource:   req.Resource,
		Action:     action,
		Message:    message,
	})
}

// Logout handles user logout
func (h *Handler) Logout(c *gin.Context) {
	// Get user from cookies to get the token
	user, err := h.cookieManager.GetUser(c.Request)
	if err == nil && user.Token != "" {
		// Attempt to logout from the auth service
		h.authService.Logout(user.Token)
	}

	// Clear cookies regardless of logout service result
	h.cookieManager.ClearUserCookies(c.Writer)

	c.JSON(http.StatusOK, auth.AuthResponse{
		Success: true,
		Message: "Logged out successfully",
	})
}

// ServeExample serves the example HTML page
func (h *Handler) ServeExample(c *gin.Context) {
	// Check if we should auto-authenticate
	if !h.cookieManager.HasValidCookie(c.Request) {
		// No valid cookie, check if this is a request that needs authentication
		// For now, just serve the example page which will handle authentication via JavaScript
	}

	c.HTML(http.StatusOK, "example.html", gin.H{
		"title":      "GoKeeper Example",
		"serverHost": h.config.ServerHost,
		"serverPort": h.config.ServerPort,
	})
}

// EnableCORS middleware for cross-origin requests
func (h *Handler) EnableCORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		// Allow requests from the same domain or localhost for development
		allowedOrigins := []string{
			"http://localhost:" + h.config.ServerPort,
			"http://" + h.config.ServerHost + ":" + h.config.ServerPort,
		}

		allowed := false
		for _, allowedOrigin := range allowedOrigins {
			if origin == allowedOrigin {
				allowed = true
				break
			}
		}

		if allowed || h.config.Debug {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
			c.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		}

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// AuthRequired middleware that requires authentication
func (h *Handler) AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := h.cookieManager.GetUser(c.Request)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			c.Abort()
			return
		}

		if user.IsExpired() {
			h.cookieManager.ClearUserCookies(c.Writer)
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Session expired",
			})
			c.Abort()
			return
		}

		// Add user to context for handlers to use
		c.Set("user", user)
		c.Next()
	}
}

// RequireRole middleware that requires a specific role
func (h *Handler) RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userInterface, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			c.Abort()
			return
		}

		user, ok := userInterface.(*auth.User)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Invalid user context",
			})
			c.Abort()
			return
		}

		if !user.HasAnyRole(roles) {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Insufficient permissions",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// HealthCheck provides a simple health check endpoint
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "GoKeeper",
		"version": "1.0.0",
	})
}

// GetCurrentUser returns the current authenticated user
func (h *Handler) GetCurrentUser(c *gin.Context) {
	user, err := h.cookieManager.GetUser(c.Request)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "No valid session found",
		})
		return
	}

	if user.IsExpired() {
		h.cookieManager.ClearUserCookies(c.Writer)
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Session expired",
		})
		return
	}

	// Remove sensitive token from response
	responseUser := *user
	responseUser.Token = ""

	c.JSON(http.StatusOK, gin.H{
		"user": responseUser,
	})
}
