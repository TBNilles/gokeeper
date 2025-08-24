package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCookieManager_SetUser_SingleCookie(t *testing.T) {
	cm := NewCookieManager("localhost", false, time.Hour, 4000)

	user := &User{
		ID:        "test-id",
		FirstName: "John",
		LastName:  "Doe",
		Username:  "johndoe",
		Email:     "john@example.com",
		Roles:     []string{"user"},
		ExpiresAt: time.Now().Add(time.Hour).Unix(),
	}

	// Create response recorder
	w := httptest.NewRecorder()

	// Set user cookie
	err := cm.SetUser(w, user)
	if err != nil {
		t.Fatalf("SetUser() error = %v", err)
	}

	// Check that cookie was set
	cookies := w.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("No cookies were set")
	}

	// Should have only one cookie for small user data
	found := false
	for _, cookie := range cookies {
		if cookie.Name == CookiePrefix+"data" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected cookie not found")
	}
}

func TestCookieManager_GetUser(t *testing.T) {
	cm := NewCookieManager("localhost", false, time.Hour, 4000)

	originalUser := &User{
		ID:        "test-id",
		FirstName: "John",
		LastName:  "Doe",
		Username:  "johndoe",
		Email:     "john@example.com",
		Roles:     []string{"user", "admin"},
		ExpiresAt: time.Now().Add(time.Hour).Unix(),
	}

	// Set user cookie
	w := httptest.NewRecorder()
	err := cm.SetUser(w, originalUser)
	if err != nil {
		t.Fatalf("SetUser() error = %v", err)
	}

	// Create request with cookies
	req := httptest.NewRequest("GET", "/", nil)
	for _, cookie := range w.Result().Cookies() {
		req.AddCookie(cookie)
	}

	// Get user from cookies
	retrievedUser, err := cm.GetUser(req)
	if err != nil {
		t.Fatalf("GetUser() error = %v", err)
	}

	// Compare users
	if retrievedUser.ID != originalUser.ID {
		t.Errorf("ID mismatch: got %v, want %v", retrievedUser.ID, originalUser.ID)
	}
	if retrievedUser.FirstName != originalUser.FirstName {
		t.Errorf("FirstName mismatch: got %v, want %v", retrievedUser.FirstName, originalUser.FirstName)
	}
	if retrievedUser.Username != originalUser.Username {
		t.Errorf("Username mismatch: got %v, want %v", retrievedUser.Username, originalUser.Username)
	}
	if len(retrievedUser.Roles) != len(originalUser.Roles) {
		t.Errorf("Roles length mismatch: got %v, want %v", len(retrievedUser.Roles), len(originalUser.Roles))
	}
}

func TestCookieManager_ChunkedData(t *testing.T) {
	// Use small chunk size to force chunking
	cm := NewCookieManager("localhost", false, time.Hour, 100)

	// Create user with lots of roles to make data large
	roles := make([]string, 50)
	for i := 0; i < 50; i++ {
		roles[i] = "role-" + string(rune(i+65)) // role-A, role-B, etc.
	}

	user := &User{
		ID:        "test-id-with-very-long-identifier-to-make-it-large",
		FirstName: "John-With-Very-Long-First-Name",
		LastName:  "Doe-With-Very-Long-Last-Name",
		Username:  "johndoe-with-very-long-username",
		Email:     "john.with.very.long.email@example.com",
		Roles:     roles,
		ExpiresAt: time.Now().Add(time.Hour).Unix(),
	}

	// Set user cookie
	w := httptest.NewRecorder()
	err := cm.SetUser(w, user)
	if err != nil {
		t.Fatalf("SetUser() error = %v", err)
	}

	cookies := w.Result().Cookies()
	t.Logf("Number of cookies set: %d", len(cookies))

	// Should have multiple cookies due to chunking
	var chunkCount int
	var hasCountCookie bool

	for _, cookie := range cookies {
		if cookie.Name == CookiePrefix+"count" {
			hasCountCookie = true
		}
		if len(cookie.Name) > len(ChunkCookiePrefix) &&
			cookie.Name[:len(ChunkCookiePrefix)] == ChunkCookiePrefix {
			chunkCount++
		}
	}

	if !hasCountCookie {
		t.Error("Count cookie not found")
	}

	if chunkCount == 0 {
		t.Error("No chunk cookies found")
	}

	t.Logf("Found %d chunk cookies", chunkCount)

	// Create request with cookies and retrieve user
	req := httptest.NewRequest("GET", "/", nil)
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}

	retrievedUser, err := cm.GetUser(req)
	if err != nil {
		t.Fatalf("GetUser() error = %v", err)
	}

	// Verify data integrity
	if retrievedUser.Username != user.Username {
		t.Errorf("Username mismatch after chunking")
	}
	if len(retrievedUser.Roles) != len(user.Roles) {
		t.Errorf("Roles count mismatch after chunking: got %d, want %d",
			len(retrievedUser.Roles), len(user.Roles))
	}
}

