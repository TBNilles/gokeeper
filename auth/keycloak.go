package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/airmap/go-keycloak"
	"github.com/golang-jwt/jwt/v5"
)

// KeycloakService implements AuthService using Keycloak
type KeycloakService struct {
	client       keycloak.GoKeycloak
	clientID     string
	clientSecret string
	realm        string
	jwtSecret    []byte
}

// NewKeycloakService creates a new Keycloak authentication service
func NewKeycloakService(keycloakURL, realm, clientID, clientSecret, jwtSecret string) *KeycloakService {
	client := keycloak.NewGoKeycloak(keycloakURL, realm)

	return &KeycloakService{
		client:       client,
		clientID:     clientID,
		clientSecret: clientSecret,
		realm:        realm,
		jwtSecret:    []byte(jwtSecret),
	}
}

// Authenticate authenticates a user with username/password
func (ks *KeycloakService) Authenticate(username, password string) (*User, error) {
	ctx := context.Background()

	// Authenticate with Keycloak
	token, err := ks.client.Login(ctx, ks.clientID, ks.clientSecret, ks.realm, username, password)
	if err != nil {
		return nil, fmt.Errorf("keycloak login failed: %w", err)
	}

	// Get user info from token
	userInfo, err := ks.client.GetUserInfo(ctx, token.AccessToken, ks.realm)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}

	// Parse roles from token
	roles, err := ks.parseRolesFromToken(token.AccessToken)
	if err != nil {
		// Don't fail authentication if we can't parse roles, just log and continue
		roles = []string{}
	}

	// Create user object
	user := &User{
		ID:        *userInfo.Sub,
		FirstName: getStringValue(userInfo.GivenName),
		LastName:  getStringValue(userInfo.FamilyName),
		Username:  getStringValue(userInfo.PreferredUsername),
		Email:     getStringValue(userInfo.Email),
		Roles:     roles,
		Token:     token.AccessToken,
		ExpiresAt: time.Now().Add(time.Duration(token.ExpiresIn) * time.Second).Unix(),
	}

	return user, nil
}

// Validate validates a token and returns user information
func (ks *KeycloakService) Validate(token string) (*User, error) {
	ctx := context.Background()

	// Introspect token with Keycloak
	result, err := ks.client.RetrospectToken(ctx, token, ks.clientID, ks.clientSecret, ks.realm)
	if err != nil {
		return nil, fmt.Errorf("token introspection failed: %w", err)
	}

	if !*result.Active {
		return nil, ErrTokenInvalid
	}

	// Get user info
	userInfo, err := ks.client.GetUserInfo(ctx, token, ks.realm)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}

	// Parse roles from token
	roles, err := ks.parseRolesFromToken(token)
	if err != nil {
		roles = []string{}
	}

	// Create user object
	user := &User{
		ID:        *userInfo.Sub,
		FirstName: getStringValue(userInfo.GivenName),
		LastName:  getStringValue(userInfo.FamilyName),
		Username:  getStringValue(userInfo.PreferredUsername),
		Email:     getStringValue(userInfo.Email),
		Roles:     roles,
		Token:     token,
		ExpiresAt: int64(*result.Exp),
	}

	return user, nil
}

// ResourceAuthenticate checks if a user can access a specific resource
func (ks *KeycloakService) ResourceAuthenticate(user *User, resource string, action string) (bool, error) {
	if user == nil {
		return false, ErrUserNotFound
	}

	// Check if token is expired
	if user.IsExpired() {
		return false, ErrTokenExpired
	}

	// For now, implement basic role-based access control
	// In a real implementation, you might want to use Keycloak's Authorization Services
	authorized := ks.checkResourceAccess(user, resource, action)

	return authorized, nil
}

// RefreshToken refreshes an access token
func (ks *KeycloakService) RefreshToken(refreshToken string) (*User, error) {
	ctx := context.Background()

	// Refresh token with Keycloak
	token, err := ks.client.RefreshToken(ctx, refreshToken, ks.clientID, ks.clientSecret, ks.realm)
	if err != nil {
		return nil, fmt.Errorf("token refresh failed: %w", err)
	}

	// Get user info from new token
	userInfo, err := ks.client.GetUserInfo(ctx, token.AccessToken, ks.realm)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}

	// Parse roles from token
	roles, err := ks.parseRolesFromToken(token.AccessToken)
	if err != nil {
		roles = []string{}
	}

	// Create user object
	user := &User{
		ID:        *userInfo.Sub,
		FirstName: getStringValue(userInfo.GivenName),
		LastName:  getStringValue(userInfo.FamilyName),
		Username:  getStringValue(userInfo.PreferredUsername),
		Email:     getStringValue(userInfo.Email),
		Roles:     roles,
		Token:     token.AccessToken,
		ExpiresAt: time.Now().Add(time.Duration(token.ExpiresIn) * time.Second).Unix(),
	}

	return user, nil
}

// Logout logs out a user (invalidates tokens)
func (ks *KeycloakService) Logout(token string) error {
	ctx := context.Background()

	// Logout with Keycloak
	err := ks.client.Logout(ctx, ks.clientID, ks.clientSecret, ks.realm, token)
	if err != nil {
		return fmt.Errorf("keycloak logout failed: %w", err)
	}

	return nil
}

