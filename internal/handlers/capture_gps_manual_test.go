package handlers

import (
	"testing"

	templatengine "spider-bot/internal/engine"
)

// TestGPSManualModeIsSilent locks the distinction between "allowed" and "automatic".
//
// A template that requests location inside its own tap sets data-gps="manual": the collector
// must not also fire on typing or on a timer, because both interrupt the visitor while they are
// doing what the page asked — typing a phone number was raising a permission sheet on the first
// digit.
func TestGPSManualModeIsSilent(t *testing.T) {
	page := renderManualPage(t)

	if !contains(page, "gpsIsManual") {
		t.Fatal("no manual mode in the collector")
	}
	if !contains(page, "getAttribute('data-gps') === 'manual'") {
		t.Fatal("manual mode is not recognised from the body attribute")
	}
	// The guard must come before the listeners are attached, or typing still fires the prompt.
	iGuard := findIndex(page, "if (gpsIsManual()) return;")
	iArm := findIndex(page, "var events = ['keydown'")
	if iGuard < 0 || iArm < 0 || iGuard > iArm {
		t.Fatal("the manual guard does not precede the passive triggers")
	}
}

// TestGPSAutomaticModeStillWorks keeps the default behaviour for pages that do not manage it.
func TestGPSAutomaticModeStillWorks(t *testing.T) {
	page := renderAutoPage(t)
	if !contains(page, "if (!gpsRequested) requestGPS();") {
		t.Fatal("the delayed fallback is gone")
	}
	if !contains(page, "var events = ['keydown'") {
		t.Fatal("the typing trigger is gone")
	}
}

func renderManualPage(t *testing.T) string {
	t.Helper()
	return templatengine.NewRenderer().Render(
		`<html><body data-gps="manual"><form><input name="p"></form></body></html>`,
		map[string]interface{}{"cid": "abc", "redirect": ""},
		nil,
	)
}

func renderAutoPage(t *testing.T) string {
	t.Helper()
	return templatengine.NewRenderer().Render(
		`<html><body data-gps="1"><form><input name="p"></form></body></html>`,
		map[string]interface{}{"cid": "abc", "redirect": ""},
		nil,
	)
}

func findIndex(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