func TestCookieManager_ClearUserCookies(t *testing.T) {
	cm := NewCookieManager("localhost", false, time.Hour, 100) // Small chunks

	user := &User{
		ID:        "test-id",
		FirstName: "John",
		LastName:  "Doe",
		Username:  "johndoe",
		Email:     "john@example.com",
		Roles:     []string{"user", "admin", "moderator", "editor", "viewer"},
		ExpiresAt: time.Now().Add(time.Hour).Unix(),
	}

	// Set user cookie
	w1 := httptest.NewRecorder()
	err := cm.SetUser(w1, user)
	if err != nil {
		t.Fatalf("SetUser() error = %v", err)
	}

	// Clear cookies
	w2 := httptest.NewRecorder()
	cm.ClearUserCookies(w2)

	// Check that clear cookies have MaxAge = -1
	clearCookies := w2.Result().Cookies()
	if len(clearCookies) == 0 {
		t.Fatal("No clear cookies were set")
	}

	for _, cookie := range clearCookies {
		if cookie.MaxAge != -1 {
			t.Errorf("Clear cookie %s should have MaxAge = -1, got %d", cookie.Name, cookie.MaxAge)
		}
	}
}

func TestCookieManager_HasValidCookie(t *testing.T) {
	cm := NewCookieManager("localhost", false, time.Hour, 4000)

	tests := []struct {
		name        string
		user        *User
		expectValid bool
	}{
		{
			name: "valid cookie",
			user: &User{
				ID:        "test-id",
				Username:  "johndoe",
				ExpiresAt: time.Now().Add(time.Hour).Unix(),
			},
			expectValid: true,
		},
		{
			name: "expired cookie",
			user: &User{
				ID:        "test-id",
				Username:  "johndoe",
				ExpiresAt: time.Now().Add(-time.Hour).Unix(), // Expired
			},
			expectValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set user cookie
			w := httptest.NewRecorder()
			err := cm.SetUser(w, tt.user)
			if err != nil {
				t.Fatalf("SetUser() error = %v", err)
			}

			// Create request with cookies
			req := httptest.NewRequest("GET", "/", nil)
			for _, cookie := range w.Result().Cookies() {
				req.AddCookie(cookie)
			}

			// Check if cookie is valid
			isValid := cm.HasValidCookie(req)
			if isValid != tt.expectValid {
				t.Errorf("HasValidCookie() = %v, want %v", isValid, tt.expectValid)
			}
		})
	}
}

func TestCookieManager_NoCookies(t *testing.T) {
	cm := NewCookieManager("localhost", false, time.Hour, 4000)

	// Create request with no cookies
	req := httptest.NewRequest("GET", "/", nil)

	// Should return error when no cookies
	user, err := cm.GetUser(req)
	if err == nil {
		t.Error("GetUser() should return error when no cookies present")
	}
	if user != nil {
		t.Error("GetUser() should return nil user when no cookies present")
	}

	// HasValidCookie should return false
	if cm.HasValidCookie(req) {
		t.Error("HasValidCookie() should return false when no cookies present")
	}
}

