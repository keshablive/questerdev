package controllers

import (
	"quester/internal/modules/lms/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// AssessmentController handles assessment HTTP requests
type AssessmentController struct {
	assessmentService *services.AssessmentService
}

// NewAssessmentController creates a new assessment controller
func NewAssessmentController(assessmentService *services.AssessmentService) *AssessmentController {
	return &AssessmentController{assessmentService: assessmentService}
}

// GetByLesson returns assessment for a lesson
func (ctrl *AssessmentController) GetByLesson(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	lessonID, err := uuid.Parse(c.Params("lessonId"))
	if err != nil {
		return response.BadRequest(c, "Invalid lesson ID")
	}

	assessment, err := ctrl.assessmentService.GetByLesson(c.Context(), tenant.TenantID, tenant.UserID, lessonID)
	if err != nil {
		return response.NotFound(c, err.Error())
	}

	return response.Success(c, assessment)
}

// Submit submits an assessment attempt
func (ctrl *AssessmentController) Submit(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	lessonID, err := uuid.Parse(c.Params("lessonId"))
	if err != nil {
		return response.BadRequest(c, "Invalid lesson ID")
	}

	var input services.SubmitAssessmentInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	result, err := ctrl.assessmentService.Submit(c.Context(), tenant.TenantID, tenant.UserID, lessonID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, result)
}
