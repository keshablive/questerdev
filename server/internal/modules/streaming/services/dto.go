package services

import (
	"time"

	"github.com/google/uuid"
)

// ========================================
// Streamer DTOs
// ========================================

// ApplyStreamerInput is the input for applying to become a streamer
type ApplyStreamerInput struct {
	Bio string `json:"bio" validate:"max=1000"`
}

// StreamerResponse is the streamer response DTO
type StreamerResponse struct {
	UserID    uuid.UUID `json:"user_id"`
	Status    string    `json:"status"`
	Bio       string    `json:"bio"`
	CreatedAt time.Time `json:"created_at"`
}

// ========================================
// Stream DTOs
// ========================================

// CreateStreamInput is the input for creating a stream
type CreateStreamInput struct {
	Title       string     `json:"title" validate:"required,min=1,max=255"`
	Description string     `json:"description,omitempty" validate:"max=2000"`
	Thumbnail   string     `json:"thumbnail,omitempty"`
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
}

// UpdateStreamInput is the input for updating a stream
type UpdateStreamInput struct {
	Title       *string    `json:"title,omitempty" validate:"omitempty,min=1,max=255"`
	Description *string    `json:"description,omitempty" validate:"omitempty,max=2000"`
	Thumbnail   *string    `json:"thumbnail,omitempty"`
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
}

// StreamResponse is the stream response DTO
type StreamResponse struct {
	ID          uuid.UUID  `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	Username    string     `json:"username,omitempty"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Thumbnail   string     `json:"thumbnail,omitempty"`
	Status      string     `json:"status"`
	ViewerCount int        `json:"viewer_count"`
	HLSUrl      string     `json:"hls_url,omitempty"`
	ChatRoomID  *uuid.UUID `json:"chat_room_id,omitempty"`
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// StreamerStreamResponse includes stream key for the streamer
type StreamerStreamResponse struct {
	StreamResponse
	StreamKey string `json:"stream_key"`
	RTMPUrl   string `json:"rtmp_url"`
}

// ========================================
// VOD DTOs
// ========================================

// CreateVODInput is the input for creating a VOD
type CreateVODInput struct {
	Title       string `json:"title" validate:"required,min=1,max=255"`
	Description string `json:"description,omitempty" validate:"max=2000"`
	VideoURL    string `json:"video_url" validate:"required,url"`
	Thumbnail   string `json:"thumbnail,omitempty"`
	Duration    int    `json:"duration"` // seconds
}

// UpdateVODInput is the input for updating a VOD
type UpdateVODInput struct {
	Title       *string `json:"title,omitempty" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=2000"`
	Thumbnail   *string `json:"thumbnail,omitempty"`
	IsPublished *bool   `json:"is_published,omitempty"`
}

// VODResponse is the VOD response DTO
type VODResponse struct {
	ID          uuid.UUID  `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	Username    string     `json:"username,omitempty"`
	StreamID    *uuid.UUID `json:"stream_id,omitempty"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	VideoURL    string     `json:"video_url"`
	Thumbnail   string     `json:"thumbnail,omitempty"`
	Duration    int        `json:"duration"`
	ViewCount   int        `json:"view_count"`
	IsPublished bool       `json:"is_published"`
	CreatedAt   time.Time  `json:"created_at"`
}

// ========================================
// Watch Progress DTOs
// ========================================

// UpdateWatchProgressInput is the input for updating watch progress
type UpdateWatchProgressInput struct {
	Position int `json:"position" validate:"min=0"` // Current position in seconds
}
