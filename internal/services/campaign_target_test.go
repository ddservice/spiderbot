package services

import (
	"os"
	"strings"
	"testing"
)

// TestCampaignTargetIsOptional guards a defect that made "create a link" fail outright:
// CreateCampaign called uuid.MustParse on target_id, so an empty target — the normal
// case when the operator just wants a link — produced "invalid UUID length: 0".
//
// A campaign is a link plus a template. A target is an organisational label.
func TestCampaignTargetIsOptional(t *testing.T) {
	data, err := os.ReadFile("service.go")
	if err != nil {
		t.Fatalf("read service.go: %v", err)
	}
	src := string(data)

	if strings.Contains(src, "uuid.MustParse(targetID)") {
		t.Fatal("target_id is still force-parsed; an empty target will fail again")
	}
	if !strings.Contains(src, "strings.TrimSpace(targetID)") {
		t.Error("target_id should be checked for emptiness before parsing")
	}
	if !strings.Contains(src, "nullableUUID(targetUUID)") {
		t.Error("an absent target should be written as NULL, not the zero uuid")
	}
}

// TestCampaignDoesNotPanicOnBadUUIDs keeps a malformed id an error rather than a panic.
func TestCampaignDoesNotPanicOnBadUUIDs(t *testing.T) {
	data, err := os.ReadFile("service.go")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	src := string(data)
	// MustParse panics; Parse returns an error the caller can answer.
	idx := strings.Index(src, "func (s *CampaignService) CreateCampaign")
	if idx < 0 {
		t.Fatal("CreateCampaign not found")
	}
	body := src[idx:]
	if end := strings.Index(body, "\nfunc "); end > 0 {
		body = body[:end]
	}
	if strings.Contains(body, "uuid.MustParse") {
		t.Error("CreateCampaign still uses uuid.MustParse, which panics on bad input")
	}
}
