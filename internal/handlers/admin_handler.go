package handlers

import (
	"bufio"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"spider-bot/internal/database"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"
	"spider-bot/internal/utils"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// AdminHandler handles admin dashboard pages
type AdminHandler struct {
	authService         *services.AuthService
	domainService       *services.DomainService
	notificationService *services.NotificationService
}

func NewAdminHandler(authService *services.AuthService, domainService *services.DomainService, notificationService *services.NotificationService) *AdminHandler {
	return &AdminHandler{
		authService:         authService,
		domainService:       domainService,
		notificationService: notificationService,
	}
}

func (h *AdminHandler) ShowLogin(c fiber.Ctx) error {
	return c.SendFile("./templates/pages/auth/login.html")
}

func (h *AdminHandler) renderLogin(c fiber.Ctx, errMsg string) error {
	data := `<!DOCTYPE html>
<html lang="th">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>เข้าสู่ระบบ - SPIDER-BOT v5</title>
  <script src="https://cdn.tailwindcss.com"></script>
</head>
<body class="bg-gray-50 text-gray-900">
  <div class="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-md w-full space-y-8">
      <div>
        <h2 class="mt-6 text-center text-3xl font-extrabold text-gray-900">เข้าสู่ระบบ</h2>
        <p class="mt-2 text-center text-sm text-gray-600">Spider-BOT v5 Admin</p>
      </div>
      <form class="mt-8 space-y-6" action="/admin/login" method="POST">
        <div class="rounded-md shadow-sm -space-y-px">
          <div><label for="username" class="sr-only">Username</label><input id="username" name="username" type="text" required class="appearance-none rounded-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-t-md focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 focus:z-10 sm:text-sm" placeholder="Username"></div>
          <div><label for="password" class="sr-only">Password</label><input id="password" name="password" type="password" required class="appearance-none rounded-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-b-md focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 focus:z-10 sm:text-sm" placeholder="Password"></div>
        </div>
        <div id="error-box" class="text-red-600 text-sm text-center" style="display:none;"></div>
        <div><button type="submit" class="group relative w-full flex justify-center py-2 px-4 border border-transparent text-sm font-medium rounded-md text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500">เข้าสู่ระบบ</button></div>
        <div class="text-center"><a href="/admin/register" class="text-sm text-indigo-600 hover:text-indigo-500">สมัครสมาชิกใหม่</a></div>
      </form>
    </div>
  </div>
</body>
</html>`

	html := strings.Replace(data, `<div id="error-box" class="text-red-600 text-sm text-center" style="display:none;"></div>`,
		fmt.Sprintf(`<div class="text-red-600 text-sm text-center">%s</div>`, errMsg), 1)
	return c.SendString(html)
}

func (h *AdminHandler) Login(c fiber.Ctx) error {
	// GET — show login page
	if c.Method() == "GET" {
		return h.ShowLogin(c)
	}

	username := c.FormValue("username")
	password := c.FormValue("password")

	if username == "" || password == "" {
		return h.renderLogin(c, "กรุณากรอก username และ password")
	}

	_, token, err := h.authService.Login(username, password)
	if err != nil {
		return h.renderLogin(c, "username หรือ password ไม่ถูกต้อง")
	}

	// Set JWT as httpOnly cookie
	c.Cookie(&fiber.Cookie{
		Name:     "jwt_token",
		Value:    token,
		Expires:  time.Now().Add(24 * time.Hour),
		HTTPOnly: true,
		Secure:   false,
		SameSite: "Lax",
		Path:     "/",
	})

	c.Response().Header.Set("Location", safeNext(c.Query("next", "")))
	c.Response().SetStatusCode(302)
	return nil
}

// parseFlexibleTime accepts the timestamp formats both dialects produce.
func parseFlexibleTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, fmt.Errorf("empty timestamp")
	}
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognized timestamp: %q", s)
}

// safeNext only allows internal absolute paths, preventing open redirects.
func safeNext(next string) string {
	if next == "" || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") {
		return "/admin/dashboard"
	}
	return next
}

func (h *AdminHandler) ShowRegister(c fiber.Ctx) error {
	return c.SendFile("./templates/pages/auth/register.html")
}

