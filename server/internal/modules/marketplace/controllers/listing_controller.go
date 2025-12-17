package controllers

import (
	"strconv"

	"quester/internal/modules/marketplace/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ListingController handles listing HTTP requests
type ListingController struct {
	listingService *services.ListingService
}

// NewListingController creates a new listing controller
func NewListingController(listingService *services.ListingService) *ListingController {
	return &ListingController{listingService: listingService}
}

// Create creates a new listing
func (ctrl *ListingController) Create(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	var input services.CreateListingInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	result, err := ctrl.listingService.Create(c.Context(), tenant.TenantID, tenant.UserID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Created(c, result)
}

// GetByID returns a listing by ID
func (ctrl *ListingController) GetByID(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	listingID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid listing ID")
	}

	result, err := ctrl.listingService.GetByID(c.Context(), tenant.TenantID, listingID)
	if err != nil {
		return response.NotFound(c, err.Error())
	}

	return response.Success(c, result)
}

// List returns listings
func (ctrl *ListingController) List(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	listingType := c.Query("type")
	category := c.Query("category")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	listings, total, err := ctrl.listingService.List(c.Context(), tenant.TenantID, listingType, category, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, listings, fiber.Map{
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}

// SearchNearby searches listings near a location
func (ctrl *ListingController) SearchNearby(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	var input services.NearbySearchInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	listings, total, err := ctrl.listingService.SearchNearby(c.Context(), tenant.TenantID, &input, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, listings, fiber.Map{
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}

// Update updates a listing
func (ctrl *ListingController) Update(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	listingID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid listing ID")
	}

	var input services.UpdateListingInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	result, err := ctrl.listingService.Update(c.Context(), tenant.TenantID, listingID, tenant.UserID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, result)
}

// Delete deletes a listing
func (ctrl *ListingController) Delete(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	listingID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid listing ID")
	}

	if err := ctrl.listingService.Delete(c.Context(), tenant.TenantID, listingID, tenant.UserID); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}
