package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// PermissionChecker is an interface for checking permissions
type PermissionChecker interface {
	HasPermission(tenantID, userID uuid.UUID, resource, action string) (bool, error)
}

var permissionChecker PermissionChecker

// SetPermissionChecker sets the permission checker (called during app init)
func SetPermissionChecker(pc PermissionChecker) {
	permissionChecker = pc
}

// RequirePermission middleware checks if user has the required permission
func RequirePermission(resource, action string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims := GetClaims(c)
		if claims == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "UNAUTHORIZED",
					"message": "Authentication required",
				},
			})
		}

		tenant := GetTenant(c)
		if tenant == nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "TENANT_REQUIRED",
					"message": "Tenant ID required",
				},
			})
		}

		// Check permission
		if permissionChecker == nil {
			// If no checker set, allow (for backward compatibility)
			return c.Next()
		}

		hasPermission, err := permissionChecker.HasPermission(tenant.TenantID, claims.UserID, resource, action)
		if err != nil || !hasPermission {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "PERMISSION_DENIED",
					"message": "You do not have permission to perform this action",
				},
			})
		}

		return c.Next()
	}
}

// RequireRole middleware checks if user has one of the required roles
func RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims := GetClaims(c)
		if claims == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "UNAUTHORIZED",
					"message": "Authentication required",
				},
			})
		}

		// Check if user has any of the required roles
		for _, requiredRole := range roles {
			for _, userRole := range claims.Roles {
				if userRole == requiredRole {
					return c.Next()
				}
			}
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "ROLE_REQUIRED",
				"message": "You do not have the required role",
			},
		})
	}
}

// RequireAdmin is a convenience middleware for admin-only routes
func RequireAdmin() fiber.Handler {
	return RequireRole("Admin")
}
