package controllers

import (
	"quester/internal/modules/notification/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// NotificationController handles notification HTTP endpoints
type NotificationController struct {
	notificationService *services.NotificationService
}

// NewNotificationController creates a new notification controller
func NewNotificationController(notificationService *services.NotificationService) *NotificationController {
	return &NotificationController{
		notificationService: notificationService,
	}
}

// List handles GET /api/v1/me/notifications
func (ctrl *NotificationController) List(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	claims := middleware.GetClaims(c)
	if claims == nil {
		return response.Unauthorized(c, "Authentication required")
	}

	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)

	notifications, total, err := ctrl.notificationService.List(c.Context(), tenant.TenantID, claims.UserID, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, notifications, response.NewPagination(page, pageSize, total))
}

// GetUnreadCount handles GET /api/v1/me/notifications/unread-count
func (ctrl *NotificationController) GetUnreadCount(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	claims := middleware.GetClaims(c)
	if claims == nil {
		return response.Unauthorized(c, "Authentication required")
	}

	count, err := ctrl.notificationService.GetUnreadCount(c.Context(), tenant.TenantID, claims.UserID)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, services.UnreadCountResponse{Count: count})
}

// MarkRead handles PUT /api/v1/me/notifications/:id/read
func (ctrl *NotificationController) MarkRead(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	notificationID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid notification ID")
	}

	if err := ctrl.notificationService.MarkRead(c.Context(), tenant.TenantID, notificationID); err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, fiber.Map{"message": "Notification marked as read"})
}

// MarkAllRead handles PUT /api/v1/me/notifications/read-all
func (ctrl *NotificationController) MarkAllRead(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	claims := middleware.GetClaims(c)
	if claims == nil {
		return response.Unauthorized(c, "Authentication required")
	}

	if err := ctrl.notificationService.MarkAllRead(c.Context(), tenant.TenantID, claims.UserID); err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, fiber.Map{"message": "All notifications marked as read"})
}