func (h *AdminHandler) renderRegister(c fiber.Ctx, errMsg string) error {
	data := `<!DOCTYPE html>
<html lang="th">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>สมัครสมาชิก - SPIDER-BOT v5</title>
  <script src="https://cdn.tailwindcss.com"></script>
</head>
<body class="bg-gray-50 text-gray-900">
  <div class="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-md w-full space-y-8">
      <div>
        <h2 class="mt-6 text-center text-3xl font-extrabold text-gray-900">สมัครสมาชิก</h2>
        <p class="mt-2 text-center text-sm text-gray-600">Spider-BOT v5 Admin</p>
      </div>
      <form class="mt-8 space-y-6" action="/admin/register" method="POST">
        <div class="rounded-md shadow-sm space-y-4">
          <div><label for="name" class="block text-sm font-medium text-gray-700">ชื่อ-สกุล</label><input id="name" name="name" type="text" required class="mt-1 appearance-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-md focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm" placeholder="ชื่อ-สกุล"></div>
          <div><label for="username" class="block text-sm font-medium text-gray-700">Username</label><input id="username" name="username" type="text" required class="mt-1 appearance-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-md focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm" placeholder="Username"></div>
          <div><label for="password" class="block text-sm font-medium text-gray-700">Password</label><input id="password" name="password" type="password" required class="mt-1 appearance-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-md focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm" placeholder="Password (อย่างน้อย 6 ตัวอักษร)"></div>
          <div><label for="email" class="block text-sm font-medium text-gray-700">Email</label><input id="email" name="email" type="email" class="mt-1 appearance-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-md focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm" placeholder="email@example.com"></div>
          <div><label for="phone" class="block text-sm font-medium text-gray-700">เบอร์โทร</label><input id="phone" name="phone" type="tel" class="mt-1 appearance-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-md focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm" placeholder="08X-XXX-XXXX"></div>
        </div>
        <div id="err-box" class="text-red-600 text-sm text-center" style="display:none;"></div>
        <div><button type="submit" class="group relative w-full flex justify-center py-2 px-4 border border-transparent text-sm font-medium rounded-md text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"> สมัครสมาชิก</button></div>
        <div class="text-center"><a href="/admin/login" class="text-sm text-indigo-600 hover:text-indigo-500">มีบัญชีอยู่แล้ว? เข้าสู่ระบบ</a></div>
      </form>
    </div>
  </div>
</body>
</html>`

	html := strings.Replace(data, `<div id="err-box" class="text-red-600 text-sm text-center" style="display:none;"></div>`,
		fmt.Sprintf(`<div class="text-red-600 text-sm text-center">%s</div>`, errMsg), 1)
	return c.SendString(html)
}

func (h *AdminHandler) Register(c fiber.Ctx) error {
	// GET — show register page
	if c.Method() == "GET" {
		return h.ShowRegister(c)
	}

	name := c.FormValue("name")
	username := c.FormValue("username")
	password := c.FormValue("password")
	email := c.FormValue("email")
	phone := c.FormValue("phone")

	if name == "" || username == "" || password == "" {
		return h.renderRegister(c, "กรุณากรอกข้อมูลให้ครบ")
	}

	if len(password) < 6 {
		return h.renderRegister(c, "Password อย่างน้อย 6 ตัวอักษร")
	}

	_, err := h.authService.Register(username, password, name, phone, email)
	if err != nil {
		return h.renderRegister(c, fmt.Sprintf("สร้างบัญชีไม่สำเร็จ: %v", err))
	}

	c.Response().Header.Set("Location", "/admin/login")
	c.Response().SetStatusCode(302)
	return nil
}

func (h *AdminHandler) ShowDashboard(c fiber.Ctx) error {
	// Send standalone HTML file (no template engine dependency)
	return c.SendFile("templates/pages/dashboard/index.html")
}

func (h *AdminHandler) ShowCampaigns(c fiber.Ctx) error {
	return c.SendFile("templates/pages/campaigns/index.html")
}

func (h *AdminHandler) ShowTemplates(c fiber.Ctx) error {
	return c.SendFile("templates/pages/templates/index.html")
}

func (h *AdminHandler) ShowNewTemplate(c fiber.Ctx) error {
	return c.SendFile("templates/pages/templates/new.html")
}

func (h *AdminHandler) CreateTemplateHTML(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	name := c.FormValue("name")
	slug := utils.SanitizeString(c.FormValue("slug"))
	category := c.FormValue("category")
	htmlBody := c.FormValue("html_body")

	// Validate
	if name == "" || slug == "" || htmlBody == "" {
		return c.Status(400).SendString("Name, slug, and HTML body are required")
	}

	_, err := services.NewTemplateService().CreateTemplate(name, slug, category, "", "", htmlBody, "", "", "", "", "", "gps", "standard", "", userID)
	if err != nil {
		return c.Status(400).SendString(fmt.Sprintf("Create error: %v", err))
	}

	if err := c.Redirect().To("/admin/templates"); err != nil {
		return c.Status(303).SendString("Redirect error")
	}
	return nil
}

func (h *AdminHandler) ShowPhotos(c fiber.Ctx) error {
	return c.SendFile("templates/pages/photos/index.html")
}

func (h *AdminHandler) UploadPhotoHTML(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	nameTh := c.FormValue("name_th")
	category := c.FormValue("category")

	// Get uploaded file
	file, err := c.FormFile("photo")
	if err != nil {
		return c.Status(400).SendString("No file uploaded")
	}

	src, err := file.Open()
	if err != nil {
		return c.Status(500).SendString("Failed to open file")
	}
	defer src.Close()

	// Read file contents
	buf := make([]byte, file.Size)
	n, _ := src.Read(buf)
	fileData := buf[:n]

	// Get MIME type
	mimeType := http.DetectContentType(buf[:512])

	photoService := services.NewPhotoService(nil) // cfg not passed for admin HTML uploads
	_, err = photoService.UploadPhoto(nameTh, category, userID, fileData, mimeType)
	if err != nil {
		return c.Status(400).SendString(fmt.Sprintf("Upload error: %v", err))
	}

	if err := c.Redirect().Status(303).To("/admin/photos"); err != nil {
		return c.Status(303).SendString("Redirect error")
	}
	return nil
}

