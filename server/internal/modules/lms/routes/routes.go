package routes

import (
	"quester/internal/modules/lms/controllers"

	"github.com/gofiber/fiber/v2"
)

// Register registers all LMS routes
func Register(
	app *fiber.App,
	authMiddleware fiber.Handler,
	courseController *controllers.CourseController,
	lessonController *controllers.LessonController,
	assessmentController *controllers.AssessmentController,
	adminController *controllers.AdminController,
	certificateController *controllers.CertificateController,
) {
	// API v1
	v1 := app.Group("/api/v1")

	// ========================================
	// Public Endpoints
	// ========================================

	// Certificates (public verification)
	v1.Get("/certificates/:id", certificateController.GetByID)

	// ========================================
	// Authenticated User Endpoints
	// ========================================
	auth := v1.Group("", authMiddleware)

	// Courses
	courses := auth.Group("/courses")
	courses.Get("", courseController.List)
	courses.Get("/:id", courseController.GetByID)
	courses.Post("/:id/enroll", courseController.Enroll)

	// Lessons
	courses.Get("/:courseId/lessons", lessonController.List)
	courses.Get("/:courseId/lessons/:id", lessonController.GetByID)
	courses.Post("/:courseId/lessons/:id/complete", lessonController.Complete)
	courses.Put("/:courseId/lessons/:id/video-progress", lessonController.UpdateVideoProgress)

	// Assessments
	lessons := auth.Group("/lessons")
	lessons.Get("/:lessonId/assessment", assessmentController.GetByLesson)
	lessons.Post("/:lessonId/assessment/submit", assessmentController.Submit)

	// My enrollments and certificates
	me := auth.Group("/me")
	me.Get("/courses", courseController.GetMyEnrollments)
	me.Get("/certificates", certificateController.GetMyCertificates)

	// ========================================
	// Instructor/Admin Endpoints
	// ========================================
	admin := auth.Group("/admin")

	// Course management
	adminCourses := admin.Group("/courses")
	adminCourses.Get("", adminController.ListMyCourses)
	adminCourses.Post("", adminController.CreateCourse)
	adminCourses.Put("/:id", adminController.UpdateCourse)
	adminCourses.Delete("/:id", adminController.DeleteCourse)
	adminCourses.Put("/:id/publish", adminController.PublishCourse)
	adminCourses.Put("/:id/unpublish", adminController.UnpublishCourse)

	// Lesson management
	adminCourses.Get("/:courseId/lessons", adminController.ListLessons)
	adminCourses.Post("/:courseId/lessons", adminController.CreateLesson)
	adminCourses.Put("/:courseId/lessons/:id", adminController.UpdateLesson)
	adminCourses.Delete("/:courseId/lessons/:id", adminController.DeleteLesson)
	adminCourses.Put("/:courseId/lessons/reorder", adminController.ReorderLessons)

	// Assessment management
	admin.Post("/lessons/:lessonId/assessment", adminController.CreateAssessment)
}
