package utils

import "testing"

// TestGPUModelHintReadsRealRendererStrings covers the values browsers actually report.
func TestGPUModelHintReadsRealRendererStrings(t *testing.T) {
	cases := map[string]string{
		"Adreno (TM) 642L":                       "Adreno 642L",
		"Adreno (TM) 730":                        "Adreno 730",
		"Mali-G78 MP14":                          "Mali-G78",
		"Apple GPU":                              "Apple GPU",
		"PowerVR Rogue GE8320":                   "PowerVR Rogue",
		"ANGLE (Qualcomm, Adreno (TM) 619, ...)": "Adreno 619",
		"SwiftShader Device":                     "ซอฟต์แวร์ (ไม่ใช่ GPU จริง)",
		"":                                       "",
	}
	for in, want := range cases {
		if got := GPUModelHint(in); got != want {
			t.Fatalf("GPUModelHint(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestGPUChipsetMapsOnlyWhatItKnows. A wrong guess is worse than none, so unknown returns "".
func TestGPUChipsetMapsOnlyWhatItKnows(t *testing.T) {
	if got := GPUChipset("Adreno 642L"); got != "Snapdragon 778G" {
		t.Fatalf("Adreno 642 = %q", got)
	}
	if got := GPUChipset("Adreno 999"); got != "" {
		t.Fatalf("unknown should be empty, got %q", got)
	}
}

// TestGPUModelHintNeverInventasAModel stops the family being reported as one handset.
func TestGPUModelHintNeverInventasAModel(t *testing.T) {
	got := GPUModelHint("Adreno (TM) 642L")
	if got == "Galaxy A54" || got == "SM-A546E" {
		t.Fatalf("GPUModelHint named a specific handset: %q", got)
	}
}
