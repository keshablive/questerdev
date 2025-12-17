package controllers

import (
	"strconv"

	"quester/internal/modules/streaming/repositories"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// AdminController handles streaming admin HTTP requests
type AdminController struct {
	streamerRepo *repositories.StreamerRepository
}

// NewAdminController creates a new admin controller
func NewAdminController(streamerRepo *repositories.StreamerRepository) *AdminController {
	return &AdminController{streamerRepo: streamerRepo}
}

// ListPendingStreamers lists pending streamer applications
func (ctrl *AdminController) ListPendingStreamers(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	streamers, total, err := ctrl.streamerRepo.ListPending(c.Context(), tenant.TenantID, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, streamers, fiber.Map{
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}

// ApproveStreamer approves a streamer application
func (ctrl *AdminController) ApproveStreamer(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	if err := ctrl.streamerRepo.Approve(c.Context(), tenant.TenantID, userID); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}

// RejectStreamer rejects a streamer application
func (ctrl *AdminController) RejectStreamer(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	if err := ctrl.streamerRepo.Reject(c.Context(), tenant.TenantID, userID); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}
