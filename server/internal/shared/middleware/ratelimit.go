package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

// RateLimitConfig holds rate limiting configuration
type RateLimitConfig struct {
	// Max requests per window
	Max int
	// Window duration
	Window time.Duration
	// Key generator function (default: IP-based)
	KeyGenerator func(*fiber.Ctx) string
}

// DefaultRateLimitConfig returns default rate limiting config
func DefaultRateLimitConfig() RateLimitConfig {
	return RateLimitConfig{
		Max:    300,
		Window: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			// Use user ID if authenticated, otherwise IP
			tenant := GetTenant(c)
			if tenant != nil && tenant.UserID.String() != "00000000-0000-0000-0000-000000000000" {
				return tenant.UserID.String()
			}
			return c.IP()
		},
	}
}

// RateLimit creates a rate limiting middleware
func RateLimit(config ...RateLimitConfig) fiber.Handler {
	cfg := DefaultRateLimitConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	return limiter.New(limiter.Config{
		Max:        cfg.Max,
		Expiration: cfg.Window,
		KeyGenerator: func(c *fiber.Ctx) string {
			if cfg.KeyGenerator != nil {
				return cfg.KeyGenerator(c)
			}
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "RATE_LIMIT_EXCEEDED",
					"message": "Too many requests. Please try again later.",
				},
			})
		},
		SkipFailedRequests:     false,
		SkipSuccessfulRequests: false,
		LimiterMiddleware:      limiter.SlidingWindow{},
	})
}

// StrictRateLimit creates a stricter rate limit for sensitive endpoints
// like login, registration, password reset
func StrictRateLimit() fiber.Handler {
	return RateLimit(RateLimitConfig{
		Max:    10,
		Window: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP() // Always IP-based for unauthenticated endpoints
		},
	})
}

// UploadRateLimit creates a rate limit for file upload endpoints
func UploadRateLimit() fiber.Handler {
	return RateLimit(RateLimitConfig{
		Max:    10,
		Window: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			tenant := GetTenant(c)
			if tenant != nil && tenant.UserID.String() != "00000000-0000-0000-0000-000000000000" {
				return "upload:" + tenant.UserID.String()
			}
			return "upload:" + c.IP()
		},
	})
}

// WebhookRateLimit creates a rate limit for webhook endpoints
func WebhookRateLimit() fiber.Handler {
	return RateLimit(RateLimitConfig{
		Max:    100,
		Window: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return "webhook:" + c.IP()
		},
	})
}