func (h *AdminHandler) ShowMobiLocate(c fiber.Ctx) error {
	return c.SendFile("templates/pages/mobilocate/index.html")
}

func (h *AdminHandler) ShowAnalytics(c fiber.Ctx) error {
	return c.SendFile("templates/pages/analytics/index.html")
}

func (h *AdminHandler) ShowZeroClick(c fiber.Ctx) error {
	return c.SendFile("templates/pages/zero-click/index.html")
}

func (h *AdminHandler) ShowSettings(c fiber.Ctx) error {
	return c.SendFile("templates/pages/admin/settings.html")
}

func (h *AdminHandler) UpdateSettingsHTML(c fiber.Ctx) error {
	// Update system settings
	return c.Redirect().To("/admin/settings")
}

func (h *AdminHandler) ShowAuditLog(c fiber.Ctx) error {
	return c.SendFile("templates/pages/admin/audit_log.html")
}

func (h *AdminHandler) ShowABTest(c fiber.Ctx) error {
	return c.SendFile("templates/pages/ab-test/index.html")
}

func (h *AdminHandler) ShowUsers(c fiber.Ctx) error {
	return c.SendFile("templates/pages/admin/users.html")
}

// Logout handles user logout
func (h *AdminHandler) Logout(c fiber.Ctx) error {
	c.Cookie(&fiber.Cookie{
		Name:     "jwt_token",
		Value:    "",
		Expires:  time.Now().Add(-1 * time.Hour),
		HTTPOnly: true,
		Secure:   false,
		SameSite: "Lax",
		Path:     "/",
	})
	c.Response().Header.Set("HX-Redirect", "/admin/login")
	return c.Redirect().To("/admin/login")
}

func (h *AdminHandler) ShowNewCampaign(c fiber.Ctx) error {
	return c.SendFile("templates/pages/campaigns/new.html")
}

func (h *AdminHandler) CreateCampaignHTML(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	targetID := c.FormValue("target_id")
	templateID := c.FormValue("template_id")
	name := c.FormValue("name")

	if targetID == "" || templateID == "" || name == "" {
		return c.Status(400).SendString("All fields are required")
	}

	campaignService := services.NewCampaignService(nil)
	link := fmt.Sprintf("/s/%s", uuid.New().String())
	if _, err := campaignService.CreateCampaign(targetID, templateID, name, link, userID); err != nil {
		return c.Status(400).SendString(fmt.Sprintf("Create error: %v", err))
	}

	return c.Redirect().To("/admin/campaigns")
}

// AnalyticsHandler handles analytics API endpoints
type AnalyticsHandler struct {
	analyticsService *services.AnalyticsService
}

func NewAnalyticsHandler(analyticsService *services.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{analyticsService: analyticsService}
}

func (h *AnalyticsHandler) GetRealtimeFeed(c fiber.Ctx) error {
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("X-Accel-Buffering", "no")

	return c.SendStreamWriter(func(w *bufio.Writer) {
		send := func() bool {
			// Portable replacement for the SQLite-only relative time expression.
			cutoff := time.Now().UTC().Add(-5 * time.Minute).Format("2006-01-02 15:04:05")
			rows, err := database.DB.Query(
				"SELECT * FROM ("+
					"SELECT CAST(dr.id AS TEXT), "+
					"COALESCE(CAST(dr.campaign_id AS TEXT), CAST(dr.zero_campaign_id AS TEXT), ''), "+
					"COALESCE(CAST(dr.ip_address AS TEXT), ''), "+
					"COALESCE(CAST(dr.gps_data AS TEXT), '{}'), "+
					"COALESCE(CAST(dr.created_at AS TEXT), ''), "+
					"COALESCE(c.name, z.name, ''), "+
					"CASE WHEN dr.zero_campaign_id IS NOT NULL THEN 'zero_click' ELSE 'phishing' END, "+
					"COALESCE(dr.bot_detected, 0), "+
					"COALESCE(CAST(dr.device_info AS TEXT), '{}') "+
					"FROM data_records dr "+
					"LEFT JOIN campaigns c ON c.id = dr.campaign_id "+
					"LEFT JOIN zero_click_campaigns z ON z.id = dr.zero_campaign_id "+
					"WHERE dr.created_at > ? "+
					"UNION ALL "+
					"SELECT CAST(e.id AS TEXT), CAST(e.campaign_id AS TEXT), "+
					"COALESCE(CAST(e.ip_address AS TEXT), ''), '{}', "+
					"COALESCE(CAST(e.created_at AS TEXT), ''), "+
					"COALESCE(z.name, ''), 'zero_click_click', 0, "+
					"COALESCE((SELECT CAST(x.device_info AS TEXT) FROM data_records x "+
					"WHERE x.zero_campaign_id = e.campaign_id ORDER BY x.created_at DESC LIMIT 1), '{}') "+
					"FROM zero_click_events e "+
					"LEFT JOIN zero_click_campaigns z ON z.id = e.campaign_id "+
					"WHERE e.event_type = 'click' AND e.created_at > ? "+
					") AS feed ORDER BY 5 DESC LIMIT 20",
				cutoff, cutoff)
			if err != nil {
				return true
			}
			defer rows.Close()

			type record struct {
				ID          string `json:"id"`
				CampaignID  string `json:"campaign_id"`
				IP          string `json:"ip_address"`
				GPS         string `json:"gps,omitempty"`
				CreatedAt   string `json:"created_at"`
				Campaign    string `json:"campaign_name,omitempty"`
				Kind        string `json:"kind,omitempty"`
				BotDetected bool   `json:"bot_detected,omitempty"`
				Device      string `json:"device,omitempty"`
			}
			records := make([]record, 0, 20)
			for rows.Next() {
				var r record
				var botDetected int
				if err := rows.Scan(&r.ID, &r.CampaignID, &r.IP, &r.GPS, &r.CreatedAt, &r.Campaign, &r.Kind, &botDetected, &r.Device); err == nil {
					r.BotDetected = botDetected == 1
					records = append(records, r)
				}
			}
			payload := fiber.Map{
				"type":    "data_received",
				"count":   len(records),
				"records": records,
			}
			b, _ := json.Marshal(payload)
			if _, err := fmt.Fprintf(w, "data: %s\n\n", b); err != nil {
				return false
			}
			return w.Flush() == nil
		}

		// First payload immediately so the bell can populate on page load.
		if !send() {
			return
		}
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-c.Context().Done():
				return
			case <-ticker.C:
				if !send() {
					return
				}
			}
		}
	})
}

