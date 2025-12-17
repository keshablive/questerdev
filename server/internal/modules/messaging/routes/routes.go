package routes

import (
	"quester/internal/modules/messaging/controllers"

	"github.com/gofiber/fiber/v2"
)

// Register registers all messaging module routes
func Register(
	app *fiber.App,
	authMiddleware fiber.Handler,
	conversationController *controllers.ConversationController,
	messageController *controllers.MessageController,
) {
	messaging := app.Group("/api/v1/messaging", authMiddleware)

	// ========================================
	// Conversations
	// ========================================
	conversations := messaging.Group("/conversations")
	conversations.Get("/", conversationController.List)
	conversations.Post("/direct", conversationController.CreateDirect)
	conversations.Post("/group", conversationController.CreateGroup)
	conversations.Get("/:id", conversationController.GetByID)
	conversations.Post("/:id/read", conversationController.MarkAsRead)
	conversations.Post("/:id/participants", conversationController.AddParticipants)
	conversations.Delete("/:id/leave", conversationController.LeaveGroup)

	// ========================================
	// Messages
	// ========================================
	messages := messaging.Group("/messages")
	messages.Get("/search", messageController.Search)
	messages.Put("/:id", messageController.Edit)
	messages.Delete("/:id", messageController.Delete)

	// Nested under conversations
	conversations.Get("/:conversationId/messages", messageController.List)
	conversations.Post("/:conversationId/messages", messageController.Send)
}
