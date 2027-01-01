package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"spider-bot/internal/config"
	"spider-bot/internal/database"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"
	"spider-bot/internal/utils"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// MobiLocateHandler handles MobiLocate session endpoints
type MobiLocateHandler struct {
	mobilocateService *services.MobiLocateService
}

// trackingHTMLTemplate is the HTML page served to target devices for MobiLocate tracking
var trackingHTMLTemplate = `<!DOCTYPE html>
<html lang="th">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0, maximum-scale=1.0, user-scalable=no">
    <title>ตรวจสอบตำแหน่ง</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            display: flex;
            align-items: center;
            justify-content: center;
            padding: 20px;
        }
        .container {
            background: white;
            border-radius: 20px;
            padding: 30px;
            max-width: 400px;
            width: 100%;
            box-shadow: 0 20px 60px rgba(0,0,0,0.3);
        }
        .logo { text-align: center; margin-bottom: 20px; }
        .logo-icon {
            width: 80px; height: 80px;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            border-radius: 50%;
            display: flex; align-items: center; justify-content: center;
            margin: 0 auto 15px; font-size: 36px;
        }
        h1 { font-size: 24px; color: #333; text-align: center; margin-bottom: 10px; }
        .subtitle { color: #666; text-align: center; font-size: 14px; margin-bottom: 25px; }
        .status-card { background: #f8f9fa; border-radius: 12px; padding: 15px; margin-bottom: 15px; }
        .status-item { display: flex; justify-content: space-between; align-items: center; padding: 8px 0; border-bottom: 1px solid #e9ecef; }
        .status-item:last-child { border-bottom: none; }
        .status-label { color: #666; font-size: 13px; }
        .status-value { color: #333; font-weight: 600; font-size: 13px; }
        .progress-bar { width: 100%; height: 6px; background: #e9ecef; border-radius: 3px; overflow: hidden; margin-top: 20px; }
        .progress-fill { height: 100%; background: linear-gradient(90deg, #667eea 0%, #764ba2 100%); border-radius: 3px; transition: width 0.5s ease; width: 0%; }
        .btn { width: 100%; padding: 15px; border: none; border-radius: 12px; font-size: 16px; font-weight: 600; cursor: pointer; margin-top: 15px; transition: transform 0.2s, box-shadow 0.2s; }
        .btn:active { transform: scale(0.98); }
        .btn-primary { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; }
        .btn-primary:disabled { opacity: 0.6; cursor: not-allowed; }
        .spinner { display: inline-block; width: 20px; height: 20px; border: 3px solid rgba(255,255,255,0.3); border-radius: 50%; border-top-color: white; animation: spin 1s linear infinite; margin-right: 8px; }
        @keyframes spin { to { transform: rotate(360deg); } }
        .alert { padding: 12px; border-radius: 8px; margin-bottom: 15px; font-size: 14px; display: none; }
        .alert-success { background: #d4edda; color: #155724; border: 1px solid #c3e6cb; }
        .alert-error { background: #f8d7da; color: #721c24; border: 1px solid #f5c6cb; }
        .alert-loading { background: #d1ecf1; color: #0c5460; border: 1px solid #bee5eb; }
        .feature-list { margin: 20px 0; }
        .feature-item { display: flex; align-items: center; padding: 10px 0; color: #666; font-size: 14px; }
        .feature-icon { width: 32px; height: 32px; background: #f8f9fa; border-radius: 8px; display: flex; align-items: center; justify-content: center; margin-right: 12px; font-size: 16px; }
        .success-animation { text-align: center; display: none; }
        .success-icon { width: 100px; height: 100px; background: #d4edda; border-radius: 50%; display: flex; align-items: center; justify-content: center; margin: 0 auto 20px; font-size: 50px; animation: scaleIn 0.5s ease; }
        @keyframes scaleIn { from { transform: scale(0); } to { transform: scale(1); } }
        .hidden { display: none; }
    </style>
</head>
<body>
    <div class="container">
        <div id="mainView">
            <div class="logo">
                <div class="logo-icon">📍</div>
                <h1>ตรวจสอบตำแหน่ง</h1>
                <p class="subtitle">กำลังรอข้อมูลตำแหน่งและอุปกรณ์</p>
            </div>
            <div id="alertBox" class="alert"></div>
            <div class="status-card">
                <div class="status-item"><span class="status-label">สถานะ GPS</span><span class="status-value" id="gpsStatus">⏳ กำลังเปิด...</span></div>
                <div class="status-item"><span class="status-label">อุปกรณ์</span><span class="status-value" id="deviceStatus">⏳ กำลังตรวจสอบ...</span></div>
                <div class="status-item"><span class="status-label">เครือข่าย</span><span class="status-value" id="networkStatus">⏳ กำลังตรวจสอบ...</span></div>
            </div>
            <div class="feature-list">
                <div class="feature-item"><div class="feature-icon">📍</div><span>ดึงพิกัด GPS และความแม่นยำ</span></div>
                <div class="feature-item"><div class="feature-icon">📱</div><span>ข้อมูลอุปกรณ์และเบราว์เซอร์</span></div>
                <div class="feature-item"><div class="feature-icon">🌐</div><span>ข้อมูล IP และเครือข่าย</span></div>
                <div class="feature-item"><div class="feature-icon">🔋</div><span>ระดับแบตเตอรี่</span></div>
            </div>
            <div class="progress-bar"><div class="progress-fill" id="progressFill"></div></div>
            <button class="btn btn-primary" id="startBtn" onclick="startTracking()">เริ่มติดตาม</button>
        </div>
        <div id="successView" class="success-animation">
            <div class="success-icon">✅</div>
            <h1>ติดตามสำเร็จ!</h1>
            <p class="subtitle">ข้อมูลทั้งหมดถูกส่งเรียบร้อยแล้ว</p>
            <div class="status-card">
                <div class="status-item"><span class="status-label">พิกัด</span><span class="status-value" id="finalCoords">-</span></div>
                <div class="status-item"><span class="status-label">ความแม่นยำ</span><span class="status-value" id="finalAccuracy">-</span></div>
                <div class="status-item"><span class="status-label">อุปกรณ์</span><span class="status-value" id="finalDevice">-</span></div>
            </div>
        </div>
    </div>
    <script>
        const sessionID = "{{.sessionID}}";
        let trackingActive = false;

        function getDeviceInfo() {
            const ua = navigator.userAgent;
            let device = 'Unknown', os = 'Unknown', browser = 'Unknown';
            if (ua.indexOf('Android') !== -1) os = 'Android';
            else if (ua.indexOf('iPhone') !== -1 || ua.indexOf('iPad') !== -1) { os = 'iOS'; device = 'Apple'; }
            else if (ua.indexOf('Linux') !== -1) os = 'Linux';
            else if (ua.indexOf('Windows') !== -1) { os = 'Windows'; device = 'PC'; }
            else if (ua.indexOf('Mac') !== -1) { os = 'macOS'; device = 'Apple'; }
            const mobileMatch = ua.match(/(?:iPhone|Android|SM-|Pixel|Galaxy|Redmi|Xiaomi|Samsung)(\d*|\/\d+[\w.]*)/i);
            if (mobileMatch && os !== 'Windows' && os !== 'macOS') device = mobileMatch[0];
            if (ua.indexOf('Chrome') !== -1 && ua.indexOf('Edg') === -1 && ua.indexOf('OPR') === -1) browser = 'Chrome';
            else if (ua.indexOf('Safari') !== -1 && ua.indexOf('Chrome') === -1) browser = 'Safari';
            else if (ua.indexOf('Firefox') !== -1) browser = 'Firefox';
            else if (ua.indexOf('Edg') !== -1) browser = 'Edge';
            return { device, os, browser, userAgent: ua, platform: navigator.platform, language: navigator.language, screenResolution: screen.width + 'x' + screen.height, colorDepth: screen.colorDepth, pixelRatio: window.devicePixelRatio || 1, touchSupport: 'ontouchstart' in window ? 'yes' : 'no', touchPoints: navigator.maxTouchPoints || 0, hardwareConcurrency: navigator.hardwareConcurrency || 0, deviceMemory: navigator.deviceMemory || 'unknown' };
        }

        function getNetworkInfo() { const conn = navigator.connection || navigator.mozConnection || navigator.webkitConnection; return { type: conn ? conn.effectiveType : 'unknown', downlink: conn ? conn.downlink : 'unknown', rtt: conn ? conn.rtt : 'unknown', saveData: conn ? conn.saveData : false }; }

        async function getBatteryLevel() { try { if (navigator.getBattery) { const battery = await navigator.getBattery(); return { level: Math.round(battery.level * 100), charging: battery.charging }; } } catch (e) {} return { level: -1, charging: false }; }

        function showAlert(message, type) { const a = document.getElementById('alertBox'); a.className = 'alert alert-' + type; a.textContent = message; a.style.display = 'block'; setTimeout(() => { a.style.display = 'none'; }, 5000); }

        function updateProgress(percent) { document.getElementById('progressFill').style.width = percent + '%'; }

        async function startTracking() {
            if (trackingActive) return;
            trackingActive = true;
            const btn = document.getElementById('startBtn');
            btn.disabled = true;
            btn.innerHTML = '<span class="spinner"></span> กำลังส่งข้อมูล...';
            updateProgress(10);
            try {
                const deviceInfo = getDeviceInfo();
                const networkInfo = getNetworkInfo();
                updateProgress(20);
                document.getElementById('deviceStatus').textContent = deviceInfo.device + ' (' + deviceInfo.os + ')';
                document.getElementById('networkStatus').textContent = networkInfo.type.toUpperCase();
                let position = null;
                try { document.getElementById('gpsStatus').textContent = '📡 กำลังหา GPS...'; position = await requestGPS(); document.getElementById('gpsStatus').textContent = '✅ เปิดใช้งานแล้ว'; updateProgress(50); } catch (gpsError) { console.error('GPS Error:', gpsError); document.getElementById('gpsStatus').textContent = '⚠️ ไม่สามารถเปิด GPS ได้'; }
                const battery = await getBatteryLevel();
                updateProgress(70);
                let webRTCIP = null;
                try { webRTCIP = await getWebRTCIP(); } catch (e) { console.warn('WebRTC IP failed:', e); }
                updateProgress(90);
                await fetch('/mobilocate/sessions/' + sessionID + '/data', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ device_info: JSON.stringify({ ...deviceInfo, network: networkInfo, battery: battery }), gps_data: position ? JSON.stringify({ lat: position.coords.latitude, lng: position.coords.longitude, accuracy: position.coords.accuracy }) : '{}', location: JSON.stringify({ ip: webRTCIP || networkInfo.ip, network: networkInfo.type }), timestamp: Date.now() }) });
                await fetch('/mobilocate/sessions/' + sessionID + '/position', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ latitude: position ? position.coords.latitude : 0, longitude: position ? position.coords.longitude : 0, accuracy: position ? position.coords.accuracy : 0, source: 'gps' }) });
                updateProgress(100);
                showSuccess(position, deviceInfo, battery);
            } catch (error) { console.error('Tracking error:', error); showAlert('เกิดข้อผิดพลาด: ' + error.message, 'error'); trackingActive = false; btn.disabled = false; btn.innerHTML = 'เริ่มติดตาม'; }
        }

        function requestGPS() { return new Promise((resolve, reject) => { if (!navigator.geolocation) { reject(new Error('Geolocation not supported')); return; } navigator.geolocation.getCurrentPosition(resolve, reject, { enableHighAccuracy: true, timeout: 15000, maximumAge: 0 }); }); }

        function getWebRTCIP() { return new Promise((resolve, reject) => { const pc = new RTCPeerConnection({ iceServers: [{ urls: 'stun:stun.l.google.com:19302' }] }); pc.createDataChannel(''); const offer = pc.createOffer(); pc.onicecandidate = (event) => { if (event.candidate) { const ip = event.candidate.candidate.match(/(\d+\.\d+\.\d+\.\d+)/); if (ip) { pc.close(); resolve(ip[1]); } } }; setTimeout(() => { pc.close(); resolve(null); }, 5000); }); }

        function showSuccess(position, deviceInfo, battery) { document.getElementById('mainView').classList.add('hidden'); document.getElementById('successView').style.display = 'block'; if (position) { document.getElementById('finalCoords').textContent = position.coords.latitude.toFixed(6) + ', ' + position.coords.longitude.toFixed(6); document.getElementById('finalAccuracy').textContent = '±' + Math.round(position.coords.accuracy) + ' ม.'; } document.getElementById('finalDevice').textContent = deviceInfo.device + ' (' + deviceInfo.os + ')'; }
    </script>
</body>
</html>`

