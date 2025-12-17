package controllers

import (
	"strconv"

	"quester/internal/modules/marketplace/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ProductController handles product HTTP requests
type ProductController struct {
	productService *services.ProductService
}

// NewProductController creates a new product controller
func NewProductController(productService *services.ProductService) *ProductController {
	return &ProductController{productService: productService}
}

// Create creates a new product
func (ctrl *ProductController) Create(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	var input services.CreateProductInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	result, err := ctrl.productService.Create(c.Context(), tenant.TenantID, tenant.UserID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Created(c, result)
}

// GetByID returns a product by ID
func (ctrl *ProductController) GetByID(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	productID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid product ID")
	}

	result, err := ctrl.productService.GetByID(c.Context(), tenant.TenantID, productID)
	if err != nil {
		return response.NotFound(c, err.Error())
	}

	return response.Success(c, result)
}

// List returns products
func (ctrl *ProductController) List(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	category := c.Query("category")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	products, total, err := ctrl.productService.List(c.Context(), tenant.TenantID, category, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, products, fiber.Map{
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}

// Search searches products
func (ctrl *ProductController) Search(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	query := c.Query("q")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	products, total, err := ctrl.productService.Search(c.Context(), tenant.TenantID, query, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, products, fiber.Map{
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}

// Update updates a product
func (ctrl *ProductController) Update(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	productID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid product ID")
	}

	var input services.UpdateProductInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	result, err := ctrl.productService.Update(c.Context(), tenant.TenantID, productID, tenant.UserID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, result)
}

// Delete deletes a product
func (ctrl *ProductController) Delete(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	productID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid product ID")
	}

	if err := ctrl.productService.Delete(c.Context(), tenant.TenantID, productID, tenant.UserID); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}
