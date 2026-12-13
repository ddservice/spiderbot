package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// LIFFService verifies LIFF/LINE Login identity tokens server-side.
//
// The browser (LIFF SDK) obtains an ID token with `liff.getIDToken()` after
// `liff.init()`; this service validates it against LINE's verify endpoint so the
// ID token never has to be trusted by the client. Verification returns the
// LINE user profile (sub = LINE user id), which the handler maps to a local
// account.
type LIFFService struct {
	channelID    string
	memberLIFFID string
	adminLIFFID  string
	verifyURL    string
	profileURL   string
	client       *http.Client
}

// LIFFProfile is the verified LINE identity.
type LIFFProfile struct {
	Sub     string `json:"sub"`
	Name    string `json:"name"`
	Picture string `json:"picture"`
	Email   string `json:"email"`
}

// NewLIFFService builds the service. Empty channelID disables verification
// (Configured() reports false and handlers answer 503).
func NewLIFFService(channelID, memberLIFFID, adminLIFFID string) *LIFFService {
	return &LIFFService{
		channelID:    strings.TrimSpace(channelID),
		memberLIFFID: strings.TrimSpace(memberLIFFID),
		adminLIFFID:  strings.TrimSpace(adminLIFFID),
		verifyURL:    "https://api.line.me/oauth2/v2.1/verify",
		profileURL:   "https://api.line.me/v2/profile",
		client:       &http.Client{Timeout: 10 * time.Second},
	}
}

// SetVerifyURL overrides the LINE verify endpoint (tests point it locally).
func (s *LIFFService) SetVerifyURL(u string) {
	if strings.TrimSpace(u) != "" {
		s.verifyURL = u
	}
}

// Configured reports whether a LINE channel ID is available for verification.
func (s *LIFFService) Configured() bool {
	return s.channelID != ""
}

// MemberLIFFID / AdminLIFFID expose the configured LIFF app ids (may be empty).
func (s *LIFFService) MemberLIFFID() string { return s.memberLIFFID }
func (s *LIFFService) AdminLIFFID() string  { return s.adminLIFFID }

// VerifyIDToken validates a LIFF ID token with LINE and returns the profile.
// An empty token, missing configuration, a non-200 answer or an audience
// mismatch are all errors: callers must not authenticate on any of them.
func (s *LIFFService) VerifyIDToken(idToken string) (*LIFFProfile, error) {
	idToken = strings.TrimSpace(idToken)
	if idToken == "" {
		return nil, fmt.Errorf("id_token is required")
	}
	if !s.Configured() {
		return nil, fmt.Errorf("LINE channel is not configured")
	}

	form := url.Values{}
	form.Set("id_token", idToken)
	form.Set("client_id", s.channelID)

	req, err := http.NewRequest("POST", s.verifyURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("LINE verify request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var apiErr struct {
			Error            string `json:"error"`
			ErrorDescription string `json:"error_description"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&apiErr)
		return nil, fmt.Errorf("LINE verify rejected token: %s %s", apiErr.Error, apiErr.ErrorDescription)
	}

	var profile LIFFProfile
	if err := json.NewDecoder(resp.Body).Decode(&profile); err != nil {
		return nil, fmt.Errorf("decode LINE profile: %w", err)
	}
	if profile.Sub == "" {
		return nil, fmt.Errorf("LINE profile has no user id")
	}
	return &profile, nil
}
