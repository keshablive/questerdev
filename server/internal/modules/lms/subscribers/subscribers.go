package subscribers

import (
	"context"

	"quester/internal/modules/lms/services"
	"quester/internal/shared/events"
	"quester/internal/shared/logger"

	"github.com/google/uuid"
)

// LMSSubscriber handles events for LMS module
type LMSSubscriber struct {
	certificateService *services.CertificateService
}

// NewLMSSubscriber creates a new LMS subscriber
func NewLMSSubscriber(certificateService *services.CertificateService) *LMSSubscriber {
	return &LMSSubscriber{
		certificateService: certificateService,
	}
}

// Subscribe registers all event handlers
func (s *LMSSubscriber) Subscribe(eventBus *events.EventBus) {
	if eventBus == nil {
		logger.Info("Event bus is nil, skipping LMS subscriptions")
		return
	}

	eventBus.Subscribe(events.EventCourseCompleted, s.handleCourseCompleted)

	logger.Info("LMS subscribers registered",
		logger.F("events", []string{events.EventCourseCompleted}),
	)
}

func (s *LMSSubscriber) handleCourseCompleted(event events.Event) {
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

	courseIDStr, _ := payload["course_id"].(string)
	courseID, err := uuid.Parse(courseIDStr)
	if err != nil {
		return
	}

	// Issue certificate
	cert, err := s.certificateService.Issue(ctx, event.TenantID, userID, courseID)
	if err != nil {
		logger.Error("Failed to issue certificate", err,
			logger.F("user_id", userID.String()),
			logger.F("course_id", courseID.String()),
		)
		return
	}

	logger.Info("Certificate issued",
		logger.F("certificate_id", cert.ID.String()),
		logger.F("user_id", userID.String()),
		logger.F("course_id", courseID.String()),
	)
}
