package services

import (
	"context"
	"fmt"

	"quester/internal/modules/gamification/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
)

// LevelService handles level business logic
type LevelService struct {
	levelRepo LevelRepository
	tm        database.TransactionManager
}

// NewLevelService creates a new level service
func NewLevelService(levelRepo LevelRepository, tm database.TransactionManager) *LevelService {
	return &LevelService{
		levelRepo: levelRepo,
		tm:        tm,
	}
}

// GetLevel returns a user's current level and tier
func (s *LevelService) GetLevel(ctx context.Context, tenantID, userID uuid.UUID) (*LevelResponse, error) {
	level, _, err := s.levelRepo.FindOrCreate(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get level: %w", err)
	}

	thresholds, err := s.levelRepo.GetThresholds(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get thresholds: %w", err)
	}

	xpToNext, progress := calculateProgress(level.TotalXP, level.CurrentLevel, thresholds)

	return &LevelResponse{
		Level:      level.CurrentLevel,
		Tier:       string(level.Tier),
		TotalXP:    level.TotalXP,
		TotalCoins: level.TotalCoins,
		XPToNext:   xpToNext,
		Progress:   progress,
	}, nil
}

// AwardCoins awards coins to a user
func (s *LevelService) AwardCoins(ctx context.Context, tenantID, userID uuid.UUID, amount int) error {
	if amount <= 0 {
		return models.ErrInvalidAmount
	}

	return s.tm.Do(ctx, func(ctx context.Context) error {
		level, _, err := s.levelRepo.FindOrCreate(ctx, tenantID, userID)
		if err != nil {
			return fmt.Errorf("failed to get level: %w", err)
		}

		level.TotalCoins += amount
		if err := s.levelRepo.Update(ctx, tenantID, level); err != nil {
			return fmt.Errorf("failed to update coins: %w", err)
		}
		return nil
	})
}

// GetThresholds returns level thresholds
func (s *LevelService) GetThresholds(ctx context.Context, tenantID uuid.UUID) ([]LevelThresholdResponse, error) {
	thresholds, err := s.levelRepo.GetThresholds(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get thresholds: %w", err)
	}

	// If no thresholds in database, return default formula-based thresholds
	if len(thresholds) == 0 {
		return getDefaultThresholds(), nil
	}

	return ToLevelThresholdResponses(thresholds), nil
}

// calculateProgress calculates XP to next level and progress percentage
func calculateProgress(totalXP, currentLevel int, thresholds []models.LevelThreshold) (int, int) {
	if len(thresholds) == 0 {
		// Use formula
		currentRequired := 50 * currentLevel * (currentLevel + 1)
		nextRequired := 50 * (currentLevel + 1) * (currentLevel + 2)
		xpInLevel := totalXP - currentRequired
		levelRange := nextRequired - currentRequired
		if levelRange <= 0 {
			return 0, 100
		}
		progress := (xpInLevel * 100) / levelRange
		xpToNext := nextRequired - totalXP
		return xpToNext, progress
	}

	// Find current and next threshold
	var currentThreshold, nextThreshold *models.LevelThreshold
	for i := range thresholds {
		if thresholds[i].Level == currentLevel {
			currentThreshold = &thresholds[i]
		}
		if thresholds[i].Level == currentLevel+1 {
			nextThreshold = &thresholds[i]
		}
	}

	if nextThreshold == nil {
		return 0, 100 // Max level
	}

	currentRequired := 0
	if currentThreshold != nil {
		currentRequired = currentThreshold.XPRequired
	}

	xpInLevel := totalXP - currentRequired
	levelRange := nextThreshold.XPRequired - currentRequired
	if levelRange <= 0 {
		return 0, 100
	}

	progress := (xpInLevel * 100) / levelRange
	xpToNext := nextThreshold.XPRequired - totalXP

	return xpToNext, progress
}

// getDefaultThresholds returns default level thresholds
func getDefaultThresholds() []LevelThresholdResponse {
	thresholds := []LevelThresholdResponse{
		{Level: 1, XPRequired: 0, Tier: "bronze"},
		{Level: 2, XPRequired: 100, Tier: "bronze"},
		{Level: 3, XPRequired: 300, Tier: "bronze"},
		{Level: 4, XPRequired: 600, Tier: "bronze"},
		{Level: 5, XPRequired: 1000, Tier: "silver"},
		{Level: 6, XPRequired: 1500, Tier: "silver"},
		{Level: 7, XPRequired: 2100, Tier: "silver"},
		{Level: 8, XPRequired: 2800, Tier: "silver"},
		{Level: 9, XPRequired: 3600, Tier: "silver"},
		{Level: 10, XPRequired: 5000, Tier: "gold"},
		{Level: 15, XPRequired: 10000, Tier: "gold"},
		{Level: 20, XPRequired: 20000, Tier: "platinum"},
		{Level: 30, XPRequired: 50000, Tier: "platinum"},
		{Level: 50, XPRequired: 100000, Tier: "diamond"},
	}
	return thresholds
}
