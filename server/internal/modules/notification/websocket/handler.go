package websocket

import (
	"quester/internal/shared/jwt"
	"quester/internal/shared/logger"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
	"github.com/google/uuid"
)

// Handler returns the WebSocket upgrade handler
func Handler(hub *Hub) fiber.Handler {
	return websocket.New(func(c *websocket.Conn) {
		// Get tenant and user from query params (set during upgrade)
		tenantIDStr := c.Query("tenant_id")
		userIDStr := c.Query("user_id")

		tenantID, err := uuid.Parse(tenantIDStr)
		if err != nil {
			logger.Error("Invalid tenant_id in WebSocket", err)
			c.Close()
			return
		}

		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			logger.Error("Invalid user_id in WebSocket", err)
			c.Close()
			return
		}

		// Create client
		client := NewClient(hub, c, tenantID, userID)

		// Register with hub
		hub.register <- client

		// Start pumps
		go client.WritePump()
		client.ReadPump()
	})
}

// UpgradeMiddleware validates JWT and extracts tenant/user before upgrade
func UpgradeMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Check if this is a WebSocket upgrade request
		if !websocket.IsWebSocketUpgrade(c) {
			return fiber.ErrUpgradeRequired
		}

		// Get token from query param
		token := c.Query("token")
		if token == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "Missing token")
		}

		// Validate JWT
		claims, err := jwt.ValidateToken(token)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "Invalid token")
		}

		// Get tenant from header or query
		tenantIDStr := c.Get("X-Tenant-ID")
		if tenantIDStr == "" {
			tenantIDStr = c.Query("tenant_id")
		}

		tenantID, err := uuid.Parse(tenantIDStr)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid tenant ID")
		}

		// Pass tenant and user to WebSocket handler via query params
		c.Request().URI().QueryArgs().Set("tenant_id", tenantID.String())
		c.Request().URI().QueryArgs().Set("user_id", claims.UserID.String())

		return c.Next()
	}
}
