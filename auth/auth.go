package auth

import (
	"encoding/json"
	"fmt"
	"time"
)

// User represents the authenticated user information
type User struct {
	ID        string   `json:"id"`
	FirstName string   `json:"first_name"`
	LastName  string   `json:"last_name"`
	Username  string   `json:"username"`
	Email     string   `json:"email"`
	Roles     []string `json:"roles"`
	Token     string   `json:"token,omitempty"`
	ExpiresAt int64    `json:"expires_at"`
}

// IsExpired checks if the user token has expired
func (u *User) IsExpired() bool {
	return time.Now().Unix() > u.ExpiresAt
}

// HasRole checks if the user has a specific role
func (u *User) HasRole(role string) bool {
	for _, r := range u.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// HasAnyRole checks if the user has any of the specified roles
func (u *User) HasAnyRole(roles []string) bool {
	for _, role := range roles {
		if u.HasRole(role) {
			return true
		}
	}
	return false
}

// AuthService defines the interface for authentication operations
type AuthService interface {
	// Authenticate authenticates a user with username/password
	Authenticate(username, password string) (*User, error)

	// Validate validates a token and returns user information
	Validate(token string) (*User, error)

	// ResourceAuthenticate checks if a user can access a specific resource
	ResourceAuthenticate(user *User, resource string, action string) (bool, error)

	// RefreshToken refreshes an access token
	RefreshToken(refreshToken string) (*User, error)

	// Logout logs out a user (invalidates tokens)
	Logout(token string) error
}

// AuthResponse represents the response structure for authentication endpoints
type AuthResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	User    *User  `json:"user,omitempty"`
	Error   string `json:"error,omitempty"`
}

// ValidationResponse represents the response structure for validation endpoints
type ValidationResponse struct {
	Valid   bool   `json:"valid"`
	User    *User  `json:"user,omitempty"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

// ResourceAuthResponse represents the response for resource authentication
type ResourceAuthResponse struct {
	Authorized bool   `json:"authorized"`
	Resource   string `json:"resource"`
	Action     string `json:"action"`
	Message    string `json:"message,omitempty"`
	Error      string `json:"error,omitempty"`
}

// LoginRequest represents the login request payload
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// ResourceAuthRequest represents the resource authentication request
type ResourceAuthRequest struct {
	Resource string `json:"resource" binding:"required"`
	Action   string `json:"action"`
}

// ToJSON converts a struct to JSON string
func ToJSON(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// Error types
var (
	ErrInvalidCredentials = fmt.Errorf("invalid credentials")
	ErrTokenExpired       = fmt.Errorf("token expired")
	ErrTokenInvalid       = fmt.Errorf("token invalid")
	ErrUserNotFound       = fmt.Errorf("user not found")
	ErrUnauthorized       = fmt.Errorf("unauthorized")
	ErrInternalError      = fmt.Errorf("internal error")
)
