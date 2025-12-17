package routes

import (
	"quester/internal/modules/quest/controllers"
	"quester/internal/shared/middleware"

	"github.com/gofiber/fiber/v2"
)

// Register registers all quest module routes
func Register(
	router fiber.Router,
	authMiddleware fiber.Handler,
	questCtrl *controllers.QuestController,
	stepCtrl *controllers.StepController,
	enrollmentCtrl *controllers.EnrollmentController,
	progressCtrl *controllers.ProgressController,
	quizCtrl *controllers.QuizController,
) {
	// All routes require authentication
	api := router.Group("/api/v1", middleware.ExtractTenant(), authMiddleware)

	// Quest routes (player view - read only)
	quests := api.Group("/quests")
	quests.Get("/", questCtrl.List)
	quests.Get("/:id", questCtrl.GetByID)

	// Enrollment routes (player actions)
	quests.Post("/:id/enroll", enrollmentCtrl.Enroll)
	quests.Delete("/:id/enroll", enrollmentCtrl.Abandon)
	quests.Get("/:id/enrollees", enrollmentCtrl.GetEnrollees)

	// Progress routes (player actions)
	quests.Get("/:questId/progress", progressCtrl.GetProgress)
	quests.Post("/:questId/steps/:stepId/complete", progressCtrl.CompleteStep)

	// Quiz routes (player actions)
	steps := quests.Group("/:questId/steps")
	steps.Get("/:stepId/quiz", quizCtrl.GetQuizQuestions)
	steps.Post("/:stepId/quiz", quizCtrl.SubmitQuiz)

	// User's enrolled quests
	me := api.Group("/me")
	me.Get("/quests", enrollmentCtrl.GetMyQuests)

	// ========================================
	// Admin routes (requires admin role)
	// ========================================
	admin := api.Group("/admin", middleware.RequireAdmin())
	admin.Get("/quests", questCtrl.ListAdmin)

	// Quest management (admin only)
	adminQuests := admin.Group("/quests")
	adminQuests.Post("/", questCtrl.Create)
	adminQuests.Put("/:id", questCtrl.Update)
	adminQuests.Delete("/:id", questCtrl.Delete)
	adminQuests.Put("/:id/publish", questCtrl.Publish)
	adminQuests.Put("/:id/unpublish", questCtrl.Unpublish)

	// Step management (admin only)
	adminSteps := adminQuests.Group("/:questId/steps")
	adminSteps.Get("/", stepCtrl.List)
	adminSteps.Post("/", stepCtrl.Create)
	adminSteps.Put("/:id", stepCtrl.Update)
	adminSteps.Delete("/:id", stepCtrl.Delete)
	adminSteps.Put("/reorder", stepCtrl.Reorder)
}
