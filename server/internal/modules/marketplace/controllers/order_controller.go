package controllers

import (
	"strconv"

	"quester/internal/modules/marketplace/models"
	"quester/internal/modules/marketplace/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// OrderController handles order HTTP requests
type OrderController struct {
	orderService *services.OrderService
}

// NewOrderController creates a new order controller
func NewOrderController(orderService *services.OrderService) *OrderController {
	return &OrderController{orderService: orderService}
}

// CreateFromCart creates order from cart
func (ctrl *OrderController) CreateFromCart(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	var input services.CreateOrderInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	result, err := ctrl.orderService.CreateFromCart(c.Context(), tenant.TenantID, tenant.UserID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Created(c, result)
}

// GetByID returns an order by ID
func (ctrl *OrderController) GetByID(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	orderID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid order ID")
	}

	result, err := ctrl.orderService.GetByID(c.Context(), tenant.TenantID, orderID, tenant.UserID)
	if err != nil {
		return response.NotFound(c, err.Error())
	}

	return response.Success(c, result)
}

// ListBuyerOrders returns orders for buyer
func (ctrl *OrderController) ListBuyerOrders(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	orders, total, err := ctrl.orderService.ListBuyerOrders(c.Context(), tenant.TenantID, tenant.UserID, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, orders, fiber.Map{
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}

// ListSellerOrders returns orders for seller
func (ctrl *OrderController) ListSellerOrders(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	orders, total, err := ctrl.orderService.ListSellerOrders(c.Context(), tenant.TenantID, tenant.UserID, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, orders, fiber.Map{
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}

// UpdateStatus updates order status
func (ctrl *OrderController) UpdateStatus(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	orderID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid order ID")
	}

	var input struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if err := ctrl.orderService.UpdateStatus(c.Context(), tenant.TenantID, orderID, models.OrderStatus(input.Status)); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}
