package controllers

import (
	"quester/internal/modules/notification/repositories"
	"quester/internal/modules/notification/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// PreferenceController handles user preference HTTP endpoints
type PreferenceController struct {
	preferenceRepo *repositories.PreferenceRepository
}

// NewPreferenceController creates a new preference controller
func NewPreferenceController(preferenceRepo *repositories.PreferenceRepository) *PreferenceController {
	return &PreferenceController{
		preferenceRepo: preferenceRepo,
	}
}

// Get handles GET /api/v1/me/notification-preferences
func (ctrl *PreferenceController) Get(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	claims := middleware.GetClaims(c)
	if claims == nil {
		return response.Unauthorized(c, "Authentication required")
	}

	pref, _, err := ctrl.preferenceRepo.FindOrCreate(c.Context(), tenant.TenantID, claims.UserID)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, services.ToPreferenceResponse(pref))
}

// Update handles PUT /api/v1/me/notification-preferences
func (ctrl *PreferenceController) Update(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	claims := middleware.GetClaims(c)
	if claims == nil {
		return response.Unauthorized(c, "Authentication required")
	}

	var input services.UpdatePreferenceInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	pref, _, err := ctrl.preferenceRepo.FindOrCreate(c.Context(), tenant.TenantID, claims.UserID)
	if err != nil {
		return response.Error(c, err)
	}

	// Apply updates
	if input.InAppEnabled != nil {
		pref.InAppEnabled = *input.InAppEnabled
	}
	if input.PushEnabled != nil {
		pref.PushEnabled = *input.PushEnabled
	}
	if input.EmailEnabled != nil {
		pref.EmailEnabled = *input.EmailEnabled
	}
	if input.SMSEnabled != nil {
		pref.SMSEnabled = *input.SMSEnabled
	}
	if input.ToastEnabled != nil {
		pref.ToastEnabled = *input.ToastEnabled
	}
	if input.Preferences != nil {
		pref.Preferences = *input.Preferences
	}

	if err := ctrl.preferenceRepo.Update(c.Context(), tenant.TenantID, pref); err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, services.ToPreferenceResponse(pref))
}
