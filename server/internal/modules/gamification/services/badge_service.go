package services

import (
	"context"
	"fmt"

	"quester/internal/modules/gamification/models"
	"quester/internal/shared/database"
	"quester/internal/shared/events"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BadgeService handles badge business logic
type BadgeService struct {
	badgeRepo     BadgeRepository
	userBadgeRepo UserBadgeRepository
	eventBus      *events.EventBus
	tm            database.TransactionManager
}

// NewBadgeService creates a new badge service
func NewBadgeService(
	badgeRepo BadgeRepository,
	userBadgeRepo UserBadgeRepository,
	eventBus *events.EventBus,
	tm database.TransactionManager,
) *BadgeService {
	return &BadgeService{
		badgeRepo:     badgeRepo,
		userBadgeRepo: userBadgeRepo,
		eventBus:      eventBus,
		tm:            tm,
	}
}

// Create creates a new badge definition
func (s *BadgeService) Create(ctx context.Context, tenantID uuid.UUID, input *CreateBadgeInput) (*BadgeResponse, error) {
	badge := &models.Badge{
		TenantID:    tenantID,
		Name:        input.Name,
		Description: input.Description,
		Type:        models.BadgeType(input.Type),
		Icon:        input.Icon,
		Criteria:    input.Criteria,
		IsActive:    true,
	}

	if err := s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.badgeRepo.Create(ctx, badge); err != nil {
			return fmt.Errorf("failed to create badge: %w", err)
		}
		return nil
	}); err != nil {
		return nil, err
	}

	resp := ToBadgeResponse(badge)
	return &resp, nil
}

// Update updates a badge definition
func (s *BadgeService) Update(ctx context.Context, tenantID, badgeID uuid.UUID, input *UpdateBadgeInput) (*BadgeResponse, error) {
	var badge *models.Badge
	err := s.tm.Do(ctx, func(ctx context.Context) error {
		var err error
		badge, err = s.badgeRepo.FindByID(ctx, tenantID, badgeID)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return models.ErrBadgeNotFound
			}
			return fmt.Errorf("failed to find badge: %w", err)
		}

		// Apply updates
		if input.Name != nil {
			badge.Name = *input.Name
		}
		if input.Description != nil {
			badge.Description = *input.Description
		}
		if input.Type != nil {
			badge.Type = models.BadgeType(*input.Type)
		}
		if input.Icon != nil {
			badge.Icon = *input.Icon
		}
		if input.Criteria != nil {
			badge.Criteria = *input.Criteria
		}
		if input.IsActive != nil {
			badge.IsActive = *input.IsActive
		}

		if err := s.badgeRepo.Update(ctx, tenantID, badge); err != nil {
			return fmt.Errorf("failed to update badge: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	resp := ToBadgeResponse(badge)
	return &resp, nil
}

// List returns all active badges
func (s *BadgeService) List(ctx context.Context, tenantID uuid.UUID) ([]BadgeResponse, error) {
	badges, err := s.badgeRepo.FindAll(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list badges: %w", err)
	}

	return ToBadgeResponses(badges), nil
}

// AwardBadge manually awards a badge to a user
func (s *BadgeService) AwardBadge(ctx context.Context, tenantID, userID, badgeID uuid.UUID) error {
	var badge *models.Badge

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		// Check if badge exists
		var err error
		badge, err = s.badgeRepo.FindByID(ctx, tenantID, badgeID)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return models.ErrBadgeNotFound
			}
			return fmt.Errorf("failed to find badge: %w", err)
		}

		// Check if already earned
		hasIt, err := s.userBadgeRepo.HasBadge(ctx, tenantID, userID, badgeID)
		if err != nil {
			return fmt.Errorf("failed to check badge: %w", err)
		}
		if hasIt {
			return models.ErrAlreadyEarned
		}

		// Award badge
		userBadge := &models.UserBadge{
			TenantID: tenantID,
			UserID:   userID,
			BadgeID:  badgeID,
		}
		if err := s.userBadgeRepo.Award(ctx, userBadge); err != nil {
			return fmt.Errorf("failed to award badge: %w", err)
		}
		return nil
	})

	if err != nil {
		return err
	}

	// Publish event
	if s.eventBus != nil {
		s.eventBus.Publish(ctx, events.EventBadgeUnlocked, tenantID, map[string]interface{}{
			"user_id":    userID.String(),
			"badge_id":   badgeID.String(),
			"badge_name": badge.Name,
			"badge_icon": badge.Icon,
		})
	}

	return nil
}

// GetUserBadges returns all badges earned by a user
func (s *BadgeService) GetUserBadges(ctx context.Context, tenantID, userID uuid.UUID) ([]UserBadgeResponse, error) {
	userBadges, err := s.userBadgeRepo.FindByUser(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user badges: %w", err)
	}

	return ToUserBadgeResponses(userBadges), nil
}
