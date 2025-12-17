package controllers

import (
	"strconv"

	"quester/internal/modules/streaming/services"
	"quester/internal/shared/middleware"
	"quester/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// StreamController handles stream HTTP requests
type StreamController struct {
	streamService *services.StreamService
}

// NewStreamController creates a new stream controller
func NewStreamController(streamService *services.StreamService) *StreamController {
	return &StreamController{streamService: streamService}
}

// ApplyStreamer applies to become a streamer
func (ctrl *StreamController) ApplyStreamer(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	var input services.ApplyStreamerInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	result, err := ctrl.streamService.ApplyStreamer(c.Context(), tenant.TenantID, tenant.UserID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Created(c, result)
}

// GetStreamerStatus returns streamer status
func (ctrl *StreamController) GetStreamerStatus(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	result, err := ctrl.streamService.GetStreamerStatus(c.Context(), tenant.TenantID, tenant.UserID)
	if err != nil {
		return response.Error(c, err)
	}

	if result == nil {
		return response.Success(c, fiber.Map{"status": "not_applied"})
	}

	return response.Success(c, result)
}

// Create creates a new stream
func (ctrl *StreamController) Create(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	var input services.CreateStreamInput
	if err := c.BodyParser(&input); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	result, err := ctrl.streamService.Create(c.Context(), tenant.TenantID, tenant.UserID, &input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Created(c, result)
}

// GetByID returns a stream by ID
func (ctrl *StreamController) GetByID(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	streamID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid stream ID")
	}

	result, err := ctrl.streamService.GetByID(c.Context(), tenant.TenantID, streamID)
	if err != nil {
		return response.NotFound(c, err.Error())
	}

	return response.Success(c, result)
}

// ListLive returns live streams
func (ctrl *StreamController) ListLive(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	streams, total, err := ctrl.streamService.ListLive(c.Context(), tenant.TenantID, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, streams, fiber.Map{
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}

// ListScheduled returns scheduled streams
func (ctrl *StreamController) ListScheduled(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	streams, total, err := ctrl.streamService.ListScheduled(c.Context(), tenant.TenantID, page, pageSize)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, streams, fiber.Map{
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	})
}

// EndStream ends a stream
func (ctrl *StreamController) EndStream(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	streamID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid stream ID")
	}

	if err := ctrl.streamService.EndStream(c.Context(), tenant.TenantID, streamID, tenant.UserID); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.NoContent(c)
}

// SendHeartbeat sends a heartbeat for a stream
func (ctrl *StreamController) SendHeartbeat(c *fiber.Ctx) error {
	tenant := middleware.GetTenant(c)
	if tenant == nil {
		return response.BadRequest(c, "Tenant context not found")
	}
	streamID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid stream ID")
	}

	if err := ctrl.streamService.SendHeartbeat(c.Context(), tenant.TenantID, tenant.UserID, streamID); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, fiber.Map{"status": "ok"})
}

// RTMPWebhook handles RTMP server webhooks
func (ctrl *StreamController) RTMPWebhook(c *fiber.Ctx) error {
	streamKey := c.Query("key")
	if streamKey == "" {
		return response.BadRequest(c, "Missing stream key")
	}

	action := c.Query("action")
	switch action {
	case "publish":
		if err := ctrl.streamService.StartStream(c.Context(), streamKey); err != nil {
			return response.BadRequest(c, err.Error())
		}
	}

	return response.Success(c, fiber.Map{"status": "ok"})
}