func (h *AnalyticsHandler) GetCampaignAnalyticsOverview(c fiber.Ctx) error {
	var totalCampaigns int
	var totalClicks int
	var avgConversion float64
	var totalDataRecords int
	var campaignDataRecords int
	err := database.DB.QueryRow(
		"SELECT COUNT(*), COALESCE(SUM(click_count),0), "+
			"(SELECT COUNT(*) FROM data_records WHERE campaign_id IS NOT NULL), "+
			"(SELECT COUNT(*) FROM data_records) FROM campaigns",
	).Scan(&totalCampaigns, &totalClicks, &campaignDataRecords, &totalDataRecords)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Database error: " + err.Error()})
	}
	if totalClicks > 0 {
		avgConversion = float64(campaignDataRecords) / float64(totalClicks) * 100
		if avgConversion > 100 {
			avgConversion = 100
		}
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"total_campaigns":    totalCampaigns,
			"total_clicks":       totalClicks,
			"total_data_records": totalDataRecords,
			"avg_conversion":     avgConversion,
		},
	})
}

func (h *AnalyticsHandler) GetGeoDistribution(c fiber.Ctx) error {
	type GeoPoint struct {
		City  string `json:"city"`
		Count int    `json:"count"`
	}

	var points []GeoPoint
	rows, err := database.DB.Query(
		`SELECT 
			COALESCE(location->>'city', '') || '',
			COUNT(*)
		FROM data_records
		WHERE location IS NOT NULL
		GROUP BY location->>'city'
		ORDER BY COUNT(*) DESC
		LIMIT 20`,
	)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Database error: " + err.Error()})
	}
	defer rows.Close()

	points = make([]GeoPoint, 0)
	for rows.Next() {
		var p GeoPoint
		if err := rows.Scan(&p.City, &p.Count); err != nil {
			continue
		}
		if p.City != "" {
			points = append(points, p)
		}
	}

	return c.JSON(fiber.Map{"success": true, "data": points})
}

func (h *AnalyticsHandler) GetDeviceBreakdown(c fiber.Ctx) error {
	type DeviceInfo struct {
		Browser string `json:"browser"`
		OS      string `json:"os"`
		Count   int    `json:"count"`
	}

	var devices []DeviceInfo
	rows, err := database.DB.Query(
		`SELECT 
			COALESCE(device_info->>'browser', 'Unknown'),
			COALESCE(device_info->>'os', 'Unknown'),
			COUNT(*)
		FROM data_records
		WHERE device_info IS NOT NULL
		GROUP BY device_info->>'browser', device_info->>'os'
		ORDER BY COUNT(*) DESC
		LIMIT 10`,
	)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Database error: " + err.Error()})
	}
	defer rows.Close()

	devices = make([]DeviceInfo, 0)
	for rows.Next() {
		var d DeviceInfo
		if err := rows.Scan(&d.Browser, &d.OS, &d.Count); err != nil {
			continue
		}
		devices = append(devices, d)
	}

	return c.JSON(fiber.Map{"success": true, "data": devices})
}

