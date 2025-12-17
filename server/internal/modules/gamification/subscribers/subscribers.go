package subscribers

import (
	"context"
	"fmt"

	"quester/internal/modules/gamification/services"
	"quester/internal/shared/events"
	"quester/internal/shared/logger"

	"github.com/google/uuid"
)

// GamificationSubscriber handles events from other modules
type GamificationSubscriber struct {
	xpService    *services.XPService
	levelService *services.LevelService
}

// NewGamificationSubscriber creates a new gamification subscriber
func NewGamificationSubscriber(
	xpService *services.XPService,
	levelService *services.LevelService,
) *GamificationSubscriber {
	return &GamificationSubscriber{
		xpService:    xpService,
		levelService: levelService,
	}
}

// Subscribe registers all event handlers
func (s *GamificationSubscriber) Subscribe(eventBus *events.EventBus) {
	if eventBus == nil {
		logger.Info("Event bus is nil, skipping gamification subscriptions")
		return
	}

	// Subscribe to quest events
	eventBus.Subscribe("quest.step_completed", s.handleStepCompleted)
	eventBus.Subscribe("quest.completed", s.handleQuestCompleted)

	// Subscribe to LMS events
	eventBus.Subscribe(events.EventLessonCompleted, s.handleLessonCompleted)
	eventBus.Subscribe(events.EventCourseCompleted, s.handleCourseCompleted)
	eventBus.Subscribe(events.EventAssessmentPassed, s.handleAssessmentPassed)

	// Subscribe to Social events
	eventBus.Subscribe(events.EventPostCreated, s.handlePostCreated)
	eventBus.Subscribe(events.EventCommentCreated, s.handleCommentCreated)

	// Subscribe to Streaming events
	eventBus.Subscribe(events.EventStreamStarted, s.handleStreamStarted)
	eventBus.Subscribe(events.EventVODPublished, s.handleVODPublished)

	// Subscribe to Marketplace events
	eventBus.Subscribe(events.EventProductListed, s.handleProductListed)
	eventBus.Subscribe(events.EventOrderPlaced, s.handleOrderPlaced)
	eventBus.Subscribe(events.EventOrderCompleted, s.handleOrderCompleted)

	logger.Info("Gamification subscribers registered",
		logger.F("events", []string{
			"quest.step_completed", "quest.completed",
			"lesson.completed", "course.completed", "assessment.passed",
			"post.created", "comment.created",
			"stream.started", "vod.published",
			"product.listed", "order.placed", "order.completed",
		}),
	)
}

// handleStepCompleted handles quest step completion events
func (s *GamificationSubscriber) handleStepCompleted(event events.Event) {
	ctx := context.Background()

	// Extract payload data
	payload, ok := event.Payload.(map[string]interface{})
	if !ok {
		logger.Error("Invalid step_completed payload", nil)
		return
	}

	userIDStr, _ := payload["user_id"].(string)
	questIDStr, _ := payload["quest_id"].(string)
	xpEarned, _ := payload["xp_earned"].(int)

	// Parse UUIDs
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		logger.Error("Invalid user_id in step_completed", err)
		return
	}

	questID, err := uuid.Parse(questIDStr)
	if err != nil {
		logger.Error("Invalid quest_id in step_completed", err)
		return
	}

	// Handle case where xp_earned might come as float64 from JSON
	if xpEarned == 0 {
		if xpFloat, ok := payload["xp_earned"].(float64); ok {
			xpEarned = int(xpFloat)
		}
	}

	if xpEarned <= 0 {
		return // No XP to award
	}

	// Award XP
	_, err = s.xpService.AwardXP(
		ctx,
		event.TenantID,
		userID,
		xpEarned,
		XPCategoryQuest,
		"quest.step_completed",
		&questID,
	)
	if err != nil {
		logger.Error("Failed to award XP for step completion", err,
			logger.F("user_id", userIDStr),
			logger.F("quest_id", questIDStr),
		)
		return
	}

	logger.Info("Awarded XP for step completion",
		logger.F("user_id", userIDStr),
		logger.F("xp", xpEarned),
	)
}

