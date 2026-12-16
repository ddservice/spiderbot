package utils

import (
	"regexp"
	"strings"
)

// DeviceDetails holds device/app context extracted from a User-Agent string.
type DeviceDetails struct {
	Manufacturer string
	Model        string
	Application  string // in-app browser context (LINE, Facebook, ...) or "unknown"
	DeviceType   string // mobile | tablet | desktop
}

// ParseDeviceDetails extracts manufacturer, model and in-app context from a UA.
// It is best-effort: unknown values are reported explicitly so the report can
// show "ไม่ทราบ" instead of guessing.
func ParseDeviceDetails(ua string) DeviceDetails {
	d := DeviceDetails{Manufacturer: "Unknown", Model: "Unknown", Application: "unknown", DeviceType: "desktop"}
	if ua == "" {
		return d
	}

	lower := strings.ToLower(ua)

	// ── Device type ──
	switch {
	case strings.Contains(lower, "ipad"), strings.Contains(lower, "tablet"), strings.Contains(lower, "silk"):
		d.DeviceType = "tablet"
	case strings.Contains(lower, "mobi"), strings.Contains(lower, "iphone"), strings.Contains(lower, "ipod"):
		d.DeviceType = "mobile"
	default:
		// Android UAs include "Mobile" on phones only.
		if strings.Contains(lower, "android") && !strings.Contains(lower, "tablet") {
			d.DeviceType = "mobile"
		}
	}

	// ── Manufacturer / model ──
	switch {
	case strings.Contains(lower, "iphone"):
		d.Manufacturer, d.Model = "Apple", "iPhone"
	case strings.Contains(lower, "ipad"):
		d.Manufacturer, d.Model = "Apple", "iPad"
	case strings.Contains(lower, "ipod"):
		d.Manufacturer, d.Model = "Apple", "iPod"
	case strings.Contains(lower, "samsung") || strings.Contains(lower, "sm-"):
		d.Manufacturer = "Samsung"
		d.Model = extractToken(ua, "SM-")
	case strings.Contains(lower, "xiaomi"), strings.Contains(lower, "redmi"), strings.Contains(lower, "poco"):
		d.Manufacturer = "Xiaomi"
		d.Model = extractParenModel(ua)
	case strings.Contains(lower, "oppo"), strings.Contains(lower, "pcgm"), strings.Contains(lower, "pdvm"), strings.Contains(lower, "cph"):
		d.Manufacturer = "OPPO"
		d.Model = extractToken(ua, "CPH")
		if d.Model == "" {
			d.Model = extractParenModel(ua)
		}
	case strings.Contains(lower, "vivo"):
		d.Manufacturer = "Vivo"
		d.Model = extractParenModel(ua)
	case strings.Contains(lower, "huawei"), strings.Contains(lower, "honor"):
		d.Manufacturer = "Huawei"
		d.Model = extractParenModel(ua)
	case strings.Contains(lower, "google pixel"), strings.Contains(lower, "pixel"):
		d.Manufacturer = "Google"
		d.Model = "Pixel"
	case strings.Contains(lower, "oneplus"):
		d.Manufacturer = "OnePlus"
		d.Model = extractParenModel(ua)
	case strings.Contains(lower, "realme"):
		d.Manufacturer = "Realme"
		d.Model = extractToken(ua, "RMX")
	case strings.Contains(lower, "infinix"), strings.Contains(lower, "tecno"), strings.Contains(lower, "itell"):
		d.Manufacturer = "Transsion"
		d.Model = extractParenModel(ua)
	case strings.Contains(lower, "nokia"):
		d.Manufacturer = "Nokia"
	case strings.Contains(lower, "asus"):
		d.Manufacturer = "Asus"
	case strings.Contains(lower, "sony"), strings.Contains(lower, "xq-"):
		d.Manufacturer = "Sony"
		d.Model = extractToken(ua, "XQ-")
	case strings.Contains(lower, "lg "), strings.Contains(lower, "lge"):
		d.Manufacturer = "LG"
	case strings.Contains(lower, "motorola"), strings.Contains(lower, "moto "):
		d.Manufacturer = "Motorola"
	case strings.Contains(lower, "windows nt"):
		d.Manufacturer = "Microsoft"
		d.Model = "Windows PC"
	case strings.Contains(lower, "macintosh"), strings.Contains(lower, "mac os"):
		d.Manufacturer = "Apple"
		d.Model = "Mac"
	}
	if d.Model == "" || d.Model == "Unknown" {
		if m := extractParenModel(ua); m != "" && d.DeviceType != "desktop" {
			d.Model = m
		}
	}

	// ── In-app browser ──
	switch {
	case strings.Contains(ua, "Line/") || strings.Contains(lower, "line:"):
		d.Application = "LINE"
	case strings.Contains(ua, "FBAN"), strings.Contains(ua, "FBAV"), strings.Contains(ua, "FB_IAB"), strings.Contains(ua, "FBSV"), strings.Contains(ua, "FBBV"), strings.Contains(ua, "FB4A"):
		d.Application = "Facebook"
	case strings.Contains(lower, "instagram"):
		d.Application = "Instagram"
	case strings.Contains(lower, "tiktok"), strings.Contains(lower, "musical_ly"), strings.Contains(lower, "bytedancwebview"), strings.Contains(lower, "trill"):
		d.Application = "TikTok"
	case strings.Contains(lower, "whatsapp"):
		d.Application = "WhatsApp"
	case strings.Contains(lower, "twitter"):
		d.Application = "Twitter/X"
	}

	return d
}

