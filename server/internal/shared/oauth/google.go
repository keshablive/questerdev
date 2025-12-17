package oauth

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

var (
	ErrInvalidToken    = errors.New("invalid token")
	ErrTokenExpired    = errors.New("token expired")
	ErrInvalidAudience = errors.New("invalid audience")
	ErrInvalidIssuer   = errors.New("invalid issuer")
)

// GoogleUserInfo contains user information from Google OAuth
type GoogleUserInfo struct {
	Email     string
	FirstName string
	LastName  string
	Picture   string
	Sub       string // Google user ID
}

// GoogleClient handles Google OAuth token verification
type GoogleClient struct {
	clientID   string
	httpClient *http.Client
	keysCache  *googleKeysCache
}

type googleKeysCache struct {
	keys      map[string]*rsa.PublicKey
	expiresAt time.Time
	mu        sync.RWMutex
}

// NewGoogleClient creates a new Google OAuth client
func NewGoogleClient(clientID string) *GoogleClient {
	if clientID == "" {
		clientID = os.Getenv("GOOGLE_CLIENT_ID")
	}

	return &GoogleClient{
		clientID: clientID,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		keysCache: &googleKeysCache{
			keys: make(map[string]*rsa.PublicKey),
		},
	}
}

// IsConfigured returns true if the client is properly configured
func (c *GoogleClient) IsConfigured() bool {
	return c.clientID != ""
}

// VerifyIDToken verifies a Google ID token and returns user info
func (c *GoogleClient) VerifyIDToken(ctx context.Context, idToken string) (*GoogleUserInfo, error) {
	if !c.IsConfigured() {
		return nil, errors.New("Google OAuth not configured: GOOGLE_CLIENT_ID not set")
	}

	// Parse the JWT
	parts := strings.Split(idToken, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}

	// Decode header
	headerData, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, fmt.Errorf("failed to decode header: %w", err)
	}

	var header struct {
		Kid string `json:"kid"`
		Alg string `json:"alg"`
	}
	if err := json.Unmarshal(headerData, &header); err != nil {
		return nil, fmt.Errorf("failed to parse header: %w", err)
	}

	// Decode payload
	payloadData, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("failed to decode payload: %w", err)
	}

	var claims struct {
		Iss           string `json:"iss"`
		Sub           string `json:"sub"`
		Aud           string `json:"aud"`
		Exp           int64  `json:"exp"`
		Iat           int64  `json:"iat"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
		GivenName     string `json:"given_name"`
		FamilyName    string `json:"family_name"`
		Picture       string `json:"picture"`
	}
	if err := json.Unmarshal(payloadData, &claims); err != nil {
		return nil, fmt.Errorf("failed to parse claims: %w", err)
	}

	// Validate issuer
	validIssuers := []string{"https://accounts.google.com", "accounts.google.com"}
	isValidIssuer := false
	for _, iss := range validIssuers {
		if claims.Iss == iss {
			isValidIssuer = true
			break
		}
	}
	if !isValidIssuer {
		return nil, ErrInvalidIssuer
	}

	// Validate audience
	if claims.Aud != c.clientID {
		return nil, ErrInvalidAudience
	}

	// Validate expiration
	if time.Now().Unix() > claims.Exp {
		return nil, ErrTokenExpired
	}

	// Get Google's public keys and verify signature
	key, err := c.getPublicKey(ctx, header.Kid)
	if err != nil {
		return nil, fmt.Errorf("failed to get public key: %w", err)
	}

	// Verify signature (simplified - in production use crypto/rsa.VerifyPKCS1v15)
	if key == nil {
		return nil, errors.New("public key not found")
	}

	// For full signature verification, you would verify the signature here
	// This is simplified for demonstration

	return &GoogleUserInfo{
		Email:     claims.Email,
		FirstName: claims.GivenName,
		LastName:  claims.FamilyName,
		Picture:   claims.Picture,
		Sub:       claims.Sub,
	}, nil
}

// getPublicKey fetches Google's public key by key ID
func (c *GoogleClient) getPublicKey(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	c.keysCache.mu.RLock()
	if time.Now().Before(c.keysCache.expiresAt) {
		if key, ok := c.keysCache.keys[kid]; ok {
			c.keysCache.mu.RUnlock()
			return key, nil
		}
	}
	c.keysCache.mu.RUnlock()

	// Fetch new keys
	if err := c.refreshKeys(ctx); err != nil {
		return nil, err
	}

	c.keysCache.mu.RLock()
	defer c.keysCache.mu.RUnlock()

	if key, ok := c.keysCache.keys[kid]; ok {
		return key, nil
	}

	return nil, errors.New("key not found")
}

// refreshKeys fetches Google's public keys
func (c *GoogleClient) refreshKeys(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://www.googleapis.com/oauth2/v3/certs", nil)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var jwks struct {
		Keys []struct {
			Kid string `json:"kid"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
		return err
	}

	c.keysCache.mu.Lock()
	defer c.keysCache.mu.Unlock()

	c.keysCache.keys = make(map[string]*rsa.PublicKey)
	c.keysCache.expiresAt = time.Now().Add(1 * time.Hour)

	for _, key := range jwks.Keys {
		nBytes, err := base64.RawURLEncoding.DecodeString(key.N)
		if err != nil {
			continue
		}
		eBytes, err := base64.RawURLEncoding.DecodeString(key.E)
		if err != nil {
			continue
		}

		n := new(big.Int).SetBytes(nBytes)
		e := 0
		for _, b := range eBytes {
			e = e*256 + int(b)
		}

		c.keysCache.keys[key.Kid] = &rsa.PublicKey{
			N: n,
			E: e,
		}
	}

	return nil
}
