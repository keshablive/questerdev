package services

import (
	"context"

	"quester/internal/modules/gamification/models"

	"github.com/google/uuid"
)

// BadgeRepository defines the interface for badge data access
type BadgeRepository interface {
	Create(ctx context.Context, badge *models.Badge) error
	FindByID(ctx context.Context, tenantID, badgeID uuid.UUID) (*models.Badge, error)
	FindAll(ctx context.Context, tenantID uuid.UUID) ([]models.Badge, error)
	FindAllIncludingInactive(ctx context.Context, tenantID uuid.UUID) ([]models.Badge, error)
	Update(ctx context.Context, tenantID uuid.UUID, badge *models.Badge) error
	Delete(ctx context.Context, tenantID, badgeID uuid.UUID) error
}

// LeaderboardRepository defines the interface for leaderboard data access
type LeaderboardRepository interface {
	Upsert(ctx context.Context, entry *models.Leaderboard) error
	GetTop(ctx context.Context, tenantID uuid.UUID, leaderboardType, period string, limit int) ([]models.Leaderboard, error)
	GetUserRank(ctx context.Context, tenantID, userID uuid.UUID, leaderboardType, period string) (*models.Leaderboard, error)
	UpdateScoresFromLevels(ctx context.Context, tenantID uuid.UUID, leaderboardType, period string) error
	RecalculateRanks(ctx context.Context, tenantID uuid.UUID, leaderboardType, period string) error
	GetUserRanks(ctx context.Context, tenantID, userID uuid.UUID) (map[string]int, error)
}

// LevelRepository defines the interface for level data access
type LevelRepository interface {
	FindOrCreate(ctx context.Context, tenantID, userID uuid.UUID) (*models.Level, bool, error)
	FindByUserID(ctx context.Context, tenantID, userID uuid.UUID) (*models.Level, error)
	Update(ctx context.Context, tenantID uuid.UUID, level *models.Level) error
	GetThresholds(ctx context.Context, tenantID uuid.UUID) ([]models.LevelThreshold, error)
	CreateThreshold(ctx context.Context, threshold *models.LevelThreshold) error
	CreateThresholds(ctx context.Context, thresholds []models.LevelThreshold) error
}

// UserBadgeRepository defines the interface for user badge data access
type UserBadgeRepository interface {
	Award(ctx context.Context, userBadge *models.UserBadge) error
	FindByUser(ctx context.Context, tenantID, userID uuid.UUID) ([]models.UserBadge, error)
	HasBadge(ctx context.Context, tenantID, userID, badgeID uuid.UUID) (bool, error)
	CountByUser(ctx context.Context, tenantID, userID uuid.UUID) (int64, error)
}

// XPRepository defines the interface for XP transaction data access
type XPRepository interface {
	CreateTransaction(ctx context.Context, transaction *models.XPTransaction) error
	FindBySourceID(ctx context.Context, tenantID uuid.UUID, sourceID uuid.UUID) (*models.XPTransaction, error)
	GetHistory(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]models.XPTransaction, int64, error)
	GetTotalByUser(ctx context.Context, tenantID, userID uuid.UUID) (int, error)
	GetTotalByCategory(ctx context.Context, tenantID, userID uuid.UUID, category string) (int, error)
	GetSummaryByCategory(ctx context.Context, tenantID, userID uuid.UUID) (map[string]int, error)
}
