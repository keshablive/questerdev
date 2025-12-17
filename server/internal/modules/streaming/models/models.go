package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Domain errors
var (
	ErrStreamNotFound      = errors.New("stream not found")
	ErrVODNotFound         = errors.New("vod not found")
	ErrRecordingNotFound   = errors.New("recording not found")
	ErrNotApprovedStreamer = errors.New("user is not an approved streamer")
	ErrStreamAlreadyLive   = errors.New("stream is already live")
	ErrStreamNotLive       = errors.New("stream is not live")
)

// StreamStatus represents the status of a stream
type StreamStatus string

const (
	StreamStatusIdle      StreamStatus = "idle"
	StreamStatusLive      StreamStatus = "live"
	StreamStatusEnded     StreamStatus = "ended"
	StreamStatusRecording StreamStatus = "recording"
	StreamStatusScheduled StreamStatus = "scheduled"
)

// StreamerStatus represents the approval status
type StreamerStatus string

const (
	StreamerPending  StreamerStatus = "pending"
	StreamerApproved StreamerStatus = "approved"
	StreamerRejected StreamerStatus = "rejected"
)

// Streamer represents an approved streamer
type Streamer struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID  uuid.UUID      `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID    uuid.UUID      `gorm:"type:uuid;not null;index:idx_streamer_user,unique" json:"user_id"`
	Status    StreamerStatus `gorm:"type:varchar(20);default:'pending'" json:"status"`
	StreamKey string         `gorm:"type:varchar(255)" json:"-"` // Generated on approval
	Bio       string         `gorm:"type:text" json:"bio"`
	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
}

// Stream represents a live stream
type Stream struct {
	ID          uuid.UUID    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID    `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID      uuid.UUID    `gorm:"type:uuid;not null;index" json:"user_id"`
	Title       string       `gorm:"type:varchar(255);not null" json:"title"`
	Description string       `gorm:"type:text" json:"description"`
	Thumbnail   string       `gorm:"type:varchar(500)" json:"thumbnail"`
	StreamKey   string       `gorm:"type:varchar(255);not null" json:"-"` // Never expose
	Status      StreamStatus `gorm:"type:varchar(20);default:'idle'" json:"status"`
	ViewerCount int          `gorm:"default:0" json:"viewer_count"`
	RTMPUrl     string       `gorm:"type:varchar(500)" json:"rtmp_url,omitempty"`
	HLSUrl      string       `gorm:"type:varchar(500)" json:"hls_url,omitempty"`
	ChatRoomID  *uuid.UUID   `gorm:"type:uuid" json:"chat_room_id,omitempty"` // Messaging integration
	ScheduledAt *time.Time   `json:"scheduled_at,omitempty"`
	StartedAt   *time.Time   `json:"started_at,omitempty"`
	EndedAt     *time.Time   `json:"ended_at,omitempty"`
	CreatedAt   time.Time    `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time    `gorm:"autoUpdateTime" json:"updated_at"`
}

// VOD represents a video on demand
type VOD struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	StreamID    *uuid.UUID `gorm:"type:uuid;index" json:"stream_id,omitempty"` // If from recording
	Title       string     `gorm:"type:varchar(255);not null" json:"title"`
	Description string     `gorm:"type:text" json:"description"`
	VideoURL    string     `gorm:"type:varchar(500);not null" json:"video_url"`
	Thumbnail   string     `gorm:"type:varchar(500)" json:"thumbnail"`
	Duration    int        `gorm:"default:0" json:"duration"` // in seconds
	ViewCount   int        `gorm:"default:0" json:"view_count"`
	IsPublished bool       `gorm:"default:true" json:"is_published"`
	CreatedAt   time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

// Recording represents a stream recording
type Recording struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID  uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	StreamID  uuid.UUID `gorm:"type:uuid;not null;index" json:"stream_id"`
	FileURL   string    `gorm:"type:varchar(500);not null" json:"file_url"`
	FileSize  int64     `gorm:"default:0" json:"file_size"` // in bytes
	Duration  int       `gorm:"default:0" json:"duration"`  // in seconds
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// WatchProgress tracks user watch time for XP
type WatchProgress struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;index:idx_watch_user_target,unique" json:"user_id"`
	TargetType   string    `gorm:"type:varchar(20);not null;index:idx_watch_user_target,unique" json:"target_type"` // stream, vod
	TargetID     uuid.UUID `gorm:"type:uuid;not null;index:idx_watch_user_target,unique" json:"target_id"`
	WatchedMins  int       `gorm:"default:0" json:"watched_mins"`
	LastXPMins   int       `gorm:"default:0" json:"last_xp_mins"`  // Mins at last XP award
	LastPosition int       `gorm:"default:0" json:"last_position"` // seconds
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// Comment represents a comment on a VOD
type Comment struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID  uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	VODID     uuid.UUID `gorm:"type:uuid;not null;index" json:"vod_id"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// Report represents a moderation report
type Report struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	ReporterID  uuid.UUID `gorm:"type:uuid;not null;index" json:"reporter_id"`
	TargetID    uuid.UUID `gorm:"type:uuid;not null;index" json:"target_id"`
	TargetType  string    `gorm:"type:varchar(20);not null" json:"target_type"` // stream, vod, comment
	Reason      string    `gorm:"type:varchar(50);not null" json:"reason"`
	Description string    `gorm:"type:text" json:"description"`
	Status      string    `gorm:"type:varchar(20);default:'pending'" json:"status"` // pending, resolved, dismissed
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName sets custom table names
func (Streamer) TableName() string      { return "streamers" }
func (Stream) TableName() string        { return "streams" }
func (VOD) TableName() string           { return "vods" }
func (Recording) TableName() string     { return "recordings" }
func (WatchProgress) TableName() string { return "watch_progress" }
func (Comment) TableName() string       { return "comments" }
func (Report) TableName() string        { return "reports" }

// Target types
const (
	TargetTypeStream = "stream"
	TargetTypeVOD    = "vod"
)
