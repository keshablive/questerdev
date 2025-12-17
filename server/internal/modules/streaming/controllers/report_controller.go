package controllers

import (
	"quester/internal/modules/streaming/services"
	"quester/internal/shared/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ReportController handles report endpoints
type ReportController struct {
	reportService *services.ReportService
}

// NewReportController creates a new report controller
func NewReportController(reportService *services.ReportService) *ReportController {
	return &ReportController{reportService: reportService}
}

// Create handles reporting content
func (c *ReportController) Create(ctx *fiber.Ctx) error {
	tenant := middleware.GetTenant(ctx)
	if tenant == nil {
		return fiber.NewError(fiber.StatusBadRequest, "Tenant context not found")
	}
	tenantID := tenant.TenantID
	userID := tenant.UserID

	var input services.CreateReportInput
	if err := ctx.BodyParser(&input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid input")
	}

	// Basic validation (should use validator)
	if input.TargetID == uuid.Nil || input.Reason == "" {
		return fiber.NewError(fiber.StatusBadRequest, "target_id and reason are required")
	}

	report, err := c.reportService.CreateReport(ctx.Context(), tenantID, userID, &input)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    report,
	})
}
