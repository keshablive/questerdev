package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Domain errors
var (
	ErrBadgeNotFound  = errors.New("badge not found")
	ErrAlreadyEarned  = errors.New("badge already earned")
	ErrLevelNotFound  = errors.New("level not found")
	ErrInvalidAmount  = errors.New("invalid amount")
	ErrDuplicateAward = errors.New("duplicate award")
)

// BadgeType represents the type of badge
type BadgeType string

const (
	BadgeTypeAchievement BadgeType = "achievement"
	BadgeTypeSkill       BadgeType = "skill"
	BadgeTypeMilestone   BadgeType = "milestone"
	BadgeTypeEvent       BadgeType = "event"
	BadgeTypeSocial      BadgeType = "social"
	BadgeTypeChallenge   BadgeType = "challenge"
	BadgeTypeCollection  BadgeType = "collection"
	BadgeTypeSpecial     BadgeType = "special"
	BadgeTypeSeasonal    BadgeType = "seasonal"
	BadgeTypeLegendary   BadgeType = "legendary"
)

// Tier represents user tier levels
type Tier string

const (
	TierBronze   Tier = "bronze"
	TierSilver   Tier = "silver"
	TierGold     Tier = "gold"
	TierPlatinum Tier = "platinum"
	TierDiamond  Tier = "diamond"
)

// XPCategory represents categories for XP
type XPCategory string

const (
	XPCategoryGeneral  XPCategory = "general"
	XPCategoryQuest    XPCategory = "quest"
	XPCategorySocial   XPCategory = "social"
	XPCategoryLearning XPCategory = "learning"
)

// LeaderboardType represents types of leaderboards
type LeaderboardType string

const (
	LeaderboardTypeGlobal  LeaderboardType = "global"
	LeaderboardTypeWeekly  LeaderboardType = "weekly"
	LeaderboardTypeMonthly LeaderboardType = "monthly"
)

// XPTransaction represents a log of XP changes (audit trail)
type XPTransaction struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID  uuid.UUID  `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	Amount    int        `gorm:"not null" json:"amount"` // positive = earn, negative = spend
	Category  string     `gorm:"type:varchar(50);default:'general'" json:"category"`
	Source    string     `gorm:"type:varchar(100)" json:"source"`      // event type that triggered
	SourceID  *uuid.UUID `gorm:"type:uuid" json:"source_id,omitempty"` // related entity ID
	CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`
}

// Level represents a user's level and progression
type Level struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_level_user_tenant" json:"user_id"`
	CurrentLevel int       `gorm:"default:1" json:"current_level"`
	TotalXP      int       `gorm:"default:0" json:"total_xp"`
	TotalCoins   int       `gorm:"default:0" json:"total_coins"` // NEW: separate coin balance
	Tier         Tier      `gorm:"type:varchar(20);default:'bronze'" json:"tier"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// LevelThreshold represents configurable level thresholds (per-tenant)
type LevelThreshold struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID   *uuid.UUID `gorm:"type:uuid;index" json:"tenant_id,omitempty"` // nullable for global defaults
	Level      int        `gorm:"not null" json:"level"`
	XPRequired int        `gorm:"not null" json:"xp_required"`
	Tier       Tier       `gorm:"type:varchar(20)" json:"tier"`
}

// Badge represents a badge definition
type Badge struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	Name        string    `gorm:"type:varchar(100);not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Type        BadgeType `gorm:"type:varchar(20)" json:"type"`
	Icon        string    `gorm:"type:varchar(500)" json:"icon"`
	Criteria    string    `gorm:"type:jsonb" json:"criteria"` // JSON criteria for auto-award
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// UserBadge represents a badge earned by a user
type UserBadge struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID   uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	BadgeID  uuid.UUID `gorm:"type:uuid;not null;index" json:"badge_id"`
	Badge    *Badge    `gorm:"foreignKey:BadgeID" json:"badge,omitempty"`
	EarnedAt time.Time `gorm:"autoCreateTime" json:"earned_at"`
}

// Leaderboard represents a leaderboard entry
type Leaderboard struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID  uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	Type      string    `gorm:"type:varchar(50);not null" json:"type"` // global, weekly, monthly
	Score     int       `gorm:"default:0" json:"score"`
	Rank      int       `gorm:"default:0" json:"rank"`
	Period    string    `gorm:"type:varchar(20)" json:"period"` // 2024-W01, 2024-01, or empty for global
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName sets custom table names
func (XPTransaction) TableName() string  { return "xp_transactions" }
func (Level) TableName() string          { return "user_levels" }
func (LevelThreshold) TableName() string { return "level_thresholds" }
func (Badge) TableName() string          { return "badges" }
func (UserBadge) TableName() string      { return "user_badges" }
func (Leaderboard) TableName() string    { return "leaderboards" }