// extractToken returns the first whitespace-delimited token containing prefix
// (e.g. "SM-G990B" or "XQ-CT54"), trimmed of trailing punctuation.
func extractToken(ua, prefix string) string {
	for _, field := range strings.Fields(ua) {
		if strings.Contains(field, prefix) {
			return strings.Trim(field, ";,()")
		}
	}
	return ""
}

// extractParenModel pulls a model-looking token out of the first parentheses
// group in a UA (Android UAs commonly carry "(SM-G990B; ...)").
func extractParenModel(ua string) string {
	start := strings.Index(ua, "(")
	end := strings.Index(ua, ")")
	if start < 0 || end <= start {
		return ""
	}
	inner := ua[start+1 : end]
	for _, field := range strings.Fields(inner) {
		f := strings.Trim(field, ";,")
		if len(f) >= 2 && strings.ContainsAny(f, "-") && !strings.Contains(strings.ToLower(f), "build") {
			return f
		}
	}
	return ""
}

// ParseVersionDetails extracts OS, browser and in-app versions for reports.
// iOS carries its version in the frozen User-Agent (e.g. "iPhone OS 18_7");
// Android's exact build is normally supplied later by client hints, so callers
// may override os_version when that arrives.
func ParseVersionDetails(ua string) map[string]string {
	out := map[string]string{
		"os_version":      "",
		"browser_version": "",
		"app_version":     "",
	}
	if ua == "" {
		return out
	}
	version := func(pattern string) string {
		if m := regexp.MustCompile(pattern).FindStringSubmatch(ua); len(m) > 1 {
			return strings.ReplaceAll(m[1], "_", ".")
		}
		return ""
	}
	lower := strings.ToLower(ua)
	switch {
	case strings.Contains(lower, "iphone"), strings.Contains(lower, "ipad"):
		out["os_version"] = version(`\bOS ([0-9][0-9_.]*)`)
	case strings.Contains(lower, "android"):
		out["os_version"] = version(`\bAndroid ([0-9]+(?:\.[0-9]+)*)`)
	}
	out["app_version"] = version(`(?i)\bLine/([0-9][0-9.]*)`)
	switch {
	case strings.Contains(ua, "Firefox/"):
		out["browser_version"] = version(`Firefox/([0-9][0-9.]*)`)
	case strings.Contains(ua, "Edg/") || strings.Contains(ua, "Edge/"):
		out["browser_version"] = version(`(?:Edg|Edge)/([0-9][0-9.]*)`)
	case strings.Contains(ua, "OPR/") || strings.Contains(strings.ToLower(ua), "opera"):
		out["browser_version"] = version(`OPR/([0-9][0-9.]*)`)
	case strings.Contains(ua, "CriOS/"):
		out["browser_version"] = version(`CriOS/([0-9][0-9.]*)`)
	case strings.Contains(ua, "Chrome/"):
		out["browser_version"] = version(`Chrome/([0-9][0-9.]*)`)
	case strings.Contains(ua, "Version/"):
		out["browser_version"] = version(`Version/([0-9][0-9.]*)`)
	case strings.Contains(ua, "Safari/"):
		out["browser_version"] = version(`Safari/([0-9][0-9.]*)`)
	}
	return out
}
