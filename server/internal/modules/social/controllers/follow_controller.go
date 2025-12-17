package controllers

import (
	"strconv"

	"quester/internal/modules/social/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// FollowController handles follow HTTP requests
type FollowController struct {
	followService *services.FollowService
}

// NewFollowController creates a new follow controller
func NewFollowController(followService *services.FollowService) *FollowController {
	return &FollowController{followService: followService}
}

// Follow follows a user
func (ctrl *FollowController) Follow(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	if err := ctrl.followService.Follow(c.Context(), tenant.TenantID, tenant.UserID, userID); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}

// Unfollow unfollows a user
func (ctrl *FollowController) Unfollow(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	if err := ctrl.followService.Unfollow(c.Context(), tenant.TenantID, tenant.UserID, userID); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}

// GetFollowers returns followers of a user
func (ctrl *FollowController) GetFollowers(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	followers, total, err := ctrl.followService.GetFollowers(c.Context(), tenant.TenantID, userID, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, followers, fiber.Map{
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}

// GetFollowing returns users that a user follows
func (ctrl *FollowController) GetFollowing(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	following, total, err := ctrl.followService.GetFollowing(c.Context(), tenant.TenantID, userID, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, following, fiber.Map{
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}

// GetCounts returns follower/following counts
func (ctrl *FollowController) GetCounts(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	counts, err := ctrl.followService.GetCounts(c.Context(), tenant.TenantID, userID)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, counts)
}
