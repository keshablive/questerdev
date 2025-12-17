package subscribers

import (
	"context"
	"encoding/json"
	"strconv"

	"quester/internal/modules/notification/models"
	"quester/internal/modules/notification/services"
	"quester/internal/modules/notification/websocket"
	"quester/internal/shared/events"
	"quester/internal/shared/logger"

	"github.com/google/uuid"
)

// NotificationSubscriber handles events from other modules
type NotificationSubscriber struct {
	notificationService *services.NotificationService
	hub                 *websocket.Hub
}

// NewNotificationSubscriber creates a new notification subscriber
func NewNotificationSubscriber(
	notificationService *services.NotificationService,
	hub *websocket.Hub,
) *NotificationSubscriber {
	return &NotificationSubscriber{
		notificationService: notificationService,
		hub:                 hub,
	}
}

// Subscribe registers all event handlers
func (s *NotificationSubscriber) Subscribe(eventBus *events.EventBus) {
	if eventBus == nil {
		logger.Info("Event bus is nil, skipping notification subscriptions")
		return
	}

	eventBus.Subscribe(events.EventXPGained, s.handleXPGained)
	eventBus.Subscribe(events.EventLevelUp, s.handleLevelUp)
	eventBus.Subscribe(events.EventBadgeUnlocked, s.handleBadgeUnlocked)

	// Subscribe to LMS events
	eventBus.Subscribe(events.EventLessonCompleted, s.handleLessonCompleted)
	eventBus.Subscribe(events.EventCourseCompleted, s.handleCourseCompleted)
	eventBus.Subscribe(events.EventAssessmentPassed, s.handleAssessmentPassed)

	// Subscribe to Streaming events
	eventBus.Subscribe(events.EventStreamScheduled, s.handleStreamScheduled)

	// Subscribe to Marketplace events
	eventBus.Subscribe(events.EventOrderCompleted, s.handleOrderCompleted)

	// Subscribe to Messaging events
	eventBus.Subscribe(events.EventMessageSent, s.handleMessageSent)

	// Subscribe to Quest events
	eventBus.Subscribe(events.EventQuestEnrolled, s.handleQuestEnrolled)
	eventBus.Subscribe(events.EventStepCompleted, s.handleStepCompleted)
	eventBus.Subscribe(events.EventQuestCompleted, s.handleQuestCompleted)

	logger.Info("Notification subscribers registered",
		logger.F("events", []string{
			events.EventXPGained, events.EventLevelUp, events.EventBadgeUnlocked,
			events.EventLessonCompleted, events.EventCourseCompleted, events.EventAssessmentPassed,
			events.EventStreamScheduled, events.EventOrderCompleted, events.EventMessageSent,
			events.EventQuestEnrolled, events.EventStepCompleted, events.EventQuestCompleted,
		}),
	)
}

func (s *NotificationSubscriber) handleXPGained(event events.Event) {
	ctx := context.Background()

	payload, ok := event.Payload.(map[string]interface{})
	if !ok {
		return
	}

	userIDStr, _ := payload["user_id"].(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return
	}

	amount := extractInt(payload, "amount")
	newTotal := extractInt(payload, "new_total")

	// Create in-app notification
	input := &services.CreateNotificationInput{
		UserID:  userID,
		Type:    models.NotificationTypeXPGained,
		Channel: models.ChannelInApp,
		Title:   "+" + strconv.Itoa(amount) + " XP",
		Body:    "You now have " + strconv.Itoa(newTotal) + " total XP",
		Icon:    "⭐",
	}
	s.notificationService.Create(ctx, event.TenantID, input)

	// Send Toast
	s.hub.SendToast(ctx, event.TenantID, userID, websocket.ToastPayload{
		Type:  "xp_gained",
		Title: "+" + strconv.Itoa(amount) + " XP",
		Body:  "You now have " + strconv.Itoa(newTotal) + " total XP",
		Icon:  "⭐",
		Data:  map[string]interface{}{"amount": amount, "total": newTotal},
	})
}

func (s *NotificationSubscriber) handleLevelUp(event events.Event) {
	ctx := context.Background()

	payload, ok := event.Payload.(map[string]interface{})
	if !ok {
		return
	}

	userIDStr, _ := payload["user_id"].(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return
	}

	oldLevel := extractInt(payload, "old_level")
	newLevel := extractInt(payload, "new_level")
	newTier, _ := payload["new_tier"].(string)

	// Create in-app notification
	input := &services.CreateNotificationInput{
		UserID:  userID,
		Type:    models.NotificationTypeLevelUp,
		Channel: models.ChannelInApp,
		Title:   "Level Up!",
		Body:    "You reached level " + strconv.Itoa(newLevel) + "!",
		Icon:    "🎉",
		Data:    toJSON(map[string]interface{}{"old_level": oldLevel, "new_level": newLevel, "tier": newTier}),
	}
	s.notificationService.Create(ctx, event.TenantID, input)

	// Send Toast
	s.hub.SendToast(ctx, event.TenantID, userID, websocket.ToastPayload{
		Type:  "level_up",
		Title: "Level Up!",
		Body:  "You reached level " + strconv.Itoa(newLevel) + "!",
		Icon:  "🎉",
		Data:  map[string]interface{}{"old_level": oldLevel, "new_level": newLevel, "tier": newTier},
	})
}

