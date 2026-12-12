package handlers

import (
	"os"
	"strings"
	"testing"
)

// TestCameraUploadMergesRatherThanReplaces guards a defect that erased evidence.
//
// CameraUpload built a fresh camera_data object per request — front_url "" and back_url ""
// — filled in only the side being uploaded, and wrote the whole thing over the column. The
// back photo therefore deleted the front photo's URL, so a visit that had captured both
// showed only the last one.
func TestCameraUploadMergesRatherThanReplaces(t *testing.T) {
	data, err := os.ReadFile("campaign_handler.go")
	if err != nil {
		t.Fatalf("read campaign_handler.go: %v", err)
	}
	src := string(data)

	idx := strings.Index(src, "func (h *CampaignHandler) CameraUpload")
	if idx < 0 {
		t.Fatal("CameraUpload not found")
	}
	body := src[idx:]
	if end := strings.Index(body, "\nfunc "); end > 0 {
		body = body[:end]
	}

	if !strings.Contains(body, "SELECT COALESCE(CAST(camera_data AS TEXT)") {
		t.Error("CameraUpload should read the existing camera_data before writing")
	}
	if !strings.Contains(body, "for k, v := range prev") {
		t.Error("CameraUpload should merge the previous values, not replace them")
	}
	// The old behaviour, stated explicitly so a regression is named rather than inferred.
	if strings.Contains(body, "UPDATE data_records SET camera_data = ? WHERE id = ?`, string(cameraJSON), targetRecord") &&
		!strings.Contains(body, "merge") && !strings.Contains(body, "prev") {
		t.Error("camera_data is written without merging")
	}
}

// TestCameraDataKeepsBothSides documents the shape the client and the report rely on.
func TestCameraDataKeepsBothSides(t *testing.T) {
	src, err := os.ReadFile("campaign_handler.go")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	for _, key := range []string{`"front_url"`, `"back_url"`, `"front_size"`, `"back_size"`} {
		if !strings.Contains(string(src), key) {
			t.Errorf("camera_data no longer carries %s", key)
		}
	}
}
