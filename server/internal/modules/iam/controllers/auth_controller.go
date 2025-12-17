package controllers

import (
	"quester/internal/modules/iam/services"
	"quester/internal/shared/errors"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// AuthController handles authentication HTTP endpoints
type AuthController struct {
	authService *services.AuthService
}

// NewAuthController creates a new auth controller
func NewAuthController(authService *services.AuthService) *AuthController {
	return &AuthController{authService: authService}
}

// Register handles POST /api/v1/auth/register
func (ctrl *AuthController) Register(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "TENANT_REQUIRED", "Tenant ID is required")
	}

	var input services.RegisterInput
	if err := c.BodyParser(&input); err != nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "INVALID_INPUT", "Invalid request body")
	}

	result, err := ctrl.authService.Register(c.Context(), tenant.TenantID, input)
	if err != nil {
		return ctrl.handleError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    result,
	})
}

// Login handles POST /api/v1/auth/login
func (ctrl *AuthController) Login(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "TENANT_REQUIRED", "Tenant ID is required")
	}

	var input services.LoginInput
	if err := c.BodyParser(&input); err != nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "INVALID_INPUT", "Invalid request body")
	}

	result, err := ctrl.authService.Login(c.Context(), tenant.TenantID, input)
	if err != nil {
		return ctrl.handleError(c, err)
	}

	return response.Success(c, result)
}

// Refresh handles POST /api/v1/auth/refresh
func (ctrl *AuthController) Refresh(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "TENANT_REQUIRED", "Tenant ID is required")
	}

	var input services.RefreshInput
	if err := c.BodyParser(&input); err != nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "INVALID_INPUT", "Invalid request body")
	}

	result, err := ctrl.authService.Refresh(c.Context(), tenant.TenantID, input)
	if err != nil {
		return ctrl.handleError(c, err)
	}

	return response.Success(c, result)
}

// Logout handles POST /api/v1/auth/logout
func (ctrl *AuthController) Logout(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "TENANT_REQUIRED", "Tenant ID is required")
	}

	// Get user ID from JWT claims
	claims := middleware.GetClaims(c)
	if claims == nil {
		return response.ErrorWithCode(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Invalid token")
	}

	if err := ctrl.authService.Logout(c.Context(), tenant.TenantID, claims.UserID); err != nil {
		return ctrl.handleError(c, err)
	}

	return response.Success(c, fiber.Map{
		"message": "Logged out successfully",
	})
}

// Me handles GET /api/v1/auth/me
func (ctrl *AuthController) Me(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "TENANT_REQUIRED", "Tenant ID is required")
	}

	// Get user ID from JWT claims
	claims := middleware.GetClaims(c)
	if claims == nil {
		return response.ErrorWithCode(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Invalid token")
	}

	result, err := ctrl.authService.GetProfile(c.Context(), tenant.TenantID, claims.UserID)
	if err != nil {
		return ctrl.handleError(c, err)
	}

	return response.Success(c, result)
}

// ForgotPassword handles POST /api/v1/auth/forgot-password
func (ctrl *AuthController) ForgotPassword(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "TENANT_REQUIRED", "Tenant ID is required")
	}

	var input services.ForgotPasswordInput
	if err := c.BodyParser(&input); err != nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "INVALID_INPUT", "Invalid request body")
	}

	// Always return success to prevent email enumeration
	_ = ctrl.authService.ForgotPassword(c.Context(), tenant.TenantID, input)

	return response.Success(c, fiber.Map{
		"message": "If the email exists, a reset link has been sent",
	})
}

// ResetPassword handles POST /api/v1/auth/reset-password
func (ctrl *AuthController) ResetPassword(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "TENANT_REQUIRED", "Tenant ID is required")
	}

	var input services.ResetPasswordInput
	if err := c.BodyParser(&input); err != nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "INVALID_INPUT", "Invalid request body")
	}

	if err := ctrl.authService.ResetPassword(c.Context(), tenant.TenantID, input); err != nil {
		return ctrl.handleError(c, err)
	}

	return response.Success(c, fiber.Map{
		"message": "Password reset successfully",
	})
}

// GoogleLogin handles POST /api/v1/auth/google
func (ctrl *AuthController) GoogleLogin(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "TENANT_REQUIRED", "Tenant ID is required")
	}

	var input services.GoogleLoginInput
	if err := c.BodyParser(&input); err != nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "INVALID_INPUT", "Invalid request body")
	}

	result, err := ctrl.authService.GoogleLogin(c.Context(), tenant.TenantID, input)
	if err != nil {
		return ctrl.handleError(c, err)
	}

	return response.Success(c, result)
}

// AppleLogin handles POST /api/v1/auth/apple
func (ctrl *AuthController) AppleLogin(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "TENANT_REQUIRED", "Tenant ID is required")
	}

	var input services.AppleLoginInput
	if err := c.BodyParser(&input); err != nil {
		return response.ErrorWithCode(c, fiber.StatusBadRequest, "INVALID_INPUT", "Invalid request body")
	}

	result, err := ctrl.authService.AppleLogin(c.Context(), tenant.TenantID, input)
	if err != nil {
		return ctrl.handleError(c, err)
	}

	return response.Success(c, result)
}

// handleError handles service errors and returns appropriate HTTP responses
func (ctrl *AuthController) handleError(c *fiber.Ctx, err error) error {
	status := errors.ToHTTPStatus(err)

	var appErr *errors.AppError
	if e, ok := err.(*errors.AppError); ok {
		appErr = e
	} else {
		appErr = errors.ErrInternal.Wrap(err)
	}

	return response.ErrorWithCode(c, status, appErr.Code, appErr.Message)
}
