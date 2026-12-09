package ws

import (
	"encoding/json"
	"sync"
	"time"

	v3websocket "github.com/gofiber/contrib/v3/websocket"
	"github.com/rs/zerolog/log"
)

// Message represents a WebSocket message
type Message struct {
	Type       string      `json:"type"`
	CampaignID string      `json:"campaign_id,omitempty"`
	SessionID  string      `json:"session_id,omitempty"`
	Position   *Position   `json:"position,omitempty"`
	Data       interface{} `json:"data,omitempty"`
	Timestamp  int64       `json:"timestamp"`
}

// Position represents GPS position
type Position struct {
	Latitude  float64 `json:"lat"`
	Longitude float64 `json:"lng"`
	Accuracy  float64 `json:"accuracy"`
}

// Client represents a WebSocket client connection
type Client struct {
	ID   string
	conn *v3websocket.Conn
	send chan []byte
	hub  *Hub
}

// NewClient creates a new WebSocket client
func NewClient(id string, conn *v3websocket.Conn, hub *Hub) *Client {
	return &Client{
		ID:   id,
		conn: conn,
		send: make(chan []byte, 256),
		hub:  hub,
	}
}

// Register adds a client to the hub
func (h *Hub) Register(client *Client) {
	h.mu.Lock()
	h.clients[client.ID] = client
	h.mu.Unlock()
	log.Info().Str("client_id", client.ID).Int("total", len(h.clients)).Msg("WebSocket client connected")
}

// Unregister removes a client from the hub
func (h *Hub) Unregister(client *Client) {
	h.mu.Lock()
	if _, ok := h.clients[client.ID]; ok {
		delete(h.clients, client.ID)
		close(client.send)
	}
	h.mu.Unlock()
	log.Info().Str("client_id", client.ID).Int("total", len(h.clients)).Msg("WebSocket client disconnected")
}

func (c *Client) ReadPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if v3websocket.IsUnexpectedCloseError(err, v3websocket.CloseGoingAway, v3websocket.CloseNormalClosure) {
				log.Err(err).Msg("WebSocket read error")
			}
			break
		}

		// Process incoming message
		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}

		// Route message to appropriate handler
		c.hub.broadcast <- msg
	}
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			if !ok {
				c.conn.WriteMessage(v3websocket.CloseMessage, []byte{})
				return
			}
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(v3websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(v3websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// Hub manages WebSocket connections
type Hub struct {
	clients    map[string]*Client
	register   chan *Client
	unregister chan *Client
	broadcast  chan Message
	mu         sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[string]*Client),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan Message, 256),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.Register(client)

		case client := <-h.unregister:
			h.Unregister(client)

		case message := <-h.broadcast:
			h.mu.RLock()
			for _, client := range h.clients {
				select {
				case client.send <- mustMarshal(message):
				default:
					close(client.send)
					delete(h.clients, client.ID)
				}
			}
			h.mu.RUnlock()
		}
	}
}

// SendToClient sends a message to a specific client
func (h *Hub) SendToClient(clientID string, message Message) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	client, ok := h.clients[clientID]
	if !ok {
		return
	}

	select {
	case client.send <- mustMarshal(message):
	default:
		h.Unregister(client)
	}
}

// SendToAll sends a message to all connected clients
func (h *Hub) SendToAll(message Message) {
	h.broadcast <- message
}

// BroadcastPosition sends position update to all clients
func (h *Hub) BroadcastPosition(sessionID string, lat, lng, accuracy float64) {
	msg := Message{
		Type:      "position_update",
		SessionID: sessionID,
		Position: &Position{
			Latitude:  lat,
			Longitude: lng,
			Accuracy:  accuracy,
		},
		Timestamp: time.Now().Unix(),
	}
	h.SendToAll(msg)
}

// BroadcastDataReceived sends data received notification
func (h *Hub) BroadcastDataReceived(campaignID string, data interface{}) {
	msg := Message{
		Type:       "data_received",
		CampaignID: campaignID,
		Data:       data,
		Timestamp:  time.Now().Unix(),
	}
	h.SendToAll(msg)
}

// BroadcastGeofenceAlert sends geofence alert
func (h *Hub) BroadcastGeofenceAlert(geofenceID, alertType, sessionName, geofenceName string, distance float64) {
	msg := Message{
		Type:       "geofence_alert",
		CampaignID: geofenceID,
		Data: map[string]interface{}{
			"alert_type":    alertType,
			"session_name":  sessionName,
			"geofence_name": geofenceName,
			"distance":      distance,
			"timestamp":     time.Now().Unix(),
		},
		Timestamp: time.Now().Unix(),
	}
	h.SendToAll(msg)
}

// BroadcastCampaignStats sends campaign statistics update
func (h *Hub) BroadcastCampaignStats(campaignID string, clicks, dataCollected int) {
	msg := Message{
		Type:       "campaign_stats",
		CampaignID: campaignID,
		Data: map[string]interface{}{
			"clicks":         clicks,
			"data_collected": dataCollected,
			"timestamp":      time.Now().Unix(),
		},
		Timestamp: time.Now().Unix(),
	}
	h.SendToAll(msg)
}

// HubSize returns the number of connected clients
func (h *Hub) HubSize() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

func mustMarshal(v interface{}) []byte {
	b, _ := json.Marshal(v)
	return b
}
