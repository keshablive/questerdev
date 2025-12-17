package controllers

import (
	"strconv"

	"quester/internal/modules/social/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// PostController handles post HTTP requests
type PostController struct {
	postService *services.PostService
}

// NewPostController creates a new post controller
func NewPostController(postService *services.PostService) *PostController {
	return &PostController{postService: postService}
}

// GetFeed returns the user's feed
func (ctrl *PostController) GetFeed(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	posts, total, err := ctrl.postService.GetFeed(c.Context(), tenant.TenantID, tenant.UserID, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, posts, fiber.Map{
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}

// Create creates a new post
func (ctrl *PostController) Create(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	var input services.CreatePostInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	post, err := ctrl.postService.Create(c.Context(), tenant.TenantID, tenant.UserID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Created(c, post)
}

// GetByID returns a post by ID
func (ctrl *PostController) GetByID(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	postID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid post ID")
	}

	post, err := ctrl.postService.GetByID(c.Context(), tenant.TenantID, postID, tenant.UserID)
	if err != nil {
		return response.NotFound(c, err.Error())
	}

	return response.Success(c, post)
}

// GetByUser returns posts by a user
func (ctrl *PostController) GetByUser(c *fiber.Ctx) error {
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

	posts, total, err := ctrl.postService.GetByUser(c.Context(), tenant.TenantID, userID, tenant.UserID, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, posts, fiber.Map{
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}

// Update updates a post
func (ctrl *PostController) Update(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	postID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid post ID")
	}

	var input services.UpdatePostInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	post, err := ctrl.postService.Update(c.Context(), tenant.TenantID, postID, tenant.UserID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, post)
}

// Delete deletes a post
func (ctrl *PostController) Delete(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	postID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid post ID")
	}

	if err := ctrl.postService.Delete(c.Context(), tenant.TenantID, postID, tenant.UserID); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}

// Hide hides a post (admin)
func (ctrl *PostController) Hide(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	postID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid post ID")
	}

	if err := ctrl.postService.Hide(c.Context(), tenant.TenantID, postID); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}
