package controllers

import (
	"quester/internal/modules/iam/models"
	"quester/internal/modules/iam/services"
	"quester/internal/shared/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// RoleController handles role HTTP requests
type RoleController struct {
	roleService *services.RoleService
}

// NewRoleController creates a new role controller
func NewRoleController(roleService *services.RoleService) *RoleController {
	return &RoleController{roleService: roleService}
}

// List returns all roles for the tenant
func (c *RoleController) List(ctx *fiber.Ctx) error {
	tenant := middleware.GetTenant(ctx)
	if tenant == nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "TENANT_REQUIRED", "message": "Tenant ID required"},
		})
	}

	roles, err := c.roleService.List(ctx.Context(), tenant.TenantID)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to list roles"},
		})
	}

	return ctx.JSON(fiber.Map{"success": true, "data": fiber.Map{"roles": roles}})
}

// GetByID returns a role by ID
func (c *RoleController) GetByID(ctx *fiber.Ctx) error {
	tenant := middleware.GetTenant(ctx)
	if tenant == nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "TENANT_REQUIRED", "message": "Tenant ID required"},
		})
	}

	id, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INVALID_ID", "message": "Invalid role ID"},
		})
	}

	role, err := c.roleService.GetByID(ctx.Context(), tenant.TenantID, id)
	if err != nil {
		if err == models.ErrRoleNotFound {
			return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"success": false,
				"error":   fiber.Map{"code": "NOT_FOUND", "message": "Role not found"},
			})
		}
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to get role"},
		})
	}

	return ctx.JSON(fiber.Map{"success": true, "data": fiber.Map{"role": role}})
}

// Create creates a new role
func (c *RoleController) Create(ctx *fiber.Ctx) error {
	tenant := middleware.GetTenant(ctx)
	if tenant == nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "TENANT_REQUIRED", "message": "Tenant ID required"},
		})
	}

	var input services.CreateRoleInput
	if err := ctx.BodyParser(&input); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INVALID_INPUT", "message": "Invalid request body"},
		})
	}

	role, err := c.roleService.Create(ctx.Context(), tenant.TenantID, input)
	if err != nil {
		if err == models.ErrRoleAlreadyExists {
			return ctx.Status(fiber.StatusConflict).JSON(fiber.Map{
				"success": false,
				"error":   fiber.Map{"code": "ALREADY_EXISTS", "message": "Role already exists"},
			})
		}
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to create role"},
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{"success": true, "data": fiber.Map{"role": role}})
}

// Update updates a role
func (c *RoleController) Update(ctx *fiber.Ctx) error {
	tenant := middleware.GetTenant(ctx)
	if tenant == nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "TENANT_REQUIRED", "message": "Tenant ID required"},
		})
	}

	id, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INVALID_ID", "message": "Invalid role ID"},
		})
	}

	var input services.UpdateRoleInput
	if err := ctx.BodyParser(&input); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INVALID_INPUT", "message": "Invalid request body"},
		})
	}

	role, err := c.roleService.Update(ctx.Context(), tenant.TenantID, id, input)
	if err != nil {
		if err == models.ErrRoleNotFound {
			return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"success": false,
				"error":   fiber.Map{"code": "NOT_FOUND", "message": "Role not found"},
			})
		}
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to update role"},
		})
	}

	return ctx.JSON(fiber.Map{"success": true, "data": fiber.Map{"role": role}})
}

// Delete deletes a role
func (c *RoleController) Delete(ctx *fiber.Ctx) error {
	tenant := middleware.GetTenant(ctx)
	if tenant == nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "TENANT_REQUIRED", "message": "Tenant ID required"},
		})
	}

	id, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INVALID_ID", "message": "Invalid role ID"},
		})
	}

	if err := c.roleService.Delete(ctx.Context(), tenant.TenantID, id); err != nil {
		if err == models.ErrRoleNotFound {
			return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"success": false,
				"error":   fiber.Map{"code": "NOT_FOUND", "message": "Role not found"},
			})
		}
		if err == models.ErrCannotDeleteSystemRole {
			return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"error":   fiber.Map{"code": "FORBIDDEN", "message": "Cannot delete system role"},
			})
		}
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to delete role"},
		})
	}

	return ctx.JSON(fiber.Map{"success": true})
}

