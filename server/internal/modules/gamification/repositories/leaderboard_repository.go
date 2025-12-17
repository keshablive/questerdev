package repositories

import (
	"context"

	"quester/internal/modules/gamification/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// LeaderboardRepository handles leaderboard data access
type LeaderboardRepository struct {
	db *gorm.DB
}

// NewLeaderboardRepository creates a new leaderboard repository
func NewLeaderboardRepository(db *gorm.DB) *LeaderboardRepository {
	return &LeaderboardRepository{db: db}
}

// Upsert updates or inserts a leaderboard entry
func (r *LeaderboardRepository) Upsert(ctx context.Context, entry *models.Leaderboard) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "user_id"}, {Name: "type"}, {Name: "period"}},
			DoUpdates: clause.AssignmentColumns([]string{"score", "rank", "updated_at"}),
		}).
		Create(entry).Error
}

// GetTop returns the top N users on a leaderboard
func (r *LeaderboardRepository) GetTop(ctx context.Context, tenantID uuid.UUID, leaderboardType, period string, limit int) ([]models.Leaderboard, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var entries []models.Leaderboard
	query := db.WithContext(ctx).
		Where("tenant_id = ? AND type = ?", tenantID, leaderboardType)

	if period != "" {
		query = query.Where("period = ?", period)
	} else {
		query = query.Where("period = '' OR period IS NULL")
	}

	err := query.
		Order("score DESC, updated_at ASC").
		Limit(limit).
		Find(&entries).Error
	return entries, err
}

// GetUserRank returns a user's rank and score on a specific leaderboard
func (r *LeaderboardRepository) GetUserRank(ctx context.Context, tenantID, userID uuid.UUID, leaderboardType, period string) (*models.Leaderboard, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var entry models.Leaderboard
	query := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ? AND type = ?", tenantID, userID, leaderboardType)

	if period != "" {
		query = query.Where("period = ?", period)
	} else {
		query = query.Where("period = '' OR period IS NULL")
	}

	err := query.First(&entry).Error
	if err != nil {
		return nil, err
	}
	return &entry, nil
}

// UpdateScoresFromLevels updates leaderboard scores from user levels
func (r *LeaderboardRepository) UpdateScoresFromLevels(ctx context.Context, tenantID uuid.UUID, leaderboardType, period string) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	// Get all user levels for this tenant
	var levels []models.Level
	if err := db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Find(&levels).Error; err != nil {
		return err
	}

	// Update or create leaderboard entries
	for _, level := range levels {
		entry := models.Leaderboard{
			TenantID: tenantID,
			UserID:   level.UserID,
			Type:     leaderboardType,
			Score:    level.TotalXP,
			Period:   period,
		}
		if err := r.Upsert(ctx, &entry); err != nil {
			return err
		}
	}

	return nil
}

// RecalculateRanks recalculates ranks for a leaderboard
func (r *LeaderboardRepository) RecalculateRanks(ctx context.Context, tenantID uuid.UUID, leaderboardType, period string) error {
	// Get all entries sorted by score
	entries, err := r.GetTop(ctx, tenantID, leaderboardType, period, 10000) // Large limit to get all
	if err != nil {
		return err
	}

	// Update ranks
	currentRank := 1
	previousScore := -1

	for i, entry := range entries {
		// Handle ties: same score = same rank
		if entry.Score != previousScore {
			currentRank = i + 1
		}
		previousScore = entry.Score

		if entry.Rank != currentRank {
			// We need to use the transactional DB here as well
			db := r.db
			if tx, ok := database.GetTxFromContext(ctx); ok {
				db = tx
			}
			db.WithContext(ctx).
				Model(&models.Leaderboard{}).
				Where("tenant_id = ? AND id = ?", tenantID, entry.ID).
				Update("rank", currentRank)
		}
	}

	return nil
}

// GetUserRanks returns a user's ranks on all leaderboard types
func (r *LeaderboardRepository) GetUserRanks(ctx context.Context, tenantID, userID uuid.UUID) (map[string]int, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var entries []models.Leaderboard
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Find(&entries).Error
	if err != nil {
		return nil, err
	}

	ranks := make(map[string]int)
	for _, entry := range entries {
		key := entry.Type
		if entry.Period != "" {
			key += "_" + entry.Period
		}
		ranks[key] = entry.Rank
	}

	return ranks, nil
}