func (s *NotificationSubscriber) handleBadgeUnlocked(event events.Event) {
	ctx := context.Background()

	payload, ok := event.Payload.(map[string]interface{})
	if !ok {
		return
	}

	userIDStr, _ := payload["user_id"].(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return
	}

	badgeName, _ := payload["badge_name"].(string)
	badgeIcon, _ := payload["badge_icon"].(string)
	if badgeIcon == "" {
		badgeIcon = "🏆"
	}

	// Create in-app notification
	input := &services.CreateNotificationInput{
		UserID:  userID,
		Type:    models.NotificationTypeBadgeUnlocked,
		Channel: models.ChannelInApp,
		Title:   "Badge Earned!",
		Body:    "You unlocked: " + badgeName,
		Icon:    badgeIcon,
	}
	s.notificationService.Create(ctx, event.TenantID, input)

	// Send Toast
	s.hub.SendToast(ctx, event.TenantID, userID, websocket.ToastPayload{
		Type:  "badge_unlocked",
		Title: "Badge Earned!",
		Body:  "You unlocked: " + badgeName,
		Icon:  badgeIcon,
		Data:  map[string]interface{}{"badge_name": badgeName},
	})
}

// handleLessonCompleted handles lesson completion events
func (s *NotificationSubscriber) handleLessonCompleted(event events.Event) {
	ctx := context.Background()

	payload, ok := event.Payload.(map[string]interface{})
	if !ok {
		return
	}

	userIDStr, _ := payload["user_id"].(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return
	}

	// Send Toast
	s.hub.SendToast(ctx, event.TenantID, userID, websocket.ToastPayload{
		Type:  "lesson_completed",
		Title: "Lesson Complete!",
		Body:  "+10 XP",
		Icon:  "📖",
		Data:  map[string]interface{}{"lesson_id": payload["lesson_id"]},
	})
}

// handleCourseCompleted handles course completion events
func (s *NotificationSubscriber) handleCourseCompleted(event events.Event) {
	ctx := context.Background()

	payload, ok := event.Payload.(map[string]interface{})
	if !ok {
		return
	}

	userIDStr, _ := payload["user_id"].(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return
	}

	// Create in-app notification
	input := &services.CreateNotificationInput{
		UserID:  userID,
		Type:    models.NotificationTypeCourseCompleted,
		Channel: models.ChannelInApp,
		Title:   "Course Completed!",
		Body:    "You completed the course and earned a certificate!",
		Icon:    "🎓",
	}
	s.notificationService.Create(ctx, event.TenantID, input)

	// Send Toast
	s.hub.SendToast(ctx, event.TenantID, userID, websocket.ToastPayload{
		Type:  "course_completed",
		Title: "Course Completed! 🎓",
		Body:  "+100 XP and Certificate earned!",
		Icon:  "🎓",
		Data:  map[string]interface{}{"course_id": payload["course_id"]},
	})
}

// handleAssessmentPassed handles assessment passed events
func (s *NotificationSubscriber) handleAssessmentPassed(event events.Event) {
	ctx := context.Background()

	payload, ok := event.Payload.(map[string]interface{})
	if !ok {
		return
	}

	userIDStr, _ := payload["user_id"].(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return
	}

	score := extractInt(payload, "score")
	xpAwarded := extractInt(payload, "xp_awarded")

	// Send Toast
	s.hub.SendToast(ctx, event.TenantID, userID, websocket.ToastPayload{
		Type:  "assessment_passed",
		Title: "Assessment Passed!",
		Body:  "Score: " + strconv.Itoa(score) + "% +" + strconv.Itoa(xpAwarded) + " XP",
		Icon:  "✅",
		Data:  map[string]interface{}{"score": score, "xp_awarded": xpAwarded},
	})
}

// handleStreamScheduled handles stream scheduled events
func (s *NotificationSubscriber) handleStreamScheduled(event events.Event) {
	ctx := context.Background()

	payload, ok := event.Payload.(map[string]interface{})
	if !ok {
		return
	}

	userIDStr, _ := payload["user_id"].(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return
	}

	title, _ := payload["title"].(string)

	// Create in-app notification
	input := &services.CreateNotificationInput{
		UserID:  userID,
		Type:    models.NotificationTypeStreamScheduled,
		Channel: models.ChannelInApp,
		Title:   "Stream Scheduled",
		Body:    title + " is now scheduled",
		Icon:    "📺",
	}
	s.notificationService.Create(ctx, event.TenantID, input)

	// Send Toast
	s.hub.SendToast(ctx, event.TenantID, userID, websocket.ToastPayload{
		Type:  "stream_scheduled",
		Title: "Stream Scheduled! 📺",
		Body:  title,
		Icon:  "📺",
		Data:  payload,
	})
}

