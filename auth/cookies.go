package auth

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	CookiePrefix      = "gk_auth_"
	ChunkCookiePrefix = "gk_chunk_"
	MaxCookieSize     = 4000 // Conservative limit for cookie size
)

// CookieManager handles cookie operations including chunking for large data
type CookieManager struct {
	Domain    string
	Secure    bool
	MaxAge    time.Duration
	ChunkSize int
}

// NewCookieManager creates a new cookie manager
func NewCookieManager(domain string, secure bool, maxAge time.Duration, chunkSize int) *CookieManager {
	return &CookieManager{
		Domain:    domain,
		Secure:    secure,
		MaxAge:    maxAge,
		ChunkSize: chunkSize,
	}
}

// SetUser stores user data in cookies, chunking if necessary
func (cm *CookieManager) SetUser(w http.ResponseWriter, user *User) error {
	// Serialize user data
	data, err := json.Marshal(user)
	if err != nil {
		return fmt.Errorf("failed to marshal user data: %w", err)
	}

	// Encode to base64
	encoded := base64.StdEncoding.EncodeToString(data)

	// Clear any existing chunks first
	cm.ClearUserCookies(w)

	// If data fits in a single cookie, use simple approach
	if len(encoded) <= cm.ChunkSize {
		cookie := &http.Cookie{
			Name:     CookiePrefix + "data",
			Value:    encoded,
			Domain:   cm.Domain,
			Path:     "/",
			MaxAge:   int(cm.MaxAge.Seconds()),
			HttpOnly: true,
			Secure:   cm.Secure,
			SameSite: http.SameSiteLaxMode,
		}
		http.SetCookie(w, cookie)
		return nil
	}

	// Data is too large, need to chunk
	chunks := cm.chunkData(encoded)

	// Set chunk count cookie
	countCookie := &http.Cookie{
		Name:     CookiePrefix + "count",
		Value:    strconv.Itoa(len(chunks)),
		Domain:   cm.Domain,
		Path:     "/",
		MaxAge:   int(cm.MaxAge.Seconds()),
		HttpOnly: true,
		Secure:   cm.Secure,
		SameSite: http.SameSiteLaxMode,
	}
	http.SetCookie(w, countCookie)

	// Set each chunk as a separate cookie
	for i, chunk := range chunks {
		cookie := &http.Cookie{
			Name:     fmt.Sprintf("%s%d", ChunkCookiePrefix, i),
			Value:    chunk,
			Domain:   cm.Domain,
			Path:     "/",
			MaxAge:   int(cm.MaxAge.Seconds()),
			HttpOnly: true,
			Secure:   cm.Secure,
			SameSite: http.SameSiteLaxMode,
		}
		http.SetCookie(w, cookie)
	}

	return nil
}

// GetUser retrieves user data from cookies, handling chunked data
func (cm *CookieManager) GetUser(r *http.Request) (*User, error) {
	// Try simple single cookie first
	if cookie, err := r.Cookie(CookiePrefix + "data"); err == nil {
		return cm.parseUserData(cookie.Value)
	}

	// Check for chunked data
	countCookie, err := r.Cookie(CookiePrefix + "count")
	if err != nil {
		return nil, fmt.Errorf("no user data found in cookies")
	}

	chunkCount, err := strconv.Atoi(countCookie.Value)
	if err != nil {
		return nil, fmt.Errorf("invalid chunk count: %w", err)
	}

	// Reconstruct data from chunks
	var chunks []string
	for i := 0; i < chunkCount; i++ {
		chunkCookie, err := r.Cookie(fmt.Sprintf("%s%d", ChunkCookiePrefix, i))
		if err != nil {
			return nil, fmt.Errorf("missing chunk %d: %w", i, err)
		}
		chunks = append(chunks, chunkCookie.Value)
	}

	// Combine chunks
	combined := strings.Join(chunks, "")
	return cm.parseUserData(combined)
}

// ClearUserCookies removes all user-related cookies
func (cm *CookieManager) ClearUserCookies(w http.ResponseWriter) {
	// Clear simple data cookie
	cm.clearCookie(w, CookiePrefix+"data")

	// Clear chunk count cookie
	cm.clearCookie(w, CookiePrefix+"count")

	// Clear up to 20 potential chunk cookies (should be more than enough)
	for i := 0; i < 20; i++ {
		cm.clearCookie(w, fmt.Sprintf("%s%d", ChunkCookiePrefix, i))
	}
}

// clearCookie sets a cookie with an expiration date in the past to delete it
func (cm *CookieManager) clearCookie(w http.ResponseWriter, name string) {
	cookie := &http.Cookie{
		Name:     name,
		Value:    "",
		Domain:   cm.Domain,
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   cm.Secure,
		SameSite: http.SameSiteLaxMode,
	}
	http.SetCookie(w, cookie)
}

// chunkData splits data into chunks of the specified size
func (cm *CookieManager) chunkData(data string) []string {
	var chunks []string
	for i := 0; i < len(data); i += cm.ChunkSize {
		end := i + cm.ChunkSize
		if end > len(data) {
			end = len(data)
		}
		chunks = append(chunks, data[i:end])
	}
	return chunks
}

// parseUserData decodes and unmarshals user data from a base64 string
func (cm *CookieManager) parseUserData(encoded string) (*User, error) {
	// Decode from base64
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("failed to decode user data: %w", err)
	}

	// Unmarshal user data
	var user User
	if err := json.Unmarshal(data, &user); err != nil {
		return nil, fmt.Errorf("failed to unmarshal user data: %w", err)
	}

	return &user, nil
}

// HasValidCookie checks if a valid user cookie exists
func (cm *CookieManager) HasValidCookie(r *http.Request) bool {
	user, err := cm.GetUser(r)
	if err != nil {
		return false
	}
	return !user.IsExpired()
}