// AssignPermission assigns a permission to a role
func (c *RoleController) AssignPermission(ctx *fiber.Ctx) error {
	tenant := middleware.GetTenant(ctx)
	if tenant == nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "TENANT_REQUIRED", "message": "Tenant ID required"},
		})
	}

	roleID, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INVALID_ID", "message": "Invalid role ID"},
		})
	}

	var input services.AssignPermissionInput
	if err := ctx.BodyParser(&input); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INVALID_INPUT", "message": "Invalid request body"},
		})
	}

	role, err := c.roleService.AssignPermission(ctx.Context(), tenant.TenantID, roleID, input)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to assign permission"},
		})
	}

	return ctx.JSON(fiber.Map{"success": true, "data": fiber.Map{"role": role}})
}

// RemovePermission removes a permission from a role
func (c *RoleController) RemovePermission(ctx *fiber.Ctx) error {
	tenant := middleware.GetTenant(ctx)
	if tenant == nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "TENANT_REQUIRED", "message": "Tenant ID required"},
		})
	}

	roleID, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INVALID_ID", "message": "Invalid role ID"},
		})
	}

	permissionID, err := uuid.Parse(ctx.Params("permissionId"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INVALID_ID", "message": "Invalid permission ID"},
		})
	}

	if err := c.roleService.RemovePermission(ctx.Context(), tenant.TenantID, roleID, permissionID); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to remove permission"},
		})
	}

	return ctx.JSON(fiber.Map{"success": true})
}

// AssignRole assigns a role to a user
func (c *RoleController) AssignRole(ctx *fiber.Ctx) error {
	tenant := middleware.GetTenant(ctx)
	if tenant == nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "TENANT_REQUIRED", "message": "Tenant ID required"},
		})
	}

	userID, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INVALID_ID", "message": "Invalid user ID"},
		})
	}

	var input services.AssignRoleInput
	if err := ctx.BodyParser(&input); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INVALID_INPUT", "message": "Invalid request body"},
		})
	}

	roleID, _ := uuid.Parse(input.RoleID)
	if err := c.roleService.AssignToUser(ctx.Context(), tenant.TenantID, userID, roleID); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to assign role"},
		})
	}

	return ctx.JSON(fiber.Map{"success": true})
}

// RemoveRole removes a role from a user
func (c *RoleController) RemoveRole(ctx *fiber.Ctx) error {
	tenant := middleware.GetTenant(ctx)
	if tenant == nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "TENANT_REQUIRED", "message": "Tenant ID required"},
		})
	}

	userID, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INVALID_ID", "message": "Invalid user ID"},
		})
	}

	roleID, err := uuid.Parse(ctx.Params("roleId"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INVALID_ID", "message": "Invalid role ID"},
		})
	}

	if err := c.roleService.RemoveFromUser(ctx.Context(), tenant.TenantID, userID, roleID); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to remove role"},
		})
	}

	return ctx.JSON(fiber.Map{"success": true})
}

// GetUserRoles returns roles for a user
func (c *RoleController) GetUserRoles(ctx *fiber.Ctx) error {
	tenant := middleware.GetTenant(ctx)
	if tenant == nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "TENANT_REQUIRED", "message": "Tenant ID required"},
		})
	}

	userID, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INVALID_ID", "message": "Invalid user ID"},
		})
	}

	roles, err := c.roleService.GetUserRoles(ctx.Context(), tenant.TenantID, userID)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INTERNAL_ERROR", "message": "Failed to get user roles"},
		})
	}

	return ctx.JSON(fiber.Map{"success": true, "data": fiber.Map{"roles": roles}})
}
