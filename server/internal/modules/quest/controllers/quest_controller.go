package controllers

import (
	"quester/internal/modules/quest/services"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// QuestController handles quest HTTP requests
type QuestController struct {
	questService *services.QuestService
}

// NewQuestController creates a new quest controller
func NewQuestController(questService *services.QuestService) *QuestController {
	return &QuestController{questService: questService}
}

// List handles GET /quests - list published quests (player view)
func (c *QuestController) List(ctx *fiber.Ctx) error {
	tenantID, err := uuid.Parse(ctx.Locals("tenantID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid tenant ID")
	}

	params := &services.ListQuestsParams{
		Page:     ctx.QueryInt("page", 1),
		PageSize: ctx.QueryInt("page_size", 20),
		Type:     ctx.Query("type"),
	}

	quests, total, err := c.questService.List(ctx.Context(), tenantID, params)
	if err != nil {
		return response.Error(ctx, err)
	}

	return response.SuccessWithMeta(ctx, quests, fiber.Map{
		"total":     total,
		"page":      params.Page,
		"page_size": params.PageSize,
	})
}

// GetByID handles GET /quests/:id
func (c *QuestController) GetByID(ctx *fiber.Ctx) error {
	tenantID, err := uuid.Parse(ctx.Locals("tenantID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid tenant ID")
	}

	questID, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return response.BadRequest(ctx, "invalid quest ID")
	}

	quest, err := c.questService.GetByID(ctx.Context(), tenantID, questID)
	if err != nil {
		return response.Error(ctx, err)
	}

	return response.Success(ctx, quest)
}

// Create handles POST /quests
func (c *QuestController) Create(ctx *fiber.Ctx) error {
	tenantID, err := uuid.Parse(ctx.Locals("tenantID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid tenant ID")
	}

	userID, err := uuid.Parse(ctx.Locals("userID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid user ID")
	}

	var input services.CreateQuestInput
	if err := ctx.BodyParser(&input); err != nil {
		return response.BadRequest(ctx, "invalid request body")
	}

	quest, err := c.questService.Create(ctx.Context(), tenantID, userID, &input)
	if err != nil {
		return response.Error(ctx, err)
	}

	return response.Created(ctx, quest)
}

// Update handles PUT /quests/:id
func (c *QuestController) Update(ctx *fiber.Ctx) error {
	tenantID, err := uuid.Parse(ctx.Locals("tenantID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid tenant ID")
	}

	questID, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return response.BadRequest(ctx, "invalid quest ID")
	}

	var input services.UpdateQuestInput
	if err := ctx.BodyParser(&input); err != nil {
		return response.BadRequest(ctx, "invalid request body")
	}

	quest, err := c.questService.Update(ctx.Context(), tenantID, questID, &input)
	if err != nil {
		return response.Error(ctx, err)
	}

	return response.Success(ctx, quest)
}

// Delete handles DELETE /quests/:id
func (c *QuestController) Delete(ctx *fiber.Ctx) error {
	tenantID, err := uuid.Parse(ctx.Locals("tenantID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid tenant ID")
	}

	questID, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return response.BadRequest(ctx, "invalid quest ID")
	}

	if err := c.questService.Delete(ctx.Context(), tenantID, questID); err != nil {
		return response.Error(ctx, err)
	}

	return response.NoContent(ctx)
}

// Publish handles PUT /quests/:id/publish
func (c *QuestController) Publish(ctx *fiber.Ctx) error {
	tenantID, err := uuid.Parse(ctx.Locals("tenantID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid tenant ID")
	}

	questID, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return response.BadRequest(ctx, "invalid quest ID")
	}

	if err := c.questService.Publish(ctx.Context(), tenantID, questID); err != nil {
		return response.Error(ctx, err)
	}

	return response.Success(ctx, fiber.Map{"message": "Quest published"})
}

// Unpublish handles PUT /quests/:id/unpublish
func (c *QuestController) Unpublish(ctx *fiber.Ctx) error {
	tenantID, err := uuid.Parse(ctx.Locals("tenantID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid tenant ID")
	}

	questID, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return response.BadRequest(ctx, "invalid quest ID")
	}

	if err := c.questService.Unpublish(ctx.Context(), tenantID, questID); err != nil {
		return response.Error(ctx, err)
	}

	return response.Success(ctx, fiber.Map{"message": "Quest unpublished"})
}

// ListAdmin handles GET /admin/quests - list all quests including drafts
func (c *QuestController) ListAdmin(ctx *fiber.Ctx) error {
	tenantID, err := uuid.Parse(ctx.Locals("tenantID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid tenant ID")
	}

	params := &services.ListQuestsParams{
		Page:     ctx.QueryInt("page", 1),
		PageSize: ctx.QueryInt("page_size", 20),
		Type:     ctx.Query("type"),
	}

	quests, total, err := c.questService.ListAdmin(ctx.Context(), tenantID, params)
	if err != nil {
		return response.Error(ctx, err)
	}

	return response.SuccessWithMeta(ctx, quests, fiber.Map{
		"total":     total,
		"page":      params.Page,
		"page_size": params.PageSize,
	})
}