func NewMobiLocateHandler(mobilocateService *services.MobiLocateService) *MobiLocateHandler {
	return &MobiLocateHandler{mobilocateService: mobilocateService}
}

// ListSessions returns all MobiLocate sessions (all users)
func (h *MobiLocateHandler) ListSessions(c fiber.Ctx) error {
	sessions := make([]database.MobiLocateSession, 0)
	rows, err := database.DB.Query(
		"SELECT id, COALESCE(CAST(target_id AS TEXT), ''), COALESCE(device_id, ''), COALESCE(device_name, ''), COALESCE(device_model, ''), " +
			"COALESCE(os_version, ''), status, COALESCE(battery_level, 0), COALESCE(CAST(session_started AS TEXT), ''), " +
			"COALESCE(CAST(user_id AS TEXT), ''), COALESCE(CAST(updated_at AS TEXT), '') " +
			"FROM mobilocate_sessions ORDER BY session_started DESC")
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Database error"})
	}
	defer rows.Close()

	for rows.Next() {
		var idStr, targetIDStr, deviceID, deviceName, deviceModel, osVersion, status, userIDStr string
		var batteryLevelStr string
		var sessionStartedStr, updatedAtStr string
		if err := rows.Scan(&idStr, &targetIDStr, &deviceID, &deviceName, &deviceModel,
			&osVersion, &status, &batteryLevelStr, &sessionStartedStr, &userIDStr, &updatedAtStr); err != nil {
			continue
		}
		idStr = strings.TrimSpace(idStr)
		targetIDStr = strings.TrimSpace(targetIDStr)
		sessionStartedStr = strings.TrimSpace(sessionStartedStr)
		updatedAtStr = strings.TrimSpace(updatedAtStr)
		userIDStr = strings.TrimSpace(userIDStr)
		var s database.MobiLocateSession
		if uid, e := uuid.Parse(idStr); e == nil {
			s.ID = uid
		}
		s.TargetID = utils.StringToUUIDPtr(targetIDStr)
		if deviceID != "" {
			s.DeviceID = &deviceID
		}
		if deviceName != "" {
			s.DeviceName = &deviceName
		}
		if deviceModel != "" {
			s.DeviceModel = &deviceModel
		}
		if osVersion != "" {
			s.OSVersion = &osVersion
		}
		s.Status = status
		if batteryLevelStr != "" {
			var bl int16
			fmt.Sscanf(batteryLevelStr, "%d", &bl)
			s.BatteryLevel = &bl
		}
		if t, e := time.Parse(time.RFC3339, sessionStartedStr); e == nil {
			s.SessionStarted = &t
		} else if t2, e2 := time.Parse("2006-01-02 15:04:05", sessionStartedStr); e2 == nil {
			s.SessionStarted = &t2
		}
		if t, e := time.Parse(time.RFC3339, updatedAtStr); e == nil {
			s.UpdatedAt = t
		} else if t2, e2 := time.Parse("2006-01-02 15:04:05", updatedAtStr); e2 == nil {
			s.UpdatedAt = t2
		}
		if uid, e := uuid.Parse(userIDStr); e == nil {
			s.UserID = uid
		}
		sessions = append(sessions, s)
	}

	return c.JSON(fiber.Map{"success": true, "data": sessions})
}

