package utils

import "testing"

func TestParseDeviceDetailsIPhoneLINE(t *testing.T) {
	ua := "Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148 Line/13.2.0"
	d := ParseDeviceDetails(ua)
	if d.Manufacturer != "Apple" {
		t.Fatalf("manufacturer = %q, want Apple", d.Manufacturer)
	}
	if d.Model != "iPhone" {
		t.Fatalf("model = %q, want iPhone", d.Model)
	}
	if d.Application != "LINE" {
		t.Fatalf("application = %q, want LINE", d.Application)
	}
	if d.DeviceType != "mobile" {
		t.Fatalf("device_type = %q, want mobile", d.DeviceType)
	}
}

func TestParseDeviceDetailsSamsungAndroid(t *testing.T) {
	ua := "Mozilla/5.0 (Linux; Android 14; SM-G990B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36"
	d := ParseDeviceDetails(ua)
	if d.Manufacturer != "Samsung" {
		t.Fatalf("manufacturer = %q, want Samsung", d.Manufacturer)
	}
	if d.Model != "SM-G990B" {
		t.Fatalf("model = %q, want SM-G990B", d.Model)
	}
	if d.DeviceType != "mobile" {
		t.Fatalf("device_type = %q, want mobile", d.DeviceType)
	}
	if d.Application != "unknown" {
		t.Fatalf("application = %q, want unknown for plain browser", d.Application)
	}
}

func TestParseDeviceDetailsFacebookInApp(t *testing.T) {
	ua := "Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148 [FBAN/FBIOS;FBAV/480.0.0.0;FBID/phone]"
	d := ParseDeviceDetails(ua)
	if d.Application != "Facebook" {
		t.Fatalf("application = %q, want Facebook", d.Application)
	}
	if d.Manufacturer != "Apple" {
		t.Fatalf("manufacturer = %q, want Apple", d.Manufacturer)
	}
}

func TestParseDeviceDetailsDesktop(t *testing.T) {
	ua := "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
	d := ParseDeviceDetails(ua)
	if d.DeviceType != "desktop" {
		t.Fatalf("device_type = %q, want desktop", d.DeviceType)
	}
	if d.Application != "unknown" {
		t.Fatalf("application = %q, want unknown", d.Application)
	}
}

func TestParseDeviceDetailsEmpty(t *testing.T) {
	d := ParseDeviceDetails("")
	if d.Manufacturer != "Unknown" || d.Model != "Unknown" || d.Application != "unknown" || d.DeviceType != "desktop" {
		t.Fatalf("empty UA should yield all-unknown defaults, got %+v", d)
	}
}

func TestParseDeviceDetailsIPad(t *testing.T) {
	ua := "Mozilla/5.0 (iPad; CPU OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Safari/605.1.15"
	d := ParseDeviceDetails(ua)
	if d.Manufacturer != "Apple" || d.Model != "iPad" || d.DeviceType != "tablet" {
		t.Fatalf("iPad UA parsed as %+v", d)
	}
}

func TestParseVersionDetails(t *testing.T) {
	iphone := "Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148 Safari Line/26.19.0"
	v := ParseVersionDetails(iphone)
	if v["os_version"] != "18.7" {
		t.Fatalf("iPhone os_version = %q, want 18.7", v["os_version"])
	}
	if v["app_version"] != "26.19.0" {
		t.Fatalf("iPhone app_version = %q, want 26.19.0", v["app_version"])
	}

	android := "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.6778.135 Mobile Safari/537.36"
	v = ParseVersionDetails(android)
	if v["os_version"] != "10" {
		t.Fatalf("Android os_version = %q, want 10", v["os_version"])
	}
	if v["browser_version"] != "131.0.6778.135" {
		t.Fatalf("Android browser_version = %q", v["browser_version"])
	}
}
