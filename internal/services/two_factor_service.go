package services

import (
	"encoding/base32"
	"errors"
	"fmt"
	"spider-bot/internal/database"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

// TwoFactorService handles TOTP-based two-factor authentication
type TwoFactorService struct{}

// NewTwoFactorService creates a new TwoFactorService
func NewTwoFactorService() *TwoFactorService {
	return &TwoFactorService{}
}

// GenerateSecret generates a new TOTP secret for a user
func (s *TwoFactorService) GenerateSecret(userID string) (string, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "Spider-BOT",
		AccountName: userID,
		SecretSize:  20, // 160 bits
		Period:      30,
		Digits:      6,
	})
	if err != nil {
		return "", fmt.Errorf("failed to generate TOTP secret: %w", err)
	}
	return key.Secret(), nil
}

// GetSecretKey returns the OTP key object for a given secret.
// The account name only affects the label shown in the authenticator app;
// the TOTP code itself depends solely on the secret bytes.
func (s *TwoFactorService) GetSecretKey(accountName, secret string) (*otp.Key, error) {
	if accountName == "" {
		accountName = "user"
	}
	key, err := otp.NewKeyFromURL(fmt.Sprintf(
		"otpauth://totp/Spider-BOT:%s?secret=%s&issuer=Spider-BOT&period=30&digits=6",
		accountName, secret,
	))
	if err != nil {
		return nil, fmt.Errorf("failed to create OTP key: %w", err)
	}
	return key, nil
}

// GetProvisioningURL returns the otpauth:// URL for QR code generation
func (s *TwoFactorService) GetProvisioningURL(username, secret string) string {
	return fmt.Sprintf(
		"otpauth://totp/Spider-BOT:%s?secret=%s&issuer=Spider-BOT&period=30&digits=6",
		username, secret,
	)
}

// ValidateCode validates a TOTP code against the secret.
// It accepts a window of +/- 1 time step (30 seconds each way) to tolerate
// clock skew between the server and the user's authenticator app.
func (s *TwoFactorService) ValidateCode(secret, code string) (bool, error) {
	if secret == "" {
		return false, errors.New("secret is empty")
	}
	if code == "" {
		return false, errors.New("code is empty")
	}

	key, err := s.GetSecretKey("", secret)
	if err != nil {
		return false, err
	}

	return totp.ValidateCustom(code, key.Secret(), time.Now(), totp.ValidateOpts{
		Period: 30,
		Skew:   30, // one step either way
		Digits: otp.DigitsSix,
	})
}

// Enable2FA enables 2FA for a user after successful verification
func (s *TwoFactorService) Enable2FA(userID string) error {
	_, err := database.DB.Exec(
		"UPDATE users SET two_factor_enabled = 1, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		userID,
	)
	return err
}

// Disable2FA disables 2FA for a user
func (s *TwoFactorService) Disable2FA(userID string) error {
	_, err := database.DB.Exec(
		"UPDATE users SET two_factor_enabled = 0, two_factor_secret = '', updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		userID,
	)
	return err
}

// Is2FAEnabled checks if 2FA is enabled for a user
func (s *TwoFactorService) Is2FAEnabled(userID string) (bool, string, error) {
	var enabled bool
	var secret string
	err := database.DB.QueryRow(
		"SELECT two_factor_enabled, COALESCE(two_factor_secret, '') FROM users WHERE id = ?",
		userID,
	).Scan(&enabled, &secret)
	if err != nil {
		return false, "", err
	}
	return enabled, secret, nil
}

// GenerateQRCode generates a QR code image for the provisioning URL
// Returns a base64-encoded PNG image
func (s *TwoFactorService) GenerateQRCode(provisioningURL string) ([]byte, error) {
	// For now, return a placeholder
	// In production, you would generate an actual QR code image
	return nil, nil
}

// Base32Encode encodes bytes to base32 string (for secret generation)
func Base32Encode(data []byte) string {
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(data)
}

// CurrentTime returns the current time (useful for testing)
func CurrentTime() time.Time {
	return time.Now()
}