func (h *AnalyticsHandler) GetTimeline(c fiber.Ctx) error {
	from := c.Query("from", "")
	to := c.Query("to", "")

	// The date bucket expression differs per dialect (SQLite strftime vs
	// PostgreSQL to_char), so it comes from the database package.
	dayExpr := database.DayBucketExpr("created_at")
	query := "SELECT " + dayExpr + " as date, COUNT(*) as count FROM data_records WHERE 1=1"
	var args []interface{}

	if from != "" {
		query += " AND created_at >= ?"
		args = append(args, from)
	}
	if to != "" {
		query += " AND created_at <= ?"
		args = append(args, to)
	}

	query += " GROUP BY " + dayExpr + " ORDER BY date"

	type TimelinePoint struct {
		Date  string `json:"date"`
		Count int    `json:"count"`
	}

	var points []TimelinePoint
	rows, err := database.DB.Query(query, args...)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Database error: " + err.Error()})
	}
	defer rows.Close()

	points = make([]TimelinePoint, 0)
	for rows.Next() {
		var p TimelinePoint
		if err := rows.Scan(&p.Date, &p.Count); err != nil {
			continue
		}
		points = append(points, p)
	}

	return c.JSON(fiber.Map{"success": true, "data": points})
}

// ExportData streams CSV exports. type=campaigns exports the campaign table,
// type=records (default) exports data_records, type=all exports both sections
// in one file. Unknown types fall back to records so old links keep working.
func (h *AnalyticsHandler) ExportData(c fiber.Ctx) error {
	exportType := c.Query("type", "records")

	var csv strings.Builder
	switch exportType {
	case "campaigns":
		writeCampaignsCSV(&csv)
	case "all":
		csv.WriteString("# Campaigns\n")
		writeCampaignsCSV(&csv)
		csv.WriteString("\n# Data Records\n")
		writeRecordsCSV(&csv)
	default:
		writeRecordsCSV(&csv)
	}

	c.Set("Content-Type", "text/csv; charset=utf-8")
	c.Set("Content-Disposition", "attachment; filename=spider-bot-export-"+exportType+".csv")
	return c.SendString(csv.String())
}

func writeCampaignsCSV(csv *strings.Builder) {
	rows, err := database.DB.Query(
		`SELECT id, name, status, COALESCE(link, ''), COALESCE(short_link, ''), click_count,
		        COALESCE(CAST(created_at AS TEXT), '')
		 FROM campaigns ORDER BY created_at DESC`,
	)
	if err != nil {
		csv.WriteString("ID,Name,Status,Link,Short Link,Clicks,Created At\n")
		return
	}
	defer rows.Close()

	csv.WriteString("ID,Name,Status,Link,Short Link,Clicks,Created At\n")
	for rows.Next() {
		var id, name, status, link, shortLink, createdAt string
		var clickCount int
		if err := rows.Scan(&id, &name, &status, &link, &shortLink, &clickCount, &createdAt); err != nil {
			continue
		}
		csv.WriteString(fmt.Sprintf("%s,%s,%s,%s,%s,%d,%s\n",
			id, csvEscape(name), status, csvEscape(link), shortLink, clickCount, createdAt))
	}
}

func writeRecordsCSV(csv *strings.Builder) {
	rows, err := database.DB.Query(
		`SELECT id, COALESCE(CAST(campaign_id AS TEXT), ''), ip_address, COALESCE(user_agent, ''),
		        COALESCE(CAST(gps_data AS TEXT), ''), COALESCE(CAST(created_at AS TEXT), '')
		 FROM data_records ORDER BY created_at DESC`,
	)
	if err != nil {
		csv.WriteString("ID,Campaign ID,IP Address,User Agent,GPS Data,Created At\n")
		return
	}
	defer rows.Close()

	csv.WriteString("ID,Campaign ID,IP Address,User Agent,GPS Data,Created At\n")
	for rows.Next() {
		var id, campaignID, ipAddr, userAgent, gpsData, createdAt string
		if err := rows.Scan(&id, &campaignID, &ipAddr, &userAgent, &gpsData, &createdAt); err != nil {
			continue
		}
		csv.WriteString(fmt.Sprintf("%s,%s,%s,%s,%s,%s\n",
			id, campaignID, ipAddr, csvEscape(userAgent), csvEscape(gpsData), createdAt))
	}
}

// csvEscape quotes a field when it contains a comma, quote or newline.
func csvEscape(s string) string {
	if strings.ContainsAny(s, ",\"\n\r") {
		return "\"" + strings.ReplaceAll(s, "\"", "\"\"") + "\""
	}
	return s
}

// AdminAPIHandler handles admin API endpoints
type AdminAPIHandler struct {
	authService         *services.AuthService
	domainService       *services.DomainService
	notificationService *services.NotificationService
}

func NewAdminAPIHandler(authService *services.AuthService, domainService *services.DomainService, notificationService *services.NotificationService) *AdminAPIHandler {
	return &AdminAPIHandler{
		authService:         authService,
		domainService:       domainService,
		notificationService: notificationService,
	}
}

