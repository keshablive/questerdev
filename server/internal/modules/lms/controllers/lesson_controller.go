package controllers

import (
	"quester/internal/modules/lms/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// LessonController handles lesson HTTP requests
type LessonController struct {
	lessonService *services.LessonService
}

// NewLessonController creates a new lesson controller
func NewLessonController(lessonService *services.LessonService) *LessonController {
	return &LessonController{lessonService: lessonService}
}

// List returns lessons for a course
func (ctrl *LessonController) List(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	courseID, err := uuid.Parse(c.Params("courseId"))
	if err != nil {
		return response.BadRequest(c, "Invalid course ID")
	}

	lessons, err := ctrl.lessonService.ListByCourseWithProgress(c.Context(), tenant.TenantID, tenant.UserID, courseID)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, lessons)
}

// GetByID returns a lesson by ID
func (ctrl *LessonController) GetByID(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	lessonID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid lesson ID")
	}

	lesson, err := ctrl.lessonService.GetByID(c.Context(), tenant.TenantID, lessonID)
	if err != nil {
		return response.NotFound(c, err.Error())
	}

	return response.Success(c, lesson)
}

// Complete marks a lesson as completed
func (ctrl *LessonController) Complete(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	lessonID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid lesson ID")
	}

	if err := ctrl.lessonService.CompleteLesson(c.Context(), tenant.TenantID, tenant.UserID, lessonID); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}

// UpdateVideoProgress updates video watch progress
func (ctrl *LessonController) UpdateVideoProgress(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	lessonID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid lesson ID")
	}

	var input services.UpdateVideoProgressInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if err := ctrl.lessonService.UpdateVideoProgress(c.Context(), tenant.TenantID, tenant.UserID, lessonID, &input); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}
