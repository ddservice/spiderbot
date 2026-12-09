package handlers

import (
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"
	"spider-bot/internal/ws"

	"github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
)

// WebSocketHandler handles WebSocket connections
type WebSocketHandler struct {
	hub                 *ws.Hub
	notificationService *services.NotificationService
}

func NewWebSocketHandler(hub *ws.Hub, notificationService *services.NotificationService) *WebSocketHandler {
	return &WebSocketHandler{hub: hub, notificationService: notificationService}
}

func (h *WebSocketHandler) HandleWebSocket(c fiber.Ctx) error {
	// middleware.Auth stores the identity in the request context, not in Locals.
	id := middleware.GetUserID(c)
	if id == "" {
		c.Status(401).SendString("Unauthorized")
		return nil
	}
	handler := websocket.New(func(conn *websocket.Conn) {
		client := ws.NewClient(id, conn, h.hub)
		h.hub.Register(client)
		go client.ReadPump()
		go client.WritePump()
	})
	return handler(c)
}

// stringPtrVal safely dereferences a *string, returning empty string if nil
func stringPtrVal(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
