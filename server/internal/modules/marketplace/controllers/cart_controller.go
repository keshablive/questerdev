package controllers

import (
	"quester/internal/modules/marketplace/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// CartController handles cart HTTP requests
type CartController struct {
	cartService *services.CartService
}

// NewCartController creates a new cart controller
func NewCartController(cartService *services.CartService) *CartController {
	return &CartController{cartService: cartService}
}

// GetCart returns user's cart
func (ctrl *CartController) GetCart(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	result, err := ctrl.cartService.GetCart(c.Context(), tenant.TenantID, tenant.UserID)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, result)
}

// AddItem adds item to cart
func (ctrl *CartController) AddItem(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	var input services.AddToCartInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	result, err := ctrl.cartService.AddItem(c.Context(), tenant.TenantID, tenant.UserID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, result)
}

// UpdateItemQuantity updates item quantity
func (ctrl *CartController) UpdateItemQuantity(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	productID, err := uuid.Parse(c.Params("productId"))
	if err != nil {
		return response.BadRequest(c, "Invalid product ID")
	}

	var input services.UpdateCartItemInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	result, err := ctrl.cartService.UpdateItemQuantity(c.Context(), tenant.TenantID, tenant.UserID, productID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, result)
}

// RemoveItem removes item from cart
func (ctrl *CartController) RemoveItem(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	productID, err := uuid.Parse(c.Params("productId"))
	if err != nil {
		return response.BadRequest(c, "Invalid product ID")
	}

	result, err := ctrl.cartService.RemoveItem(c.Context(), tenant.TenantID, tenant.UserID, productID)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, result)
}

// ClearCart clears the cart
func (ctrl *CartController) ClearCart(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	if err := ctrl.cartService.ClearCart(c.Context(), tenant.TenantID, tenant.UserID); err != nil {
		return response.Error(c, err)
	}

	return response.NoContent(c)
}