// handleQuestCompleted handles quest completion events
func (s *GamificationSubscriber) handleQuestCompleted(event events.Event) {
	ctx := context.Background()

	// Extract payload data
	payload, ok := event.Payload.(map[string]interface{})
	if !ok {
		logger.Error("Invalid quest_completed payload", nil)
		return
	}

	userIDStr, _ := payload["user_id"].(string)
	questIDStr, _ := payload["quest_id"].(string)
	xpEarned, _ := payload["xp_earned"].(int)
	coinsEarned, _ := payload["coins_earned"].(int)

	// Parse UUIDs
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		logger.Error("Invalid user_id in quest_completed", err)
		return
	}

	questID, err := uuid.Parse(questIDStr)
	if err != nil {
		logger.Error("Invalid quest_id in quest_completed", err)
		return
	}

	// Handle case where values might come as float64 from JSON
	if xpEarned == 0 {
		if xpFloat, ok := payload["xp_earned"].(float64); ok {
			xpEarned = int(xpFloat)
		}
	}
	if coinsEarned == 0 {
		if coinsFloat, ok := payload["coins_earned"].(float64); ok {
			coinsEarned = int(coinsFloat)
		}
	}

	// Award XP for quest completion
	if xpEarned > 0 {
		sourceID := questID // Use quest ID as source for idempotency
		_, err = s.xpService.AwardXP(
			ctx,
			event.TenantID,
			userID,
			xpEarned,
			XPCategoryQuest,
			"quest.completed",
			&sourceID,
		)
		if err != nil {
			logger.Error("Failed to award XP for quest completion", err,
				logger.F("user_id", userIDStr),
				logger.F("quest_id", questIDStr),
			)
		}
	}

	// Award coins
	if coinsEarned > 0 {
		err = s.levelService.AwardCoins(ctx, event.TenantID, userID, coinsEarned)
		if err != nil {
			logger.Error("Failed to award coins for quest completion", err,
				logger.F("user_id", userIDStr),
				logger.F("quest_id", questIDStr),
			)
		}
	}

	logger.Info("Processed quest completion",
		logger.F("user_id", userIDStr),
		logger.F("xp", xpEarned),
		logger.F("coins", coinsEarned),
	)
}

// handleLessonCompleted handles lesson completion events
func (s *GamificationSubscriber) handleLessonCompleted(event events.Event) {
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

	// Award 10 XP for lesson completion
	sourceIDStr, _ := payload["lesson_id"].(string)
	sourceID, _ := uuid.Parse(sourceIDStr)
	_, err = s.xpService.AwardXP(ctx, event.TenantID, userID, 10, XPCategoryLMS, "lesson.completed", &sourceID)
	if err != nil {
		logger.Error("Failed to award XP for lesson completion", err,
			logger.F("user_id", userIDStr),
		)
	}
}

// handleCourseCompleted handles course completion events
func (s *GamificationSubscriber) handleCourseCompleted(event events.Event) {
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

	// Award 100 XP for course completion
	sourceIDStr, _ := payload["course_id"].(string)
	sourceID, _ := uuid.Parse(sourceIDStr)
	_, err = s.xpService.AwardXP(ctx, event.TenantID, userID, 100, XPCategoryLMS, "course.completed", &sourceID)
	if err != nil {
		logger.Error("Failed to award XP for course completion", err,
			logger.F("user_id", userIDStr),
		)
	}
}

