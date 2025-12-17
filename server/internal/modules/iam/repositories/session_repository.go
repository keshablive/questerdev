package repositories

import (
	"context"
	"fmt"

	"quester/internal/modules/iam/models"
	"quester/internal/shared/database"
	"quester/internal/shared/errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// SessionRepository handles session data access
type SessionRepository struct {
	db *gorm.DB
}

// NewSessionRepository creates a new session repository
func NewSessionRepository(db *gorm.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

// Create creates a new session
func (r *SessionRepository) Create(ctx context.Context, session *models.Session) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	if err := db.WithContext(ctx).Create(session).Error; err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}
	return nil
}

// FindByRefreshToken finds a session by refresh token
// CRITICAL: Always filter by TenantID
func (r *SessionRepository) FindByRefreshToken(ctx context.Context, tenantID uuid.UUID, refreshToken string) (*models.Session, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var session models.Session
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND refresh_token = ?", tenantID, refreshToken).
		First(&session).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrNotFound
		}
		return nil, fmt.Errorf("failed to find session: %w", err)
	}
	return &session, nil
}

// FindByUserID finds all sessions for a user
// CRITICAL: Always filter by TenantID
func (r *SessionRepository) FindByUserID(ctx context.Context, tenantID, userID uuid.UUID) ([]models.Session, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var sessions []models.Session
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Find(&sessions).Error

	if err != nil {
		return nil, fmt.Errorf("failed to find sessions: %w", err)
	}
	return sessions, nil
}

// DeleteByUserID deletes all sessions for a user (single-session policy)
// CRITICAL: Always filter by TenantID
func (r *SessionRepository) DeleteByUserID(ctx context.Context, tenantID, userID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	result := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Delete(&models.Session{})

	if result.Error != nil {
		return fmt.Errorf("failed to delete sessions: %w", result.Error)
	}
	return nil
}

// Delete deletes a specific session
// CRITICAL: Always filter by TenantID
func (r *SessionRepository) Delete(ctx context.Context, tenantID, sessionID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	result := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, sessionID).
		Delete(&models.Session{})

	if result.Error != nil {
		return fmt.Errorf("failed to delete session: %w", result.Error)
	}
	return nil
}

// DeleteExpired deletes all expired sessions
func (r *SessionRepository) DeleteExpired(ctx context.Context) (int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	result := db.WithContext(ctx).
		Where("expires_at < NOW()").
		Delete(&models.Session{})

	if result.Error != nil {
		return 0, fmt.Errorf("failed to delete expired sessions: %w", result.Error)
	}
	return result.RowsAffected, nil
}
