package controllers

import (
	"quester/internal/modules/social/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// LikeController handles like HTTP requests
type LikeController struct {
	likeService *services.LikeService
}

// NewLikeController creates a new like controller
func NewLikeController(likeService *services.LikeService) *LikeController {
	return &LikeController{likeService: likeService}
}

// TogglePostLike toggles a like on a post
func (ctrl *LikeController) TogglePostLike(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	postID, err := uuid.Parse(c.Params("postId"))
	if err != nil {
		return response.BadRequest(c, "Invalid post ID")
	}

	result, err := ctrl.likeService.TogglePostLike(c.Context(), tenant.TenantID, tenant.UserID, postID)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, result)
}

// ToggleCommentLike toggles a like on a comment
func (ctrl *LikeController) ToggleCommentLike(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	commentID, err := uuid.Parse(c.Params("commentId"))
	if err != nil {
		return response.BadRequest(c, "Invalid comment ID")
	}

	result, err := ctrl.likeService.ToggleCommentLike(c.Context(), tenant.TenantID, tenant.UserID, commentID)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, result)
}