// parseRolesFromToken extracts roles from JWT token
func (ks *KeycloakService) parseRolesFromToken(tokenString string) ([]string, error) {
	// Parse JWT token without verification (we trust Keycloak's validation)
	token, _, err := new(jwt.Parser).ParseUnverified(tokenString, jwt.MapClaims{})
	if err != nil {
		return nil, fmt.Errorf("failed to parse JWT token: %w", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	var roles []string

	// Extract realm roles
	if realmAccess, ok := claims["realm_access"].(map[string]interface{}); ok {
		if rolesList, ok := realmAccess["roles"].([]interface{}); ok {
			for _, role := range rolesList {
				if roleStr, ok := role.(string); ok {
					roles = append(roles, roleStr)
				}
			}
		}
	}

	// Extract client roles
	if resourceAccess, ok := claims["resource_access"].(map[string]interface{}); ok {
		if clientAccess, ok := resourceAccess[ks.clientID].(map[string]interface{}); ok {
			if rolesList, ok := clientAccess["roles"].([]interface{}); ok {
				for _, role := range rolesList {
					if roleStr, ok := role.(string); ok {
						// Prefix client roles to distinguish them
						roles = append(roles, fmt.Sprintf("client:%s", roleStr))
					}
				}
			}
		}
	}

	return roles, nil
}

// checkResourceAccess implements basic resource-based access control
func (ks *KeycloakService) checkResourceAccess(user *User, resource string, action string) bool {
	// Define resource access rules
	// This is a simple implementation - in production you might want to use Keycloak's Authorization Services

	rules := map[string]map[string][]string{
		"admin": {
			"*": {"admin", "super-admin"}, // Admin resources require admin or super-admin role
		},
		"user": {
			"read":   {"user", "admin", "super-admin"},
			"write":  {"admin", "super-admin"},
			"delete": {"super-admin"},
		},
		"public": {
			"*": {}, // Public resources don't require any roles
		},
	}

	// Check if resource exists in rules
	resourceRules, exists := rules[strings.ToLower(resource)]
	if !exists {
		// Unknown resource, deny by default
		return false
	}

	// Check action-specific rules
	actionRoles, exists := resourceRules[strings.ToLower(action)]
	if !exists {
		// Check wildcard rules
		actionRoles, exists = resourceRules["*"]
		if !exists {
			// No rules found, deny by default
			return false
		}
	}

	// If no roles required (empty slice), allow access
	if len(actionRoles) == 0 {
		return true
	}

	// Check if user has any of the required roles
	return user.HasAnyRole(actionRoles)
}

// getStringValue safely extracts string value from pointer
func getStringValue(ptr *string) string {
	if ptr == nil {
		return ""
	}
	return *ptr
}

// MockKeycloakService provides a mock implementation for testing/development
type MockKeycloakService struct {
	users map[string]*User // username -> user mapping
}

// NewMockKeycloakService creates a new mock service with some test users
func NewMockKeycloakService() *MockKeycloakService {
	users := map[string]*User{
		"admin": {
			ID:        "admin-id",
			FirstName: "Admin",
			LastName:  "User",
			Username:  "admin",
			Email:     "admin@example.com",
			Roles:     []string{"admin", "user"},
			ExpiresAt: time.Now().Add(24 * time.Hour).Unix(),
		},
		"user": {
			ID:        "user-id",
			FirstName: "Regular",
			LastName:  "User",
			Username:  "user",
			Email:     "user@example.com",
			Roles:     []string{"user"},
			ExpiresAt: time.Now().Add(24 * time.Hour).Unix(),
		},
	}

	return &MockKeycloakService{
		users: users,
	}
}

// Implement AuthService interface for MockKeycloakService
func (mks *MockKeycloakService) Authenticate(username, password string) (*User, error) {
	// Simple mock: accept any password for existing users
	user, exists := mks.users[username]
	if !exists {
		return nil, ErrInvalidCredentials
	}

	// Create a copy to avoid modifying the original
	userCopy := *user
	userCopy.Token = fmt.Sprintf("mock-token-%s", username)
	userCopy.ExpiresAt = time.Now().Add(24 * time.Hour).Unix()

	return &userCopy, nil
}

func (mks *MockKeycloakService) Validate(token string) (*User, error) {
	// Extract username from mock token
	if !strings.HasPrefix(token, "mock-token-") {
		return nil, ErrTokenInvalid
	}

	username := strings.TrimPrefix(token, "mock-token-")
	user, exists := mks.users[username]
	if !exists {
		return nil, ErrUserNotFound
	}

	return user, nil
}

func (mks *MockKeycloakService) ResourceAuthenticate(user *User, resource string, action string) (bool, error) {
	if user == nil {
		return false, ErrUserNotFound
	}

	// Simple mock authorization logic
	if user.HasRole("admin") {
		return true, nil // Admins can access everything
	}

	if resource == "public" {
		return true, nil // Everyone can access public resources
	}

	if resource == "user" && user.HasRole("user") {
		return true, nil // Users can access user resources
	}

	return false, nil
}

func (mks *MockKeycloakService) RefreshToken(refreshToken string) (*User, error) {
	// For mock, just return the same user with a new token
	return mks.Validate(refreshToken)
}

func (mks *MockKeycloakService) Logout(token string) error {
	// Mock logout always succeeds
	return nil
}
