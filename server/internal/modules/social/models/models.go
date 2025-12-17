package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Domain errors
var (
	ErrPostNotFound     = errors.New("post not found")
	ErrCommentNotFound  = errors.New("comment not found")
	ErrAlreadyLiked     = errors.New("already liked")
	ErrNotLiked         = errors.New("not liked")
	ErrAlreadyFollowing = errors.New("already following")
	ErrNotFollowing     = errors.New("not following")
	ErrCannotFollowSelf = errors.New("cannot follow yourself")
)

// Post represents a social media post
type Post struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID      `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID       uuid.UUID      `gorm:"type:uuid;not null;index" json:"user_id"`
	Content      string         `gorm:"type:text" json:"content"`
	MediaURLs    string         `gorm:"type:jsonb" json:"media_urls,omitempty"` // JSON array
	LikeCount    int            `gorm:"default:0" json:"like_count"`
	CommentCount int            `gorm:"default:0" json:"comment_count"`
	IsPublished  bool           `gorm:"default:true" json:"is_published"`
	IsHidden     bool           `gorm:"default:false" json:"is_hidden"` // Admin moderation
	CreatedAt    time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Comments []Comment `gorm:"foreignKey:PostID" json:"comments,omitempty"`
}

// Comment represents a comment on a post
type Comment struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID  uuid.UUID      `gorm:"type:uuid;not null;index" json:"tenant_id"`
	PostID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"post_id"`
	UserID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"user_id"`
	ParentID  *uuid.UUID     `gorm:"type:uuid;index" json:"parent_id,omitempty"` // For nested replies
	Content   string         `gorm:"type:text;not null" json:"content"`
	LikeCount int            `gorm:"default:0" json:"like_count"`
	IsHidden  bool           `gorm:"default:false" json:"is_hidden"` // Admin moderation
	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Nested replies
	Replies []Comment `gorm:"foreignKey:ParentID" json:"replies,omitempty"`
}

// Like represents a like on a post or comment
type Like struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID   uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID     uuid.UUID `gorm:"type:uuid;not null;index:idx_like_unique,unique" json:"user_id"`
	TargetType string    `gorm:"type:varchar(20);not null;index:idx_like_unique,unique" json:"target_type"` // post, comment
	TargetID   uuid.UUID `gorm:"type:uuid;not null;index:idx_like_unique,unique" json:"target_id"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// Follow represents a follow relationship
type Follow struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	FollowerID  uuid.UUID `gorm:"type:uuid;not null;index:idx_follow_unique,unique" json:"follower_id"`
	FollowingID uuid.UUID `gorm:"type:uuid;not null;index:idx_follow_unique,unique" json:"following_id"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// Target types for likes
const (
	TargetTypePost    = "post"
	TargetTypeComment = "comment"
)

// TableName sets custom table names
func (Post) TableName() string    { return "posts" }
func (Comment) TableName() string { return "comments" }
func (Like) TableName() string    { return "likes" }
func (Follow) TableName() string  { return "follows" }
