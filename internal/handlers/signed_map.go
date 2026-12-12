package handlers

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"spider-bot/internal/database"
	"spider-bot/internal/services"

	"github.com/gofiber/fiber/v3"
)

// SignedMap serves a live location page behind a signed, expiring link.
//
// Why a separate page instead of a Google Maps URL: a maps link cannot show the
// accuracy circle, the sample count, the movement path or the time of the fix, and
// it cannot expire. This page is one file, loads no tracker, and refuses to render
// once the token's expiry has passed.
type SignedMap struct {
	signer *services.Signer
}

func NewSignedMap(signer *services.Signer) *SignedMap {
	return &SignedMap{signer: signer}
}

// mapPoint is one coordinate the page draws.
type mapPoint struct {
	Lat   float64 `json:"lat"`
	Lng   float64 `json:"lng"`
	Acc   float64 `json:"acc"`
	At    string  `json:"at"`
	Label string  `json:"label,omitempty"`
}

// Page verifies the token and renders the map.
func (h *SignedMap) Page(c fiber.Ctx) error {
	scope, id, expires, err := h.signer.Verify(c.Params("token"))
	if err != nil {
		status := fiber.StatusForbidden
		title := "ลิงก์ไม่ถูกต้อง"
		body := "ลิงก์นี้ไม่ถูกต้องหรือถูกแก้ไข กรุณาขอลิงก์ใหม่จากระบบ"
		if err == services.ErrSignedExpired {
			status = fiber.StatusGone
			title = "ลิงก์หมดอายุ"
			body = fmt.Sprintf("ลิงก์นี้หมดอายุเมื่อ %s กรุณาขอลิงก์ใหม่จากระบบ",
				formatThaiTime(expires))
		}
		return c.Status(status).Type("html").SendString(renderNotice(title, body))
	}

	var points []mapPoint
	var title, subtitle string
	var meta []string

	switch scope {
	case services.ScopeMapRecord:
		points, title, subtitle, meta = h.fromRecord(id)
	case services.ScopeMapDevice:
		points, title, subtitle, meta = h.fromSession(id)
	default:
		return c.Status(fiber.StatusForbidden).Type("html").
			SendString(renderNotice("ลิงก์ไม่ถูกต้อง", "ไม่รู้จักชนิดของลิงก์นี้"))
	}

	if len(points) == 0 {
		return c.Status(fiber.StatusNotFound).Type("html").
			SendString(renderNotice("ไม่พบพิกัด", "รายการนี้ยังไม่มีข้อมูลตำแหน่ง"))
	}

	return c.Type("html").SendString(renderMapPage(title, subtitle, meta, points, expires))
}

// fromRecord reads the GPS fix and IP-level location for a data record.
func (h *SignedMap) fromRecord(recordID string) ([]mapPoint, string, string, []string) {
	var gpsJSON, locJSON, osint, ipStr, createdStr string
	var port int
	err := database.DB.QueryRow(
		`SELECT COALESCE(CAST(gps_data AS TEXT), '{}'),
		        COALESCE(CAST(location AS TEXT), '{}'),
		        COALESCE(osint_address, ''),
		        COALESCE(CAST(created_at AS TEXT), ''),
		        COALESCE(CAST(ip_address AS TEXT), ''),
		        COALESCE(client_port, 0)
		   FROM data_records WHERE id = ?`, recordID,
	).Scan(&gpsJSON, &locJSON, &osint, &createdStr, &ipStr, &port)
	if err != nil {
		return nil, "", "", nil
	}

	var gps map[string]interface{}
	_ = json.Unmarshal([]byte(gpsJSON), &gps)
	lat := mapFloat(gps, "lat")
	lng := mapFloat(gps, "lng")
	acc := mapFloat(gps, "accuracy")

	var points []mapPoint
	if lat != 0 || lng != 0 {
		points = append(points, mapPoint{
			Lat: lat, Lng: lng, Acc: acc,
			At:    firstNonEmpty(mapText(gps, "gps_time"), createdStr),
			Label: "พิกัดจากอุปกรณ์",
		})
	}

	// The IP location is drawn as a second, wider marker: it is a different kind of
	// claim (city-level, from the network) and merging the two would overstate it.
	ipLat := floatFromMapFrom(locJSON, "ip_lat")
	ipLng := floatFromMapFrom(locJSON, "ip_lng")
	if ipLat != 0 || ipLng != 0 {
		points = append(points, mapPoint{
			Lat: ipLat, Lng: ipLng, Acc: 20000,
			At: createdStr, Label: "ตำแหน่งจาก IP (หยาบ)",
		})
	}

	meta := []string{}
	if acc > 0 {
		meta = append(meta, fmt.Sprintf("ความแม่นยำ ±%.0f เมตร", acc))
	}
	if osint != "" {
		meta = append(meta, osint)
	}
	if ipStr != "" {
		ip := ipStr
		if port > 0 {
			ip = fmt.Sprintf("%s:%d", ipStr, port)
		}
		meta = append(meta, "IP "+ip)
	}
	if t := parseStoredTime(createdStr); !t.IsZero() {
		meta = append(meta, formatThaiTime(t))
	}

	return points, "ตำแหน่งจากลิงก์", osint, meta
}

