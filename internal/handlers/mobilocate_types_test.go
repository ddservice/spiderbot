package handlers

import "testing"

// TestDeviceDataTypesIncludesLocationState guards the type that makes the GPS-off
// record possible. It is not a snapshot but an event, and without it the panel can
// never answer "was location switched off, and when".
func TestDeviceDataTypesIncludesLocationState(t *testing.T) {
	column, ok := deviceDataTypes["location_state"]
	if !ok {
		t.Fatal("location_state must be an accepted device-data type")
	}
	if column != "connection_info" {
		t.Fatalf("location_state maps to %q, want connection_info", column)
	}
}

// TestDeviceDataTypesStaySmall stops arbitrary strings being accepted as a type:
// each entry writes to a specific column, so an unknown one has nowhere to go.
func TestDeviceDataTypesStaySmall(t *testing.T) {
	if len(deviceDataTypes) > 8 {
		t.Fatalf("%d accepted types — each needs a destination column", len(deviceDataTypes))
	}
	for kind, column := range deviceDataTypes {
		if kind == "" || column == "" {
			t.Fatalf("empty entry: %q -> %q", kind, column)
		}
	}
}

// TestOriginalDeviceDataTypesStillWork keeps the existing kinds addressable.
func TestOriginalDeviceDataTypesStillWork(t *testing.T) {
	for _, kind := range []string{"contacts", "sms", "apps", "wifi", "photos"} {
		if _, ok := deviceDataTypes[kind]; !ok {
			t.Fatalf("%q was dropped from the accepted types", kind)
		}
	}
}
