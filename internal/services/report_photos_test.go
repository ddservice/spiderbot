package services

import (
	"os"
	"strings"
	"testing"
)

// TestReportPhotosComeFromTheRecord guards a defect that sent the wrong images, and sometimes
// none.
//
// buildFullReport searched the whole campaign for camera_data instead of the record it was
// reporting. One visit's report could therefore carry another visit's photos, and older rows
// with an empty camera_data could fill the five-row limit so a real image was never found.
func TestReportPhotosComeFromTheRecord(t *testing.T) {
	data, err := os.ReadFile("service.go")
	if err != nil {
		t.Fatalf("read service.go: %v", err)
	}
	src := string(data)

	idx := strings.Index(src, "func (s *NotificationService) buildFullReport")
	if idx < 0 {
		t.Fatal("buildFullReport not found")
	}
	body := src[idx:]
	if end := strings.Index(body, "\nfunc "); end > 0 {
		body = body[:end]
	}

	// The primary lookup must be by record id.
	if !strings.Contains(body, "WHERE id = ? AND camera_data IS NOT NULL") {
		t.Error("photos should be read from the record being reported")
	}
	// The campaign-wide search may only survive as an explicit fallback.
	if strings.Contains(body, "ORDER BY created_at DESC LIMIT 5`, campaignID)") &&
		!strings.Contains(body, "legacy") {
		t.Error("a campaign-wide photo search is still the primary lookup")
	}
	// The pattern must tolerate both spacings: json.Marshal writes `"front_url":"/data/...`
	// with no space, while a hand-built blob may include one. Matching only one form is what
	// made the fallback look correct and find nothing.
	if !strings.Contains(body, `_url":%data/photos/%`) {
		t.Error("the fallback should only consider rows that actually carry a photo URL")
	}
}

// TestReportSendsImagesOnlyWithAPublicBaseURL documents the dependency: LINE fetches the image
// itself, so a relative path is useless to it.
func TestReportSendsImagesOnlyWithAPublicBaseURL(t *testing.T) {
	data, err := os.ReadFile("service.go")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	src := string(data)
	if !strings.Contains(src, `"originalContentUrl": base + report.frontURL`) {
		t.Fatal("front image is not sent to LINE")
	}
	if !strings.Contains(src, `"originalContentUrl": base + report.backURL`) {
		t.Fatal("back image is not sent to LINE")
	}
	if !strings.Contains(src, `if s.cfg.BaseURL != "" {`) {
		t.Error("images must not be sent without a public base URL")
	}
}
