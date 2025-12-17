package services

import (
	"context"
	"fmt"
	"time"

	"quester/internal/modules/iam/models"
	"quester/internal/modules/iam/repositories"
	"quester/internal/shared/database"
	"quester/internal/shared/email"
	"quester/internal/shared/errors"
	"quester/internal/shared/events"
	"quester/internal/shared/jwt"
	"quester/internal/shared/logger"
	"quester/internal/shared/oauth"
	"quester/internal/shared/validation"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// AuthService handles authentication business logic
type AuthService struct {
	userRepo     UserRepository
	sessionRepo  SessionRepository
	resetRepo    PasswordResetRepository
	emailService email.EmailService
	frontendURL  string
	googleClient *oauth.GoogleClient
	appleClient  *oauth.AppleClient
	tm           database.TransactionManager
}

// NewAuthService creates a new auth service
func NewAuthService(
	userRepo UserRepository,
	sessionRepo SessionRepository,
	resetRepo PasswordResetRepository,
	emailService email.EmailService,
	frontendURL string,
	googleClient *oauth.GoogleClient,
	appleClient *oauth.AppleClient,
	tm database.TransactionManager,
) *AuthService {
	return &AuthService{
		userRepo:     userRepo,
		sessionRepo:  sessionRepo,
		resetRepo:    resetRepo,
		emailService: emailService,
		frontendURL:  frontendURL,
		googleClient: googleClient,
		appleClient:  appleClient,
		tm:           tm,
	}
}

// RegisterInput represents registration input
type RegisterInput struct {
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8"`
	FirstName string `json:"first_name" validate:"required"`
	LastName  string `json:"last_name" validate:"required"`
}

// LoginInput represents login input
type LoginInput struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// RefreshInput represents refresh token input
type RefreshInput struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// ForgotPasswordInput represents forgot password input
type ForgotPasswordInput struct {
	Email string `json:"email" validate:"required,email"`
}

// ResetPasswordInput represents reset password input
type ResetPasswordInput struct {
	Token    string `json:"token" validate:"required"`
	Password string `json:"password" validate:"required,min=8"`
}

// GoogleLoginInput represents Google OAuth input
type GoogleLoginInput struct {
	IDToken string `json:"id_token" validate:"required"`
}

// AppleLoginInput represents Apple Sign-In input
type AppleLoginInput struct {
	IdentityToken string `json:"identity_token" validate:"required"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
}

// AuthResponse represents authentication response
type AuthResponse struct {
	User         *UserResponse `json:"user"`
	AccessToken  string        `json:"access_token"`
	RefreshToken string        `json:"refresh_token"`
	ExpiresIn    int64         `json:"expires_in"`
}

// TokenResponse represents token refresh response
type TokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int64  `json:"expires_in"`
}

// UserResponse represents user data in responses
type UserResponse struct {
	ID        uuid.UUID `json:"id"`
	TenantID  uuid.UUID `json:"tenant_id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Avatar    string    `json:"avatar,omitempty"`
	IsActive  bool      `json:"is_active"`
	Roles     []string  `json:"roles"`
}

// Register registers a new user
func (s *AuthService) Register(ctx context.Context, tenantID uuid.UUID, input RegisterInput) (*AuthResponse, error) {
	// Validate input
	if err := validation.Struct(input); err != nil {
		return nil, errors.ErrValidation.WithMessage(validation.FormatErrors(err).Error())
	}

	var authResponse *AuthResponse

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		// Check if user already exists
		existing, _ := s.userRepo.FindByEmail(ctx, tenantID, input.Email)
		if existing != nil {
			return errors.ErrConflict.WithMessage("User with this email already exists")
		}

		// Hash password (bcrypt cost 12+)
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), 12)
		if err != nil {
			return fmt.Errorf("failed to hash password: %w", err)
		}

		// Create user
		user := &models.User{
			TenantID:  tenantID,
			Email:     input.Email,
			Password:  string(hashedPassword),
			FirstName: input.FirstName,
			LastName:  input.LastName,
			IsActive:  true,
		}

		if err := s.userRepo.Create(ctx, user); err != nil {
			return fmt.Errorf("failed to create user: %w", err)
		}

		// Generate tokens
		var errSession error
		authResponse, errSession = s.createSession(ctx, tenantID, user)
		if errSession != nil {
			return errSession
		}

		// Publish event for feedback loop
		events.Publish(ctx, events.EventUserCreated, tenantID, map[string]interface{}{
			"user_id":    user.ID.String(),
			"first_name": user.FirstName,
		})

		logger.Info("User registered",
			logger.F("user_id", user.ID.String()),
			logger.F("tenant_id", tenantID.String()),
		)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return authResponse, nil
}

