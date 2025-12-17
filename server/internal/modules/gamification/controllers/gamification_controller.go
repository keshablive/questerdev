package controllers

import (
	"quester/internal/modules/gamification/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// GamificationController handles gamification HTTP endpoints
type GamificationController struct {
	xpService          *services.XPService
	levelService       *services.LevelService
	badgeService       *services.BadgeService
	leaderboardService *services.LeaderboardService
}

// NewGamificationController creates a new gamification controller
func NewGamificationController(
	xpService *services.XPService,
	levelService *services.LevelService,
	badgeService *services.BadgeService,
	leaderboardService *services.LeaderboardService,
) *GamificationController {
	return &GamificationController{
		xpService:          xpService,
		levelService:       levelService,
		badgeService:       badgeService,
		leaderboardService: leaderboardService,
	}
}

// GetMyXP handles GET /api/v1/me/xp
func (ctrl *GamificationController) GetMyXP(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	claims := middleware.GetClaims(c)
	if claims == nil {
		return response.Unauthorized(c, "Authentication required")
	}

	summary, err := ctrl.xpService.GetSummary(c.Context(), tenant.TenantID, claims.UserID)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, summary)
}

// GetXPHistory handles GET /api/v1/me/xp/history
func (ctrl *GamificationController) GetXPHistory(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	claims := middleware.GetClaims(c)
	if claims == nil {
		return response.Unauthorized(c, "Authentication required")
	}

	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)

	transactions, total, err := ctrl.xpService.GetHistory(c.Context(), tenant.TenantID, claims.UserID, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, transactions, response.NewPagination(page, pageSize, total))
}

// GetMyLevel handles GET /api/v1/me/level
func (ctrl *GamificationController) GetMyLevel(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	claims := middleware.GetClaims(c)
	if claims == nil {
		return response.Unauthorized(c, "Authentication required")
	}

	level, err := ctrl.levelService.GetLevel(c.Context(), tenant.TenantID, claims.UserID)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, level)
}

// GetThresholds handles GET /api/v1/levels/thresholds
func (ctrl *GamificationController) GetThresholds(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	thresholds, err := ctrl.levelService.GetThresholds(c.Context(), tenant.TenantID)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, thresholds)
}

// ListBadges handles GET /api/v1/badges
func (ctrl *GamificationController) ListBadges(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	badges, err := ctrl.badgeService.List(c.Context(), tenant.TenantID)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, badges)
}

// GetMyBadges handles GET /api/v1/me/badges
func (ctrl *GamificationController) GetMyBadges(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	claims := middleware.GetClaims(c)
	if claims == nil {
		return response.Unauthorized(c, "Authentication required")
	}

	badges, err := ctrl.badgeService.GetUserBadges(c.Context(), tenant.TenantID, claims.UserID)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, badges)
}

// GetGlobalLeaderboard handles GET /api/v1/leaderboards/global
func (ctrl *GamificationController) GetGlobalLeaderboard(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	limit := c.QueryInt("limit", 100)
	if limit > 1000 {
		limit = 1000
	}

	leaderboard, err := ctrl.leaderboardService.GetGlobal(c.Context(), tenant.TenantID, limit)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, leaderboard)
}

// GetWeeklyLeaderboard handles GET /api/v1/leaderboards/weekly
func (ctrl *GamificationController) GetWeeklyLeaderboard(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	limit := c.QueryInt("limit", 100)
	if limit > 1000 {
		limit = 1000
	}

	leaderboard, err := ctrl.leaderboardService.GetWeekly(c.Context(), tenant.TenantID, limit)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, leaderboard)
}

// GetMonthlyLeaderboard handles GET /api/v1/leaderboards/monthly
func (ctrl *GamificationController) GetMonthlyLeaderboard(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	limit := c.QueryInt("limit", 100)
	if limit > 1000 {
		limit = 1000
	}

	leaderboard, err := ctrl.leaderboardService.GetMonthly(c.Context(), tenant.TenantID, limit)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, leaderboard)
}

// GetMyRank handles GET /api/v1/me/rank
func (ctrl *GamificationController) GetMyRank(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil || tenant.TenantID == uuid.Nil {
		return response.BadRequest(c, "Tenant ID is required")
	}

	claims := middleware.GetClaims(c)
	if claims == nil {
		return response.Unauthorized(c, "Authentication required")
	}

	ranks, err := ctrl.leaderboardService.GetUserRanks(c.Context(), tenant.TenantID, claims.UserID)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, ranks)
}
