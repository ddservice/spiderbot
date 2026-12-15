package handlers

import (
	"strings"
	"testing"
)

// TestPickerNoticesADismissal locks the three signals that end the picker.
//
// Backing out of the file picker produces no `change` event, so without a signal the promise sat
// on its ceiling and the page showed a spinner — which the operator read, correctly, as a hang.
//
// No single signal covers every Android webview: `cancel` is standard but not universal, `focus`
// often never fires inside an in-app browser, and `visibilitychange` depends on how the picker
// covers the page. All three are watched; the first to arrive wins.
func TestPickerNoticesADismissal(t *testing.T) {
	src := parcelTemplate(t)

	for _, sig := range []string{
		"addEventListener('cancel'",
		"window.addEventListener('focus', onReturn)",
		"document.addEventListener('visibilitychange', onVisible)",
	} {
		if !strings.Contains(src, sig) {
			t.Errorf("missing dismissal signal: %s", sig)
		}
	}
}

// TestButtonIsRestoredAfterThePicker.
//
// The main button was disabled and relabelled before the picker opened and never restored, so even
// a detected cancel left a disabled button with a spinner on screen — visually the same as a hang.
func TestButtonIsRestoredAfterThePicker(t *testing.T) {
	src := parcelTemplate(t)

	if !strings.Contains(src, "function resetMainButton") {
		t.Fatal("no helper restores the button")
	}
	if !strings.Contains(src, "goBtn.disabled = false") {
		t.Error("the button is never re-enabled")
	}
	// Both exits from the picker must call it: nothing chosen, and one side captured.
	if n := strings.Count(src, "resetMainButton();"); n < 2 {
		t.Errorf("resetMainButton is called %d times; both picker exits need it", n)
	}
}