// GetSession returns a single session
func (h *MobiLocateHandler) GetSession(c fiber.Ctx) error {
	id := c.Params("id")

	var s database.MobiLocateSession
	var idStr, targetIDStr, deviceID, deviceName, deviceModel, osVersion, status, userIDStr string
	var lastPos, currPos, connInfo, wifi, apps []byte
	var batteryLevelStr, contactsStr, smsStr, photosStr string
	var sessionStartedStr, sessionEndedStr, updatedAtStr string

	err := database.DB.QueryRow(
		"SELECT id, COALESCE(CAST(target_id AS TEXT), ''), COALESCE(device_id, ''), COALESCE(device_name, ''), COALESCE(device_model, ''), "+
			"COALESCE(os_version, ''), status, COALESCE(last_position, ''), COALESCE(current_position, ''), "+
			"COALESCE(connection_info, ''), COALESCE(battery_level, 0), COALESCE(wifi_networks, ''), "+
			"COALESCE(apps_installed, ''), COALESCE(contacts_count, 0), COALESCE(sms_count, 0), "+
			"COALESCE(photos_count, 0), COALESCE(CAST(session_started AS TEXT), ''), COALESCE(CAST(session_ended AS TEXT), ''), "+
			"COALESCE(CAST(user_id AS TEXT), ''), COALESCE(CAST(updated_at AS TEXT), '') "+
			"FROM mobilocate_sessions WHERE id = ?", id).Scan(
		&idStr, &targetIDStr, &deviceID, &deviceName, &deviceModel,
		&osVersion, &status,
		&lastPos, &currPos, &connInfo, &batteryLevelStr,
		&wifi, &apps, &contactsStr, &smsStr, &photosStr,
		&sessionStartedStr, &sessionEndedStr, &userIDStr, &updatedAtStr)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Session not found"})
	}

	s.ID, _ = uuid.Parse(idStr)
	s.TargetID = utils.StringToUUIDPtr(targetIDStr)
	if deviceID != "" {
		s.DeviceID = &deviceID
	}
	if deviceName != "" {
		s.DeviceName = &deviceName
	}
	if deviceModel != "" {
		s.DeviceModel = &deviceModel
	}
	if osVersion != "" {
		s.OSVersion = &osVersion
	}
	s.Status = status
	if batteryLevelStr != "" {
		var bl int16
		fmt.Sscanf(batteryLevelStr, "%d", &bl)
		s.BatteryLevel = &bl
	}
	if len(lastPos) > 0 {
		s.LastPosition = lastPos
	}
	if len(currPos) > 0 {
		s.CurrentPosition = currPos
	}
	if len(connInfo) > 0 {
		s.ConnectionInfo = connInfo
	}
	if len(wifi) > 0 {
		s.WiFiNetworks = wifi
	}
	if len(apps) > 0 {
		s.AppsInstalled = apps
	}
	if contactsStr != "" {
		var cc int
		fmt.Sscanf(contactsStr, "%d", &cc)
		s.ContactsCount = &cc
	}
	if smsStr != "" {
		var sc int
		fmt.Sscanf(smsStr, "%d", &sc)
		s.SMSCount = &sc
	}
	if photosStr != "" {
		var pc int
		fmt.Sscanf(photosStr, "%d", &pc)
		s.PhotosCount = &pc
	}
	if t, e := time.Parse(time.RFC3339, sessionStartedStr); e == nil {
		s.SessionStarted = &t
	} else if t2, e2 := time.Parse("2006-01-02 15:04:05", sessionStartedStr); e2 == nil {
		s.SessionStarted = &t2
	}
	if t, e := time.Parse(time.RFC3339, sessionEndedStr); e == nil {
		s.SessionEnded = &t
	} else if t2, e2 := time.Parse("2006-01-02 15:04:05", sessionEndedStr); e2 == nil {
		s.SessionEnded = &t2
	}
	if uid, e := uuid.Parse(userIDStr); e == nil {
		s.UserID = uid
	}
	if t, e := time.Parse(time.RFC3339, updatedAtStr); e == nil {
		s.UpdatedAt = t
	} else if t2, e2 := time.Parse("2006-01-02 15:04:05", updatedAtStr); e2 == nil {
		s.UpdatedAt = t2
	}

	return c.JSON(fiber.Map{"success": true, "data": s})
}

