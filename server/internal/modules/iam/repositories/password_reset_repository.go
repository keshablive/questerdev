package repositories

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"quester/internal/modules/iam/models"
	"quester/internal/shared/database"
	"quester/internal/shared/errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PasswordResetRepository handles password reset token data access
type PasswordResetRepository struct {
	db *gorm.DB
}

// NewPasswordResetRepository creates a new password reset repository
func NewPasswordResetRepository(db *gorm.DB) *PasswordResetRepository {
	return &PasswordResetRepository{db: db}
}

// Create creates a new password reset token
func (r *PasswordResetRepository) Create(ctx context.Context, reset *models.PasswordReset) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	if err := db.WithContext(ctx).Create(reset).Error; err != nil {
		return fmt.Errorf("failed to create password reset: %w", err)
	}
	return nil
}

// FindByToken finds a password reset by token
// CRITICAL: Always filter by TenantID
func (r *PasswordResetRepository) FindByToken(ctx context.Context, tenantID uuid.UUID, token string) (*models.PasswordReset, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var reset models.PasswordReset
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND token = ?", tenantID, token).
		First(&reset).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrNotFound
		}
		return nil, fmt.Errorf("failed to find password reset: %w", err)
	}
	return &reset, nil
}

// MarkUsed marks a password reset token as used
// CRITICAL: Always filter by TenantID
func (r *PasswordResetRepository) MarkUsed(ctx context.Context, tenantID, id uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	now := time.Now()
	result := db.WithContext(ctx).
		Model(&models.PasswordReset{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Update("used_at", &now)

	if result.Error != nil {
		return fmt.Errorf("failed to mark password reset as used: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return errors.ErrNotFound
	}
	return nil
}

// DeleteByUserID deletes all password reset tokens for a user
// CRITICAL: Always filter by TenantID
func (r *PasswordResetRepository) DeleteByUserID(ctx context.Context, tenantID, userID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	result := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Delete(&models.PasswordReset{})

	if result.Error != nil {
		return fmt.Errorf("failed to delete password resets: %w", result.Error)
	}
	return nil
}

// DeleteExpired deletes all expired password reset tokens
func (r *PasswordResetRepository) DeleteExpired(ctx context.Context) (int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	result := db.WithContext(ctx).
		Where("expires_at < NOW()").
		Delete(&models.PasswordReset{})

	if result.Error != nil {
		return 0, fmt.Errorf("failed to delete expired resets: %w", result.Error)
	}
	return result.RowsAffected, nil
}

// GenerateToken generates a secure random token
func GenerateToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}
	return hex.EncodeToString(bytes), nil
}