// Login authenticates a user
func (s *AuthService) Login(ctx context.Context, tenantID uuid.UUID, input LoginInput) (*AuthResponse, error) {
	// Validate input
	if err := validation.Struct(input); err != nil {
		return nil, errors.ErrValidation.WithMessage(validation.FormatErrors(err).Error())
	}

	var authResponse *AuthResponse

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		// Find user by email
		user, err := s.userRepo.FindByEmail(ctx, tenantID, input.Email)
		if err != nil {
			// Generic error to prevent email enumeration
			return errors.ErrUnauthorized.WithMessage("Invalid credentials")
		}

		// Verify password
		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
			return errors.ErrUnauthorized.WithMessage("Invalid credentials")
		}

		// Check if user is active
		if !user.IsActive {
			return errors.ErrUnauthorized.WithMessage("Account is inactive")
		}

		// Delete existing sessions (single-session policy)
		if err := s.sessionRepo.DeleteByUserID(ctx, tenantID, user.ID); err != nil {
			logger.Error("Failed to delete existing sessions", err,
				logger.F("user_id", user.ID.String()),
			)
		}

		// Create new session
		var errSession error
		authResponse, errSession = s.createSession(ctx, tenantID, user)
		if errSession != nil {
			return errSession
		}

		// Publish event for feedback loop
		events.Publish(ctx, "auth.login", tenantID, map[string]interface{}{
			"user_id":    user.ID.String(),
			"first_name": user.FirstName,
		})

		logger.Info("User logged in",
			logger.F("user_id", user.ID.String()),
			logger.F("tenant_id", tenantID.String()),
		)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return authResponse, nil
}

