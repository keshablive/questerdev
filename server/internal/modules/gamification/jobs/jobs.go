package jobs

import (
	"context"
	"time"

	"quester/internal/modules/gamification/services"
	"quester/internal/shared/logger"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// LeaderboardUpdateJob updates leaderboards periodically
type LeaderboardUpdateJob struct {
	leaderboardService *services.LeaderboardService
	db                 *gorm.DB
	interval           time.Duration
	stopCh             chan struct{}
}

// NewLeaderboardUpdateJob creates a new leaderboard update job
func NewLeaderboardUpdateJob(
	leaderboardService *services.LeaderboardService,
	db *gorm.DB,
	interval time.Duration,
) *LeaderboardUpdateJob {
	return &LeaderboardUpdateJob{
		leaderboardService: leaderboardService,
		db:                 db,
		interval:           interval,
		stopCh:             make(chan struct{}),
	}
}

// Start starts the background job
func (j *LeaderboardUpdateJob) Start() {
	logger.Info("Leaderboard update job started",
		logger.F("interval", j.interval.String()),
	)

	go func() {
		ticker := time.NewTicker(j.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				j.run()
			case <-j.stopCh:
				logger.Info("Leaderboard update job stopped")
				return
			}
		}
	}()
}

// Stop stops the background job
func (j *LeaderboardUpdateJob) Stop() {
	close(j.stopCh)
}

// run executes the leaderboard update for all tenants
func (j *LeaderboardUpdateJob) run() {
	ctx := context.Background()

	// Get all unique tenant IDs from user_levels table
	var tenantIDs []uuid.UUID
	if err := j.db.WithContext(ctx).
		Table("user_levels").
		Distinct("tenant_id").
		Pluck("tenant_id", &tenantIDs).Error; err != nil {
		logger.Error("Failed to get tenant IDs for leaderboard update", err)
		return
	}

	for _, tenantID := range tenantIDs {
		if err := j.leaderboardService.UpdateLeaderboards(ctx, tenantID); err != nil {
			logger.Error("Failed to update leaderboards for tenant", err,
				logger.F("tenant_id", tenantID.String()),
			)
			continue
		}
		logger.Debug("Updated leaderboards for tenant",
			logger.F("tenant_id", tenantID.String()),
		)
	}

	logger.Info("Leaderboard update complete",
		logger.F("tenants_processed", len(tenantIDs)),
	)
}

// RunOnce runs the job once immediately (useful for testing)
func (j *LeaderboardUpdateJob) RunOnce() {
	j.run()
}
