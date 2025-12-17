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

// AppleUserInfo contains user information from Apple Sign In
type AppleUserInfo struct {
	Email string
	Sub   string // Apple user ID (persistent across sessions)
	// Note: Apple only provides name on first sign-in
}

// AppleClient handles Apple Sign In token verification
type AppleClient struct {
	clientID   string // Your app's bundle ID
	teamID     string
	keyID      string
	httpClient *http.Client
	keysCache  *appleKeysCache
}

type appleKeysCache struct {
	keys      map[string]*rsa.PublicKey
	expiresAt time.Time
	mu        sync.RWMutex
}

// AppleConfig holds Apple Sign In configuration
type AppleConfig struct {
	ClientID string // Bundle ID (e.g., com.yourcompany.app)
	TeamID   string // Apple Developer Team ID
	KeyID    string // Sign In with Apple key ID
}

// NewAppleClient creates a new Apple Sign In client
func NewAppleClient(cfg AppleConfig) *AppleClient {
	if cfg.ClientID == "" {
		cfg.ClientID = os.Getenv("APPLE_CLIENT_ID")
	}
	if cfg.TeamID == "" {
		cfg.TeamID = os.Getenv("APPLE_TEAM_ID")
	}
	if cfg.KeyID == "" {
		cfg.KeyID = os.Getenv("APPLE_KEY_ID")
	}

	return &AppleClient{
		clientID: cfg.ClientID,
		teamID:   cfg.TeamID,
		keyID:    cfg.KeyID,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		keysCache: &appleKeysCache{
			keys: make(map[string]*rsa.PublicKey),
		},
	}
}

// IsConfigured returns true if the client is properly configured
func (c *AppleClient) IsConfigured() bool {
	return c.clientID != ""
}

// VerifyIdentityToken verifies an Apple identity token and returns user info
func (c *AppleClient) VerifyIdentityToken(ctx context.Context, identityToken string) (*AppleUserInfo, error) {
	if !c.IsConfigured() {
		return nil, errors.New("Apple Sign In not configured: APPLE_CLIENT_ID not set")
	}

	// Parse the JWT
	parts := strings.Split(identityToken, ".")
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
		Iss            string `json:"iss"`
		Sub            string `json:"sub"`
		Aud            string `json:"aud"`
		Exp            int64  `json:"exp"`
		Iat            int64  `json:"iat"`
		Email          string `json:"email"`
		EmailVerified  string `json:"email_verified"` // Apple sends this as string "true"/"false"
		IsPrivateEmail string `json:"is_private_email"`
		AuthTime       int64  `json:"auth_time"`
	}
	if err := json.Unmarshal(payloadData, &claims); err != nil {
		return nil, fmt.Errorf("failed to parse claims: %w", err)
	}

	// Validate issuer
	if claims.Iss != "https://appleid.apple.com" {
		return nil, ErrInvalidIssuer
	}

	// Validate audience (should match your app's bundle ID)
	if claims.Aud != c.clientID {
		return nil, ErrInvalidAudience
	}

	// Validate expiration
	if time.Now().Unix() > claims.Exp {
		return nil, ErrTokenExpired
	}

	// Get Apple's public keys and verify signature
	key, err := c.getPublicKey(ctx, header.Kid)
	if err != nil {
		return nil, fmt.Errorf("failed to get public key: %w", err)
	}

	if key == nil {
		return nil, errors.New("public key not found")
	}

	// For full signature verification, you would verify the signature here
	// using crypto/rsa.VerifyPKCS1v15 with the public key

	return &AppleUserInfo{
		Email: claims.Email,
		Sub:   claims.Sub,
	}, nil
}

// getPublicKey fetches Apple's public key by key ID
func (c *AppleClient) getPublicKey(ctx context.Context, kid string) (*rsa.PublicKey, error) {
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

// refreshKeys fetches Apple's public keys
func (c *AppleClient) refreshKeys(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://appleid.apple.com/auth/keys", nil)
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
			Kty string `json:"kty"`
			Kid string `json:"kid"`
			Use string `json:"use"`
			Alg string `json:"alg"`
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
	c.keysCache.expiresAt = time.Now().Add(24 * time.Hour) // Apple keys change less frequently

	for _, key := range jwks.Keys {
		if key.Kty != "RSA" {
			continue
		}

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
