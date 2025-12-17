package controllers

import (
	"strconv"

	"quester/internal/modules/social/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// CommentController handles comment HTTP requests
type CommentController struct {
	commentService *services.CommentService
}

// NewCommentController creates a new comment controller
func NewCommentController(commentService *services.CommentService) *CommentController {
	return &CommentController{commentService: commentService}
}

// Create creates a new comment
func (ctrl *CommentController) Create(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	postID, err := uuid.Parse(c.Params("postId"))
	if err != nil {
		return response.BadRequest(c, "Invalid post ID")
	}

	var input services.CreateCommentInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	comment, err := ctrl.commentService.Create(c.Context(), tenant.TenantID, tenant.UserID, postID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Created(c, comment)
}

// ListByPost returns comments for a post
func (ctrl *CommentController) ListByPost(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	postID, err := uuid.Parse(c.Params("postId"))
	if err != nil {
		return response.BadRequest(c, "Invalid post ID")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	comments, total, err := ctrl.commentService.ListByPost(c.Context(), tenant.TenantID, postID, tenant.UserID, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, comments, fiber.Map{
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}

// Update updates a comment
func (ctrl *CommentController) Update(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	commentID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid comment ID")
	}

	var input services.UpdateCommentInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	comment, err := ctrl.commentService.Update(c.Context(), tenant.TenantID, commentID, tenant.UserID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, comment)
}

// Delete deletes a comment
func (ctrl *CommentController) Delete(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	commentID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid comment ID")
	}

	if err := ctrl.commentService.Delete(c.Context(), tenant.TenantID, commentID, tenant.UserID); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}

// Hide hides a comment (admin)
func (ctrl *CommentController) Hide(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	commentID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid comment ID")
	}

	if err := ctrl.commentService.Hide(c.Context(), tenant.TenantID, commentID); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}
