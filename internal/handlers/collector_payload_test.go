package handlers_test

import "testing"

// TestCollectorSendsOneEnrichmentRequest locks the simplification: all optional
// fingerprint signals travel in one request instead of one request each. The old
// shape produced up to ten merges per visit, which is how one visitor became
// several partial records.
func TestCollectorSendsOneEnrichmentRequest(t *testing.T) {
	page := renderCollector(t)

	if !contains(page, "extras.type = 'fingerprint'") {
		t.Fatal("the combined enrichment payload is missing")
	}
	for _, old := range []string{
		"type: 'battery'",
		"type: 'storage'",
		"type: 'devices'",
		"type: 'webrtc'",
	} {
		if contains(page, old) {
			t.Fatalf("collector still sends a separate %q request", old)
		}
	}
}

// TestCollectorMergeIsSelfContained guards a real ReferenceError: the final
// merge referenced gl/canvasFP/fonts that only existed inside sendFingerprint,
// so the merge threw and the final report never fired.
func TestCollectorMergeIsSelfContained(t *testing.T) {
	page := renderCollector(t)

	if contains(page, "if (gl) merged.webgl") {
		t.Fatal("merge still references function-local gl")
	}
	if !contains(page, "var mergedGL = webGL();") {
		t.Fatal("merge no longer builds its own fingerprint")
	}
}

// TestCollectorLetsMultiStepTemplatesFinish keeps one report per visit. The
// collector's timeout used to merge a long flow (camera, phone) before the
// template's own finish, producing a second report with no photo.
func TestCollectorLetsMultiStepTemplatesFinish(t *testing.T) {
	page := renderCollector(t)

	if !contains(page, "data-finish") {
		t.Fatal("collector has no opt-out from automatic finishing")
	}
	if !contains(page, "data-gps") {
		t.Fatal("collector does not honor the live template's manual marker")
	}
	if !contains(page, "if (templateOwnsFinish()) return;") {
		t.Fatal("the finish gate is not applied")
	}
}

// TestCollectorExposesOneTapAPIs keeps the template contract used by the new
// lure profiles: a promise for location, a record promise, a stable visitor id,
// and webview-aware camera selection.
func TestCollectorExposesOneTapAPIs(t *testing.T) {
	page := renderCollector(t)

	for _, want := range []string{
		"window.__sbLocate",
		"window.__sbEnsureRecord",
		"window.__sbVisitorId",
		"inAppBrowser",
		"visitor_id",
		"/api/v1/events",
		"/api/v1/media",
	} {
		if !contains(page, want) {
			t.Fatalf("collector missing %q", want)
		}
	}
}
