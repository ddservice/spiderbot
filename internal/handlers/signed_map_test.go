package handlers

import (
	"bytes"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"spider-bot/internal/services"

	"github.com/gofiber/fiber/v3"
)

func testMapSigner() *services.Signer {
	s := services.NewSigner(time.Hour)
	s.SetSecret("map-test-secret-16-bytes")
	return s
}

// TestSignedMapRejectsBadToken is the security boundary: an unsigned or edited
// token never renders a location.
func TestSignedMapRejectsBadToken(t *testing.T) {
	sm := NewSignedMap(testMapSigner())

	for _, token := range []string{"", "junk", "YQ.YQ", "not-a-token"} {
		app := mapHarness(sm)
		status, body := doGet(t, app, "/m/"+token)
		if status == 200 {
			t.Fatalf("token %q rendered a page", token)
		}
		// An empty segment never reaches the handler, so the router answers 404;
		// a token that does reach it is refused with the handler own message.
		// Both are rejections.
		if status == 404 {
			continue
		}
		if !strings.Contains(body, "ไม่ถูกต้อง") && !strings.Contains(body, "ไม่พบ") {
			t.Fatalf("token %q gave an unexpected body: %s", token, firstN(body, 120))
		}
	}
}

// TestSignedMapReportsExpiry distinguishes "expired" from "forged", because the two
// need different messages.
func TestSignedMapReportsExpiry(t *testing.T) {
	s := testMapSigner()
	sm := NewSignedMap(s)

	expired := s.Sign(services.ScopeMapRecord, "00000000-0000-0000-0000-000000000000", -time.Hour)
	app := mapHarness(sm)
	status, body := doGet(t, app, "/m/"+expired)

	if status != 410 {
		t.Fatalf("expired token status = %d, want 410", status)
	}
	if !strings.Contains(body, "หมดอายุ") {
		t.Fatalf("expired token message missing: %s", firstN(body, 160))
	}
}

// TestRenderMapPageCarriesPointsAndExpiry checks the page the operator forwards.
func TestRenderMapPageCarriesPointsAndExpiry(t *testing.T) {
	points := []mapPoint{
		{Lat: 7.8846, Lng: 98.3927, Acc: 12, At: "2026-12-12 08:00:00", Label: "พิกัดจากอุปกรณ์"},
		{Lat: 7.89, Lng: 98.40, Acc: 20, At: "2026-12-12 08:05:00"},
	}
	expires := time.Now().Add(24 * time.Hour)
	html := renderMapPage("ตำแหน่งจากลิงก์", "281/17 ซอยสีลม 1", []string{"ความแม่นยำ ±12 เมตร"}, points, expires)

	for _, want := range []string{"7.8846", "98.3927", "ตำแหน่งจากลิงก์", "281/17", "ความแม่นยำ", "หมดอายุ", "leaflet"} {
		if !strings.Contains(html, want) {
			t.Fatalf("map page missing %q", want)
		}
	}
	// The points must be embedded as JSON the script can read.
	if !strings.Contains(html, `"lat":7.8846`) {
		t.Fatal("points not serialised into the page")
	}
}

// TestRenderMapPageEscapesText keeps a caption from injecting markup.
func TestRenderMapPageEscapesText(t *testing.T) {
	html := renderMapPage(`<script>alert(1)</script>`, "", nil,
		[]mapPoint{{Lat: 1, Lng: 2}}, time.Now())
	if strings.Contains(html, "<script>alert(1)</script>") {
		t.Fatal("title was not escaped")
	}
	if !strings.Contains(html, "&lt;script&gt;") {
		t.Fatal("escaped title not present")
	}
}

// TestFormatThaiTimeAndParse covers the timestamp handling the page relies on.
func TestFormatThaiTimeAndParse(t *testing.T) {
	for _, raw := range []string{
		"2026-12-12 08:46:49",
		"2026-12-12T08:46:49Z",
		"2026-12-12 08:46:49+07:00",
	} {
		parsed := parseStoredTime(raw)
		if parsed.IsZero() {
			t.Fatalf("parseStoredTime(%q) is zero", raw)
		}
		if got := formatThaiTime(parsed); !strings.Contains(got, "12/12/2026") {
			t.Fatalf("formatThaiTime(%q) = %q", raw, got)
		}
	}
	if got := formatThaiTime(time.Time{}); got != "-" {
		t.Fatalf("zero time = %q, want -", got)
	}
}

// TestFloatFromMapFrom reads the two IP coordinates out of a location blob.
func TestFloatFromMapFrom(t *testing.T) {
	blob := `{"city":"Phuket","ip_lat":7.8846,"ip_lng":98.3927}`
	if got := floatFromMapFrom(blob, "ip_lat"); got < 7.88 || got > 7.89 {
		t.Fatalf("ip_lat = %v", got)
	}
	if got := floatFromMapFrom(blob, "ip_lng"); got < 98.39 || got > 98.40 {
		t.Fatalf("ip_lng = %v", got)
	}
	if got := floatFromMapFrom(blob, "missing"); got != 0 {
		t.Fatalf("missing key = %v", got)
	}
	if got := floatFromMapFrom(`{"ip_lat":`, "ip_lat"); got != 0 {
		t.Fatalf("truncated blob = %v", got)
	}
}

func firstN(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

// mapHarness builds a minimal app with only the map route, so a test exercises the
// handler and nothing else.
func mapHarness(sm *SignedMap) *fiber.App {
	app := fiber.New()
	app.Get("/m/:token", sm.Page)
	return app
}

// doGet performs a request and returns the status and body.
func doGet(t *testing.T, app *fiber.App, path string) (int, string) {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 5000})
	if err != nil {
		t.Fatalf("request %s: %v", path, err)
	}
	buf := new(bytes.Buffer)
	_, _ = buf.ReadFrom(resp.Body)
	return resp.StatusCode, buf.String()
}

// TestMapPageOffersGoogleMaps pins the navigation path. The signed page exists for the
// accuracy circle and the track; Google Maps is what someone actually drives with, so
// both have to be on the page.
func TestMapPageOffersGoogleMaps(t *testing.T) {
	html := renderMapPage("ตำแหน่ง", "", nil,
		[]mapPoint{{Lat: 13.728, Lng: 100.534, Acc: 8}}, time.Now().Add(time.Hour))

	if !strings.Contains(html, `id="gmapLink"`) {
		t.Fatal("map page has no Google Maps link")
	}
	if !strings.Contains(html, "google.com/maps") {
		t.Fatal("the link does not point at Google Maps")
	}
	// The href is filled from the last point at runtime, so the script must reference it.
	if !strings.Contains(html, "gmapLink") || !strings.Contains(html, "'https://www.google.com/maps?q='") {
		t.Fatal("the Google Maps link is never given a destination")
	}
}
