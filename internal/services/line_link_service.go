package services

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"time"

	"spider-bot/internal/database"

	"github.com/rs/zerolog/log"
)

// LineLinkService attaches a LINE account to an existing panel user.
//
// The webhook already auto-registers unknown senders, but that creates a separate
// "LINE User" row. Reports are addressed to the campaign owner, so an operator who
// set the system up would never receive one. This closes that gap with a code the
// operator sends to the bot from the LINE account they want linked.
type LineLinkService struct {
	// TTL is short because the code is pasted into a chat.
	TTL time.Duration
}

func NewLineLinkService() *LineLinkService {
	return &LineLinkService{TTL: 10 * time.Minute}
}

// dbReady guards every query in this file. The webhook can be hit before the
// database is initialised (or during a restart), and a nil pointer panic inside a
// request handler would take the whole endpoint down instead of answering.
func dbReady() bool {
	return database.DB != nil
}

// NewCode issues a six-digit code for a user and stores it.
func (s *LineLinkService) NewCode(userID string) (string, time.Time, error) {
	if strings.TrimSpace(userID) == "" {
		return "", time.Time{}, fmt.Errorf("user id is required")
	}
	if !dbReady() {
		return "", time.Time{}, fmt.Errorf("database is not ready")
	}

	code, err := randomDigits(6)
	if err != nil {
		return "", time.Time{}, err
	}
	expires := time.Now().Add(s.TTL)

	// One live code per user: an older one must not keep working.
	if _, err := database.DB.Exec(
		"DELETE FROM line_link_codes WHERE user_id = ?", userID); err != nil {
		log.Warn().Err(err).Msg("failed to clear previous line link codes")
	}
	if _, err := database.DB.Exec(
		"INSERT INTO line_link_codes (code, user_id, expires_at, created_at) VALUES (?, ?, ?, CURRENT_TIMESTAMP)",
		code, userID, expires.Format("2006-01-02 15:04:05-07:00"),
	); err != nil {
		return "", time.Time{}, fmt.Errorf("store code: %w", err)
	}
	return code, expires, nil
}

// Redeem links a LINE id to whichever user owns the code. It returns the user id
// on success so the webhook can reply with something specific.
//
// A wrong code is not an error the caller should shout about: it just does not
// match, and the operator retries. Attempts are counted so a code cannot be
// brute-forced from the chat.
func (s *LineLinkService) Redeem(code, lineID string) (userID string, ok bool) {
	if len(code) != 6 || strings.TrimSpace(lineID) == "" {
		return "", false
	}
	if !dbReady() {
		return "", false
	}

	var owner, expiresAt string
	var attempts int
	err := database.DB.QueryRow(
		"SELECT user_id, CAST(expires_at AS TEXT), COALESCE(attempts,0) FROM line_link_codes WHERE code = ?",
		code,
	).Scan(&owner, &expiresAt, &attempts)
	if err != nil {
		return "", false
	}

	// A code that has been guessed at too often is burnt.
	if attempts >= 5 {
		database.DB.Exec("DELETE FROM line_link_codes WHERE code = ?", code)
		return "", false
	}

	if exp := parseRecordTime(expiresAt); !exp.IsZero() && time.Now().After(exp) {
		database.DB.Exec("DELETE FROM line_link_codes WHERE code = ?", code)
		return "", false
	}

	// Attach. line_id is unique, so a previously linked account is cleared first
	// rather than failing the update.
	if _, err := database.DB.Exec(
		"UPDATE users SET line_id = '' WHERE line_id = ? AND id <> ?", lineID, owner); err != nil {
		log.Warn().Err(err).Msg("failed to clear previous line_id holder")
	}
	if _, err := database.DB.Exec(
		"UPDATE users SET line_id = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", lineID, owner,
	); err != nil {
		log.Error().Err(err).Str("user_id", owner).Msg("failed to link line_id")
		database.DB.Exec("UPDATE line_link_codes SET attempts = attempts + 1 WHERE code = ?", code)
		return "", false
	}

	database.DB.Exec("DELETE FROM line_link_codes WHERE code = ?", code)
	log.Info().Str("user_id", owner).Str("line_id", lineID).Msg("LINE account linked to panel user")
	return owner, true
}

// RecordAttempt bumps the failure counter for a known code.
func (s *LineLinkService) RecordAttempt(code string) {
	if !dbReady() {
		return
	}
	database.DB.Exec("UPDATE line_link_codes SET attempts = COALESCE(attempts,0) + 1 WHERE code = ?", code)
}

// PendingCode reports whether a live code exists for the user, so the UI can say
// "already generated, expires at ...".
func (s *LineLinkService) PendingCode(userID string) (code string, expires time.Time, found bool) {
	if !dbReady() {
		return "", time.Time{}, false
	}
	var expiresAt string
	err := database.DB.QueryRow(
		"SELECT code, CAST(expires_at AS TEXT) FROM line_link_codes WHERE user_id = ? ORDER BY created_at DESC LIMIT 1",
		userID,
	).Scan(&code, &expiresAt)
	if err != nil {
		return "", time.Time{}, false
	}
	exp := parseRecordTime(expiresAt)
	if !exp.IsZero() && time.Now().After(exp) {
		return "", time.Time{}, false
	}
	return code, exp, true
}

// LineIDForUser returns the linked LINE id, or "" when the account has none.
func LineIDForUser(userID string) string {
	if !dbReady() {
		return ""
	}
	var lineID string
	if err := database.DB.QueryRow(
		"SELECT COALESCE(line_id, '') FROM users WHERE id = ?", userID).Scan(&lineID); err != nil {
		return ""
	}
	return lineID
}

// randomDigits builds a numeric code with a crypto source, avoiding a predictable
// time-based value.
func randomDigits(n int) (string, error) {
	var b strings.Builder
	max := big.NewInt(10)
	for i := 0; i < n; i++ {
		v, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b.WriteString(v.String())
	}
	return b.String(), nil
}
