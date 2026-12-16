package utils

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestParseEXIFReadsGPSAndCamera(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "exif-gps.jpg"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	ex := ParseEXIF(raw)
	if ex == nil {
		t.Fatal("ParseEXIF returned nil for a JPEG with EXIF")
	}
	if ex.Make != "Apple" {
		t.Errorf("Make = %q, want Apple", ex.Make)
	}
	if ex.Model != "iPhone 15 Pro" {
		t.Errorf("Model = %q, want iPhone 15 Pro", ex.Model)
	}
	if !ex.HasGPS {
		t.Fatal("HasGPS = false, want true")
	}
	wantLat := 13 + 45.0/60 + 30.0/3600
	wantLon := 100 + 30.0/60 + 15.0/3600
	if math.Abs(ex.Latitude-wantLat) > 1e-6 {
		t.Errorf("Latitude = %v, want %v", ex.Latitude, wantLat)
	}
	if math.Abs(ex.Longitude-wantLon) > 1e-6 {
		t.Errorf("Longitude = %v, want %v", ex.Longitude, wantLon)
	}
	if !ex.HasAlt || math.Abs(ex.Altitude-12.5) > 1e-6 {
		t.Errorf("Altitude = %v (has=%v), want 12.5", ex.Altitude, ex.HasAlt)
	}
	if ex.GPSDate != "2026:12:16" {
		t.Errorf("GPSDate = %q", ex.GPSDate)
	}
}

func TestParseEXIFIgnoresNonJPEG(t *testing.T) {
	if ex := ParseEXIF([]byte("not a jpeg")); ex != nil {
		t.Fatalf("ParseEXIF(non-JPEG) = %+v, want nil", ex)
	}
}
