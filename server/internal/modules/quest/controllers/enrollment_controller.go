package controllers

import (
	"quester/internal/modules/quest/services"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// EnrollmentController handles enrollment HTTP requests
type EnrollmentController struct {
	enrollmentService *services.EnrollmentService
}

// NewEnrollmentController creates a new enrollment controller
func NewEnrollmentController(enrollmentService *services.EnrollmentService) *EnrollmentController {
	return &EnrollmentController{enrollmentService: enrollmentService}
}

// GetMyQuests handles GET /me/quests
func (c *EnrollmentController) GetMyQuests(ctx *fiber.Ctx) error {
	tenantID, err := uuid.Parse(ctx.Locals("tenantID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid tenant ID")
	}

	userID, err := uuid.Parse(ctx.Locals("userID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid user ID")
	}

	enrollments, err := c.enrollmentService.GetMyQuests(ctx.Context(), tenantID, userID)
	if err != nil {
		return response.Error(ctx, err)
	}

	return response.Success(ctx, enrollments)
}

// Enroll handles POST /quests/:id/enroll
func (c *EnrollmentController) Enroll(ctx *fiber.Ctx) error {
	tenantID, err := uuid.Parse(ctx.Locals("tenantID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid tenant ID")
	}

	userID, err := uuid.Parse(ctx.Locals("userID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid user ID")
	}

	questID, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return response.BadRequest(ctx, "invalid quest ID")
	}

	enrollment, err := c.enrollmentService.Enroll(ctx.Context(), tenantID, userID, questID)
	if err != nil {
		return response.Error(ctx, err)
	}

	return response.Created(ctx, enrollment)
}

// Abandon handles DELETE /quests/:id/enroll
func (c *EnrollmentController) Abandon(ctx *fiber.Ctx) error {
	tenantID, err := uuid.Parse(ctx.Locals("tenantID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid tenant ID")
	}

	userID, err := uuid.Parse(ctx.Locals("userID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid user ID")
	}

	questID, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return response.BadRequest(ctx, "invalid quest ID")
	}

	if err := c.enrollmentService.Abandon(ctx.Context(), tenantID, userID, questID); err != nil {
		return response.Error(ctx, err)
	}

	return response.NoContent(ctx)
}

// GetEnrollees handles GET /quests/:id/enrollees
func (c *EnrollmentController) GetEnrollees(ctx *fiber.Ctx) error {
	tenantID, err := uuid.Parse(ctx.Locals("tenantID").(string))
	if err != nil {
		return response.BadRequest(ctx, "invalid tenant ID")
	}

	questID, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return response.BadRequest(ctx, "invalid quest ID")
	}

	enrollees, err := c.enrollmentService.GetEnrollees(ctx.Context(), tenantID, questID)
	if err != nil {
		return response.Error(ctx, err)
	}

	return response.Success(ctx, enrollees)
}
