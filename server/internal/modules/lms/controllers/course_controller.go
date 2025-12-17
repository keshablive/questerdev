package controllers

import (
	"strconv"

	"quester/internal/modules/lms/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// CourseController handles course HTTP requests
type CourseController struct {
	courseService     *services.CourseService
	enrollmentService *services.EnrollmentService
}

// NewCourseController creates a new course controller
func NewCourseController(
	courseService *services.CourseService,
	enrollmentService *services.EnrollmentService,
) *CourseController {
	return &CourseController{
		courseService:     courseService,
		enrollmentService: enrollmentService,
	}
}

// List returns published courses
func (ctrl *CourseController) List(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))
	level := c.Query("level")

	courses, total, err := ctrl.courseService.List(c.Context(), tenant.TenantID, level, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, courses, fiber.Map{
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}

// GetByID returns a course by ID
func (ctrl *CourseController) GetByID(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	courseID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid course ID")
	}

	course, err := ctrl.courseService.GetByID(c.Context(), tenant.TenantID, courseID)
	if err != nil {
		return response.NotFound(c, err.Error())
	}

	return response.Success(c, course)
}

// Enroll enrolls the user in a course
func (ctrl *CourseController) Enroll(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	courseID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid course ID")
	}

	enrollment, err := ctrl.enrollmentService.Enroll(c.Context(), tenant.TenantID, tenant.UserID, courseID)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Created(c, enrollment)
}

// GetMyEnrollments returns user's enrollments
func (ctrl *CourseController) GetMyEnrollments(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	enrollments, total, err := ctrl.enrollmentService.GetMyEnrollments(c.Context(), tenant.TenantID, tenant.UserID, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, enrollments, fiber.Map{
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}
