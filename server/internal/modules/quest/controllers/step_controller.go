package controllers

import (
	"quester/internal/modules/quest/services"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// StepController handles step HTTP requests
type StepController struct {
	stepService *services.StepService
}

// NewStepController creates a new step controller
func NewStepController(stepService *services.StepService) *StepController {
	return &StepController{stepService: stepService}
}

// List handles GET /quests/:questId/steps
func (c *StepController) List(ctx *fiber.Ctx) error {
	tenantID, err := uuid.Parse(ctx.Locals("tenantID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid tenant ID")
	}

	questID, err := uuid.Parse(ctx.Params("questId"))
	if err != nil {
		return response.BadRequest(ctx, "invalid quest ID")
	}

	steps, err := c.stepService.List(ctx.Context(), tenantID, questID)
	if err != nil {
		return response.Error(ctx, err)
	}

	return response.Success(ctx, steps)
}

// Create handles POST /quests/:questId/steps
func (c *StepController) Create(ctx *fiber.Ctx) error {
	tenantID, err := uuid.Parse(ctx.Locals("tenantID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid tenant ID")
	}

	questID, err := uuid.Parse(ctx.Params("questId"))
	if err != nil {
		return response.BadRequest(ctx, "invalid quest ID")
	}

	var input services.CreateStepInput
	if err := ctx.BodyParser(&input); err != nil {
		return response.BadRequest(ctx, "invalid request body")
	}

	step, err := c.stepService.Create(ctx.Context(), tenantID, questID, &input)
	if err != nil {
		return response.Error(ctx, err)
	}

	return response.Created(ctx, step)
}

// Update handles PUT /quests/:questId/steps/:id
func (c *StepController) Update(ctx *fiber.Ctx) error {
	tenantID, err := uuid.Parse(ctx.Locals("tenantID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid tenant ID")
	}

	questID, err := uuid.Parse(ctx.Params("questId"))
	if err != nil {
		return response.BadRequest(ctx, "invalid quest ID")
	}

	stepID, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return response.BadRequest(ctx, "invalid step ID")
	}

	var input services.UpdateStepInput
	if err := ctx.BodyParser(&input); err != nil {
		return response.BadRequest(ctx, "invalid request body")
	}

	step, err := c.stepService.Update(ctx.Context(), tenantID, questID, stepID, &input)
	if err != nil {
		return response.Error(ctx, err)
	}

	return response.Success(ctx, step)
}

// Delete handles DELETE /quests/:questId/steps/:id
func (c *StepController) Delete(ctx *fiber.Ctx) error {
	tenantID, err := uuid.Parse(ctx.Locals("tenantID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid tenant ID")
	}

	questID, err := uuid.Parse(ctx.Params("questId"))
	if err != nil {
		return response.BadRequest(ctx, "invalid quest ID")
	}

	stepID, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return response.BadRequest(ctx, "invalid step ID")
	}

	if err := c.stepService.Delete(ctx.Context(), tenantID, questID, stepID); err != nil {
		return response.Error(ctx, err)
	}

	return response.NoContent(ctx)
}

// Reorder handles PUT /quests/:questId/steps/reorder
func (c *StepController) Reorder(ctx *fiber.Ctx) error {
	tenantID, err := uuid.Parse(ctx.Locals("tenantID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid tenant ID")
	}

	questID, err := uuid.Parse(ctx.Params("questId"))
	if err != nil {
		return response.BadRequest(ctx, "invalid quest ID")
	}

	var input services.ReorderStepsInput
	if err := ctx.BodyParser(&input); err != nil {
		return response.BadRequest(ctx, "invalid request body")
	}

	if err := c.stepService.Reorder(ctx.Context(), tenantID, questID, &input); err != nil {
		return response.Error(ctx, err)
	}

	return response.Success(ctx, fiber.Map{"message": "Steps reordered"})
}
