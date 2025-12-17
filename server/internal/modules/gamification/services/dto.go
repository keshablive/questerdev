package services

import (
	"time"

	"quester/internal/modules/gamification/models"

	"github.com/google/uuid"
)

// ========================================
// XP DTOs
// ========================================

// XPSummaryResponse represents XP summary by category
type XPSummaryResponse struct {
	Total      int            `json:"total"`
	ByCategory map[string]int `json:"by_category"`
}

// XPTransactionResponse represents an XP transaction in responses
type XPTransactionResponse struct {
	ID        uuid.UUID  `json:"id"`
	Amount    int        `json:"amount"`
	Category  string     `json:"category"`
	Source    string     `json:"source"`
	SourceID  *uuid.UUID `json:"source_id,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

// AwardXPInput represents input for awarding XP
type AwardXPInput struct {
	UserID   uuid.UUID  `json:"user_id" validate:"required"`
	Amount   int        `json:"amount" validate:"required,min=1"`
	Category string     `json:"category" validate:"required,oneof=general quest social learning"`
	Source   string     `json:"source"`
	SourceID *uuid.UUID `json:"source_id"`
}

// XPGainedResponse represents the response after XP is awarded
type XPGainedResponse struct {
	Amount    int    `json:"amount"`
	NewTotal  int    `json:"new_total"`
	LeveledUp bool   `json:"leveled_up"`
	OldLevel  int    `json:"old_level,omitempty"`
	NewLevel  int    `json:"new_level,omitempty"`
	OldTier   string `json:"old_tier,omitempty"`
	NewTier   string `json:"new_tier,omitempty"`
}

// ========================================
// Level DTOs
// ========================================

// LevelResponse represents a user's level in responses
type LevelResponse struct {
	Level      int    `json:"level"`
	Tier       string `json:"tier"`
	TotalXP    int    `json:"total_xp"`
	TotalCoins int    `json:"total_coins"`
	XPToNext   int    `json:"xp_to_next"`
	Progress   int    `json:"progress_percent"` // 0-100
}

// LevelThresholdResponse represents a level threshold
type LevelThresholdResponse struct {
	Level      int    `json:"level"`
	XPRequired int    `json:"xp_required"`
	Tier       string `json:"tier"`
}

// ========================================
// Badge DTOs
// ========================================

// BadgeResponse represents a badge in responses
type BadgeResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Type        string    `json:"type"`
	Icon        string    `json:"icon"`
	IsActive    bool      `json:"is_active,omitempty"`
}

// UserBadgeResponse represents a user's earned badge
type UserBadgeResponse struct {
	Badge    BadgeResponse `json:"badge"`
	EarnedAt time.Time     `json:"earned_at"`
}

// CreateBadgeInput represents input for creating a badge
type CreateBadgeInput struct {
	Name        string `json:"name" validate:"required,min=1,max=100"`
	Description string `json:"description"`
	Type        string `json:"type" validate:"required,oneof=achievement skill milestone event social challenge collection special seasonal legendary"`
	Icon        string `json:"icon"`
	Criteria    string `json:"criteria"` // JSON string
}

// UpdateBadgeInput represents input for updating a badge
type UpdateBadgeInput struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Type        *string `json:"type,omitempty"`
	Icon        *string `json:"icon,omitempty"`
	Criteria    *string `json:"criteria,omitempty"`
	IsActive    *bool   `json:"is_active,omitempty"`
}

// AwardBadgeInput represents input for manually awarding a badge
type AwardBadgeInput struct {
	UserID uuid.UUID `json:"user_id" validate:"required"`
}

// ========================================
// Leaderboard DTOs
// ========================================

// LeaderboardEntry represents an entry on a leaderboard
type LeaderboardEntry struct {
	Rank   int       `json:"rank"`
	UserID uuid.UUID `json:"user_id"`
	Score  int       `json:"score"`
	// These would be populated from user data
	Username  string `json:"username,omitempty"`
	AvatarURL string `json:"avatar_url,omitempty"`
}

// LeaderboardResponse represents a full leaderboard
type LeaderboardResponse struct {
	Type    string             `json:"type"`
	Period  string             `json:"period,omitempty"`
	Entries []LeaderboardEntry `json:"entries"`
}

// UserRankResponse represents a user's ranks on all leaderboards
type UserRankResponse struct {
	Global  int `json:"global"`
	Weekly  int `json:"weekly"`
	Monthly int `json:"monthly"`
}

// ========================================
// Conversion Helpers
// ========================================

// ToXPTransactionResponse converts model to response
func ToXPTransactionResponse(tx *models.XPTransaction) XPTransactionResponse {
	return XPTransactionResponse{
		ID:        tx.ID,
		Amount:    tx.Amount,
		Category:  tx.Category,
		Source:    tx.Source,
		SourceID:  tx.SourceID,
		CreatedAt: tx.CreatedAt,
	}
}

// ToXPTransactionResponses converts a slice of models to responses
func ToXPTransactionResponses(txs []models.XPTransaction) []XPTransactionResponse {
	responses := make([]XPTransactionResponse, len(txs))
	for i, tx := range txs {
		responses[i] = ToXPTransactionResponse(&tx)
	}
	return responses
}

// ToBadgeResponse converts model to response
func ToBadgeResponse(badge *models.Badge) BadgeResponse {
	return BadgeResponse{
		ID:          badge.ID,
		Name:        badge.Name,
		Description: badge.Description,
		Type:        string(badge.Type),
		Icon:        badge.Icon,
		IsActive:    badge.IsActive,
	}
}

// ToBadgeResponses converts a slice of models to responses
func ToBadgeResponses(badges []models.Badge) []BadgeResponse {
	responses := make([]BadgeResponse, len(badges))
	for i, badge := range badges {
		responses[i] = ToBadgeResponse(&badge)
	}
	return responses
}

// ToUserBadgeResponse converts model to response
func ToUserBadgeResponse(ub *models.UserBadge) UserBadgeResponse {
	resp := UserBadgeResponse{
		EarnedAt: ub.EarnedAt,
	}
	if ub.Badge != nil {
		resp.Badge = ToBadgeResponse(ub.Badge)
	}
	return resp
}

// ToUserBadgeResponses converts a slice of models to responses
func ToUserBadgeResponses(ubs []models.UserBadge) []UserBadgeResponse {
	responses := make([]UserBadgeResponse, len(ubs))
	for i, ub := range ubs {
		responses[i] = ToUserBadgeResponse(&ub)
	}
	return responses
}

// ToLeaderboardEntry converts model to entry
func ToLeaderboardEntry(lb *models.Leaderboard) LeaderboardEntry {
	return LeaderboardEntry{
		Rank:   lb.Rank,
		UserID: lb.UserID,
		Score:  lb.Score,
	}
}

// ToLeaderboardEntries converts a slice of models to entries
func ToLeaderboardEntries(lbs []models.Leaderboard) []LeaderboardEntry {
	entries := make([]LeaderboardEntry, len(lbs))
	for i, lb := range lbs {
		entries[i] = ToLeaderboardEntry(&lb)
	}
	return entries
}

// ToLevelThresholdResponse converts model to response
func ToLevelThresholdResponse(lt *models.LevelThreshold) LevelThresholdResponse {
	return LevelThresholdResponse{
		Level:      lt.Level,
		XPRequired: lt.XPRequired,
		Tier:       string(lt.Tier),
	}
}

// ToLevelThresholdResponses converts a slice of models to responses
func ToLevelThresholdResponses(lts []models.LevelThreshold) []LevelThresholdResponse {
	responses := make([]LevelThresholdResponse, len(lts))
	for i, lt := range lts {
		responses[i] = ToLevelThresholdResponse(&lt)
	}
	return responses
}
