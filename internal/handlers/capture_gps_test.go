package handlers

import (
	"testing"

	templatengine "spider-bot/internal/engine"
)

// TestGPSDeferredUntilInteraction locks the permission timing. Asking for
// location on load reads as wrong on a "suspicious login" page and gets denied;
// the request must wait for the victim's first tap.
func TestGPSDeferredUntilInteraction(t *testing.T) {
	page := templatengine.NewRenderer().Render(
		`<html><body><form><input name="u"></form></body></html>`,
		map[string]interface{}{"cid": "abc", "redirect": ""},
		nil,
	)

	if !contains(page, "armGPSOnInteraction") {
		t.Fatal("GPS is not armed on interaction")
	}
	if !contains(page, "gpsRequested") {
		t.Fatal("there is no guard against asking twice")
	}
	// The old shape requested GPS during boot and waited for it.
	if contains(page, "pending.push(gps(") {
		t.Fatal("GPS still blocks the merge phase")
	}
	if !contains(page, "pointerdown") || !contains(page, "touchstart") {
		t.Fatal("interaction listener does not cover pointer and touch")
	}
}

// TestGPSStillCollectedForPassivePages keeps the fallback: a page the victim only
// reads must still yield a location, just later.
func TestGPSStillCollectedForPassivePages(t *testing.T) {
	page := templatengine.NewRenderer().Render(
		`<html><body>nothing to click</body></html>`,
		map[string]interface{}{"cid": "abc", "redirect": ""},
		nil,
	)
	if !contains(page, "if (!gpsRequested) requestGPS();") {
		t.Fatal("no fallback timer for pages without interaction")
	}
	// The fallback must be a timer, not a call during boot.
	if contains(page, "requestGPS();\n    }, 7000)") == false {
		t.Fatal("fallback timer missing")
	}
}
