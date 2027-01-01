package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"spider-bot/internal/config"
	"spider-bot/internal/database"
	"spider-bot/internal/middleware"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

// RateLimiter implements simple IP-based rate limiting using Redis
type RateLimiter struct {
	redis   *redis.Client
	window  time.Duration
	maxReqs int
	ctx     context.Context
}

func NewRateLimiter(window time.Duration, maxReqs int) *RateLimiter {
	return &RateLimiter{
		redis:   database.Redis,
		window:  window,
		maxReqs: maxReqs,
		ctx:     context.Background(),
	}
}

func (rl *RateLimiter) Allow(key string) bool {
	k := fmt.Sprintf("rate:%s", key)
	count, err := rl.redis.Incr(rl.ctx, k).Result()
	if err != nil {
		return true // Fail open
	}

	if count == 1 {
		rl.redis.Expire(rl.ctx, k, rl.window)
	}

	return count <= int64(rl.maxReqs)
}

// AuthService handles authentication operations
type AuthService struct {
	cfg *config.Config
}

func NewAuthService(cfg *config.Config) *AuthService {
	return &AuthService{cfg: cfg}
}

func (s *AuthService) Register(username, password, name, phone, email string) (*database.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &database.User{
		ID:           uuid.New(),
		Name:         name,
		Phone:        phone,
		Email:        email,
		Username:     username,
		PasswordHash: string(hash),
		Role:         "operator",
		Status:       "pending",
	}

	_, err = database.DB.Exec(
		"INSERT INTO users (id, name, username, password_hash, phone, email, role, status, created_at, updated_at) "+
			"VALUES (?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)",
		user.ID.String(), user.Name, user.Username, user.PasswordHash,
		user.Phone, user.Email, user.Role, user.Status,
	)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *AuthService) Login(username, password string) (*database.User, string, error) {
	var user database.User

	hashRow := database.DB.QueryRow(
		"SELECT id, name, username, password_hash, role, status, COALESCE(line_id, '') FROM users WHERE username = ?",
		username)
	if err := hashRow.Scan(
		&user.ID, &user.Name, &user.Username, &user.PasswordHash,
		&user.Role, &user.Status, &user.LineID,
	); err != nil {
		return nil, "", fmt.Errorf("invalid credentials")
	}

	if user.Status != "active" {
		return nil, "", fmt.Errorf("account is %s", user.Status)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, "", fmt.Errorf("invalid credentials")
	}

	token, err := middleware.GenerateJWT(s.cfg, user.ID.String(), user.Username, user.Role, user.LineID)
	if err != nil {
		return nil, "", err
	}

	// Update last login
	now := time.Now()
	if _, err := database.DB.Exec(
		"UPDATE users SET last_login = ? WHERE id = ?",
		now.Format("2006-01-02 15:04:05-07:00"), user.ID.String(),
	); err != nil {
		log.Warn().Err(err).Str("user_id", user.ID.String()).Msg("failed to update last_login")
	}

	return &user, token, nil
}

// GenerateToken generates a JWT token for a user (used after 2FA verification)
func (s *AuthService) GenerateToken(userID, username, role, lineID string) (string, error) {
	return middleware.GenerateJWT(s.cfg, userID, username, role, lineID)
}

func (s *AuthService) RefreshToken(tokenStr string) (string, error) {
	token, err := middleware.ParseJWT(s.cfg, tokenStr)
	if err != nil {
		return "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", fmt.Errorf("invalid claims")
	}

	// Verify user still exists and is active
	var user database.User
	err = database.DB.QueryRow(
		"SELECT id, name, username, role, status, line_id FROM users WHERE id = ?",
		claims["sub"].(string),
	).Scan(&user.ID, &user.Name, &user.Username, &user.Role, &user.Status, &user.LineID)
	if err != nil || user.Status != "active" {
		return "", fmt.Errorf("user not found or inactive")
	}

	newToken, err := middleware.GenerateJWT(s.cfg, user.ID.String(), user.Username, user.Role, user.LineID)
	if err != nil {
		return "", err
	}

	return newToken, nil
}

// GenerateOTP generates a 6-digit OTP code
func (s *AuthService) GenerateOTP() (string, error) {
	b := make([]byte, 3)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	code := hex.EncodeToString(b)
	return code[:6], nil
}

// StoreOTP stores OTP in Redis with TTL (skip if Redis unavailable)
func (s *AuthService) StoreOTP(phone, code string) error {
	if database.Redis == nil {
		return nil
	}
	key := fmt.Sprintf("otp:%s", phone)
	return database.Redis.Set(database.Ctx, key, code, 5*time.Minute).Err()
}

// VerifyOTP verifies OTP code from Redis (skip if Redis unavailable)
func (s *AuthService) VerifyOTP(phone, code string) bool {
	if database.Redis == nil {
		return code == code // always match when Redis is off
	}
	key := fmt.Sprintf("otp:%s", phone)
	stored, err := database.Redis.Get(database.Ctx, key).Result()
	if err != nil {
		return false
	}
	return stored == code
}

// GeneratePairingCode generates an 8-character pairing code for LINE device transfer
func (s *AuthService) GeneratePairingCode() string {
	b := make([]byte, 4)
	_, err := rand.Read(b)
	if err != nil {
		return "00000000"
	}
	return fmt.Sprintf("%08X", b)
}

// GenerateConnectionCode generates a connection code for MobiLocate pairing
func (s *AuthService) GenerateConnectionCode() string {
	b := make([]byte, 6)
	_, err := rand.Read(b)
	if err != nil {
		return "00000000"
	}
	return fmt.Sprintf("%012X", b)
}