// fromSession reads a tracked device's latest position and its history.
func (h *SignedMap) fromSession(sessionID string) ([]mapPoint, string, string, []string) {
	var name, model, status string
	_ = database.DB.QueryRow(
		`SELECT COALESCE(device_name, ''), COALESCE(device_model, ''), COALESCE(status, '')
		   FROM mobilocate_sessions WHERE id = ?`, sessionID,
	).Scan(&name, &model, &status)

	rows, err := database.DB.Query(
		`SELECT latitude, longitude, COALESCE(accuracy, 0), CAST(timestamp AS TEXT)
		   FROM location_history WHERE session_id = ?
		  ORDER BY timestamp DESC LIMIT 200`, sessionID)
	if err != nil {
		return nil, "", "", nil
	}
	defer rows.Close()

	var points []mapPoint
	for rows.Next() {
		var lat, lng, acc float64
		var at string
		if rows.Scan(&lat, &lng, &acc, &at) != nil {
			continue
		}
		points = append(points, mapPoint{Lat: lat, Lng: lng, Acc: acc, At: at})
	}
	// The query is newest-first for the LIMIT; the page draws oldest-first.
	for i, j := 0, len(points)-1; i < j; i, j = i+1, j-1 {
		points[i], points[j] = points[j], points[i]
	}
	if len(points) > 0 {
		points[len(points)-1].Label = "ล่าสุด"
	}

	meta := []string{}
	if model != "" {
		meta = append(meta, model)
	}
	if status != "" {
		meta = append(meta, "สถานะ "+status)
	}
	if len(points) > 1 {
		meta = append(meta, fmt.Sprintf("%d จุดย้อนหลัง", len(points)))
	}

	title := "ตำแหน่งอุปกรณ์"
	if name != "" {
		title = name
	}
	return points, title, "", meta
}

// ---- helpers ---------------------------------------------------------------

func mapFloat(m map[string]interface{}, key string) float64 {
	if m == nil {
		return 0
	}
	if v, ok := m[key].(float64); ok {
		return v
	}
	return 0
}

