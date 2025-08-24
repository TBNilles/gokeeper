package auth

import (
	"testing"
	"time"
)

func TestUser_IsExpired(t *testing.T) {
	tests := []struct {
		name      string
		expiresAt int64
		want      bool
	}{
		{
			name:      "not expired",
			expiresAt: time.Now().Add(1 * time.Hour).Unix(),
			want:      false,
		},
		{
			name:      "expired",
			expiresAt: time.Now().Add(-1 * time.Hour).Unix(),
			want:      true,
		},
		{
			name:      "just expired",
			expiresAt: time.Now().Add(-1 * time.Second).Unix(),
			want:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := &User{
				ExpiresAt: tt.expiresAt,
			}
			if got := u.IsExpired(); got != tt.want {
				t.Errorf("User.IsExpired() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUser_HasRole(t *testing.T) {
	user := &User{
		Roles: []string{"admin", "user", "moderator"},
	}

	tests := []struct {
		name string
		role string
		want bool
	}{
		{
			name: "has admin role",
			role: "admin",
			want: true,
		},
		{
			name: "has user role",
			role: "user",
			want: true,
		},
		{
			name: "does not have role",
			role: "superuser",
			want: false,
		},
		{
			name: "empty role",
			role: "",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := user.HasRole(tt.role); got != tt.want {
				t.Errorf("User.HasRole() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUser_HasAnyRole(t *testing.T) {
	user := &User{
		Roles: []string{"admin", "user", "moderator"},
	}

	tests := []struct {
		name  string
		roles []string
		want  bool
	}{
		{
			name:  "has one of the roles",
			roles: []string{"admin", "superuser"},
			want:  true,
		},
		{
			name:  "has all roles",
			roles: []string{"admin", "user"},
			want:  true,
		},
		{
			name:  "has none of the roles",
			roles: []string{"superuser", "guest"},
			want:  false,
		},
		{
			name:  "empty roles list",
			roles: []string{},
			want:  false,
		},
		{
			name:  "nil roles list",
			roles: nil,
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := user.HasAnyRole(tt.roles); got != tt.want {
				t.Errorf("User.HasAnyRole() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMockKeycloakService_Authenticate(t *testing.T) {
	service := NewMockKeycloakService()

	tests := []struct {
		name     string
		username string
		password string
		wantErr  bool
		wantUser bool
	}{
		{
			name:     "valid admin user",
			username: "admin",
			password: "any",
			wantErr:  false,
			wantUser: true,
		},
		{
			name:     "valid regular user",
			username: "user",
			password: "any",
			wantErr:  false,
			wantUser: true,
		},
		{
			name:     "invalid user",
			username: "nonexistent",
			password: "any",
			wantErr:  true,
			wantUser: false,
		},
		{
			name:     "empty username",
			username: "",
			password: "any",
			wantErr:  true,
			wantUser: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := service.Authenticate(tt.username, tt.password)

			if (err != nil) != tt.wantErr {
				t.Errorf("MockKeycloakService.Authenticate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if (user != nil) != tt.wantUser {
				t.Errorf("MockKeycloakService.Authenticate() user = %v, wantUser %v", user, tt.wantUser)
				return
			}

			if user != nil {
				if user.Username != tt.username {
					t.Errorf("MockKeycloakService.Authenticate() username = %v, want %v", user.Username, tt.username)
				}

				if user.Token == "" {
					t.Errorf("MockKeycloakService.Authenticate() token is empty")
				}

				if user.IsExpired() {
					t.Errorf("MockKeycloakService.Authenticate() user is expired")
				}
			}
		})
	}
}

func TestMockKeycloakService_Validate(t *testing.T) {
	service := NewMockKeycloakService()

	tests := []struct {
		name    string
		token   string
		wantErr bool
	}{
		{
			name:    "valid admin token",
			token:   "mock-token-admin",
			wantErr: false,
		},
		{
			name:    "valid user token",
			token:   "mock-token-user",
			wantErr: false,
		},
		{
			name:    "invalid token format",
			token:   "invalid-token",
			wantErr: true,
		},
		{
			name:    "nonexistent user token",
			token:   "mock-token-nonexistent",
			wantErr: true,
		},
		{
			name:    "empty token",
			token:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := service.Validate(tt.token)

			if (err != nil) != tt.wantErr {
				t.Errorf("MockKeycloakService.Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && user == nil {
				t.Errorf("MockKeycloakService.Validate() expected user but got nil")
			}
		})
	}
}

func TestMockKeycloakService_ResourceAuthenticate(t *testing.T) {
	service := NewMockKeycloakService()

	adminUser := &User{
		Username:  "admin",
		Roles:     []string{"admin", "user"},
		ExpiresAt: time.Now().Add(1 * time.Hour).Unix(),
	}

	regularUser := &User{
		Username:  "user",
		Roles:     []string{"user"},
		ExpiresAt: time.Now().Add(1 * time.Hour).Unix(),
	}

	tests := []struct {
		name     string
		user     *User
		resource string
		action   string
		want     bool
		wantErr  bool
	}{
		{
			name:     "admin can access admin resource",
			user:     adminUser,
			resource: "admin",
			action:   "read",
			want:     true,
			wantErr:  false,
		},
		{
			name:     "admin can access user resource",
			user:     adminUser,
			resource: "user",
			action:   "read",
			want:     true,
			wantErr:  false,
		},
		{
			name:     "admin can access public resource",
			user:     adminUser,
			resource: "public",
			action:   "read",
			want:     true,
			wantErr:  false,
		},
		{
			name:     "user cannot access admin resource",
			user:     regularUser,
			resource: "admin",
			action:   "read",
			want:     false,
			wantErr:  false,
		},
		{
			name:     "user can access user resource",
			user:     regularUser,
			resource: "user",
			action:   "read",
			want:     true,
			wantErr:  false,
		},
		{
			name:     "user can access public resource",
			user:     regularUser,
			resource: "public",
			action:   "read",
			want:     true,
			wantErr:  false,
		},
		{
			name:     "nil user returns error",
			user:     nil,
			resource: "public",
			action:   "read",
			want:     false,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := service.ResourceAuthenticate(tt.user, tt.resource, tt.action)

			if (err != nil) != tt.wantErr {
				t.Errorf("MockKeycloakService.ResourceAuthenticate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if got != tt.want {
				t.Errorf("MockKeycloakService.ResourceAuthenticate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMockKeycloakService_RefreshToken(t *testing.T) {
	service := NewMockKeycloakService()

	tests := []struct {
		name         string
		refreshToken string
		wantErr      bool
	}{
		{
			name:         "valid refresh token",
			refreshToken: "mock-token-admin",
			wantErr:      false,
		},
		{
			name:         "invalid refresh token",
			refreshToken: "invalid-token",
			wantErr:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := service.RefreshToken(tt.refreshToken)

			if (err != nil) != tt.wantErr {
				t.Errorf("MockKeycloakService.RefreshToken() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && user == nil {
				t.Errorf("MockKeycloakService.RefreshToken() expected user but got nil")
			}
		})
	}
}

func TestMockKeycloakService_Logout(t *testing.T) {
	service := NewMockKeycloakService()

	tests := []struct {
		name  string
		token string
	}{
		{
			name:  "valid token",
			token: "mock-token-admin",
		},
		{
			name:  "invalid token",
			token: "invalid-token",
		},
		{
			name:  "empty token",
			token: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.Logout(tt.token)

			// Mock service should never return an error for logout
			if err != nil {
				t.Errorf("MockKeycloakService.Logout() error = %v, want nil", err)
			}
		})
	}
}

// Benchmark tests
func BenchmarkUser_HasRole(b *testing.B) {
	user := &User{
		Roles: []string{"admin", "user", "moderator", "editor", "viewer"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		user.HasRole("moderator")
	}
}

func BenchmarkUser_HasAnyRole(b *testing.B) {
	user := &User{
		Roles: []string{"admin", "user", "moderator", "editor", "viewer"},
	}
	roles := []string{"guest", "moderator", "superuser"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		user.HasAnyRole(roles)
	}
}

func BenchmarkMockKeycloakService_Authenticate(b *testing.B) {
	service := NewMockKeycloakService()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.Authenticate("admin", "password")
	}
}
