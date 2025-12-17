package controllers

import (
	"strconv"

	"quester/internal/modules/lms/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// AdminController handles admin LMS HTTP requests
type AdminController struct {
	courseService     *services.CourseService
	lessonService     *services.LessonService
	assessmentService *services.AssessmentService
}

// NewAdminController creates a new admin controller
func NewAdminController(
	courseService *services.CourseService,
	lessonService *services.LessonService,
	assessmentService *services.AssessmentService,
) *AdminController {
	return &AdminController{
		courseService:     courseService,
		lessonService:     lessonService,
		assessmentService: assessmentService,
	}
}

// ========================================
// Course Admin Endpoints
// ========================================

// ListMyCourses returns instructor's courses
func (ctrl *AdminController) ListMyCourses(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	courses, err := ctrl.courseService.ListByInstructor(c.Context(), tenant.TenantID, tenant.UserID)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, courses)
}

// CreateCourse creates a new course
func (ctrl *AdminController) CreateCourse(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	var input services.CreateCourseInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	course, err := ctrl.courseService.Create(c.Context(), tenant.TenantID, tenant.UserID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Created(c, course)
}

// UpdateCourse updates a course
func (ctrl *AdminController) UpdateCourse(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	courseID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid course ID")
	}

	var input services.UpdateCourseInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	course, err := ctrl.courseService.Update(c.Context(), tenant.TenantID, courseID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, course)
}

// DeleteCourse deletes a course
func (ctrl *AdminController) DeleteCourse(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	courseID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid course ID")
	}

	if err := ctrl.courseService.Delete(c.Context(), tenant.TenantID, courseID); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}

// PublishCourse publishes a course
func (ctrl *AdminController) PublishCourse(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	courseID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid course ID")
	}

	if err := ctrl.courseService.Publish(c.Context(), tenant.TenantID, courseID); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}

// UnpublishCourse unpublishes a course
func (ctrl *AdminController) UnpublishCourse(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	courseID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid course ID")
	}

	if err := ctrl.courseService.Unpublish(c.Context(), tenant.TenantID, courseID); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}

// ========================================
// Lesson Admin Endpoints
// ========================================

// ListLessons returns lessons for a course
func (ctrl *AdminController) ListLessons(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	courseID, err := uuid.Parse(c.Params("courseId"))
	if err != nil {
		return response.BadRequest(c, "Invalid course ID")
	}

	lessons, err := ctrl.lessonService.ListByCourse(c.Context(), tenant.TenantID, courseID)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, lessons)
}

// CreateLesson creates a new lesson
func (ctrl *AdminController) CreateLesson(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	courseID, err := uuid.Parse(c.Params("courseId"))
	if err != nil {
		return response.BadRequest(c, "Invalid course ID")
	}

	var input services.CreateLessonInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	lesson, err := ctrl.lessonService.Create(c.Context(), tenant.TenantID, courseID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Created(c, lesson)
}

// UpdateLesson updates a lesson
func (ctrl *AdminController) UpdateLesson(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	lessonID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid lesson ID")
	}

	var input services.UpdateLessonInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	lesson, err := ctrl.lessonService.Update(c.Context(), tenant.TenantID, lessonID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, lesson)
}

// DeleteLesson deletes a lesson
func (ctrl *AdminController) DeleteLesson(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	lessonID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid lesson ID")
	}

	if err := ctrl.lessonService.Delete(c.Context(), tenant.TenantID, lessonID); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}

// ReorderLessons reorders lessons
func (ctrl *AdminController) ReorderLessons(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	courseID, err := uuid.Parse(c.Params("courseId"))
	if err != nil {
		return response.BadRequest(c, "Invalid course ID")
	}

	var input services.ReorderLessonsInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if err := ctrl.lessonService.Reorder(c.Context(), tenant.TenantID, courseID, input.LessonIDs); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}

// ========================================
// Assessment Admin Endpoints
// ========================================

// CreateAssessment creates a new assessment
func (ctrl *AdminController) CreateAssessment(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	lessonID, err := uuid.Parse(c.Params("lessonId"))
	if err != nil {
		return response.BadRequest(c, "Invalid lesson ID")
	}

	var input services.CreateAssessmentInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Set max attempts default
	if input.MaxAttempts == 0 {
		input.MaxAttempts, _ = strconv.Atoi(c.Query("max_attempts", "3"))
	}

	assessment, err := ctrl.assessmentService.Create(c.Context(), tenant.TenantID, lessonID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Created(c, assessment)
}
