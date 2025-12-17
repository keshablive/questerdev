package websocket

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"quester/internal/shared/logger"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	// RedisChannel for cross-instance notifications
	RedisChannel = "notifications:toast"
	// BatchWindow for debouncing similar notifications
	BatchWindow = 5 * time.Second
)

// Message represents a WebSocket message
type Message struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

// ToastPayload represents toast notification payload
type ToastPayload struct {
	ID       string                 `json:"id"`
	Type     string                 `json:"type"`
	Title    string                 `json:"title"`
	Body     string                 `json:"body"`
	Icon     string                 `json:"icon,omitempty"`
	Data     map[string]interface{} `json:"data,omitempty"`
	TenantID string                 `json:"tenant_id"`
	UserID   string                 `json:"user_id"`
}

// Hub maintains the set of active clients and broadcasts messages
type Hub struct {
	// Registered clients by tenant+user key
	clients map[string]map[*Client]bool
	mu      sync.RWMutex

	// Register requests from clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Redis client for cross-instance messaging
	redisClient *redis.Client

	// Batching for similar notifications
	batchMu     sync.Mutex
	batchBuffer map[string]*batchEntry
}

type batchEntry struct {
	count     int
	firstTime time.Time
	lastToast ToastPayload
	timer     *time.Timer
}

// NewHub creates a new Hub
func NewHub(redisClient *redis.Client) *Hub {
	return &Hub{
		clients:     make(map[string]map[*Client]bool),
		register:    make(chan *Client),
		unregister:  make(chan *Client),
		redisClient: redisClient,
		batchBuffer: make(map[string]*batchEntry),
	}
}

// Run starts the hub
func (h *Hub) Run() {
	// Start Redis subscriber if available
	if h.redisClient != nil {
		go h.subscribeToRedis()
	}

	for {
		select {
		case client := <-h.register:
			h.registerClient(client)
		case client := <-h.unregister:
			h.unregisterClient(client)
		}
	}
}

// clientKey generates a unique key for tenant+user
func clientKey(tenantID, userID uuid.UUID) string {
	return tenantID.String() + ":" + userID.String()
}

func (h *Hub) registerClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	key := clientKey(client.TenantID, client.UserID)
	if h.clients[key] == nil {
		h.clients[key] = make(map[*Client]bool)
	}
	h.clients[key][client] = true

	logger.Debug("WebSocket client registered",
		logger.F("user_id", client.UserID.String()),
		logger.F("tenant_id", client.TenantID.String()),
	)
}

func (h *Hub) unregisterClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	key := clientKey(client.TenantID, client.UserID)
	if clients, ok := h.clients[key]; ok {
		if _, ok := clients[client]; ok {
			delete(clients, client)
			close(client.send)
			if len(clients) == 0 {
				delete(h.clients, key)
			}
		}
	}

	logger.Debug("WebSocket client unregistered",
		logger.F("user_id", client.UserID.String()),
	)
}

// SendToast sends a toast notification to a specific user
func (h *Hub) SendToast(ctx context.Context, tenantID, userID uuid.UUID, toast ToastPayload) {
	toast.TenantID = tenantID.String()
	toast.UserID = userID.String()
	toast.ID = uuid.New().String()

	// Check for batching
	h.batchMu.Lock()
	batchKey := toast.TenantID + ":" + toast.UserID + ":" + toast.Type
	entry, exists := h.batchBuffer[batchKey]

	if exists && time.Since(entry.firstTime) < BatchWindow {
		// Batch this toast
		entry.count++
		entry.lastToast = toast
		h.batchMu.Unlock()
		return
	}

	// Start new batch
	h.batchBuffer[batchKey] = &batchEntry{
		count:     1,
		firstTime: time.Now(),
		lastToast: toast,
	}
	h.batchMu.Unlock()

	// Set timer to send batched toast
	go func() {
		time.Sleep(BatchWindow)
		h.flushBatch(batchKey)
	}()
}

func (h *Hub) flushBatch(batchKey string) {
	h.batchMu.Lock()
	entry, exists := h.batchBuffer[batchKey]
	if !exists {
		h.batchMu.Unlock()
		return
	}
	delete(h.batchBuffer, batchKey)
	h.batchMu.Unlock()

	toast := entry.lastToast
	if entry.count > 1 {
		// Modify toast for batching
		toast.Title = h.formatBatchTitle(toast.Type, entry.count)
		toast.Body = h.formatBatchBody(toast.Type, entry.count)
	}

	h.broadcastToUser(toast)
}

func (h *Hub) formatBatchTitle(toastType string, count int) string {
	switch toastType {
	case "xp_gained":
		return "XP Gained!"
	case "level_up":
		return "Level Up!"
	case "badge_unlocked":
		return "Badges Earned!"
	default:
		return "Notification"
	}
}

func (h *Hub) formatBatchBody(toastType string, count int) string {
	switch toastType {
	case "xp_gained":
		return "You earned XP from multiple actions"
	case "badge_unlocked":
		return "You unlocked multiple badges!"
	default:
		return "You have new notifications"
	}
}

func (h *Hub) broadcastToUser(toast ToastPayload) {
	// Publish to Redis for cross-instance delivery
	if h.redisClient != nil {
		data, _ := json.Marshal(toast)
		h.redisClient.Publish(context.Background(), RedisChannel, data)
		return
	}

	// Local delivery only
	h.deliverToUser(toast)
}

func (h *Hub) deliverToUser(toast ToastPayload) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	key := toast.TenantID + ":" + toast.UserID
	clients, ok := h.clients[key]
	if !ok {
		return
	}

	message := Message{
		Type:    "toast",
		Payload: toast,
	}
	data, _ := json.Marshal(message)

	for client := range clients {
		select {
		case client.send <- data:
		default:
			// Client buffer full, skip
		}
	}
}

func (h *Hub) subscribeToRedis() {
	ctx := context.Background()
	pubsub := h.redisClient.Subscribe(ctx, RedisChannel)
	defer pubsub.Close()

	ch := pubsub.Channel()
	for msg := range ch {
		var toast ToastPayload
		if err := json.Unmarshal([]byte(msg.Payload), &toast); err != nil {
			continue
		}
		h.deliverToUser(toast)
	}
}

// GetConnectedClients returns the number of connected clients
func (h *Hub) GetConnectedClients() int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	count := 0
	for _, clients := range h.clients {
		count += len(clients)
	}
	return count
}
