package utils

import (
	"regexp"
	"strings"
)

// GPUModelHint turns a WebGL renderer string into a chip family.
//
// This matters because the user agent is deliberately reduced on modern browsers: iOS reports
// "iPhone" with no model, and Chrome on Android reports "Linux; Android 10; K" for most
// handsets. The GPU renderer is not reduced, and it names the chip, which narrows the handset
// far more than the screen does.
//
// The mapping is family-level, not model-level, and says so: "Adreno 642L" is a Snapdragon
// 778G, used by the Galaxy A52s and A54 among others. Reporting the chip is honest; picking one
// handset from that list would not be.
func GPUModelHint(renderer string) string {
	if renderer == "" {
		return ""
	}
	r := strings.TrimSpace(renderer)

	// Qualcomm Adreno: the number alone identifies the chip generation.
	if m := adrenoRe.FindStringSubmatch(r); len(m) > 1 {
		return "Adreno " + m[1]
	}

	// ARM Mali, common on Exynos and MediaTek.
	if m := maliRe.FindStringSubmatch(r); len(m) > 1 {
		return "Mali-" + strings.ToUpper(m[1])
	}

	// Apple's GPUs are reported generically; the generation comes from the OS version, so the
	// hint stays at the vendor level rather than inventing a number.
	if appleRe.MatchString(r) {
		return "Apple GPU"
	}

	// Imagination PowerVR, found in older and budget chipsets.
	if m := powervrRe.FindStringSubmatch(r); len(m) > 1 {
		return "PowerVR " + m[1]
	}

	// Software rendering: an emulator, a desktop browser, or a device with WebGL disabled.
	if softwareRe.MatchString(r) {
		return "ซอฟต์แวร์ (ไม่ใช่ GPU จริง)"
	}

	return ""
}

var (
	adrenoRe   = regexp.MustCompile(`(?i)Adreno\s*\(TM\)\s*(\d{3}[A-Za-z]?)`)
	maliRe     = regexp.MustCompile(`Mali-([A-Za-z0-9]+)`)
	appleRe    = regexp.MustCompile(`(?i)Apple\s*GPU`)
	powervrRe  = regexp.MustCompile(`(?i)PowerVR\s+([A-Za-z0-9]+)`)
	softwareRe = regexp.MustCompile(`(?i)swiftshader|llvmpipe|software`)
)

// GPUChipset maps a GPU family to the SoC it belongs to, for the report.
//
// Kept as a small table of the chipsets common in this market rather than an exhaustive list:
// a wrong guess is worse than none, so unknown entries return "".
func GPUChipset(gpu string) string {
	g := strings.ToLower(strings.TrimSpace(gpu))
	switch {
	case strings.Contains(g, "adreno 642l"):
		return "Snapdragon 778G"
	case strings.Contains(g, "adreno 619"):
		return "Snapdragon 480/750G"
	case strings.Contains(g, "adreno 620"):
		return "Snapdragon 765G"
	case strings.Contains(g, "adreno 610"):
		return "Snapdragon 665/680"
	case strings.Contains(g, "adreno 650"):
		return "Snapdragon 865"
	case strings.Contains(g, "adreno 660"):
		return "Snapdragon 888"
	case strings.Contains(g, "adreno 730"):
		return "Snapdragon 8 Gen 1"
	case strings.Contains(g, "adreno 740"):
		return "Snapdragon 8 Gen 2"
	case strings.Contains(g, "mali-g68"):
		return "Exynos 1280 / Dimensity 900"
	case strings.Contains(g, "mali-g78"):
		return "Exynos 2100 / Dimensity 1200"
	case strings.Contains(g, "mali-g57"):
		return "Dimensity 700/810"
	case strings.Contains(g, "mali-g52"):
		return "Helio G85 / Exynos 850"
	case strings.Contains(g, "apple gpu"):
		return "Apple A-series"
	}
	return ""
}
