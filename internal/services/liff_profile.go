package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// LINEProfile is what the messaging profile endpoint returns.
//
// The ID token only carries a subset: sub, name, picture, email — and email only when the
// scope was granted. The profile endpoint adds statusMessage, and it is authorised by the
// access token rather than the ID token, so it is a separate call.
type LINEProfile struct {
	UserID        string `json:"userId"`
	DisplayName   string `json:"displayName"`
	PictureURL    string `json:"pictureUrl"`
	StatusMessage string `json:"statusMessage"`
	Language      string `json:"language"`
}

// FetchProfile reads the full profile for an access token.
//
// Everything here is data the user has already made visible to the channel: their display
// name, avatar and status line. Nothing is inferred and nothing is private.
func (s *LIFFService) FetchProfile(accessToken string) (*LINEProfile, error) {
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return nil, fmt.Errorf("access_token is required")
	}

	profileURL := s.profileURL
	if profileURL == "" {
		profileURL = "https://api.line.me/v2/profile"
	}

	req, err := http.NewRequest("GET", profileURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")

	client := s.client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("LINE profile request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var apiErr struct {
			Message string `json:"message"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&apiErr)
		return nil, fmt.Errorf("LINE profile rejected the token: status=%d %s", resp.StatusCode, apiErr.Message)
	}

	var p LINEProfile
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		return nil, fmt.Errorf("decode LINE profile: %w", err)
	}
	if p.UserID == "" {
		return nil, fmt.Errorf("LINE profile has no user id")
	}
	return &p, nil
}

// SetProfileURL points the profile lookup somewhere else (tests use a local handler).
func (s *LIFFService) SetProfileURL(u string) {
	if strings.TrimSpace(u) != "" {
		s.profileURL = u
	}
}

// MergeProfile folds a profile call into what the ID token already gave.
//
// The profile endpoint is the better source for displayName and picture — it is the live
// value, not the one baked into a token that may be minutes old — so its values win where
// both are present.
func MergeProfile(fromToken *LIFFProfile, fromAPI *LINEProfile) *LIFFProfile {
	if fromToken == nil {
		fromToken = &LIFFProfile{}
	}
	if fromAPI == nil {
		return fromToken
	}
	if fromAPI.UserID != "" {
		fromToken.Sub = fromAPI.UserID
	}
	if fromAPI.DisplayName != "" {
		fromToken.Name = fromAPI.DisplayName
	}
	if fromAPI.PictureURL != "" {
		fromToken.Picture = fromAPI.PictureURL
	}
	return fromToken
}
