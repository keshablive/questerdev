package controllers

import (
	"strconv"

	"quester/internal/modules/messaging/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// MessageController handles message HTTP requests
type MessageController struct {
	messageService *services.MessageService
}

// NewMessageController creates a new message controller
func NewMessageController(messageService *services.MessageService) *MessageController {
	return &MessageController{messageService: messageService}
}

// Send sends a message
func (ctrl *MessageController) Send(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	conversationID, err := uuid.Parse(c.Params("conversationId"))
	if err != nil {
		return response.BadRequest(c, "Invalid conversation ID")
	}

	var input services.SendMessageInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	result, err := ctrl.messageService.Send(c.Context(), tenant.TenantID, conversationID, tenant.UserID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Created(c, result)
}

// List returns messages in a conversation
func (ctrl *MessageController) List(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	conversationID, err := uuid.Parse(c.Params("conversationId"))
	if err != nil {
		return response.BadRequest(c, "Invalid conversation ID")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "50"))

	messages, total, err := ctrl.messageService.ListByConversation(c.Context(), tenant.TenantID, conversationID, tenant.UserID, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, messages, fiber.Map{
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}

// Edit edits a message
func (ctrl *MessageController) Edit(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	messageID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid message ID")
	}

	var input services.EditMessageInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	result, err := ctrl.messageService.Edit(c.Context(), tenant.TenantID, messageID, tenant.UserID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, result)
}

// Delete deletes a message
func (ctrl *MessageController) Delete(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	messageID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid message ID")
	}

	if err := ctrl.messageService.Delete(c.Context(), tenant.TenantID, messageID, tenant.UserID); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}

// Search searches messages
func (ctrl *MessageController) Search(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	query := c.Query("q")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	messages, total, err := ctrl.messageService.Search(c.Context(), tenant.TenantID, tenant.UserID, query, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, messages, fiber.Map{
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}
