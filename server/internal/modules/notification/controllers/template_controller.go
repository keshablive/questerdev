package controllers

import (
	"quester/internal/modules/notification/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// TemplateController handles template HTTP endpoints (admin)
type TemplateController struct {
	templateService *services.TemplateService
}

// NewTemplateController creates a new template controller
func NewTemplateController(templateService *services.TemplateService) *TemplateController {
	return &TemplateController{
		templateService: templateService,
	}
}

// List handles GET /api/v1/admin/notification-templates
func (ctrl *TemplateController) List(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	templates, err := ctrl.templateService.List(c.Context(), tenant.TenantID)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, templates)
}

// Create handles POST /api/v1/admin/notification-templates
func (ctrl *TemplateController) Create(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	var input services.CreateTemplateInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	template, err := ctrl.templateService.Create(c.Context(), tenant.TenantID, &input)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Created(c, template)
}

// GetByID handles GET /api/v1/admin/notification-templates/:id
func (ctrl *TemplateController) GetByID(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	templateID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid template ID")
	}

	template, err := ctrl.templateService.GetByID(c.Context(), tenant.TenantID, templateID)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, template)
}

// Update handles PUT /api/v1/admin/notification-templates/:id
func (ctrl *TemplateController) Update(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	templateID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid template ID")
	}

	var input services.UpdateTemplateInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	template, err := ctrl.templateService.Update(c.Context(), tenant.TenantID, templateID, &input)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, template)
}

// Delete handles DELETE /api/v1/admin/notification-templates/:id
func (ctrl *TemplateController) Delete(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	templateID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid template ID")
	}

	if err := ctrl.templateService.Delete(c.Context(), tenant.TenantID, templateID); err != nil {
		return response.Error(c, err)
	}

	return response.NoContent(c)
}
