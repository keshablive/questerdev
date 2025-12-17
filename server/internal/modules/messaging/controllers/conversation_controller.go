package controllers

import (
	"strconv"

	"quester/internal/modules/messaging/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ConversationController handles conversation HTTP requests
type ConversationController struct {
	convService *services.ConversationService
}

// NewConversationController creates a new conversation controller
func NewConversationController(convService *services.ConversationService) *ConversationController {
	return &ConversationController{convService: convService}
}

// CreateDirect creates a DM conversation
func (ctrl *ConversationController) CreateDirect(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	var input services.CreateDirectConversationInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	result, err := ctrl.convService.CreateDirect(c.Context(), tenant.TenantID, tenant.UserID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Created(c, result)
}

// CreateGroup creates a group conversation
func (ctrl *ConversationController) CreateGroup(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	var input services.CreateGroupConversationInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	result, err := ctrl.convService.CreateGroup(c.Context(), tenant.TenantID, tenant.UserID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Created(c, result)
}

// GetByID returns a conversation by ID
func (ctrl *ConversationController) GetByID(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	conversationID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid conversation ID")
	}

	result, err := ctrl.convService.GetByID(c.Context(), tenant.TenantID, conversationID, tenant.UserID)
	if err != nil {
		return response.NotFound(c, err.Error())
	}

	return response.Success(c, result)
}

// List returns conversations for the user
func (ctrl *ConversationController) List(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	conversations, total, err := ctrl.convService.List(c.Context(), tenant.TenantID, tenant.UserID, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, conversations, fiber.Map{
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}

// MarkAsRead marks conversation as read
func (ctrl *ConversationController) MarkAsRead(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	conversationID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid conversation ID")
	}

	if err := ctrl.convService.MarkAsRead(c.Context(), tenant.TenantID, conversationID, tenant.UserID); err != nil {
		return response.Error(c, err)
	}

	return response.NoContent(c)
}

// AddParticipants adds participants to a group
func (ctrl *ConversationController) AddParticipants(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	conversationID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid conversation ID")
	}

	var input services.AddParticipantsInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if err := ctrl.convService.AddParticipants(c.Context(), tenant.TenantID, conversationID, tenant.UserID, &input); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}

// LeaveGroup removes user from a group
func (ctrl *ConversationController) LeaveGroup(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	conversationID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid conversation ID")
	}

	if err := ctrl.convService.LeaveGroup(c.Context(), tenant.TenantID, conversationID, tenant.UserID); err != nil {
		return response.Error(c, err)
	}

	return response.NoContent(c)
}
