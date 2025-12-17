package controllers

import (
	"strconv"

	"quester/internal/modules/streaming/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// VODController handles VOD HTTP requests
type VODController struct {
	vodService *services.VODService
}

// NewVODController creates a new VOD controller
func NewVODController(vodService *services.VODService) *VODController {
	return &VODController{vodService: vodService}
}

// Create creates a new VOD
func (ctrl *VODController) Create(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	var input services.CreateVODInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	result, err := ctrl.vodService.Create(c.Context(), tenant.TenantID, tenant.UserID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Created(c, result)
}

// GetByID returns a VOD by ID
func (ctrl *VODController) GetByID(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	vodID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid VOD ID")
	}

	result, err := ctrl.vodService.GetByID(c.Context(), tenant.TenantID, vodID)
	if err != nil {
		return response.NotFound(c, err.Error())
	}

	return response.Success(c, result)
}

// List returns published VODs
func (ctrl *VODController) List(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	vods, total, err := ctrl.vodService.List(c.Context(), tenant.TenantID, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, vods, fiber.Map{
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}

// Update updates a VOD
func (ctrl *VODController) Update(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	vodID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid VOD ID")
	}

	var input services.UpdateVODInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	result, err := ctrl.vodService.Update(c.Context(), tenant.TenantID, vodID, tenant.UserID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, result)
}

// Delete deletes a VOD
func (ctrl *VODController) Delete(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	vodID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid VOD ID")
	}

	if err := ctrl.vodService.Delete(c.Context(), tenant.TenantID, vodID, tenant.UserID); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}

// AddComment adds a comment to a VOD
func (ctrl *VODController) AddComment(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	vodID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid VOD ID")
	}

	var input struct {
		Content string `json:"content"`
	}
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if input.Content == "" {
		return response.BadRequest(c, "Content is required")
	}

	result, err := ctrl.vodService.AddComment(c.Context(), tenant.TenantID, tenant.UserID, vodID, input.Content)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Created(c, result)
}

// GetComments returns comments for a VOD
func (ctrl *VODController) GetComments(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	vodID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid VOD ID")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	comments, total, err := ctrl.vodService.GetComments(c.Context(), tenant.TenantID, vodID, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, comments, fiber.Map{
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}
