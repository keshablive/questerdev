package routes

import (
	"quester/internal/modules/iam/controllers"
	"quester/internal/shared/middleware"

	"github.com/gofiber/fiber/v2"
)

// Register registers IAM module routes
func Register(
	router fiber.Router,
	userController *controllers.UserController,
	authController *controllers.AuthController,
	roleController *controllers.RoleController,
) {
	// Public auth routes (no auth required, strict rate limit to prevent brute force)
	auth := router.Group("/auth", middleware.StrictRateLimit())
	auth.Post("/register", authController.Register)
	auth.Post("/login", authController.Login)
	auth.Post("/refresh", authController.Refresh)
	auth.Post("/forgot-password", authController.ForgotPassword)
	auth.Post("/reset-password", authController.ResetPassword)
	auth.Post("/google", authController.GoogleLogin)
	auth.Post("/apple", authController.AppleLogin)

	// Protected auth routes (auth required)
	authProtected := auth.Group("", middleware.Auth())
	authProtected.Post("/logout", authController.Logout)
	authProtected.Get("/me", authController.Me)

	// Protected user routes (auth required)
	users := router.Group("/users", middleware.Auth())
	users.Get("/", userController.List)
	users.Get("/:id", userController.GetByID)
	users.Post("/", userController.Create)
	users.Get("/:id/roles", roleController.GetUserRoles)
	users.Post("/:id/roles", middleware.RequireAdmin(), roleController.AssignRole)
	users.Delete("/:id/roles/:roleId", middleware.RequireAdmin(), roleController.RemoveRole)

	// Role management routes (admin only)
	roles := router.Group("/roles", middleware.Auth(), middleware.RequireAdmin())
	roles.Get("/", roleController.List)
	roles.Get("/:id", roleController.GetByID)
	roles.Post("/", roleController.Create)
	roles.Put("/:id", roleController.Update)
	roles.Delete("/:id", roleController.Delete)
	roles.Post("/:id/permissions", roleController.AssignPermission)
	roles.Delete("/:id/permissions/:permissionId", roleController.RemovePermission)
}
