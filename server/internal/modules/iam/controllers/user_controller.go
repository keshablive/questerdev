package controllers

import (
	"quester/internal/modules/iam/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// UserController handles user HTTP endpoints
type UserController struct {
	userService *services.UserService
}

// NewUserController creates a new user controller
func NewUserController(userService *services.UserService) *UserController {
	return &UserController{userService: userService}
}

// Create handles POST /users
func (ctrl *UserController) Create(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "TENANT_REQUIRED", "Tenant ID is required")
	}

	var input services.CreateUserInput
	if err := c.BodyParser(&input); err != nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "INVALID_INPUT", "Invalid request body")
	}

	// TODO: Add input validation

	user, err := ctrl.userService.Create(c.Context(), tenant.TenantID, input)
	if err != nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "CREATE_FAILED", err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    user,
	})
}

// GetByID handles GET /users/:id
func (ctrl *UserController) GetByID(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "TENANT_REQUIRED", "Tenant ID is required")
	}

	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "INVALID_ID", "Invalid user ID format")
	}

	user, err := ctrl.userService.GetByID(c.Context(), tenant.TenantID, userID)
	if err != nil {
		return response.ErrorWithCode(c, fiber.StatusNotFound, "NOT_FOUND", "User not found")
	}

	return response.Success(c, user)
}

// List handles GET /users
func (ctrl *UserController) List(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "TENANT_REQUIRED", "Tenant ID is required")
	}

	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)

	users, total, err := ctrl.userService.List(c.Context(), tenant.TenantID, page, pageSize)
	if err != nil {
		return response.ErrorWithCode(c, fiber.StatusInternalServerError, "LIST_FAILED", err.Error())
	}

	return response.SuccessWithMeta(c, users, response.NewPagination(page, pageSize, total))
}
