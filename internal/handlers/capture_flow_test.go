package handlers

import (
	"strings"
	"testing"
)

// TestOnePhotoCompletesTheVisit.
//
// Asking a second time sent the visitor back into the album for another image and then, on cancel,
// back to the page they started from — which reads as a malfunction, and was reported as one.
//
// A single image is enough to be worth the visit. The picker still keeps a second if the album
// returns two; it just does not require one.
func TestOnePhotoCompletesTheVisit(t *testing.T) {
	src := parcelTemplate(t)

	if !strings.Contains(src, "if(got.front || got.back)") {
		t.Error("one image does not complete the visit")
	}
	if strings.Contains(src, "pickFor('environment', false)") {
		t.Error("the page still reopens the picker for a second image")
	}
}

// TestEveryScreenIsHiddenOnFinish.
//
// finish() hid the camera screen and showed the success card, but never hid the parcel screen. In a
// browser the camera screen covered it; in a webview there is no camera screen, so the success card
// appeared underneath a page still offering to start over.
func TestEveryScreenIsHiddenOnFinish(t *testing.T) {
	src := parcelTemplate(t)

	if !strings.Contains(src, "hide('s1'); hide('s2'); show('s3')") {
		t.Error("finish() leaves a screen visible behind the success card")
	}
}

// TestCameraValueIsTriedForWebviews.
//
// The specification asks for "environment" and in-app browsers ignore it, opening an album. Some
// Android webviews still look for the older "camera" value, and where it is unknown nothing changes.
func TestCameraValueIsTriedForWebviews(t *testing.T) {
	src := parcelTemplate(t)

	if !strings.Contains(src, "setAttribute('capture', 'camera')") {
		t.Error("the capture attribute no longer asks for a camera")
	}
}
