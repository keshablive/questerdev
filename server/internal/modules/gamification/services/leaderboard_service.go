package services

import (
	"context"
	"fmt"
	"time"

	"quester/internal/modules/gamification/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
)

// LeaderboardService handles leaderboard business logic
type LeaderboardService struct {
	leaderboardRepo LeaderboardRepository
	tm              database.TransactionManager
}

// NewLeaderboardService creates a new leaderboard service
func NewLeaderboardService(leaderboardRepo LeaderboardRepository, tm database.TransactionManager) *LeaderboardService {
	return &LeaderboardService{
		leaderboardRepo: leaderboardRepo,
		tm:              tm,
	}
}

// GetGlobal returns the global (all-time) leaderboard
func (s *LeaderboardService) GetGlobal(ctx context.Context, tenantID uuid.UUID, limit int) (*LeaderboardResponse, error) {
	entries, err := s.leaderboardRepo.GetTop(ctx, tenantID, string(models.LeaderboardTypeGlobal), "", limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get global leaderboard: %w", err)
	}

	return &LeaderboardResponse{
		Type:    "global",
		Entries: ToLeaderboardEntries(entries),
	}, nil
}

// GetWeekly returns the current week's leaderboard
func (s *LeaderboardService) GetWeekly(ctx context.Context, tenantID uuid.UUID, limit int) (*LeaderboardResponse, error) {
	period := getCurrentWeekPeriod()
	entries, err := s.leaderboardRepo.GetTop(ctx, tenantID, string(models.LeaderboardTypeWeekly), period, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get weekly leaderboard: %w", err)
	}

	return &LeaderboardResponse{
		Type:    "weekly",
		Period:  period,
		Entries: ToLeaderboardEntries(entries),
	}, nil
}

// GetMonthly returns the current month's leaderboard
func (s *LeaderboardService) GetMonthly(ctx context.Context, tenantID uuid.UUID, limit int) (*LeaderboardResponse, error) {
	period := getCurrentMonthPeriod()
	entries, err := s.leaderboardRepo.GetTop(ctx, tenantID, string(models.LeaderboardTypeMonthly), period, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get monthly leaderboard: %w", err)
	}

	return &LeaderboardResponse{
		Type:    "monthly",
		Period:  period,
		Entries: ToLeaderboardEntries(entries),
	}, nil
}

// GetUserRanks returns a user's ranks on all leaderboards
func (s *LeaderboardService) GetUserRanks(ctx context.Context, tenantID, userID uuid.UUID) (*UserRankResponse, error) {
	// Get global rank
	globalEntry, err := s.leaderboardRepo.GetUserRank(ctx, tenantID, userID, string(models.LeaderboardTypeGlobal), "")
	globalRank := 0
	if err == nil && globalEntry != nil {
		globalRank = globalEntry.Rank
	}

	// Get weekly rank
	weeklyPeriod := getCurrentWeekPeriod()
	weeklyEntry, err := s.leaderboardRepo.GetUserRank(ctx, tenantID, userID, string(models.LeaderboardTypeWeekly), weeklyPeriod)
	weeklyRank := 0
	if err == nil && weeklyEntry != nil {
		weeklyRank = weeklyEntry.Rank
	}

	// Get monthly rank
	monthlyPeriod := getCurrentMonthPeriod()
	monthlyEntry, err := s.leaderboardRepo.GetUserRank(ctx, tenantID, userID, string(models.LeaderboardTypeMonthly), monthlyPeriod)
	monthlyRank := 0
	if err == nil && monthlyEntry != nil {
		monthlyRank = monthlyEntry.Rank
	}

	return &UserRankResponse{
		Global:  globalRank,
		Weekly:  weeklyRank,
		Monthly: monthlyRank,
	}, nil
}

// UpdateLeaderboards updates all leaderboard types for a tenant
func (s *LeaderboardService) UpdateLeaderboards(ctx context.Context, tenantID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		// Update global leaderboard
		if err := s.leaderboardRepo.UpdateScoresFromLevels(ctx, tenantID, string(models.LeaderboardTypeGlobal), ""); err != nil {
			return fmt.Errorf("failed to update global leaderboard: %w", err)
		}
		if err := s.leaderboardRepo.RecalculateRanks(ctx, tenantID, string(models.LeaderboardTypeGlobal), ""); err != nil {
			return fmt.Errorf("failed to recalculate global ranks: %w", err)
		}

		// Update weekly leaderboard
		weeklyPeriod := getCurrentWeekPeriod()
		if err := s.leaderboardRepo.UpdateScoresFromLevels(ctx, tenantID, string(models.LeaderboardTypeWeekly), weeklyPeriod); err != nil {
			return fmt.Errorf("failed to update weekly leaderboard: %w", err)
		}
		if err := s.leaderboardRepo.RecalculateRanks(ctx, tenantID, string(models.LeaderboardTypeWeekly), weeklyPeriod); err != nil {
			return fmt.Errorf("failed to recalculate weekly ranks: %w", err)
		}

		// Update monthly leaderboard
		monthlyPeriod := getCurrentMonthPeriod()
		if err := s.leaderboardRepo.UpdateScoresFromLevels(ctx, tenantID, string(models.LeaderboardTypeMonthly), monthlyPeriod); err != nil {
			return fmt.Errorf("failed to update monthly leaderboard: %w", err)
		}
		if err := s.leaderboardRepo.RecalculateRanks(ctx, tenantID, string(models.LeaderboardTypeMonthly), monthlyPeriod); err != nil {
			return fmt.Errorf("failed to recalculate monthly ranks: %w", err)
		}

		return nil
	})
}

// getCurrentWeekPeriod returns the current week in format "2024-W01"
func getCurrentWeekPeriod() string {
	now := time.Now().UTC()
	year, week := now.ISOWeek()
	return fmt.Sprintf("%d-W%02d", year, week)
}

// getCurrentMonthPeriod returns the current month in format "2024-01"
func getCurrentMonthPeriod() string {
	now := time.Now().UTC()
	return fmt.Sprintf("%d-%02d", now.Year(), now.Month())
}
