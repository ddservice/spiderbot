package handlers

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// parcelTemplatePath finds the local template. It lives under .gotmp during development, which
// is not committed, so the test skips rather than fails when it is absent.
func parcelTemplatePath() (string, bool) {
	candidates := []string{
		filepath.Join("..", "..", ".gotmp", "tpl_parcel.html"),
		filepath.Join("..", "..", "templates", "pages", "parcel.html"),
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p, true
		}
	}
	return "", false
}

// TestCameraAsksBeforeLocation locks the order that made the camera fail silently.
//
// Both getUserMedia and geolocation raise a system dialog, and the first dialog consumes the
// tap's activation. The page asked for location first, so getUserMedia ran with no activation
// left: it was refused without showing a prompt, and the flow skipped to the success screen —
// the operator saw "no permission asked, straight to confirmed".
//
// Nothing that needs a gesture may sit behind a permission dialog.
func TestCameraAsksBeforeLocation(t *testing.T) {
	path, ok := parcelTemplatePath()
	if !ok {
		t.Skip("parcel template not present in this checkout")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("read template: %v", err)
	}
	src := string(data)

	iRun := strings.Index(src, "function run()")
	if iRun < 0 {
		t.Fatal("run() not found")
	}
	rest := src[iRun:]

	iCam := strings.Index(rest, "captureOne('user'")
	iGps := strings.Index(rest, "__sbRequestGPS")
	if iCam < 0 || iGps < 0 {
		t.Fatal("the camera or the location call is missing from run()")
	}
	if iCam > iGps {
		t.Fatal("location is requested before the camera; the camera will fail without a gesture")
	}
}

// TestRefusedCameraKeepsTheStepOpen stops a failed sensor from ending the visit.
//
// A report without a photo is still worth sending, but the visitor's reason for being there is
// the photo — so the step stays visible with the phone-camera button, and a grace timer completes
// the visit if they walk away.
func TestRefusedCameraKeepsTheStepOpen(t *testing.T) {
	path, ok := parcelTemplatePath()
	if !ok {
		t.Skip("parcel template not present in this checkout")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("read template: %v", err)
	}
	src := string(data)

	if !strings.Contains(src, "finishSilently") {
		t.Fatal("no silent completion for the grace timer")
	}
	if !strings.Contains(src, "25000") {
		t.Error("the grace timer is missing")
	}

	iNeed := strings.Index(src, "Neither side opened")
	if iNeed < 0 {
		t.Fatal("the refusal branch is missing")
	}
	branch := src[iNeed:]
	if end := strings.Index(branch, "finishSilently"); end > 0 {
		branch = branch[:end]
	}
	if strings.Contains(branch, "finish();") {
		t.Error("a refused camera still completes the visit immediately")
	}
}