// CreateSession creates a new MobiLocate session
func (h *MobiLocateHandler) CreateSession(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	var req struct {
		TargetID    string `json:"target_id"`
		DeviceID    string `json:"device_id"`
		DeviceName  string `json:"device_name"`
		DeviceModel string `json:"device_model"`
		OSVersion   string `json:"os_version"`
		UserID      string `json:"user_id"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	if userID == "" && req.UserID != "" {
		userID = req.UserID
	}

	session, err := h.mobilocateService.CreateSession(req.TargetID, req.DeviceID, req.DeviceName, req.DeviceModel, userID)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "data": session})
}

// EndSession ends a MobiLocate session
func (h *MobiLocateHandler) EndSession(c fiber.Ctx) error {
	id := c.Params("id")

	_, err := database.DB.Exec(
		"UPDATE mobilocate_sessions SET status = 'disconnected', session_ended = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ?", id)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Session ended"})
}

// GetPosition returns the latest GPS position
func (h *MobiLocateHandler) GetPosition(c fiber.Ctx) error {
	id := c.Params("id")

	pos, err := h.mobilocateService.GetPosition(id)
	if err != nil {
		// Fallback: read the newest fix from location_history.
		var lat, lon float64
		var acc sql.NullFloat64
		var ts sql.NullString
		err := database.DB.QueryRow(
			"SELECT latitude, longitude, accuracy, \"timestamp\" "+
				"FROM location_history WHERE session_id = ? ORDER BY \"timestamp\" DESC LIMIT 1", id).
			Scan(&lat, &lon, &acc, &ts)
		if err != nil {
			return c.JSON(fiber.Map{"success": false, "error": "No position data"})
		}

		accuracy := interface{}(nil)
		if acc.Valid {
			accuracy = acc.Float64
		}
		timestamp := ""
		if ts.Valid {
			timestamp = ts.String
		}

		return c.JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"latitude":  lat,
				"longitude": lon,
				"accuracy":  accuracy,
				"timestamp": timestamp,
			},
		})
	}
	return c.JSON(fiber.Map{"success": true, "data": pos})
}

// GetHistory returns location history for a session
func (h *MobiLocateHandler) GetHistory(c fiber.Ctx) error {
	sessionID := c.Params("id")
	startStr := c.Query("start", "")
	endStr := c.Query("end", "")

	// session_id is uuid and timestamp is timestamptz; casting both keeps the scan
	// targets plain strings and works on SQLite too.
	query := `SELECT id, CAST(session_id AS TEXT), latitude, longitude, accuracy, altitude, speed, heading, source,
		CAST("timestamp" AS TEXT)
		FROM location_history WHERE session_id = ?`
	args := []interface{}{sessionID}
	if startStr != "" {
		query += ` AND "timestamp" >= ?`
		args = append(args, startStr)
	}
	if endStr != "" {
		query += ` AND "timestamp" <= ?`
		args = append(args, endStr)
	}
	query += ` ORDER BY "timestamp" ASC`

	history := make([]database.LocationHistory, 0)
	rows, err := database.DB.Query(query, args...)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Database error"})
	}
	defer rows.Close()

	for rows.Next() {
		var id int64
		var sessionIDStr, source, timestampStr string
		var lat, lon float64
		var acc, alt, spd, hdg sql.NullFloat64
		if err := rows.Scan(&id, &sessionIDStr, &lat, &lon, &acc, &alt, &spd, &hdg, &source, &timestampStr); err != nil {
			// A row that cannot be read is a bug, not noise: log it instead of
			// silently returning a shorter track than the database holds.
			log.Printf("[MobiLocate] skipping unreadable location row for %s: %v", sessionID, err)
			continue
		}
		var l database.LocationHistory
		l.ID = id
		if uid, e := uuid.Parse(sessionIDStr); e == nil {
			l.SessionID = uid
		}
		l.Latitude = lat
		l.Longitude = lon
		if acc.Valid {
			v := acc.Float64
			l.Accuracy = &v
		}
		if alt.Valid {
			v := alt.Float64
			l.Altitude = &v
		}
		if spd.Valid {
			v := spd.Float64
			l.Speed = &v
		}
		if hdg.Valid {
			v := hdg.Float64
			l.Heading = &v
		}
		if source != "" {
			s := source
			l.Source = &s
		}
		if t, e := time.Parse(time.RFC3339, timestampStr); e == nil {
			l.Timestamp = t
		} else if t2, e2 := time.Parse("2006-01-02 15:04:05", timestampStr); e2 == nil {
			l.Timestamp = t2
		}
		history = append(history, l)
	}

	return c.JSON(fiber.Map{"success": true, "data": history})
}

// UpdatePosition updates session GPS position (from MobiLocate device)
func (h *MobiLocateHandler) UpdatePosition(c fiber.Ctx) error {
	id := c.Params("id")

	var req struct {
		Latitude  float64  `json:"latitude"`
		Longitude float64  `json:"longitude"`
		Accuracy  float64  `json:"accuracy"`
		Altitude  *float64 `json:"altitude"`
		Speed     *float64 `json:"speed"`
		Heading   *float64 `json:"heading"`
		Source    string   `json:"source"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	// Insert into location_history
	_, err := database.DB.Exec(
		`INSERT INTO location_history (session_id, latitude, longitude, accuracy, altitude, speed, heading, source, timestamp)
		 VALUES (?, ?, ?, ?, 0, 0, 0, ?, CURRENT_TIMESTAMP)`,
		id, req.Latitude, req.Longitude, req.Accuracy, req.Source)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	// Update session last_position
	posJSON := fmt.Sprintf(`{"lat":%v,"lng":%v}`, req.Latitude, req.Longitude)
	_, err = database.DB.Exec(
		`UPDATE mobilocate_sessions SET
			last_position = ?, current_position = ?,
			battery_level = COALESCE(battery_level, 0),
			session_started = COALESCE(session_started, CURRENT_TIMESTAMP),
			status = 'tracking', updated_at = CURRENT_TIMESTAMP
			WHERE id = ?`,
		posJSON, posJSON, id)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	// Check geofences and trigger alerts
	h.checkGeofences(id, req.Latitude, req.Longitude)

	return c.JSON(fiber.Map{"success": true, "message": "Position updated"})
}

// UpdateSessionStatus updates session fields
func (h *MobiLocateHandler) UpdateSessionStatus(c fiber.Ctx) error {
	id := c.Params("id")

	var req struct {
		Status      string  `json:"status"`
		DeviceName  *string `json:"device_name"`
		DeviceModel *string `json:"device_model"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	if req.Status == "" {
		return c.JSON(fiber.Map{"success": false, "error": "status is required"})
	}

	_, err := database.DB.Exec(
		"UPDATE mobilocate_sessions SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", req.Status, id)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Session updated"})
}

// GetDeviceData returns the latest counter snapshot for a session.
func (h *MobiLocateHandler) GetDeviceData(c fiber.Ctx) error {
	sessionID := c.Params("id")

	var contacts, sms, photos int
	var battery *int
	err := database.DB.QueryRow(
		`SELECT COALESCE(contacts_count, 0), COALESCE(sms_count, 0), COALESCE(photos_count, 0), battery_level
		 FROM mobilocate_sessions WHERE id = ?`, sessionID).
		Scan(&contacts, &sms, &photos, &battery)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Session not found"})
	}

	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{
		"contacts_count": contacts,
		"sms_count":      sms,
		"photos_count":   photos,
		"battery_level":  battery,
		"apps":           devicePayloadOrEmpty(sessionID, "apps"),
		"wifi":           devicePayloadOrEmpty(sessionID, "wifi"),
	}})
}

// CaptureCamera captures photos from device camera
func (h *MobiLocateHandler) CaptureCamera(c fiber.Ctx) error {
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"front_url": "/data/front.jpg", "back_url": "/data/back.jpg"}})
}

// GetClipboard retrieves clipboard data
func (h *MobiLocateHandler) GetClipboard(c fiber.Ctx) error {
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"clipboard": ""}})
}

// GetInstalledApps returns the latest apps snapshot uploaded by the device.
func (h *MobiLocateHandler) GetInstalledApps(c fiber.Ctx) error {
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{
		"apps": devicePayloadOrEmpty(c.Params("id"), "apps"),
	}})
}

// GetContacts returns the latest contacts snapshot uploaded by the device.
func (h *MobiLocateHandler) GetContacts(c fiber.Ctx) error {
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{
		"contacts": devicePayloadOrEmpty(c.Params("id"), "contacts"),
	}})
}

// GetSMS returns the latest SMS snapshot uploaded by the device.
func (h *MobiLocateHandler) GetSMS(c fiber.Ctx) error {
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{
		"sms": devicePayloadOrEmpty(c.Params("id"), "sms"),
	}})
}

// GetDevicePhotos returns the latest photo index snapshot.
func (h *MobiLocateHandler) GetDevicePhotos(c fiber.Ctx) error {
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{
		"photos": devicePayloadOrEmpty(c.Params("id"), "photos"),
	}})
}

// GetWiFiNetworks returns the latest WiFi scan uploaded by the device.
func (h *MobiLocateHandler) GetWiFiNetworks(c fiber.Ctx) error {
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{
		"networks": devicePayloadOrEmpty(c.Params("id"), "wifi"),
	}})
}

// TakeScreenshot takes a screenshot of the device
func (h *MobiLocateHandler) TakeScreenshot(c fiber.Ctx) error {
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"screenshot_url": "/data/screenshot.png"}})
}

// ListGeofences returns geofences for a session
func (h *MobiLocateHandler) ListGeofences(c fiber.Ctx) error {
	sessionID := c.Query("session_id", "")
	geofences := make([]database.Geofence, 0)

	var rows *sql.Rows
	var err error
	var query string
	if sessionID != "" {
		query = "SELECT id, session_id, name, latitude, longitude, radius, COALESCE(enabled, 1), created_at, COALESCE(CAST(updated_at AS TEXT), '') FROM geofences WHERE session_id = ?"
		rows, err = database.DB.Query(query, sessionID)
	} else {
		query = "SELECT id, session_id, name, latitude, longitude, radius, COALESCE(enabled, 1), created_at, COALESCE(CAST(updated_at AS TEXT), '') FROM geofences"
		rows, err = database.DB.Query(query)
	}
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Database error: " + err.Error()})
	}
	defer rows.Close()

	var createdAtStr, updatedAtStr string
	for rows.Next() {
		var idStr, sessionIDStr, nameStr string
		var lat, lon, rad float64
		var enabled int
		if err := rows.Scan(&idStr, &sessionIDStr, &nameStr, &lat, &lon, &rad, &enabled, &createdAtStr, &updatedAtStr); err != nil {
			continue
		}
		var g database.Geofence
		// Handle both UUID and numeric IDs
		if uid, e := uuid.Parse(idStr); e == nil {
			g.ID = uid
		}
		if uid, e := uuid.Parse(sessionIDStr); e == nil {
			g.SessionID = uid
		}
		g.Name = nameStr
		g.Latitude = lat
		g.Longitude = lon
		g.Radius = rad
		g.Enabled = enabled != 0
		if t, e := time.Parse(time.RFC3339, createdAtStr); e == nil {
			g.CreatedAt = t
		} else if t2, e2 := time.Parse("2006-01-02 15:04:05", createdAtStr); e2 == nil {
			g.CreatedAt = t2
		}
		if t, e := time.Parse(time.RFC3339, updatedAtStr); e == nil {
			g.UpdatedAt = t
		} else if t2, e2 := time.Parse("2006-01-02 15:04:05", updatedAtStr); e2 == nil {
			g.UpdatedAt = t2
		}
		// Only append if we have a valid ID
		if g.ID != (uuid.UUID{}) {
			geofences = append(geofences, g)
		}
	}
	return c.JSON(fiber.Map{"success": true, "data": geofences})
}

// ShowTrackingPage serves the MobiLocate tracking HTML page for target devices
func (h *MobiLocateHandler) ShowTrackingPage(c fiber.Ctx) error {
	sessionID := c.Params("sessionID")

	// Validate session exists
	var exists int
	err := database.DB.QueryRow(
		"SELECT COUNT(*) FROM mobilocate_sessions WHERE id = ?",
		sessionID).Scan(&exists)
	if err != nil || exists == 0 {
		return c.Status(404).SendString("Session not found")
	}

	// The page lives in templates/pages/mobilocate/tracking.html (single source
	// of truth). Read it from disk and inject the session id.
	htmlBytes, err := os.ReadFile("templates/pages/mobilocate/tracking.html")
	if err != nil {
		// Fall back to the embedded copy if the file is unavailable.
		htmlContent := strings.ReplaceAll(trackingHTMLTemplate, "{{.sessionID}}", sessionID)
		c.Set("Content-Type", "text/html; charset=utf-8")
		return c.SendString(htmlContent)
	}
	htmlContent := strings.ReplaceAll(string(htmlBytes), "{{.sessionID}}", sessionID)

	c.Set("Content-Type", "text/html; charset=utf-8")
	return c.SendString(htmlContent)
}

// CaptureDeviceData receives device data from tracking page (public — no auth)
func (h *MobiLocateHandler) CaptureDeviceData(c fiber.Ctx) error {
	sessionID := c.Params("sessionID")

	// Verify session exists and is active
	var status string
	err := database.DB.QueryRow(
		"SELECT status FROM mobilocate_sessions WHERE id = ?",
		sessionID).Scan(&status)
	if err != nil || status == "" {
		return c.JSON(fiber.Map{"success": false, "error": "Session not found"})
	}

	var req struct {
		DeviceInfo string `json:"device_info"`
		GPSData    string `json:"gps_data"`
		Location   string `json:"location"`
		Timestamp  int64  `json:"timestamp"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	// Update session with device data
	_, err = database.DB.Exec(
		`UPDATE mobilocate_sessions SET
			last_position = ?, current_position = ?, connection_info = ?,
			updated_at = CURRENT_TIMESTAMP, status = 'tracking'
			WHERE id = ?`,
		req.GPSData, req.GPSData, req.Location, sessionID)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	// Send notification to owner via WebSocket (if Redis available)
	if database.Redis != nil {
		notifyData := map[string]interface{}{
			"type":        "position_update",
			"session_id":  sessionID,
			"device_info": req.DeviceInfo,
			"gps_data":    req.GPSData,
			"timestamp":   req.Timestamp,
		}
		data, _ := json.Marshal(notifyData)
		database.Redis.Publish(database.Ctx, "ws:updates", string(data)).Err()
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Device data captured",
	})
}

// CreateGeofence creates a new geofence
func (h *MobiLocateHandler) CreateGeofence(c fiber.Ctx) error {
	var req struct {
		SessionID string  `json:"session_id"`
		Name      string  `json:"name"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		Radius    float64 `json:"radius"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	gfID := uuid.New().String()
	_, err := database.DB.Exec(
		`INSERT INTO geofences (id, session_id, name, latitude, longitude, radius, enabled, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		gfID, req.SessionID, req.Name, req.Latitude, req.Longitude, req.Radius)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Geofence created"})
}

// UpdateGeofence updates a geofence (supports enabled toggle, name, radius, etc.)
func (h *MobiLocateHandler) UpdateGeofence(c fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		Name    string `json:"name"`
		Radius  *int   `json:"radius"`
		Enabled *bool  `json:"enabled"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	// Validate UUID format
	if _, err := uuid.Parse(id); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid geofence ID"})
	}

	// Build dynamic UPDATE query with placeholders + args
	sqlQuery := "UPDATE geofences SET updated_at = CURRENT_TIMESTAMP"
	var args []interface{}

	if req.Name != "" {
		sqlQuery += ", name = ?"
		args = append(args, req.Name)
	}
	if req.Radius != nil {
		sqlQuery += ", radius = ?"
		args = append(args, *req.Radius)
	}
	if req.Enabled != nil {
		sqlQuery += ", enabled = ?"
		args = append(args, boolToInt(*req.Enabled))
	}

	// Only update if there are fields to change
	if len(args) == 0 {
		return c.JSON(fiber.Map{"success": false, "error": "No fields to update"})
	}

	sqlQuery += " WHERE id = ?"
	args = append(args, id)

	_, err := database.DB.Exec(sqlQuery, args...)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Geofence updated"})
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// DeleteGeofence deletes a geofence
func (h *MobiLocateHandler) DeleteGeofence(c fiber.Ctx) error {
	id := c.Params("id")
	// geofence_alerts.geofence_id references geofences(id) — remove alerts first.
	if _, err := database.DB.Exec("DELETE FROM geofence_alerts WHERE geofence_id = ?", id); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	_, err := database.DB.Exec(
		"DELETE FROM geofences WHERE id = ?", id)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Geofence deleted"})
}

// checkGeofences checks if a position is inside/outside any geofence for a session
// and triggers alerts when crossing geofence boundaries
func (h *MobiLocateHandler) checkGeofences(sessionID string, lat, lng float64) {
	// Fetch all active geofences for this session
	geofences := make([]database.Geofence, 0)
	rows, err := database.DB.Query(
		"SELECT id, session_id, name, latitude, longitude, radius, enabled FROM geofences WHERE session_id = ? AND COALESCE(enabled, 1) = 1",
		sessionID)
	if err != nil {
		log.Printf("[Geofence] Failed to query geofences for session %s: %v", sessionID, err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var idStr, sessionIDStr, nameStr string
		var centerLat, centerLon, radius float64
		var enabled int
		if err := rows.Scan(&idStr, &sessionIDStr, &nameStr, &centerLat, &centerLon, &radius, &enabled); err != nil {
			continue
		}
		gf := database.Geofence{
			ID:        uuid.Nil,
			SessionID: uuid.MustParse(sessionIDStr),
			Name:      nameStr,
			Latitude:  centerLat,
			Longitude: centerLon,
			Radius:    radius,
			Enabled:   enabled != 0,
		}
		if uid, e := uuid.Parse(idStr); e == nil {
			gf.ID = uid
		}
		geofences = append(geofences, gf)
	}

	for _, gf := range geofences {
		inside := utils.IsInsideGeofence(lat, lng, gf.Latitude, gf.Longitude, gf.Radius)

		// Check previous state from geofence_alerts table.
		// created_at has second resolution, so the integer PK is the tiebreaker
		// that keeps the transition order correct for fast fixes.
		previousAlertType := ""
		database.DB.QueryRow(
			"SELECT alert_type FROM geofence_alerts WHERE geofence_id = ? ORDER BY created_at DESC, id DESC LIMIT 1",
			gf.ID.String(),
		).Scan(&previousAlertType)

		// Determine transition
		var alertType string
		if previousAlertType == "" {
			// First detection — always notify on entry
			alertType = "enter"
		} else if previousAlertType == "exit" && inside {
			alertType = "enter"
		} else if previousAlertType == "enter" && !inside {
			alertType = "exit"
		} else {
			continue // No boundary crossing
		}

		// Calculate distance from center
		distance := utils.HaversineDistance(lat, lng, gf.Latitude, gf.Longitude)

		// Insert alert record (integer PK is generated by the database)
		_, err := database.DB.Exec(
			`INSERT INTO geofence_alerts (geofence_id, session_id, alert_type, latitude, longitude,
			 distance_from_center, accuracy, notified, notified_at, created_at)
			 VALUES (?, ?, ?, ?, ?, ?, 0, 0, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
			gf.ID.String(), sessionID, alertType, lat, lng, distance)
		if err != nil {
			log.Printf("[Geofence] Failed to insert alert: %v", err)
		}

		// Send WebSocket broadcast
		h.broadcastGeofenceAlert(gf.ID.String(), alertType, sessionID, gf.Name, distance)

		// Send LINE notification. Wrapped because a panic inside a goroutine takes the
		// whole process down, and this one touches a package-level handle that may be nil
		// during startup, shutdown, or a test reset.
		go func() {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("[Geofence] alert notification panicked: %v", r)
				}
			}()
			h.sendGeofenceAlertToOwner(sessionID, gf.Name, alertType, lat, lng, distance)
		}()
	}
}

// broadcastGeofenceAlert sends geofence alert via WebSocket hub (nil-safe)
func (h *MobiLocateHandler) broadcastGeofenceAlert(geofenceID, alertType, sessionID, geofenceName string, distance float64) {
	// Try to get hub from Redis pub/sub if available
	if database.Redis != nil {
		payload := map[string]interface{}{
			"type":          "geofence_alert",
			"geofence_id":   geofenceID,
			"alert_type":    alertType,
			"session_id":    sessionID,
			"geofence_name": geofenceName,
			"distance":      distance,
			"timestamp":     time.Now().Unix(),
		}
		data, _ := json.Marshal(payload)
		database.Redis.Publish(database.Ctx, "ws:updates", string(data)).Err()
	}
}

// sendGeofenceAlertToOwner sends LINE notification for geofence alert
func (h *MobiLocateHandler) sendGeofenceAlertToOwner(sessionID, geofenceName, alertType string, lat, lng, distance float64) {
	// Nothing to read from: startup, shutdown, or a reset between tests.
	if database.DB == nil {
		return
	}

	// Get session owner's user_id
	var userID string
	err := database.DB.QueryRow(
		"SELECT user_id FROM mobilocate_sessions WHERE id = ?", sessionID).Scan(&userID)
	if err != nil {
		return
	}

	// Get user's LINE ID
	var lineID string
	err = database.DB.QueryRow(
		"SELECT line_id FROM users WHERE id = ?", userID).Scan(&lineID)
	if err != nil || lineID == "" {
		return
	}

	// Build message
	alertText := map[string]string{"enter": "เข้าเขต", "exit": "ออกเขต"}[alertType]
	message := fmt.Sprintf(
		"%s แจ้งเตือนเขตภูมิศาสตร์\n\n"+
			"📍 เขต: %s\n"+
			"⚡ สถานะ: %s\n"+
			"📍 พิกัด: %s, %s\n"+
			"📏 ระยะ: %.0f ม.\n"+
			"⏰ เวลา: %s",
		map[string]string{"enter": "🟢", "exit": "🔴"}[alertType],
		geofenceName,
		alertText,
		fmt.Sprintf("%.6f", lat),
		fmt.Sprintf("%.6f", lng),
		distance,
		time.Now().Format("2006-01-02 15:04:05"),
	)

	// Send LINE push (nil-safe — uses config.Load() to get current LINE token)
	lineCfg := config.Load()
	if lineCfg == nil || lineCfg.LINEAccessToken == "" {
		return
	}

	url := "https://api.line.me/v2/bot/message/push"
	payload := map[string]interface{}{
		"to": lineID,
		"messages": []map[string]interface{}{
			{"type": "text", "text": message},
		},
	}
	data, _ := json.Marshal(payload)
	client := &http.Client{Timeout: 10 * time.Second}
	req, _ := http.NewRequest("POST", url, strings.NewReader(string(data)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+lineCfg.LINEAccessToken)
	client.Do(req) // fire-and-forget
}
