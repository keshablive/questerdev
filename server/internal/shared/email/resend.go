package email

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// EmailService defines the email sending interface
type EmailService interface {
	SendPasswordReset(ctx context.Context, to, firstName, resetLink string) error
	SendWelcome(ctx context.Context, to, firstName string) error
}

// ResendClient implements EmailService using Resend API
type ResendClient struct {
	apiKey      string
	fromAddress string
	fromName    string
	httpClient  *http.Client
}

// ResendConfig holds Resend configuration
type ResendConfig struct {
	APIKey      string
	FromAddress string
	FromName    string
}

// NewResendClient creates a new Resend email client
func NewResendClient(cfg ResendConfig) *ResendClient {
	if cfg.FromAddress == "" {
		cfg.FromAddress = "noreply@quester.app"
	}
	if cfg.FromName == "" {
		cfg.FromName = "Quester"
	}

	return &ResendClient{
		apiKey:      cfg.APIKey,
		fromAddress: cfg.FromAddress,
		fromName:    cfg.FromName,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// NewResendClientFromEnv creates a client from environment variables
func NewResendClientFromEnv() *ResendClient {
	return NewResendClient(ResendConfig{
		APIKey:      os.Getenv("RESEND_API_KEY"),
		FromAddress: os.Getenv("RESEND_FROM_ADDRESS"),
		FromName:    os.Getenv("RESEND_FROM_NAME"),
	})
}

// IsConfigured returns true if the API key is set
func (c *ResendClient) IsConfigured() bool {
	return c.apiKey != ""
}

// resendRequest represents the Resend API request body
type resendRequest struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	HTML    string   `json:"html"`
	Text    string   `json:"text,omitempty"`
}

// resendResponse represents the Resend API response
type resendResponse struct {
	ID    string `json:"id,omitempty"`
	Error string `json:"error,omitempty"`
}

// send sends an email via Resend API
func (c *ResendClient) send(ctx context.Context, to, subject, htmlContent, textContent string) error {
	if !c.IsConfigured() {
		// Skip sending in development when not configured
		fmt.Printf("[EMAIL] Would send to %s: %s\n", to, subject)
		return nil
	}

	req := resendRequest{
		From:    fmt.Sprintf("%s <%s>", c.fromName, c.fromAddress),
		To:      []string{to},
		Subject: subject,
		HTML:    htmlContent,
		Text:    textContent,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", "https://api.resend.com/emails", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	var resendResp resendResponse
	if err := json.NewDecoder(resp.Body).Decode(&resendResp); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("resend API error: %s (status %d)", resendResp.Error, resp.StatusCode)
	}

	return nil
}

// SendPasswordReset sends a password reset email
func (c *ResendClient) SendPasswordReset(ctx context.Context, to, firstName, resetLink string) error {
	subject := "Reset Your Quester Password"

	html := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Reset Your Password</title>
</head>
<body style="font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; line-height: 1.6; color: #333; max-width: 600px; margin: 0 auto; padding: 20px;">
    <div style="background: linear-gradient(135deg, #667eea 0%%, #764ba2 100%%); padding: 30px; border-radius: 12px 12px 0 0; text-align: center;">
        <h1 style="color: white; margin: 0; font-size: 28px;">🎮 Quester</h1>
    </div>
    
    <div style="background: #ffffff; padding: 30px; border: 1px solid #e5e7eb; border-top: none; border-radius: 0 0 12px 12px;">
        <h2 style="color: #1f2937; margin-top: 0;">Hi %s,</h2>
        
        <p style="color: #4b5563;">We received a request to reset your password. Click the button below to create a new password:</p>
        
        <div style="text-align: center; margin: 30px 0;">
            <a href="%s" style="display: inline-block; background: linear-gradient(135deg, #667eea 0%%, #764ba2 100%%); color: white; text-decoration: none; padding: 14px 32px; border-radius: 8px; font-weight: 600; font-size: 16px;">
                Reset Password
            </a>
        </div>
        
        <p style="color: #6b7280; font-size: 14px;">This link will expire in <strong>1 hour</strong>.</p>
        
        <p style="color: #6b7280; font-size: 14px;">If you didn't request a password reset, you can safely ignore this email. Your password won't be changed.</p>
        
        <hr style="border: none; border-top: 1px solid #e5e7eb; margin: 24px 0;">
        
        <p style="color: #9ca3af; font-size: 12px; text-align: center;">
            If the button doesn't work, copy and paste this link into your browser:<br>
            <a href="%s" style="color: #667eea; word-break: break-all;">%s</a>
        </p>
    </div>
    
    <div style="text-align: center; padding: 20px; color: #9ca3af; font-size: 12px;">
        <p>© 2024 Quester. All rights reserved.</p>
    </div>
</body>
</html>
`, firstName, resetLink, resetLink, resetLink)

	text := fmt.Sprintf(`Hi %s,

We received a request to reset your password.

Reset your password by clicking this link: %s

This link will expire in 1 hour.

If you didn't request a password reset, you can safely ignore this email.

--
Quester Team
`, firstName, resetLink)

	return c.send(ctx, to, subject, html, text)
}

// SendWelcome sends a welcome email to new users
func (c *ResendClient) SendWelcome(ctx context.Context, to, firstName string) error {
	subject := "Welcome to Quester! 🎮"

	html := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Welcome to Quester</title>
</head>
<body style="font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; line-height: 1.6; color: #333; max-width: 600px; margin: 0 auto; padding: 20px;">
    <div style="background: linear-gradient(135deg, #667eea 0%%, #764ba2 100%%); padding: 30px; border-radius: 12px 12px 0 0; text-align: center;">
        <h1 style="color: white; margin: 0; font-size: 28px;">🎮 Quester</h1>
    </div>
    
    <div style="background: #ffffff; padding: 30px; border: 1px solid #e5e7eb; border-top: none; border-radius: 0 0 12px 12px;">
        <h2 style="color: #1f2937; margin-top: 0;">Welcome, %s! 🎉</h2>
        
        <p style="color: #4b5563;">Your adventure begins now! You've just joined Quester, the gamified learning platform where every lesson is a quest.</p>
        
        <h3 style="color: #1f2937;">What's next?</h3>
        
        <ul style="color: #4b5563; padding-left: 20px;">
            <li><strong>Complete your profile</strong> - Add a photo and bio</li>
            <li><strong>Start a quest</strong> - Explore our learning paths</li>
            <li><strong>Earn XP</strong> - Level up as you learn</li>
            <li><strong>Unlock badges</strong> - Show off your achievements</li>
        </ul>
        
        <div style="text-align: center; margin: 30px 0;">
            <a href="https://quester.app" style="display: inline-block; background: linear-gradient(135deg, #667eea 0%%, #764ba2 100%%); color: white; text-decoration: none; padding: 14px 32px; border-radius: 8px; font-weight: 600; font-size: 16px;">
                Start Your Journey
            </a>
        </div>
        
        <hr style="border: none; border-top: 1px solid #e5e7eb; margin: 24px 0;">
        
        <p style="color: #9ca3af; font-size: 12px; text-align: center;">
            Questions? Reply to this email or visit our help center.
        </p>
    </div>
    
    <div style="text-align: center; padding: 20px; color: #9ca3af; font-size: 12px;">
        <p>© 2024 Quester. All rights reserved.</p>
    </div>
</body>
</html>
`, firstName)

	text := fmt.Sprintf(`Welcome, %s! 🎉

Your adventure begins now! You've just joined Quester, the gamified learning platform where every lesson is a quest.

What's next?
- Complete your profile - Add a photo and bio
- Start a quest - Explore our learning paths
- Earn XP - Level up as you learn
- Unlock badges - Show off your achievements

Start your journey at https://quester.app

--
Quester Team
`, firstName)

	return c.send(ctx, to, subject, html, text)
}

// NoopEmailService is a no-op implementation for testing
type NoopEmailService struct{}

func (n *NoopEmailService) SendPasswordReset(ctx context.Context, to, firstName, resetLink string) error {
	fmt.Printf("[EMAIL-NOOP] Password reset to %s (link: %s)\n", to, resetLink)
	return nil
}

func (n *NoopEmailService) SendWelcome(ctx context.Context, to, firstName string) error {
	fmt.Printf("[EMAIL-NOOP] Welcome email to %s (%s)\n", to, firstName)
	return nil
}