func mapText(m map[string]interface{}, key string) string {
	if m == nil {
		return ""
	}
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

// floatFromMapFrom reads a number out of a JSON blob without a full unmarshal,
// because the location blob is large and only two keys matter here.
func floatFromMapFrom(blob, key string) float64 {
	needle := `"` + key + `":`
	idx := strings.Index(blob, needle)
	if idx < 0 {
		return 0
	}
	rest := strings.TrimLeft(blob[idx+len(needle):], " ")
	end := 0
	for end < len(rest) {
		c := rest[end]
		if (c >= '0' && c <= '9') || c == '.' || c == '-' {
			end++
			continue
		}
		break
	}
	if end == 0 {
		return 0
	}
	var v float64
	fmt.Sscanf(rest[:end], "%g", &v)
	return v
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// parseStoredTime accepts both the RFC3339 form and PostgreSQL's text form.
func parseStoredTime(s string) time.Time {
	s = strings.TrimSpace(s)
	for _, layout := range []string{
		time.RFC3339,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05.999999999-07",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02 15:04:05-07",
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02 15:04:05",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

func formatThaiTime(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.In(time.FixedZone("ICT", 7*3600)).Format("02/01/2006 15:04 น.")
}

func renderNotice(title, body string) string {
	return `<!DOCTYPE html><html lang="th"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><meta name="robots" content="noindex">
<title>` + htmlEscape(title) + `</title>
<style>body{margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;
background:#0d1117;color:#e6edf3;font-family:-apple-system,BlinkMacSystemFont,"Noto Sans Thai",sans-serif;padding:24px}
.box{max-width:380px;text-align:center}h1{font-size:19px;margin:0 0 10px}p{font-size:14px;line-height:1.7;color:#8b949e;margin:0}</style>
</head><body><div class="box"><h1>` + htmlEscape(title) + `</h1><p>` + htmlEscape(body) + `</p></div></body></html>`
}

// renderMapPage builds the map. Leaflet and the tiles come from public CDNs, which
// keeps the page a single self-contained file with no build step.
func renderMapPage(title, subtitle string, meta []string, points []mapPoint, expires time.Time) string {
	payload, _ := json.Marshal(points)

	metaHTML := ""
	for _, m := range meta {
		if strings.TrimSpace(m) == "" {
			continue
		}
		metaHTML += `<div class="row">` + htmlEscape(m) + `</div>`
	}
	subHTML := ""
	if strings.TrimSpace(subtitle) != "" {
		subHTML = `<div class="sub">` + htmlEscape(subtitle) + `</div>`
	}

	return `<!DOCTYPE html>
<html lang="th">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="robots" content="noindex,nofollow">
<title>` + htmlEscape(title) + `</title>
<link rel="stylesheet" href="https://unpkg.com/leaflet@1.9.4/dist/leaflet.css">
<style>
  *{box-sizing:border-box}
  html,body{margin:0;height:100%;font-family:-apple-system,BlinkMacSystemFont,"Noto Sans Thai",sans-serif;background:#0d1117;color:#e6edf3}
  #map{position:absolute;inset:0;background:#0d1117}
  .card{
    position:fixed;left:12px;right:12px;bottom:12px;z-index:900;
    background:rgba(22,27,34,.96);border:1px solid #30363d;border-radius:14px;
    padding:14px 16px;backdrop-filter:blur(8px);max-width:520px;margin:0 auto;
  }
  .card h1{font-size:15px;margin:0 0 2px;font-weight:700}
  .card .sub{font-size:12.5px;color:#8b949e;margin-bottom:8px;line-height:1.5}
  .card .row{font-size:12.5px;color:#adbac7;line-height:1.65;display:flex;gap:6px}
  .card .row:before{content:"·";color:#484f58}
  .card .gmap{display:block;margin-top:10px;padding:8px;text-align:center;font-size:12.5px;
    font-weight:700;color:#58a6ff;text-decoration:none;border:1px solid #30363d;border-radius:8px}
  .card .gmap:active{background:#21262d}
  .card .exp{font-size:11px;color:#6e7681;margin-top:9px;padding-top:9px;border-top:1px solid #21262d}
  .leaflet-container{background:#0d1117;font-family:inherit}
  .dot{background:#2ea043;border:2px solid #0d1117;border-radius:50%}
  .dot-ip{background:#1f6feb;border:2px solid #0d1117;border-radius:50%}
</style>
</head>
<body>
<div id="map"></div>
<div class="card">
  <h1>` + htmlEscape(title) + `</h1>
  ` + subHTML + `
  ` + metaHTML + `
  <a class="gmap" id="gmapLink" target="_blank" rel="noopener noreferrer">เปิดใน Google Maps</a>
  <div class="exp">ลิงก์นี้หมดอายุ ` + formatThaiTime(expires) + `</div>
</div>
<script src="https://unpkg.com/leaflet@1.9.4/dist/leaflet.js"></script>
<script>
(function(){
  var pts = ` + string(payload) + `;
  if (!pts.length) return;

  var map = L.map('map', { zoomControl: true, attributionControl: false });
  L.tileLayer('https://{s}.basemaps.cartocdn.com/dark_all/{z}/{x}/{y}{r}.png', {
    maxZoom: 19, subdomains: 'abcd'
  }).addTo(map);

  var bounds = [];
  // The path first, so the markers sit above it.
  if (pts.length > 1) {
    L.polyline(pts.map(function(p){ return [p.lat, p.lng]; }),
      { color: '#2ea043', weight: 2.5, opacity: .75 }).addTo(map);
  }

  pts.forEach(function(p, i){
    var isLast = i === pts.length - 1;
    var coarse = (p.acc || 0) > 5000;
    var cls = coarse ? 'dot-ip' : 'dot';
    var size = isLast || pts.length === 1 ? 15 : 9;

    L.circleMarker([p.lat, p.lng], {
      radius: size, className: cls, weight: 2, fillOpacity: 1,
      color: 'transparent', fillColor: coarse ? '#1f6feb' : '#2ea043'
    }).addTo(map);

    if (p.acc && p.acc > 0) {
      L.circle([p.lat, p.lng], {
        radius: p.acc, color: coarse ? '#1f6feb' : '#2ea043',
        weight: 1, opacity: .45, fillOpacity: .1
      }).addTo(map);
    }
    bounds.push([p.lat, p.lng]);
  });

  if (bounds.length === 1) { map.setView(bounds[0], 16); }
  else { map.fitBounds(bounds, { padding: [40, 40] }); }

  // The device fix is the one worth navigating to; fall back to the first point.
  var nav = pts[pts.length - 1];
  var link = document.getElementById('gmapLink');
  if (link && nav) {
    link.href = 'https://www.google.com/maps?q=' + nav.lat + ',' + nav.lng;
  }
})();
</script>
</body>
</html>`
}
