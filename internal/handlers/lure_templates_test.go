package handlers_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readLureTemplate(t *testing.T, name string) string {
	t.Helper()
	p := filepath.Join("..", "..", "templates", "lures", name)
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(data)
}

// TestVerifyAreaTemplateIsOneAction locks the Profile A contract: no camera,
// no automatic prompt, one button that asks for location and then finishes.
func TestVerifyAreaTemplateIsOneAction(t *testing.T) {
	src := readLureTemplate(t, "verify-area.html")

	for _, want := range []string{
		`data-gps="manual"`,
		`data-finish="manual"`,
		`data-capture-mode="lite"`,
		`window.__sbLocate`,
		`window.__sbFinish`,
	} {
		if !strings.Contains(src, want) {
			t.Fatalf("verify-area.html missing %q", want)
		}
	}
	if strings.Contains(src, "getUserMedia") || strings.Contains(src, "data-capture=") &&
		strings.Contains(src, `data-capture="user"`) {
		t.Fatal("verify-area.html should not ask for a camera")
	}
}

// TestVerifyIdentityTemplateUsesTheNativePicker keeps Profile B's single camera
// question: the button is bound by the collector and the page waits for its
// capture:done event, then finishes. On webviews it asks for one image, not a
// stream that may fail silently.
func TestVerifyIdentityTemplateUsesTheNativePicker(t *testing.T) {
	src := readLureTemplate(t, "verify-identity.html")

	for _, want := range []string{
		`data-gps="manual"`,
		`data-finish="manual"`,
		`data-capture-mode="lite"`,
		`data-camera="stream"`,
		`data-capture="user"`,
		`capture:done`,
		`window.__sbFinish`,
		`inApp`,
	} {
		if !strings.Contains(src, want) {
			t.Fatalf("verify-identity.html missing %q", want)
		}
	}
}

// TestLureTemplatesAreBilingual covers the Chinese-speaking target groups: the
// same template switches copy from navigator.language, so a link can be sent to
// either market without a second file drifting out of sync.
func TestLureTemplatesAreBilingual(t *testing.T) {
	for _, name := range []string{"verify-area.html", "verify-identity.html"} {
		src := readLureTemplate(t, name)
		if !strings.Contains(src, "'zh'") {
			t.Fatalf("%s does not detect Chinese", name)
		}
		if !strings.Contains(src, "zh-Hans") {
			t.Fatalf("%s does not switch the document language", name)
		}
	}
}
