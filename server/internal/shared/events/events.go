package events

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"quester/internal/shared/logger"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// Event represents a domain event
type Event struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	TenantID  uuid.UUID `json:"tenant_id"`
	Payload   any       `json:"payload"`
	Timestamp time.Time `json:"timestamp"`
}

// Handler is a function that handles an event
type Handler func(event Event)

// EventBus manages event publishing and subscribing
type EventBus struct {
	client   *redis.Client
	handlers map[string][]Handler
	mu       sync.RWMutex
}

var (
	defaultBus *EventBus
	once       sync.Once
)

// NewEventBus creates a new event bus
func NewEventBus(client *redis.Client) *EventBus {
	return &EventBus{
		client:   client,
		handlers: make(map[string][]Handler),
	}
}

// Init initializes the event bus with a Redis client
func Init(client *redis.Client) *EventBus {
	once.Do(func() {
		defaultBus = &EventBus{
			client:   client,
			handlers: make(map[string][]Handler),
		}
	})
	return defaultBus
}

// GetBus returns the default event bus
func GetBus() *EventBus {
	return defaultBus
}

// Publish publishes an event to Redis
func Publish(ctx context.Context, eventType string, tenantID uuid.UUID, payload any) error {
	if defaultBus == nil {
		return fmt.Errorf("event bus not initialized")
	}
	return defaultBus.Publish(ctx, eventType, tenantID, payload)
}

// Publish publishes an event
func (eb *EventBus) Publish(ctx context.Context, eventType string, tenantID uuid.UUID, payload any) error {
	event := Event{
		ID:        uuid.New().String(),
		Type:      eventType,
		TenantID:  tenantID,
		Payload:   payload,
		Timestamp: time.Now().UTC(),
	}

	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	// Publish to Redis
	if eb.client != nil {
		if err := eb.client.Publish(ctx, eventType, data).Err(); err != nil {
			logger.Error("Failed to publish event to Redis", err,
				logger.F("event_type", eventType),
				logger.F("tenant_id", tenantID.String()),
			)
			// Fall through to local handlers
		}
	}

	// Also dispatch to local handlers
	eb.dispatchLocal(event)

	logger.Info("Event published",
		logger.F("event_type", eventType),
		logger.F("event_id", event.ID),
	)

	return nil
}

// Subscribe subscribes to an event type
func Subscribe(eventType string, handler Handler) {
	if defaultBus == nil {
		return
	}
	defaultBus.Subscribe(eventType, handler)
}

// Subscribe registers a handler for an event type
func (eb *EventBus) Subscribe(eventType string, handler Handler) {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	eb.handlers[eventType] = append(eb.handlers[eventType], handler)

	// Start Redis subscription if client is available
	if eb.client != nil {
		go eb.startRedisSubscription(eventType)
	}
}

// startRedisSubscription starts listening for Redis pub/sub messages
func (eb *EventBus) startRedisSubscription(eventType string) {
	ctx := context.Background()
	pubsub := eb.client.Subscribe(ctx, eventType)
	defer pubsub.Close()

	ch := pubsub.Channel()
	for msg := range ch {
		var event Event
		if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
			logger.Error("Failed to unmarshal event", err,
				logger.F("event_type", eventType),
			)
			continue
		}

		eb.dispatchLocal(event)
	}
}

// dispatchLocal dispatches event to local handlers
func (eb *EventBus) dispatchLocal(event Event) {
	eb.mu.RLock()
	handlers := eb.handlers[event.Type]
	eb.mu.RUnlock()

	for _, handler := range handlers {
		go func(h Handler) {
			defer func() {
				if r := recover(); r != nil {
					logger.Error("Handler panic recovered", nil,
						logger.F("event_type", event.Type),
						logger.F("panic", fmt.Sprintf("%v", r)),
					)
				}
			}()
			h(event)
		}(handler)
	}
}

// Common event types
const (
	// User events
	EventUserCreated = "user.created"
	EventUserUpdated = "user.updated"
	EventUserDeleted = "user.deleted"

	// Quest events
	EventQuestCreated   = "quest.created"
	EventQuestCompleted = "quest.completed"
	EventStepCompleted  = "quest.step.completed"
	EventQuestEnrolled  = "quest.enrolled"
	EventQuestAbandoned = "quest.abandoned"

	// Gamification events
	EventXPGained      = "xp.gained"
	EventLevelUp       = "level.up"
	EventBadgeUnlocked = "badge.unlocked"

	// Social events
	EventPostCreated    = "post.created"
	EventCommentCreated = "comment.created"
	EventLikeAdded      = "like.added"

	// LMS events
	EventLessonCompleted  = "lesson.completed"
	EventCourseCompleted  = "course.completed"
	EventAssessmentPassed = "assessment.passed"
	EventCourseEnrolled   = "course.enrolled"

	// Streaming events
	EventStreamStarted   = "stream.started"
	EventStreamScheduled = "stream.scheduled"
	EventStreamHeartbeat = "stream.heartbeat"
	EventVODPublished    = "vod.published"

	// Marketplace events
	EventProductListed  = "product.listed"
	EventOrderPlaced    = "order.placed"
	EventOrderCompleted = "order.completed"
	EventListingCreated = "listing.created"

	// Messaging events
	EventMessageSent = "message.sent"
)
