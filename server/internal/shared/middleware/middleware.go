package middleware

import (
	"quester/internal/shared/jwt"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// TenantContext holds tenant information extracted from request
type TenantContext struct {
	TenantID uuid.UUID
	UserID   uuid.UUID
}

// TenantKey is the context key for tenant information
const TenantKey = "tenant"

// ExtractTenant middleware extracts TenantID from request headers or JWT claims
func ExtractTenant() fiber.Handler {
	return func(c *fiber.Ctx) error {
		var tenantID uuid.UUID
		var err error

		// Try to get TenantID from header
		tenantHeader := c.Get("X-Tenant-ID")
		if tenantHeader != "" {
			tenantID, err = uuid.Parse(tenantHeader)
			if err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"success": false,
					"error": fiber.Map{
						"code":    "INVALID_TENANT_ID",
						"message": "Invalid tenant ID format",
					},
				})
			}
		}

		// Store in context
		c.Locals(TenantKey, &TenantContext{
			TenantID: tenantID,
		})

		return c.Next()
	}
}

// GetTenant retrieves tenant context from Fiber context
func GetTenant(c *fiber.Ctx) *TenantContext {
	tenant, ok := c.Locals(TenantKey).(*TenantContext)
	if !ok {
		return nil
	}
	return tenant
}

// RequireTenant middleware ensures TenantID is present
func RequireTenant() fiber.Handler {
	return func(c *fiber.Ctx) error {
		tenant := GetTenant(c)
		if tenant == nil || tenant.TenantID == uuid.Nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "TENANT_REQUIRED",
					"message": "Tenant ID is required",
				},
			})
		}
		return c.Next()
	}
}

// Auth middleware validates JWT token and extracts user claims
func Auth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "UNAUTHORIZED",
					"message": "Authorization header required",
				},
			})
		}

		// Extract Bearer token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "INVALID_TOKEN_FORMAT",
					"message": "Invalid authorization header format",
				},
			})
		}

		// Validate JWT token
		token := parts[1]
		claims, err := jwt.ValidateToken(token)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "TOKEN_INVALID",
					"message": "Invalid or expired token",
				},
			})
		}

		// Update tenant context with user info from JWT
		tenant := GetTenant(c)
		if tenant != nil {
			tenant.UserID = claims.UserID
			// Use TenantID from JWT if not already set in header
			if tenant.TenantID == uuid.Nil {
				tenant.TenantID = claims.TenantID
			}
		} else {
			c.Locals(TenantKey, &TenantContext{
				TenantID: claims.TenantID,
				UserID:   claims.UserID,
			})
		}

		// Store claims in context for handlers
		c.Locals("claims", claims)

		return c.Next()
	}
}

// GetClaims retrieves JWT claims from context
func GetClaims(c *fiber.Ctx) *jwt.Claims {
	claims, ok := c.Locals("claims").(*jwt.Claims)
	if !ok {
		return nil
	}
	return claims
}