// handleOrderCompleted handles order completed events
func (s *NotificationSubscriber) handleOrderCompleted(event events.Event) {
	ctx := context.Background()

	payload, ok := event.Payload.(map[string]interface{})
	if !ok {
		return
	}

	userIDStr, _ := payload["user_id"].(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return
	}

	// Send Toast
	s.hub.SendToast(ctx, event.TenantID, userID, websocket.ToastPayload{
		Type:  "order_completed",
		Title: "Order Completed! 📦",
		Body:  "+5 XP earned",
		Icon:  "📦",
		Data:  map[string]interface{}{"order_id": payload["order_id"]},
	})
}

// handleMessageSent handles new message events
func (s *NotificationSubscriber) handleMessageSent(event events.Event) {
	ctx := context.Background()

	payload, ok := event.Payload.(map[string]interface{})
	if !ok {
		return
	}

	senderIDStr, _ := payload["sender_id"].(string)
	senderID, _ := uuid.Parse(senderIDStr)

	content, _ := payload["content"].(string)
	if len(content) > 50 {
		content = content[:47] + "..."
	}

	// Send Toast to sender as confirmation
	s.hub.SendToast(ctx, event.TenantID, senderID, websocket.ToastPayload{
		Type:  "message_sent",
		Title: "Message Sent",
		Body:  content,
		Icon:  "💬",
		Data:  map[string]interface{}{"conversation_id": payload["conversation_id"]},
	})
}

// handleQuestEnrolled handles quest enrollment events
func (s *NotificationSubscriber) handleQuestEnrolled(event events.Event) {
	ctx := context.Background()

	payload, ok := event.Payload.(map[string]interface{})
	if !ok {
		return
	}

	userIDStr, _ := payload["user_id"].(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return
	}

	questTitle, _ := payload["quest_title"].(string)

	// Send Toast
	s.hub.SendToast(ctx, event.TenantID, userID, websocket.ToastPayload{
		Type:  "quest_enrolled",
		Title: "🎯 Quest Started!",
		Body:  questTitle,
		Icon:  "🎯",
		Data:  map[string]interface{}{"quest_id": payload["quest_id"]},
	})
}

// handleStepCompleted handles quest step completion events
func (s *NotificationSubscriber) handleStepCompleted(event events.Event) {
	ctx := context.Background()

	payload, ok := event.Payload.(map[string]interface{})
	if !ok {
		return
	}

	userIDStr, _ := payload["user_id"].(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return
	}

	stepTitle, _ := payload["step_title"].(string)
	xpEarned := extractInt(payload, "xp_earned")

	// Send Toast
	s.hub.SendToast(ctx, event.TenantID, userID, websocket.ToastPayload{
		Type:  "step_completed",
		Title: "✅ Step Complete!",
		Body:  stepTitle + " +" + strconv.Itoa(xpEarned) + " XP",
		Icon:  "✅",
		Data:  map[string]interface{}{"step_id": payload["step_id"], "xp_earned": xpEarned},
	})
}

// handleQuestCompleted handles quest completion events
func (s *NotificationSubscriber) handleQuestCompleted(event events.Event) {
	ctx := context.Background()

	payload, ok := event.Payload.(map[string]interface{})
	if !ok {
		return
	}

	userIDStr, _ := payload["user_id"].(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return
	}

	questTitle, _ := payload["quest_title"].(string)
	xpEarned := extractInt(payload, "xp_earned")
	coinsEarned := extractInt(payload, "coins_earned")

	// Create in-app notification
	input := &services.CreateNotificationInput{
		UserID:  userID,
		Type:    models.NotificationTypeQuestComplete,
		Channel: models.ChannelInApp,
		Title:   "🏆 Quest Completed!",
		Body:    questTitle + " - Earned " + strconv.Itoa(xpEarned) + " XP",
		Icon:    "🏆",
		Data:    toJSON(map[string]interface{}{"quest_id": payload["quest_id"], "xp_earned": xpEarned, "coins_earned": coinsEarned}),
	}
	s.notificationService.Create(ctx, event.TenantID, input)

	// Send Toast
	s.hub.SendToast(ctx, event.TenantID, userID, websocket.ToastPayload{
		Type:  "quest_completed",
		Title: "🏆 Quest Complete!",
		Body:  questTitle + " +" + strconv.Itoa(xpEarned) + " XP, +" + strconv.Itoa(coinsEarned) + " Coins",
		Icon:  "🏆",
		Data:  map[string]interface{}{"quest_id": payload["quest_id"], "xp_earned": xpEarned, "coins_earned": coinsEarned},
	})
}

func extractInt(payload map[string]interface{}, key string) int {
	if val, ok := payload[key].(int); ok {
		return val
	}
	if val, ok := payload[key].(float64); ok {
		return int(val)
	}
	return 0
}

func toJSON(data map[string]interface{}) string {
	bytes, _ := json.Marshal(data)
	return string(bytes)
}
