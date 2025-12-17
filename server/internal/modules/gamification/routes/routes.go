package routes

import (
	"quester/internal/modules/gamification/controllers"
	"quester/internal/shared/middleware"

	"github.com/gofiber/fiber/v2"
)

// Register registers all gamification module routes
func Register(
	router fiber.Router,
	authMiddleware fiber.Handler,
	gamificationCtrl *controllers.GamificationController,
	adminCtrl *controllers.AdminController,
) {
	// All routes require authentication
	api := router.Group("/api/v1", middleware.ExtractTenant(), authMiddleware)

	// XP routes
	me := api.Group("/me")
	me.Get("/xp", gamificationCtrl.GetMyXP)
	me.Get("/xp/history", gamificationCtrl.GetXPHistory)
	me.Get("/level", gamificationCtrl.GetMyLevel)
	me.Get("/badges", gamificationCtrl.GetMyBadges)
	me.Get("/rank", gamificationCtrl.GetMyRank)

	// Level thresholds
	api.Get("/levels/thresholds", gamificationCtrl.GetThresholds)

	// Badge routes
	api.Get("/badges", gamificationCtrl.ListBadges)

	// Leaderboard routes
	leaderboards := api.Group("/leaderboards")
	leaderboards.Get("/global", gamificationCtrl.GetGlobalLeaderboard)
	leaderboards.Get("/weekly", gamificationCtrl.GetWeeklyLeaderboard)
	leaderboards.Get("/monthly", gamificationCtrl.GetMonthlyLeaderboard)

	// Admin routes (requires admin role)
	admin := api.Group("/admin", middleware.RequireAdmin())
	admin.Post("/xp/award", adminCtrl.AwardXP)
	admin.Post("/badges", adminCtrl.CreateBadge)
	admin.Put("/badges/:id", adminCtrl.UpdateBadge)
	admin.Post("/badges/:id/award", adminCtrl.AwardBadge)
}
