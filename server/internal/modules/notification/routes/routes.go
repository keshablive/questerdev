package routes

import (
	"quester/internal/modules/notification/controllers"
	"quester/internal/shared/middleware"

	"github.com/gofiber/fiber/v2"
)

// Register registers all notification module routes
func Register(
	router fiber.Router,
	authMiddleware fiber.Handler,
	notificationCtrl *controllers.NotificationController,
	templateCtrl *controllers.TemplateController,
	preferenceCtrl *controllers.PreferenceController,
) {
	// All routes require authentication
	api := router.Group("/api/v1", middleware.ExtractTenant(), authMiddleware)

	// User notifications
	me := api.Group("/me")
	me.Get("/notifications", notificationCtrl.List)
	me.Get("/notifications/unread-count", notificationCtrl.GetUnreadCount)
	me.Put("/notifications/:id/read", notificationCtrl.MarkRead)
	me.Put("/notifications/read-all", notificationCtrl.MarkAllRead)
	me.Get("/notification-preferences", preferenceCtrl.Get)
	me.Put("/notification-preferences", preferenceCtrl.Update)

	// Admin routes (requires admin role)
	admin := api.Group("/admin", middleware.RequireAdmin())
	admin.Get("/notification-templates", templateCtrl.List)
	admin.Post("/notification-templates", templateCtrl.Create)
	admin.Get("/notification-templates/:id", templateCtrl.GetByID)
	admin.Put("/notification-templates/:id", templateCtrl.Update)
	admin.Delete("/notification-templates/:id", templateCtrl.Delete)
}