// handleAssessmentPassed handles assessment passed events
func (s *GamificationSubscriber) handleAssessmentPassed(event events.Event) {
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

	xpAwarded := extractInt(payload, "xp_awarded")
	if xpAwarded <= 0 {
		xpAwarded = 50 // Default 50 XP
	}

	sourceIDStr, _ := payload["assessment_id"].(string)
	sourceID, _ := uuid.Parse(sourceIDStr)
	_, err = s.xpService.AwardXP(ctx, event.TenantID, userID, xpAwarded, XPCategoryLMS, "assessment.passed", &sourceID)
	if err != nil {
		logger.Error("Failed to award XP for assessment passed", err,
			logger.F("user_id", userIDStr),
		)
	}
}

// handlePostCreated handles social post creation events
func (s *GamificationSubscriber) handlePostCreated(event events.Event) {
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

	// Award 5 XP for creating a post
	sourceIDStr, _ := payload["post_id"].(string)
	sourceID, _ := uuid.Parse(sourceIDStr)
	_, _ = s.xpService.AwardXP(ctx, event.TenantID, userID, 5, XPCategorySocial, "post.created", &sourceID)
}

// handleCommentCreated handles social comment creation events
func (s *GamificationSubscriber) handleCommentCreated(event events.Event) {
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

	// Award 2 XP for creating a comment
	sourceIDStr, _ := payload["comment_id"].(string)
	sourceID, _ := uuid.Parse(sourceIDStr)
	_, _ = s.xpService.AwardXP(ctx, event.TenantID, userID, 2, XPCategorySocial, "comment.created", &sourceID)
}

// handleStreamStarted handles stream started events
func (s *GamificationSubscriber) handleStreamStarted(event events.Event) {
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

	// Award 10 XP for starting a stream
	sourceIDStr, _ := payload["stream_id"].(string)
	sourceID, _ := uuid.Parse(sourceIDStr)
	_, _ = s.xpService.AwardXP(ctx, event.TenantID, userID, 10, XPCategoryStreaming, "stream.started", &sourceID)
}

// handleVODPublished handles VOD published events
func (s *GamificationSubscriber) handleVODPublished(event events.Event) {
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

	// Award 5 XP for publishing a VOD
	sourceIDStr, _ := payload["vod_id"].(string)
	sourceID, _ := uuid.Parse(sourceIDStr)
	_, _ = s.xpService.AwardXP(ctx, event.TenantID, userID, 5, XPCategoryStreaming, "vod.published", &sourceID)
}

// handleProductListed handles product listing events
func (s *GamificationSubscriber) handleProductListed(event events.Event) {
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

	// Award 5 XP for listing a product
	sourceIDStr, _ := payload["product_id"].(string)
	sourceID, _ := uuid.Parse(sourceIDStr)
	_, _ = s.xpService.AwardXP(ctx, event.TenantID, userID, 5, XPCategoryMarketplace, "product.listed", &sourceID)
}

// handleOrderPlaced handles order placed events
func (s *GamificationSubscriber) handleOrderPlaced(event events.Event) {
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

	// Award 2 XP for placing an order
	sourceIDStr, _ := payload["order_id"].(string)
	sourceID, _ := uuid.Parse(sourceIDStr)
	_, _ = s.xpService.AwardXP(ctx, event.TenantID, userID, 2, XPCategoryMarketplace, "order.placed", &sourceID)
}

// handleOrderCompleted handles order completed events
func (s *GamificationSubscriber) handleOrderCompleted(event events.Event) {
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

	// Award 5 XP for completing an order
	sourceIDStr, _ := payload["order_id"].(string)
	sourceID, _ := uuid.Parse(sourceIDStr)
	_, _ = s.xpService.AwardXP(ctx, event.TenantID, userID, 5, XPCategoryMarketplace, "order.completed", &sourceID)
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

// XP Categories
const (
	XPCategoryQuest       = "quest"
	XPCategoryLMS         = "lms"
	XPCategorySocial      = "social"
	XPCategoryStreaming   = "streaming"
	XPCategoryMarketplace = "marketplace"
)

// init removes the const since we reference services.XPCategoryQuest (but it doesn't exist)
// We define it here to avoid the import cycle
func init() {
	// Ensure this file compiles
	_ = fmt.Sprintf
}
