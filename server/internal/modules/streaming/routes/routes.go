package routes

import (
	"quester/internal/modules/streaming/controllers"
	"quester/internal/shared/middleware"

	"github.com/gofiber/fiber/v2"
)

// Register registers all streaming module routes
func Register(
	app *fiber.App,
	authMiddleware fiber.Handler,
	streamController *controllers.StreamController,
	vodController *controllers.VODController,
	reportController *controllers.ReportController,
	adminController *controllers.AdminController,
) {
	streaming := app.Group("/api/v1/streaming")

	// ========================================
	// Streamer Application
	// ========================================
	streamer := streaming.Group("/streamer", authMiddleware)
	streamer.Post("/apply", streamController.ApplyStreamer)
	streamer.Get("/status", streamController.GetStreamerStatus)

	// ========================================
	// Streams
	// ========================================
	streams := streaming.Group("/streams", authMiddleware)
	streams.Get("/live", streamController.ListLive)
	streams.Get("/scheduled", streamController.ListScheduled)
	streams.Post("/", streamController.Create)
	streams.Get("/:id", streamController.GetByID)
	streams.Post("/:id/end", streamController.EndStream)
	streams.Post("/:id/heartbeat", streamController.SendHeartbeat)

	// ========================================
	// VODs
	// ========================================
	vods := streaming.Group("/vods", authMiddleware)
	vods.Get("/", vodController.List)
	vods.Post("/", vodController.Create)
	vods.Get("/:id", vodController.GetByID)
	vods.Put("/:id", vodController.Update)
	vods.Delete("/:id", vodController.Delete)
	vods.Post("/:id/comments", vodController.AddComment)
	vods.Get("/:id/comments", vodController.GetComments)

	// ========================================
	// Reports
	// ========================================
	reports := streaming.Group("/reports", authMiddleware)
	reports.Post("/", reportController.Create)

	// ========================================
	// Admin (requires admin role)
	// ========================================
	admin := streaming.Group("/admin", authMiddleware, middleware.RequireAdmin())
	admin.Get("/streamers/pending", adminController.ListPendingStreamers)
	admin.Post("/streamers/:userId/approve", adminController.ApproveStreamer)
	admin.Post("/streamers/:userId/reject", adminController.RejectStreamer)

	// ========================================
	// RTMP Webhooks (rate limited, for internal use)
	// ========================================
	webhooks := streaming.Group("/webhooks", middleware.WebhookRateLimit())
	webhooks.Post("/rtmp", streamController.RTMPWebhook)
}
