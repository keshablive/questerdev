package services

import (
	"context"
	"fmt"

	"quester/internal/modules/gamification/models"
	"quester/internal/shared/database"
	"quester/internal/shared/events"

	"github.com/google/uuid"
)

// XPService handles XP business logic
type XPService struct {
	xpRepo    XPRepository
	levelRepo LevelRepository
	eventBus  *events.EventBus
	tm        database.TransactionManager
}

// NewXPService creates a new XP service
func NewXPService(
	xpRepo XPRepository,
	levelRepo LevelRepository,
	eventBus *events.EventBus,
	tm database.TransactionManager,
) *XPService {
	return &XPService{
		xpRepo:    xpRepo,
		levelRepo: levelRepo,
		eventBus:  eventBus,
		tm:        tm,
	}
}

// AwardXP awards XP to a user with idempotency check
func (s *XPService) AwardXP(ctx context.Context, tenantID, userID uuid.UUID, amount int, category, source string, sourceID *uuid.UUID) (*XPGainedResponse, error) {
	if amount <= 0 {
		return nil, models.ErrInvalidAmount
	}

	// Idempotency check: if sourceID provided, check for existing transaction
	if sourceID != nil {
		existing, _ := s.xpRepo.FindBySourceID(ctx, tenantID, *sourceID)
		if existing != nil {
			return nil, models.ErrDuplicateAward
		}
	}

	var level *models.Level
	var leveledUp bool
	var oldLevel, newLevel int
	var oldTier, newTier models.Tier

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		// Get or create user level
		var err error
		level, _, err = s.levelRepo.FindOrCreate(ctx, tenantID, userID)
		if err != nil {
			return fmt.Errorf("failed to get user level: %w", err)
		}

		// Store old level/tier for comparison
		oldLevel = level.CurrentLevel
		oldTier = level.Tier

		// Create XP transaction
		transaction := &models.XPTransaction{
			TenantID: tenantID,
			UserID:   userID,
			Amount:   amount,
			Category: category,
			Source:   source,
			SourceID: sourceID,
		}
		if err := s.xpRepo.CreateTransaction(ctx, transaction); err != nil {
			return fmt.Errorf("failed to create XP transaction: %w", err)
		}

		// Update level total XP
		level.TotalXP += amount

		// Check for level up
		thresholds, err := s.levelRepo.GetThresholds(ctx, tenantID)
		if err != nil {
			return fmt.Errorf("failed to get thresholds: %w", err)
		}

		newLevel, newTier = calculateLevelFromXP(level.TotalXP, thresholds)
		level.CurrentLevel = newLevel
		level.Tier = newTier

		if err := s.levelRepo.Update(ctx, tenantID, level); err != nil {
			return fmt.Errorf("failed to update level: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	leveledUp = newLevel > oldLevel

	// Publish xp.gained event
	if s.eventBus != nil {
		s.eventBus.Publish(ctx, events.EventXPGained, tenantID, map[string]interface{}{
			"user_id":   userID.String(),
			"amount":    amount,
			"category":  category,
			"new_total": level.TotalXP,
		})

		// Publish level.up event if applicable
		if leveledUp {
			s.eventBus.Publish(ctx, events.EventLevelUp, tenantID, map[string]interface{}{
				"user_id":   userID.String(),
				"old_level": oldLevel,
				"new_level": newLevel,
				"old_tier":  string(oldTier),
				"new_tier":  string(newTier),
			})
		}
	}

	return &XPGainedResponse{
		Amount:    amount,
		NewTotal:  level.TotalXP,
		LeveledUp: leveledUp,
		OldLevel:  oldLevel,
		NewLevel:  newLevel,
		OldTier:   string(oldTier),
		NewTier:   string(newTier),
	}, nil
}

// GetSummary returns XP summary by category for a user
func (s *XPService) GetSummary(ctx context.Context, tenantID, userID uuid.UUID) (*XPSummaryResponse, error) {
	byCategory, err := s.xpRepo.GetSummaryByCategory(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get XP summary: %w", err)
	}

	total := 0
	for _, v := range byCategory {
		total += v
	}

	return &XPSummaryResponse{
		Total:      total,
		ByCategory: byCategory,
	}, nil
}

// GetHistory returns paginated XP transaction history
func (s *XPService) GetHistory(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]XPTransactionResponse, int64, error) {
	transactions, total, err := s.xpRepo.GetHistory(ctx, tenantID, userID, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get XP history: %w", err)
	}

	return ToXPTransactionResponses(transactions), total, nil
}

// calculateLevelFromXP determines level and tier from total XP
func calculateLevelFromXP(totalXP int, thresholds []models.LevelThreshold) (int, models.Tier) {
	// Default values
	level := 1
	tier := models.TierBronze

	// If no thresholds configured, use formula: XP_for_level = 50 * level * (level + 1)
	if len(thresholds) == 0 {
		for l := 1; l <= 100; l++ {
			required := 50 * l * (l + 1)
			if totalXP >= required {
				level = l + 1
				tier = getTierForLevel(level)
			} else {
				break
			}
		}
		return level, tier
	}

	// Use configured thresholds
	for _, t := range thresholds {
		if totalXP >= t.XPRequired {
			level = t.Level
			tier = t.Tier
		} else {
			break
		}
	}

	return level, tier
}

// getTierForLevel returns tier based on level
func getTierForLevel(level int) models.Tier {
	switch {
	case level >= 50:
		return models.TierDiamond
	case level >= 20:
		return models.TierPlatinum
	case level >= 10:
		return models.TierGold
	case level >= 5:
		return models.TierSilver
	default:
		return models.TierBronze
	}
}