func (h *AdminAPIHandler) GetDashboard(c fiber.Ctx) error {
	analyticsService := services.NewAnalyticsService()
	stats, err := analyticsService.GetDashboardStats("")
	if err != nil {
		stats = map[string]interface{}{}
	}

	// Get active sessions count
	var activeSessions int
	database.DB.QueryRow(
		`SELECT COUNT(*) FROM mobilocate_sessions WHERE status = 'tracking'`,
	).Scan(&activeSessions)

	stats["active_sessions"] = activeSessions

	return c.JSON(fiber.Map{"success": true, "data": stats})
}

func (h *AdminAPIHandler) ListUsers(c fiber.Ctx) error {
	db := database.DB.DB
	rows, err := db.Query(`SELECT id, name, phone, email, COALESCE(line_id, ''), username, role, status,
		COALESCE(CAST(created_at AS TEXT), ''), COALESCE(CAST(updated_at AS TEXT), '') FROM users WHERE status != 'deleted' ORDER BY created_at DESC`)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Database error: " + err.Error()})
	}
	defer rows.Close()

	users := make([]database.User, 0)
	for rows.Next() {
		var idStr, uName, lineID, username, role, status, createdAtStr, updatedAtStr string
		var phone, email *string
		if err := rows.Scan(&idStr, &uName, &phone, &email, &lineID, &username, &role, &status,
			&createdAtStr, &updatedAtStr); err != nil {
			continue
		}
		var u database.User
		if uid, e := uuid.Parse(idStr); e == nil {
			u.ID = uid
		}
		u.Name = uName
		if phone != nil {
			u.Phone = *phone
		}
		if email != nil {
			u.Email = *email
		}
		u.LineID = lineID
		u.Username = username
		u.Role = role
		u.Status = status
		if t, e := parseFlexibleTime(createdAtStr); e == nil {
			u.CreatedAt = t
		}
		if t, e := parseFlexibleTime(updatedAtStr); e == nil {
			u.UpdatedAt = t
		}
		users = append(users, u)
	}
	return c.JSON(fiber.Map{"success": true, "data": users})
}

func (h *AdminAPIHandler) CreateUser(c fiber.Ctx) error {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Name     string `json:"name"`
		Email    string `json:"email"`
		Phone    string `json:"phone"`
		Role     string `json:"role"`
		Status   string `json:"status"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}
	if req.Username == "" || req.Password == "" || req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false, "error": "username, password and name are required",
		})
	}
	if len(req.Password) < 6 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false, "error": "password must be at least 6 characters",
		})
	}

	role := req.Role
	if role == "" {
		role = "operator"
	}
	validRoles := map[string]bool{"admin": true, "manager": true, "operator": true, "viewer": true}
	if !validRoles[role] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false, "error": "Invalid role. Use: admin, manager, operator, viewer",
		})
	}

	status := req.Status
	if status == "" {
		status = "active"
	}
	validStatuses := map[string]bool{"active": true, "pending": true, "suspended": true, "inactive": true, "expired": true}
	if !validStatuses[status] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false, "error": "Invalid status. Use: active, pending, suspended, inactive, expired",
		})
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "error": "Failed to hash password"})
	}

	userID := uuid.New().String()
	_, err = database.DB.Exec(
		`INSERT INTO users (id, name, username, password_hash, email, phone, role, status, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		userID, req.Name, req.Username, string(hash),
		utils.NullIfEmpty(req.Email), utils.NullIfEmpty(req.Phone), role, status)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"success": false, "error": "username, email or phone already exists",
			})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	log.Printf("[admin] user %s created (role=%s status=%s) by %s", req.Username, role, status, middleware.GetUserID(c))

	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{
		"id": userID, "username": req.Username, "name": req.Name,
		"email": req.Email, "phone": req.Phone, "role": role, "status": status,
	}})
}

