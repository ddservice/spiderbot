package utils

import (
	"strings"
	"testing"
)

// TestInferDeviceModelFromIphoneScreen is the case from the competitor's report:
// their message says only "Apple รุ่น iPhone", but 430x932 @3x identifies the
// family exactly.
func TestInferDeviceModelFromIphoneScreen(t *testing.T) {
	p := InferDeviceModel("", "iPhone", "iOS", 430, 932, 3)

	if len(p.Options) == 0 {
		t.Fatalf("no candidates for 430x932@3: %+v", p)
	}
	joined := strings.Join(p.Options, ",")
	for _, want := range []string{"iPhone 14 Pro Max", "iPhone 15 Pro Max"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("candidates missing %q: %v", want, p.Options)
		}
	}
	if p.Model != "" {
		t.Fatalf("ambiguous profile must not claim one model: %q", p.Model)
	}

	desc := p.Describe()
	if !strings.Contains(desc, "คาดว่าเป็น") {
		t.Fatalf("describe should say it is a guess: %q", desc)
	}
}

// Bare "iPhone" from the UA should not hide the screen-profile candidates.
func TestInferDeviceModelGenericIPhoneUsesScreen(t *testing.T) {
	p := InferDeviceModel("iPhone", "iPhone", "iOS", 393, 852, 3)
	if len(p.Options) == 0 {
		t.Fatal("generic iPhone did not produce screen-profile candidates")
	}
	if p.Model != "" {
		t.Fatalf("generic iPhone should stay a candidate list, got %q", p.Model)
	}
}

// TestInferDeviceModelUniqueProfile picks the single model when the panel is
// used by one handset only.
func TestInferDeviceModelUniqueProfile(t *testing.T) {
	p := InferDeviceModel("", "iPhone", "iOS", 440, 956, 3)
	if p.Model != "iPhone 16 Pro Max" {
		t.Fatalf("model = %q, want iPhone 16 Pro Max", p.Model)
	}
	if !strings.Contains(p.Describe(), "iPhone 16 Pro Max") {
		t.Fatalf("describe = %q", p.Describe())
	}
}

// TestInferDeviceModelPrefersRealModel keeps first-hand data ahead of inference.
func TestInferDeviceModelPrefersRealModel(t *testing.T) {
	p := InferDeviceModel("SM-S918B", "Android", "Android", 384, 854, 2.8125)
	if p.Model != "SM-S918B" {
		t.Fatalf("client hint should win, got %q", p.Model)
	}
	if strings.Contains(p.Describe(), "อนุมาน") {
		t.Fatalf("a real model must not be labelled inferred: %q", p.Describe())
	}
}

// TestInferDeviceModelHandlesRotation means a landscape device is not reported as
// an unknown screen.
func TestInferDeviceModelHandlesRotation(t *testing.T) {
	portrait := InferDeviceModel("", "iPhone", "iOS", 430, 932, 3)
	landscape := InferDeviceModel("", "iPhone", "iOS", 932, 430, 3)

	if len(portrait.Options) != len(landscape.Options) {
		t.Fatalf("rotation changed the result: %v vs %v", portrait.Options, landscape.Options)
	}
}

// TestInferDeviceModelIgnoresPlaceholders stops "unknown" from being reported as
// a model.
func TestInferDeviceModelIgnoresPlaceholders(t *testing.T) {
	for _, junk := range []string{"", "unknown", "Unknown", "ไม่ทราบ", "  "} {
		p := InferDeviceModel(junk, "iPhone", "iOS", 390, 844, 3)
		if p.Model == junk && junk != "" {
			t.Fatalf("placeholder %q accepted as a model", junk)
		}
		if len(p.Options) == 0 {
			t.Fatalf("placeholder %q blocked inference", junk)
		}
	}
}

// TestInferDeviceModelAndroidStaysHonest avoids inventing an Android model: the
// same resolution is shared by dozens of handsets.
func TestInferDeviceModelAndroidStaysHonest(t *testing.T) {
	p := InferDeviceModel("", "Linux armv8l", "Android", 412, 915, 2.625)
	if p.Model != "" {
		t.Fatalf("should not claim an Android model: %q", p.Model)
	}
	if p.Note == "" {
		t.Fatal("should explain why it has no model")
	}
	if p.Width != 412 || p.Height != 915 {
		t.Fatalf("profile not preserved: %+v", p)
	}
}

// TestInferDeviceModelNoScreen guards against a zero-size profile.
func TestInferDeviceModelNoScreen(t *testing.T) {
	p := InferDeviceModel("", "iPhone", "iOS", 0, 0, 0)
	if p.Model != "" || len(p.Options) != 0 {
		t.Fatalf("zero screen produced a model: %+v", p)
	}
	if p.Note == "" {
		t.Fatal("should note the missing screen data")
	}
}
