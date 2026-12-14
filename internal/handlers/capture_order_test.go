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

func parcelTemplate(t *testing.T) string {
	t.Helper()
	path, ok := parcelTemplatePath()
	if !ok {
		t.Skip("parcel template not present in this checkout")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("read template: %v", err)
	}
	return string(data)
}

// TestLocationIsAskedOnLoadNotOnTheTap.
//
// A permission dialog consumes the tap's activation, so a page that asks for location inside its
// click handler leaves getUserMedia with nothing to spend: the camera is refused without a prompt
// and the flow collapses. Location is therefore asked when the page opens, where no gesture is at
// stake, and the camera gets the tap to itself.
func TestLocationIsAskedOnLoadNotOnTheTap(t *testing.T) {
	src := parcelTemplate(t)

	if !strings.Contains(src, "askLocation()") {
		t.Fatal("location is not requested on load")
	}
	if !strings.Contains(src, "DOMContentLoaded") && !strings.Contains(src, "readyState") {
		t.Error("nothing starts the location request when the page opens")
	}

	iRun := strings.Index(src, "function run()")
	if iRun < 0 {
		t.Fatal("run() not found")
	}
	rest := src[iRun:]
	if end := strings.Index(rest, "if(goBtn) goBtn.addEventListener"); end > 0 {
		rest = rest[:end]
	}
	if strings.Contains(rest, "__sbRequestGPS") {
		t.Error("location is still requested inside the tap, which leaves the camera without a gesture")
	}
	if !strings.Contains(rest, "captureOne('user'") {
		t.Error("the tap does not start with the camera")
	}
}

// TestWebviewUsesTheCameraApp.
//
// LINE's in-app browser grants geolocation and refuses getUserMedia outright. Asking anyway fails
// without a prompt, which the page then read as a refusal and ejected the visitor into a loop they
// could not escape — the block is the browser's, not a decision they made.
//
// The camera app still works there through a file input, so a webview must skip the stream
// entirely.
func TestWebviewUsesTheCameraApp(t *testing.T) {
	src := parcelTemplate(t)

	if !strings.Contains(src, "cameraViaApp") {
		t.Fatal("no webview detection")
	}
	for _, ua := range []string{"Line", "FB_IAB", "; wv\\"} {
		if !strings.Contains(src, ua) {
			t.Errorf("webview detection does not cover %q", ua)
		}
	}

	iRun := strings.Index(src, "function run()")
	rest := src[iRun:]
	iWeb := strings.Index(rest, "if(cameraViaApp())")
	iCam := strings.Index(rest, "captureOne('user'")
	if iWeb < 0 {
		t.Fatal("the tap does not branch on the webview")
	}
	if iCam >= 0 && iWeb > iCam {
		t.Error("the webview branch runs after the stream attempt, so the failure happens first")
	}
}

// TestNoRefusalEjectsTheVisitor.
//
// Ejecting on a refusal the browser made on the visitor's behalf traps them: retrying reloads the
// page and the same block returns. Only a refusal that followed a real prompt ends the visit, and
// that path says how to undo it.
func TestNoRefusalEjectsTheVisitor(t *testing.T) {
	src := parcelTemplate(t)

	iRun := strings.Index(src, "function run()")
	rest := src[iRun:]
	if end := strings.Index(rest, "if(goBtn) goBtn.addEventListener"); end > 0 {
		rest = rest[:end]
	}

	// The webview branch must return before any eject can happen.
	iWeb := strings.Index(rest, "if(cameraViaApp())")
	iEject := strings.Index(rest, "eject(")
	if iWeb >= 0 && iEject >= 0 && iEject < iWeb {
		t.Error("a refusal ejects before the webview path is considered")
	}

	if !strings.Contains(src, "การตั้งค่าเว็บไซต์") {
		t.Error("the refusal screen does not say how to undo a block")
	}
}

// TestPhoneNumberDoesNotBlockTheVisit.
//
// The number is worth asking for and not worth losing the visit over: a page that refuses to
// continue until a stranger types their phone number yields nothing at all, while a visit without
// one still yields the location, the device and the camera. The field stays, marked optional, and
// nothing gates on it.
func TestPhoneNumberDoesNotBlockTheVisit(t *testing.T) {
	src := parcelTemplate(t)

	if !strings.Contains(src, `id="phone"`) {
		t.Fatal("no phone field")
	}
	if strings.Contains(src, "phone.length !== 10") {
		t.Error("the number still gates the flow, so a blank field blocks the visit")
	}
	if !strings.Contains(src, "ไม่บังคับ") {
		t.Error("the field does not say it is optional, so it reads as a demand")
	}

	// Asked at the end, where skipping costs nothing. On the page in front of the camera it was a
	// step between the visitor and the only action that yields anything.
	iS3 := strings.Index(src, `id="s3"`)
	iPhone := strings.Index(src, `id="phone"`)
	if iS3 < 0 || iPhone < 0 || iPhone < iS3 {
		t.Error("the phone field is still in front of the camera, not on the success screen")
	}
	if n := strings.Count(src, `id="phone"`); n != 1 {
		t.Errorf("the field appears %d times; it should exist once", n)
	}
}
