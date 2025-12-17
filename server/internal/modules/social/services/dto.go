package services

import (
	"time"

	"github.com/google/uuid"
)

// ========================================
// Post DTOs
// ========================================

// CreatePostInput is the input for creating a post
type CreatePostInput struct {
	Content   string   `json:"content" validate:"required,min=1,max=5000"`
	MediaURLs []string `json:"media_urls,omitempty"`
}

// UpdatePostInput is the input for updating a post
type UpdatePostInput struct {
	Content   *string  `json:"content,omitempty" validate:"omitempty,min=1,max=5000"`
	MediaURLs []string `json:"media_urls,omitempty"`
}

// PostResponse is the post response DTO
type PostResponse struct {
	ID           uuid.UUID         `json:"id"`
	UserID       uuid.UUID         `json:"user_id"`
	Username     string            `json:"username,omitempty"`
	AvatarURL    string            `json:"avatar_url,omitempty"`
	Content      string            `json:"content"`
	MediaURLs    []string          `json:"media_urls,omitempty"`
	LikeCount    int               `json:"like_count"`
	CommentCount int               `json:"comment_count"`
	IsLiked      bool              `json:"is_liked"`
	CreatedAt    time.Time         `json:"created_at"`
	Comments     []CommentResponse `json:"comments,omitempty"`
}

// ========================================
// Comment DTOs
// ========================================

// CreateCommentInput is the input for creating a comment
type CreateCommentInput struct {
	Content  string     `json:"content" validate:"required,min=1,max=2000"`
	ParentID *uuid.UUID `json:"parent_id,omitempty"`
}

// UpdateCommentInput is the input for updating a comment
type UpdateCommentInput struct {
	Content string `json:"content" validate:"required,min=1,max=2000"`
}

// CommentResponse is the comment response DTO
type CommentResponse struct {
	ID        uuid.UUID         `json:"id"`
	PostID    uuid.UUID         `json:"post_id"`
	UserID    uuid.UUID         `json:"user_id"`
	Username  string            `json:"username,omitempty"`
	AvatarURL string            `json:"avatar_url,omitempty"`
	ParentID  *uuid.UUID        `json:"parent_id,omitempty"`
	Content   string            `json:"content"`
	LikeCount int               `json:"like_count"`
	IsLiked   bool              `json:"is_liked"`
	CreatedAt time.Time         `json:"created_at"`
	Replies   []CommentResponse `json:"replies,omitempty"`
}

// ========================================
// Like DTOs
// ========================================

// ToggleLikeResponse is the response for toggling a like
type ToggleLikeResponse struct {
	IsLiked   bool `json:"is_liked"`
	LikeCount int  `json:"like_count"`
}

// ========================================
// Follow DTOs
// ========================================

// UserProfileResponse is a user profile with follow info
type UserProfileResponse struct {
	UserID         uuid.UUID `json:"user_id"`
	Username       string    `json:"username"`
	DisplayName    string    `json:"display_name,omitempty"`
	AvatarURL      string    `json:"avatar_url,omitempty"`
	Bio            string    `json:"bio,omitempty"`
	FollowerCount  int64     `json:"follower_count"`
	FollowingCount int64     `json:"following_count"`
	IsFollowing    bool      `json:"is_following"`
}

// FollowCountsResponse is the follow counts response
type FollowCountsResponse struct {
	FollowerCount  int64 `json:"follower_count"`
	FollowingCount int64 `json:"following_count"`
}
