package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"quester/internal/modules/iam/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTransactionRollback(t *testing.T) {
	s := SetupIntegrationTest(t)
	ctx := context.Background()

	// Ensure User table exists
	err := s.DB.AutoMigrate(&models.User{})
	require.NoError(t, err)

	tm := database.NewGormTransactionManager(s.DB)
	tenantID := uuid.New()
	email := "rollback_test@" + uuid.New().String() + ".com"

	t.Run("should rollback changes on error", func(t *testing.T) {
		// Attempt to create user inside a transaction that returns error
		err := tm.Do(ctx, func(ctx context.Context) error {
			user := &models.User{
				TenantID:  tenantID,
				Email:     email,
				Password:  "hashed_password",
				FirstName: "Test",
				LastName:  "User",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			// 1. Create User (should succeed momentarily in tx)
			if err := s.DB.WithContext(ctx).Create(user).Error; err != nil {
				return err
			}

			// 2. Return an error to force rollback
			return errors.New("forcing rollback")
		})

		// Assert error was returned
		assert.Error(t, err)
		assert.Equal(t, "forcing rollback", err.Error())

		// Assert User does NOT exist in DB
		var count int64
		s.DB.Model(&models.User{}).Where("email = ?", email).Count(&count)
		assert.Equal(t, int64(0), count, "User should have been rolled back")
	})

	t.Run("should commit changes on success", func(t *testing.T) {
		successEmail := "commit_test@" + uuid.New().String() + ".com"

		err := tm.Do(ctx, func(ctx context.Context) error {
			user := &models.User{
				TenantID:  tenantID,
				Email:     successEmail,
				Password:  "hashed_password",
				FirstName: "Test",
				LastName:  "User",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			return s.DB.WithContext(ctx).Create(user).Error
		})

		// Assert no error
		assert.NoError(t, err)

		// Assert User EXISTS in DB
		var count int64
		s.DB.Model(&models.User{}).Where("email = ?", successEmail).Count(&count)
		assert.Equal(t, int64(1), count, "User should have been committed")
	})
}
