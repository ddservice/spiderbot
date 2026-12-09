package utils

import (
	"math"
	"testing"
)

// TestHaversineDistance locks the formula: an operator-precedence slip here
// silently breaks every geofence alert.
func TestHaversineDistance(t *testing.T) {
	cases := []struct {
		name                   string
		lat1, lon1, lat2, lon2 float64
		want                   float64
		tolerance              float64
	}{
		{"same point", 13.7563, 100.5018, 13.7563, 100.5018, 0, 0.001},
		{"bangkok to chiang mai", 13.7563, 100.5018, 18.7883, 98.9853, 583_000, 15_000},
		{"one degree of latitude", 0, 0, 1, 0, 111_195, 200},
		{"antimeridian crossing", 0, 179.5, 0, -179.5, 111_195, 500},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := HaversineDistance(tc.lat1, tc.lon1, tc.lat2, tc.lon2)
			if math.Abs(got-tc.want) > tc.tolerance {
				t.Fatalf("distance = %.1f m, want %.1f m (±%.0f)", got, tc.want, tc.tolerance)
			}
		})
	}
}

func TestIsInsideGeofence(t *testing.T) {
	centerLat, centerLon := 13.7563, 100.5018

	if !IsInsideGeofence(centerLat, centerLon, centerLat, centerLon, 50) {
		t.Fatal("centre point must be inside its own geofence")
	}

	// ~200 m north of the centre with a 100 m radius -> outside
	if IsInsideGeofence(centerLat+0.0018, centerLon, centerLat, centerLon, 100) {
		t.Fatal("point ~200m away reported as inside a 100m radius")
	}

	// ~55 m north with a 100 m radius -> inside
	if !IsInsideGeofence(centerLat+0.0005, centerLon, centerLat, centerLon, 100) {
		t.Fatal("point ~55m away reported as outside a 100m radius")
	}
}
