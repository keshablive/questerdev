package controllers

import (
	"quester/internal/modules/quest/services"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ProgressController handles progress HTTP requests
type ProgressController struct {
	progressService *services.ProgressService
}

// NewProgressController creates a new progress controller
func NewProgressController(progressService *services.ProgressService) *ProgressController {
	return &ProgressController{progressService: progressService}
}

// GetProgress handles GET /quests/:questId/progress
func (c *ProgressController) GetProgress(ctx *fiber.Ctx) error {
	tenantID, err := uuid.Parse(ctx.Locals("tenantID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid tenant ID")
	}

	userID, err := uuid.Parse(ctx.Locals("userID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid user ID")
	}

	questID, err := uuid.Parse(ctx.Params("questId"))
	if err != nil {
		return response.BadRequest(ctx, "invalid quest ID")
	}

	progress, err := c.progressService.GetProgress(ctx.Context(), tenantID, userID, questID)
	if err != nil {
		return response.Error(ctx, err)
	}

	return response.Success(ctx, progress)
}

// CompleteStep handles POST /quests/:questId/steps/:stepId/complete
func (c *ProgressController) CompleteStep(ctx *fiber.Ctx) error {
	tenantID, err := uuid.Parse(ctx.Locals("tenantID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid tenant ID")
	}

	userID, err := uuid.Parse(ctx.Locals("userID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid user ID")
	}

	questID, err := uuid.Parse(ctx.Params("questId"))
	if err != nil {
		return response.BadRequest(ctx, "invalid quest ID")
	}

	stepID, err := uuid.Parse(ctx.Params("stepId"))
	if err != nil {
		return response.BadRequest(ctx, "invalid step ID")
	}

	result, err := c.progressService.CompleteStep(ctx.Context(), tenantID, userID, questID, stepID)
	if err != nil {
		return response.Error(ctx, err)
	}

	return response.Success(ctx, result)
}
