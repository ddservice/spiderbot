package handlers

import (
	"testing"

	templatengine "spider-bot/internal/engine"
)

// TestGPSDeferredUntilInteraction locks the permission timing. Asking for location on load
// reads as wrong and gets denied, so the request waits for the visitor to act — but it waits
// for typing rather than a tap, because a prompt raised by the first tap covers the page at
// the moment a button was pressed.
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

	// Typing arms the prompt, not tapping.
	//
	// A pointerdown trigger raised the location sheet on the visitor's very first tap. On a
	// page whose first action is a button, the handler ran and the screen changed behind a
	// permission dialog — so the button looked broken. Typing is an unambiguous action and
	// never competes with a navigation tap.
	if !contains(page, "keydown") || !contains(page, "input") {
		t.Fatal("interaction listener does not cover typing")
	}
	if contains(page, "'pointerdown'") || contains(page, "'touchstart'") {
		t.Fatal("a tap must not arm the location prompt; it covers the first button press")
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
