package services

import (
	"os"
	"strings"
	"testing"
)

// TestLineImageUsesPreviewImageUrl pins the field name LINE actually accepts.
//
// The message was sent with "previewUrl"; LINE answers
//
//	{"details":[{"message":"May not be empty","property":"messages[0].previewImageUrl"}]}
//
// and rejects the entire push with 400, so the report text is lost as well. Verified against
// the live API: the same image with previewImageUrl returns 200.
func TestLineImageUsesPreviewImageUrl(t *testing.T) {
	data, err := os.ReadFile("service.go")
	if err != nil {
		t.Fatalf("read service.go: %v", err)
	}
	src := string(data)

	if strings.Contains(src, `"previewUrl":`) {
		t.Error(`"previewUrl" is not a LINE field; use "previewImageUrl"`)
	}
	if strings.Count(src, `"previewImageUrl":`) < 2 {
		t.Error("both the front and back image messages should set previewImageUrl")
	}
}

// TestLineImageSkippedWhenTooSmall keeps a blank frame from failing the whole push.
//
// A camera frame that failed to render is a few hundred bytes; LINE refuses images that small
// and one refused message fails the push, taking the report body with it.
func TestLineImageSkippedWhenTooSmall(t *testing.T) {
	data, err := os.ReadFile("service.go")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	src := string(data)

	if !strings.Contains(src, "minLineImageBytes") {
		t.Fatal("there is no minimum size check for LINE images")
	}
	if !strings.Contains(src, "report.frontBytes >= minLineImageBytes") {
		t.Error("the front image is not size-checked before sending")
	}
	if !strings.Contains(src, "report.backBytes >= minLineImageBytes") {
		t.Error("the back image is not size-checked before sending")
	}
	if minLineImageBytes < 4*1024 {
		t.Fatalf("minLineImageBytes = %d, too small to reject a blank frame", minLineImageBytes)
	}
}
