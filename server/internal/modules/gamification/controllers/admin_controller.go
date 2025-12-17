package controllers

import (
	"quester/internal/modules/gamification/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// AdminController handles admin gamification endpoints
type AdminController struct {
	xpService    *services.XPService
	badgeService *services.BadgeService
}

// NewAdminController creates a new admin controller
func NewAdminController(
	xpService *services.XPService,
	badgeService *services.BadgeService,
) *AdminController {
	return &AdminController{
		xpService:    xpService,
		badgeService: badgeService,
	}
}

// AwardXP handles POST /api/v1/admin/xp/award
func (ctrl *AdminController) AwardXP(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	var input services.AwardXPInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	result, err := ctrl.xpService.AwardXP(
		c.Context(),
		tenant.TenantID,
		input.UserID,
		input.Amount,
		input.Category,
		input.Source,
		input.SourceID,
	)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, result)
}

// CreateBadge handles POST /api/v1/admin/badges
func (ctrl *AdminController) CreateBadge(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	var input services.CreateBadgeInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	badge, err := ctrl.badgeService.Create(c.Context(), tenant.TenantID, &input)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Created(c, badge)
}

// UpdateBadge handles PUT /api/v1/admin/badges/:id
func (ctrl *AdminController) UpdateBadge(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	badgeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid badge ID")
	}

	var input services.UpdateBadgeInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	badge, err := ctrl.badgeService.Update(c.Context(), tenant.TenantID, badgeID, &input)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, badge)
}

// AwardBadge handles POST /api/v1/admin/badges/:id/award
func (ctrl *AdminController) AwardBadge(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	badgeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid badge ID")
	}

	var input services.AwardBadgeInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if err := ctrl.badgeService.AwardBadge(c.Context(), tenant.TenantID, input.UserID, badgeID); err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, fiber.Map{"message": "Badge awarded successfully"})
}