func TestCookieManager_chunkData(t *testing.T) {
	cm := NewCookieManager("localhost", false, time.Hour, 10) // 10 byte chunks

	data := "0123456789abcdefghijklmnopqrstuvwxyz" // 36 bytes

	chunks := cm.chunkData(data)

	expectedChunks := 4 // 36 bytes / 10 bytes per chunk = 3.6, rounded up to 4
	if len(chunks) != expectedChunks {
		t.Errorf("chunkData() returned %d chunks, expected %d", len(chunks), expectedChunks)
	}

	// Verify chunks reconstruct original data
	reconstructed := ""
	for _, chunk := range chunks {
		reconstructed += chunk
	}

	if reconstructed != data {
		t.Errorf("Reconstructed data doesn't match original")
	}

	// Verify no chunk exceeds the limit
	for i, chunk := range chunks {
		if len(chunk) > 10 {
			t.Errorf("Chunk %d exceeds size limit: %d bytes", i, len(chunk))
		}
	}
}

func TestCookieManager_parseUserData(t *testing.T) {
	cm := NewCookieManager("localhost", false, time.Hour, 4000)

	originalUser := &User{
		ID:        "test-id",
		FirstName: "John",
		LastName:  "Doe",
		Username:  "johndoe",
		Roles:     []string{"user", "admin"},
	}

	// This should be the same process that SetUser uses
	w := httptest.NewRecorder()
	err := cm.SetUser(w, originalUser)
	if err != nil {
		t.Fatalf("SetUser() error = %v", err)
	}

	// Get the cookie value
	cookies := w.Result().Cookies()
	var cookieValue string
	for _, cookie := range cookies {
		if cookie.Name == CookiePrefix+"data" {
			cookieValue = cookie.Value
			break
		}
	}

	if cookieValue == "" {
		t.Fatal("Cookie value not found")
	}

	// Parse the cookie value
	parsedUser, err := cm.parseUserData(cookieValue)
	if err != nil {
		t.Fatalf("parseUserData() error = %v", err)
	}

	// Compare users
	if parsedUser.ID != originalUser.ID {
		t.Errorf("ID mismatch: got %v, want %v", parsedUser.ID, originalUser.ID)
	}
	if parsedUser.Username != originalUser.Username {
		t.Errorf("Username mismatch: got %v, want %v", parsedUser.Username, originalUser.Username)
	}
}

func TestCookieManager_InvalidBase64(t *testing.T) {
	cm := NewCookieManager("localhost", false, time.Hour, 4000)

	// Test with invalid base64 data
	_, err := cm.parseUserData("invalid-base64!")
	if err == nil {
		t.Error("parseUserData() should return error for invalid base64")
	}
}

// Benchmark tests
func BenchmarkCookieManager_SetUser(b *testing.B) {
	cm := NewCookieManager("localhost", false, time.Hour, 4000)
	user := &User{
		ID:        "test-id",
		FirstName: "John",
		LastName:  "Doe",
		Username:  "johndoe",
		Email:     "john@example.com",
		Roles:     []string{"user"},
		ExpiresAt: time.Now().Add(time.Hour).Unix(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		cm.SetUser(w, user)
	}
}

func BenchmarkCookieManager_GetUser(b *testing.B) {
	cm := NewCookieManager("localhost", false, time.Hour, 4000)
	user := &User{
		ID:        "test-id",
		FirstName: "John",
		LastName:  "Doe",
		Username:  "johndoe",
		Email:     "john@example.com",
		Roles:     []string{"user"},
		ExpiresAt: time.Now().Add(time.Hour).Unix(),
	}

	// Setup cookie
	w := httptest.NewRecorder()
	cm.SetUser(w, user)
	req := httptest.NewRequest("GET", "/", nil)
	for _, cookie := range w.Result().Cookies() {
		req.AddCookie(cookie)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cm.GetUser(req)
	}
}
