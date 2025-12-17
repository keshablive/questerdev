package services

import (
	"context"
	"fmt"

	"quester/internal/modules/social/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
)

// FollowService handles follow business logic
type FollowService struct {
	followRepo FollowRepository
	tm         database.TransactionManager
}

// NewFollowService creates a new follow service
func NewFollowService(followRepo FollowRepository, tm database.TransactionManager) *FollowService {
	return &FollowService{
		followRepo: followRepo,
		tm:         tm,
	}
}

// Follow follows a user
func (s *FollowService) Follow(ctx context.Context, tenantID, followerID, followingID uuid.UUID) error {
	if followerID == followingID {
		return models.ErrCannotFollowSelf
	}

	return s.tm.Do(ctx, func(ctx context.Context) error {
		isFollowing, err := s.followRepo.IsFollowing(ctx, tenantID, followerID, followingID)
		if err != nil {
			return fmt.Errorf("failed to check follow status: %w", err)
		}

		if isFollowing {
			return models.ErrAlreadyFollowing
		}

		follow := &models.Follow{
			TenantID:    tenantID,
			FollowerID:  followerID,
			FollowingID: followingID,
		}

		if err := s.followRepo.Follow(ctx, follow); err != nil {
			return fmt.Errorf("failed to follow: %w", err)
		}

		return nil
	})
}

// Unfollow unfollows a user
func (s *FollowService) Unfollow(ctx context.Context, tenantID, followerID, followingID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		isFollowing, err := s.followRepo.IsFollowing(ctx, tenantID, followerID, followingID)
		if err != nil {
			return fmt.Errorf("failed to check follow status: %w", err)
		}

		if !isFollowing {
			return models.ErrNotFollowing
		}

		return s.followRepo.Unfollow(ctx, tenantID, followerID, followingID)
	})
}

// IsFollowing checks if user is following another
func (s *FollowService) IsFollowing(ctx context.Context, tenantID, followerID, followingID uuid.UUID) (bool, error) {
	return s.followRepo.IsFollowing(ctx, tenantID, followerID, followingID)
}

// GetFollowers returns followers of a user
func (s *FollowService) GetFollowers(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]uuid.UUID, int64, error) {
	return s.followRepo.GetFollowers(ctx, tenantID, userID, page, pageSize)
}

// GetFollowing returns users that a user follows
func (s *FollowService) GetFollowing(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]uuid.UUID, int64, error) {
	return s.followRepo.GetFollowing(ctx, tenantID, userID, page, pageSize)
}

// GetCounts returns follower and following counts
func (s *FollowService) GetCounts(ctx context.Context, tenantID, userID uuid.UUID) (*FollowCountsResponse, error) {
	followers, err := s.followRepo.CountFollowers(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to count followers: %w", err)
	}

	following, err := s.followRepo.CountFollowing(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to count following: %w", err)
	}

	return &FollowCountsResponse{
		FollowerCount:  followers,
		FollowingCount: following,
	}, nil
}