// Refresh refreshes an access token
func (s *AuthService) Refresh(ctx context.Context, tenantID uuid.UUID, input RefreshInput) (*TokenResponse, error) {
	// Validate input
	if err := validation.Struct(input); err != nil {
		return nil, errors.ErrValidation.WithMessage(validation.FormatErrors(err).Error())
	}

	// Find session by refresh token
	session, err := s.sessionRepo.FindByRefreshToken(ctx, tenantID, input.RefreshToken)
	if err != nil {
		return nil, errors.ErrUnauthorized.WithMessage("Invalid refresh token")
	}

	// Check if session is expired
	if time.Now().After(session.ExpiresAt) {
		// Delete expired session
		s.sessionRepo.Delete(ctx, tenantID, session.ID)
		return nil, errors.ErrTokenExpired.WithMessage("Refresh token has expired")
	}

	// Get user for token claims
	user, err := s.userRepo.FindByID(ctx, tenantID, session.UserID)
	if err != nil {
		return nil, errors.ErrUnauthorized.WithMessage("User not found")
	}

	// Generate new access token (same refresh token - no rotation)
	accessToken, err := jwt.GenerateAccessToken(user.ID, tenantID, user.Email, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	return &TokenResponse{
		AccessToken: accessToken,
		ExpiresIn:   int64(jwt.GetConfig().Expiry.Seconds()),
	}, nil
}

// Logout logs out a user
func (s *AuthService) Logout(ctx context.Context, tenantID, userID uuid.UUID) error {
	// Delete all sessions for user (ensures complete logout)
	if err := s.sessionRepo.DeleteByUserID(ctx, tenantID, userID); err != nil {
		return fmt.Errorf("failed to logout: %w", err)
	}

	// Publish event
	events.Publish(ctx, "auth.logout", tenantID, map[string]interface{}{
		"user_id": userID.String(),
	})

	logger.Info("User logged out",
		logger.F("user_id", userID.String()),
		logger.F("tenant_id", tenantID.String()),
	)

	return nil
}

// GetProfile gets the current user's profile
func (s *AuthService) GetProfile(ctx context.Context, tenantID, userID uuid.UUID) (*UserResponse, error) {
	user, err := s.userRepo.FindByID(ctx, tenantID, userID)
	if err != nil {
		return nil, errors.ErrNotFound.WithMessage("User not found")
	}

	return s.toUserResponse(user), nil
}

// ForgotPassword initiates password reset
func (s *AuthService) ForgotPassword(ctx context.Context, tenantID uuid.UUID, input ForgotPasswordInput) error {
	// Validate input
	if err := validation.Struct(input); err != nil {
		return errors.ErrValidation.WithMessage(validation.FormatErrors(err).Error())
	}

	return s.tm.Do(ctx, func(ctx context.Context) error {
		// Find user (don't reveal if email exists)
		user, err := s.userRepo.FindByEmail(ctx, tenantID, input.Email)
		if err != nil {
			// Don't reveal that email doesn't exist
			logger.Info("Password reset requested for non-existent email",
				logger.F("tenant_id", tenantID.String()),
			)
			return nil
		}

		// Delete any existing reset tokens for this user
		s.resetRepo.DeleteByUserID(ctx, tenantID, user.ID)

		// Generate reset token
		token, err := repositories.GenerateToken()
		if err != nil {
			return fmt.Errorf("failed to generate reset token: %w", err)
		}

		// Create password reset record
		reset := &models.PasswordReset{
			UserID:    user.ID,
			TenantID:  tenantID,
			Token:     token,
			ExpiresAt: time.Now().Add(1 * time.Hour), // 1 hour expiry
		}

		if err := s.resetRepo.Create(ctx, reset); err != nil {
			return fmt.Errorf("failed to create password reset: %w", err)
		}

		// Construct reset link
		resetLink := fmt.Sprintf("%s/reset-password?token=%s", s.frontendURL, token)

		// Send password reset email
		if s.emailService != nil {
			go func() {
				if err := s.emailService.SendPasswordReset(context.Background(), user.Email, user.FirstName, resetLink); err != nil {
					logger.Error("Failed to send password reset email", err,
						logger.F("user_id", user.ID.String()),
					)
				} else {
					logger.Info("Password reset email sent",
						logger.F("user_id", user.ID.String()),
					)
				}
			}()
		} else {
			// Fallback for development without email service
			logger.Info("Password reset token created (no email service configured)",
				logger.F("user_id", user.ID.String()),
				logger.F("reset_link", resetLink),
			)
		}
		return nil
	})
}

// ResetPassword resets password with token
func (s *AuthService) ResetPassword(ctx context.Context, tenantID uuid.UUID, input ResetPasswordInput) error {
	// Validate input
	if err := validation.Struct(input); err != nil {
		return errors.ErrValidation.WithMessage(validation.FormatErrors(err).Error())
	}

	return s.tm.Do(ctx, func(ctx context.Context) error {
		// Find reset token
		reset, err := s.resetRepo.FindByToken(ctx, tenantID, input.Token)
		if err != nil {
			return errors.ErrBadRequest.WithMessage("Invalid reset token")
		}

		// Check if token is valid
		if !reset.IsValid() {
			if reset.IsExpired() {
				return errors.ErrBadRequest.WithMessage("Reset token has expired")
			}
			if reset.IsUsed() {
				return errors.ErrBadRequest.WithMessage("Reset token has already been used")
			}
		}

		// Hash new password
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), 12)
		if err != nil {
			return fmt.Errorf("failed to hash password: %w", err)
		}

		// Update user password
		user, err := s.userRepo.FindByID(ctx, tenantID, reset.UserID)
		if err != nil {
			return errors.ErrNotFound.WithMessage("User not found")
		}

		user.Password = string(hashedPassword)
		if err := s.userRepo.Update(ctx, tenantID, user); err != nil {
			return fmt.Errorf("failed to update password: %w", err)
		}

		// Mark token as used
		if err := s.resetRepo.MarkUsed(ctx, tenantID, reset.ID); err != nil {
			logger.Error("Failed to mark reset token as used", err)
		}

		// Invalidate all sessions (security measure)
		if err := s.sessionRepo.DeleteByUserID(ctx, tenantID, user.ID); err != nil {
			logger.Error("Failed to invalidate sessions after password reset", err)
		}

		// Publish event
		events.Publish(ctx, "auth.password_reset", tenantID, map[string]interface{}{
			"user_id": user.ID.String(),
		})

		logger.Info("Password reset completed",
			logger.F("user_id", user.ID.String()),
			logger.F("tenant_id", tenantID.String()),
		)
		return nil
	})
}

