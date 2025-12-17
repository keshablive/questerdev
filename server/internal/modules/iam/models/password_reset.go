package models

import (
	"time"

	"github.com/google/uuid"
)

// PasswordReset represents a password reset token
type PasswordReset struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	TenantID  uuid.UUID  `gorm:"type:uuid;not null;index" json:"tenant_id"`
	Token     string     `gorm:"type:varchar(255);not null;uniqueIndex" json:"-"`
	ExpiresAt time.Time  `gorm:"not null" json:"expires_at"`
	UsedAt    *time.Time `json:"used_at,omitempty"`
	CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`
}

// TableName sets the table name for PasswordReset
func (PasswordReset) TableName() string {
	return "password_resets"
}

// IsExpired checks if the reset token has expired
func (p *PasswordReset) IsExpired() bool {
	return time.Now().After(p.ExpiresAt)
}

// IsUsed checks if the reset token has been used
func (p *PasswordReset) IsUsed() bool {
	return p.UsedAt != nil
}

// IsValid checks if the reset token is valid (not expired and not used)
func (p *PasswordReset) IsValid() bool {
	return !p.IsExpired() && !p.IsUsed()
}