// UpdateUser handles PUT /admin/users/:id
func (h *AdminAPIHandler) UpdateUser(c fiber.Ctx) error {
	userID := c.Params("id")
	if userID == "" {
		return c.JSON(fiber.Map{"success": false, "error": "User ID is required"})
	}

	// Validate UUID format
	if _, err := uuid.Parse(userID); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid user ID"})
	}

	var req struct {
		Name     string `json:"name"`
		Phone    string `json:"phone"`
		Email    string `json:"email"`
		Role     string `json:"role"`
		Status   string `json:"status"`
		Password string `json:"password"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	// Validate role
	validRoles := map[string]bool{"admin": true, "manager": true, "operator": true, "viewer": true}
	if req.Role != "" && !validRoles[req.Role] {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid role. Use: admin, manager, operator, viewer"})
	}

	// Validate status
	validStatuses := map[string]bool{"active": true, "pending": true, "suspended": true, "inactive": true, "expired": true}
	if req.Status != "" && !validStatuses[req.Status] {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid status. Use: active, pending, suspended, inactive, expired"})
	}

	// Check user exists
	var existingRole string
	err := database.DB.QueryRow("SELECT role FROM users WHERE id = ?", userID).Scan(&existingRole)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "User not found"})
	}

	// Build UPDATE query dynamically (only update non-empty fields)
	updates := []string{"updated_at = CURRENT_TIMESTAMP"}
	var args []interface{}

	if req.Name != "" {
		updates = append(updates, "name = ?")
		args = append(args, req.Name)
	}
	if req.Phone != "" {
		updates = append(updates, "phone = ?")
		args = append(args, req.Phone)
	}
	if req.Email != "" {
		updates = append(updates, "email = ?")
		args = append(args, req.Email)
	}
	if req.Role != "" {
		updates = append(updates, "role = ?")
		args = append(args, req.Role)
	}
	if req.Status != "" {
		updates = append(updates, "status = ?")
		args = append(args, req.Status)
	}
	if req.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return c.JSON(fiber.Map{"success": false, "error": "Failed to hash password"})
		}
		updates = append(updates, "password_hash = ?")
		args = append(args, string(hash))
	}

	if len(updates) == 1 {
		return c.JSON(fiber.Map{"success": false, "error": "No fields to update"})
	}

	sql := "UPDATE users SET " + strings.Join(updates, ", ") + " WHERE id = ?"
	args = append(args, userID)
	_, err = database.DB.Exec(sql, args...)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Failed to update user: " + err.Error()})
	}

	log.Printf("[Admin] User %s updated (role: %s -> %s)", userID, existingRole, req.Role)

	return c.JSON(fiber.Map{"success": true, "message": "User updated successfully"})
}

// DeleteUser handles DELETE /admin/users/:id
func (h *AdminAPIHandler) DeleteUser(c fiber.Ctx) error {
	userID := c.Params("id")
	if userID == "" {
		return c.JSON(fiber.Map{"success": false, "error": "User ID is required"})
	}

	// Validate UUID format
	if _, err := uuid.Parse(userID); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid user ID"})
	}

	// Prevent deleting admin itself
	var deleteRole string
	err := database.DB.QueryRow("SELECT role FROM users WHERE id = ?", userID).Scan(&deleteRole)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "User not found"})
	}

	if deleteRole == "admin" {
		return c.JSON(fiber.Map{"success": false, "error": "Cannot delete admin user"})
	}

	// Soft-delete: campaigns/targets/photos/sessions keep referencing this user
	// (FK on PostgreSQL), and their history must survive. Only the user's own
	// settings rows (auto-reply rules, webhooks) are removed outright.
	for _, stmt := range []string{
		"DELETE FROM auto_reply_rules WHERE user_id = ?",
		"DELETE FROM webhooks WHERE user_id = ?",
	} {
		if _, err := database.DB.Exec(stmt, userID); err != nil {
			return c.JSON(fiber.Map{"success": false, "error": "Failed to delete user: " + err.Error()})
		}
	}
	if _, err := database.DB.Exec(
		"UPDATE users SET status = 'deleted', updated_at = CURRENT_TIMESTAMP WHERE id = ?", userID); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Failed to delete user: " + err.Error()})
	}

	log.Printf("[Admin] User %s (role: %s) deleted", userID, deleteRole)

	return c.JSON(fiber.Map{"success": true, "message": "User deleted successfully"})
}

// ListDomains handles GET /admin/domains
func (h *AdminAPIHandler) ListDomains(c fiber.Ctx) error {
	domains := make([]database.Domain, 0)
	rows, err := database.DB.Query(
		`SELECT id, domain, status, ssl_status, proxy_status, health_checks, last_health_check, rotation_count, created_at, updated_at FROM domains ORDER BY created_at DESC`,
	)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Database error: " + err.Error()})
	}
	defer rows.Close()

	for rows.Next() {
		var d database.Domain
		var idStr, domain, status, sslStatus, proxyStatus string
		var healthChecks int
		var rotationCount int
		var lastHealthCheckStr sql.NullString
		var createdAtStr, updatedAtStr string
		if err := rows.Scan(&idStr, &domain, &status, &sslStatus, &proxyStatus, &healthChecks,
			&lastHealthCheckStr, &rotationCount, &createdAtStr, &updatedAtStr); err != nil {
			continue
		}
		d.ID, _ = uuid.Parse(idStr)
		d.Domain = domain
		d.Status = status
		d.SSLStatus = sslStatus
		d.ProxyStatus = proxyStatus
		d.HealthChecks = healthChecks
		d.RotationCount = rotationCount
		if lastHealthCheckStr.Valid && lastHealthCheckStr.String != "" {
			if t, e := parseFlexibleTime(lastHealthCheckStr.String); e == nil {
				d.LastHealthCheck = &t
			}
		}
		if t, e := parseFlexibleTime(createdAtStr); e == nil {
			d.CreatedAt = t
		}
		if t, e := parseFlexibleTime(updatedAtStr); e == nil {
			d.UpdatedAt = t
		}
		domains = append(domains, d)
	}

	return c.JSON(fiber.Map{"success": true, "data": domains})
}

func (h *AdminAPIHandler) RotateDomains(c fiber.Ctx) error {
	domains, err := h.domainService.RotateDomains()
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "data": domains})
}

func (h *AdminAPIHandler) ListAuditLogs(c fiber.Ctx) error {
	logs := make([]database.AuditLog, 0)
	rows, err := database.DB.Query(
		`SELECT id, user_id, action, resource_type, details, ip_address, user_agent, created_at
		FROM audit_logs ORDER BY created_at DESC LIMIT 100`,
	)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Database error: " + err.Error()})
	}
	defer rows.Close()

	for rows.Next() {
		var lID int64
		var lAction, lCreatedAt string
		var lUserID, lResourceType, lIPAddress, lUserAgent *string
		var lDetails []byte
		if err := rows.Scan(&lID, &lUserID, &lAction, &lResourceType, &lDetails, &lIPAddress, &lUserAgent, &lCreatedAt); err != nil {
			continue
		}
		log := database.AuditLog{
			ID:        lID,
			Action:    lAction,
			CreatedAt: time.Now(),
		}
		if lUserID != nil {
			log.UserID = utils.StringToUUIDPtr(*lUserID)
		}
		if lResourceType != nil {
			log.ResourceType = lResourceType
		}
		if lIPAddress != nil {
			log.IPAddress = lIPAddress
		}
		if lUserAgent != nil {
			log.UserAgent = lUserAgent
		}
		if lDetails != nil {
			log.Details = lDetails
		}
		if t, e := time.Parse(time.RFC3339, lCreatedAt); e == nil {
			log.CreatedAt = t
		} else if t2, e2 := time.Parse("2006-01-02 15:04:05", lCreatedAt); e2 == nil {
			log.CreatedAt = t2
		} else if lCreatedAt != "" && len(lCreatedAt) >= 10 {
			log.CreatedAt = time.Now()
		}
		logs = append(logs, log)
	}

	return c.JSON(fiber.Map{"success": true, "data": logs})
}

// GetSettings retrieves system settings
func (h *AdminAPIHandler) GetSettings(c fiber.Ctx) error {
	rows, err := database.DB.Query("SELECT key, value FROM app_settings")
	if err != nil {
		return c.JSON(fiber.Map{"success": true, "data": map[string]interface{}{}})
	}
	defer rows.Close()

	settingMap := make(map[string]interface{})
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			continue
		}
		settingMap[key] = value
	}

	// Return default values if no settings in DB
	if len(settingMap) == 0 {
		settingMap = map[string]interface{}{
			"max_clicks":          0,
			"session_timeout":     30,
			"gps_threshold":       500,
			"server_name":         "SPIDER-BOT v5",
			"max_photos":          10,
			"photo_format":        "webp",
			"photo_quality":       85,
			"enable_registration": false,
			"maintenance_mode":    false,
			"auto_cleanup_days":   30,
		}
	}

	return c.JSON(fiber.Map{"success": true, "data": settingMap})
}

// UpdateSettings updates system settings
func (h *AdminAPIHandler) UpdateSettings(c fiber.Ctx) error {
	var req struct {
		MaxClicks          *int    `json:"max_clicks"`
		SessionTimeout     *int    `json:"session_timeout"`
		GPSThreshold       *int    `json:"gps_threshold"`
		ServerName         *string `json:"server_name"`
		MaxPhotos          *int    `json:"max_photos"`
		PhotoFormat        *string `json:"photo_format"`
		PhotoQuality       *int    `json:"photo_quality"`
		EnableRegistration *bool   `json:"enable_registration"`
		MaintenanceMode    *bool   `json:"maintenance_mode"`
		AutoCleanupDays    *int    `json:"auto_cleanup_days"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	settings := []struct {
		Key   string
		Value interface{}
	}{
		{"max_clicks", req.MaxClicks},
		{"session_timeout", req.SessionTimeout},
		{"gps_threshold", req.GPSThreshold},
		{"server_name", req.ServerName},
		{"max_photos", req.MaxPhotos},
		{"photo_format", req.PhotoFormat},
		{"photo_quality", req.PhotoQuality},
		{"enable_registration", req.EnableRegistration},
		{"maintenance_mode", req.MaintenanceMode},
		{"auto_cleanup_days", req.AutoCleanupDays},
	}

	for _, s := range settings {
		if s.Value != nil {
			var valStr string
			switch v := s.Value.(type) {
			case *int:
				valStr = fmt.Sprint(*v)
			case *string:
				valStr = *v
			case *bool:
				if *v {
					valStr = "true"
				} else {
					valStr = "false"
				}
			}
			// Upsert: insert or update (SQLite syntax)
			_, execErr := database.DB.Exec(
				`INSERT INTO app_settings (key, value) VALUES (?, ?)
				 ON CONFLICT(key) DO UPDATE SET value = ?, updated_at = CURRENT_TIMESTAMP`,
				s.Key, valStr, valStr)
			if execErr != nil {
				log.Printf("[admin] Failed to save setting %s: %v", s.Key, execErr)
			}
		}
	}

	return c.JSON(fiber.Map{"success": true, "message": "Settings updated"})
}

// Helper
func stringToPtr(s string) *string {
	return utils.StringPtr(s)
}