// createSession creates a new session and returns auth response
func (s *AuthService) createSession(ctx context.Context, tenantID uuid.UUID, user *models.User) (*AuthResponse, error) {
	// Generate tokens
	accessToken, refreshToken, err := jwt.GenerateTokenPair(user.ID, tenantID, user.Email, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	// Create session
	session := &models.Session{
		UserID:       user.ID,
		TenantID:     tenantID,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(jwt.GetConfig().RefreshExpiry),
	}

	if err := s.sessionRepo.Create(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	return &AuthResponse{
		User:         s.toUserResponse(user),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(jwt.GetConfig().Expiry.Seconds()),
	}, nil
}

// toUserResponse converts User model to UserResponse
func (s *AuthService) toUserResponse(user *models.User) *UserResponse {
	roles := make([]string, 0)
	for _, role := range user.Roles {
		roles = append(roles, role.Name)
	}

	return &UserResponse{
		ID:        user.ID,
		TenantID:  user.TenantID,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Avatar:    user.Avatar,
		IsActive:  user.IsActive,
		Roles:     roles,
	}
}

// GoogleLogin authenticates a user via Google OAuth
func (s *AuthService) GoogleLogin(ctx context.Context, tenantID uuid.UUID, input GoogleLoginInput) (*AuthResponse, error) {
	// Validate input
	if err := validation.Struct(input); err != nil {
		return nil, errors.ErrValidation.WithMessage(validation.FormatErrors(err).Error())
	}

	// Check if Google OAuth is configured
	if s.googleClient == nil || !s.googleClient.IsConfigured() {
		return nil, errors.ErrUnauthorized.WithMessage("Google Sign In is not configured")
	}

	// Verify Google ID token
	userInfo, err := s.googleClient.VerifyIDToken(ctx, input.IDToken)
	if err != nil {
		logger.Error("Google token verification failed", err)
		return nil, errors.ErrUnauthorized.WithMessage("Invalid Google token")
	}

	email := userInfo.Email
	firstName := userInfo.FirstName
	lastName := userInfo.LastName

	var authResponse *AuthResponse

	err = s.tm.Do(ctx, func(ctx context.Context) error {
		// Find or create user
		user, err := s.userRepo.FindByEmail(ctx, tenantID, email)
		if err != nil {
			// User doesn't exist, create new one
			user = &models.User{
				TenantID:  tenantID,
				Email:     email,
				Password:  "", // OAuth users don't have passwords
				FirstName: firstName,
				LastName:  lastName,
				IsActive:  true,
			}

			if err := s.userRepo.Create(ctx, user); err != nil {
				return fmt.Errorf("failed to create user: %w", err)
			}

			// Publish event for new user
			events.Publish(ctx, events.EventUserCreated, tenantID, map[string]interface{}{
				"user_id":    user.ID.String(),
				"first_name": user.FirstName,
				"provider":   "google",
			})
		}

		// Check if user is active
		if !user.IsActive {
			return errors.ErrUnauthorized.WithMessage("Account is inactive")
		}

		// Delete existing sessions (single-session policy)
		if err := s.sessionRepo.DeleteByUserID(ctx, tenantID, user.ID); err != nil {
			logger.Error("Failed to delete existing sessions", err,
				logger.F("user_id", user.ID.String()),
			)
		}

		// Create new session
		var errSession error
		authResponse, errSession = s.createSession(ctx, tenantID, user)
		if errSession != nil {
			return errSession
		}

		// Publish login event
		events.Publish(ctx, "auth.oauth_login", tenantID, map[string]interface{}{
			"user_id":    user.ID.String(),
			"first_name": user.FirstName,
			"provider":   "google",
		})

		logger.Info("User logged in via Google",
			logger.F("user_id", user.ID.String()),
			logger.F("tenant_id", tenantID.String()),
		)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return authResponse, nil
}

// AppleLogin authenticates a user via Apple Sign-In
func (s *AuthService) AppleLogin(ctx context.Context, tenantID uuid.UUID, input AppleLoginInput) (*AuthResponse, error) {
	// Validate input
	if err := validation.Struct(input); err != nil {
		return nil, errors.ErrValidation.WithMessage(validation.FormatErrors(err).Error())
	}

	// Check if Apple Sign In is configured
	if s.appleClient == nil || !s.appleClient.IsConfigured() {
		return nil, errors.ErrUnauthorized.WithMessage("Apple Sign In is not configured")
	}

	// Verify Apple identity token
	userInfo, err := s.appleClient.VerifyIdentityToken(ctx, input.IdentityToken)
	if err != nil {
		logger.Error("Apple token verification failed", err)
		return nil, errors.ErrUnauthorized.WithMessage("Invalid Apple token")
	}

	email := userInfo.Email

	var authResponse *AuthResponse

	err = s.tm.Do(ctx, func(ctx context.Context) error {
		// Find or create user
		user, err := s.userRepo.FindByEmail(ctx, tenantID, email)
		if err != nil {
			// User doesn't exist, create new one
			// Note: Apple only sends name on first login
			firstName := input.FirstName
			lastName := input.LastName
			if firstName == "" {
				firstName = "Apple"
			}
			if lastName == "" {
				lastName = "User"
			}

			user = &models.User{
				TenantID:  tenantID,
				Email:     email,
				Password:  "", // OAuth users don't have passwords
				FirstName: firstName,
				LastName:  lastName,
				IsActive:  true,
			}

			if err := s.userRepo.Create(ctx, user); err != nil {
				return fmt.Errorf("failed to create user: %w", err)
			}

			// Publish event for new user
			events.Publish(ctx, events.EventUserCreated, tenantID, map[string]interface{}{
				"user_id":    user.ID.String(),
				"first_name": user.FirstName,
				"provider":   "apple",
			})
		}

		// Check if user is active
		if !user.IsActive {
			return errors.ErrUnauthorized.WithMessage("Account is inactive")
		}

		// Delete existing sessions (single-session policy)
		if err := s.sessionRepo.DeleteByUserID(ctx, tenantID, user.ID); err != nil {
			logger.Error("Failed to delete existing sessions", err,
				logger.F("user_id", user.ID.String()),
			)
		}

		// Create new session
		var errSession error
		authResponse, errSession = s.createSession(ctx, tenantID, user)
		if errSession != nil {
			return errSession
		}

		// Publish login event
		events.Publish(ctx, "auth.oauth_login", tenantID, map[string]interface{}{
			"user_id":    user.ID.String(),
			"first_name": user.FirstName,
			"provider":   "apple",
		})

		logger.Info("User logged in via Apple",
			logger.F("user_id", user.ID.String()),
			logger.F("tenant_id", tenantID.String()),
		)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return authResponse, nil
}

// Note: OAuth token verification is now handled by oauth.GoogleClient and oauth.AppleClient
// in the shared/oauth package
