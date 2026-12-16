package utils

import (
	"fmt"
	"strings"
)

// ScreenProfile infers the handset model from the values a page can actually
// read: CSS viewport in points, device pixel ratio, and the platform.
//
// This matters because neither iOS nor most Android builds expose the model:
// the UA string is frozen and iOS returns nothing at all. But the pair
// (CSS width×height, DPR) is close to unique per iPhone generation, which is how
// a report can say "iPhone 15 Pro Max" instead of just "iPhone".
//
// Resolution only narrows the field, so the result is reported as a short list of
// candidates when more than one model shares the profile. Guessing a single model
// would be wrong often enough to be misleading.
type ScreenProfile struct {
	Width   int
	Height  int
	DPR     float64
	Model   string   // exact model when the profile is unique
	Options []string // candidates when it is not
	Note    string
}

// iphoneScreens maps CSS points × DPR to the models that use that panel.
// Apple ships few panels, so this is stable and small.
var iphoneScreens = []struct {
	W, H int
	DPR  float64
	Opts []string
}{
	// 6.9" — 15/16 Pro Max
	{440, 956, 3, []string{"iPhone 16 Pro Max"}},
	{430, 932, 3, []string{"iPhone 14 Pro Max", "iPhone 15 Pro Max", "iPhone 15 Plus"}},
	// 6.7" — 12/13/14 Plus & Pro Max
	{428, 926, 3, []string{"iPhone 12 Pro Max", "iPhone 13 Pro Max", "iPhone 14 Plus"}},
	{414, 896, 3, []string{"iPhone 11 Pro Max", "iPhone XS Max"}},
	{414, 896, 2, []string{"iPhone 11", "iPhone XR"}},
	// 6.1"
	{393, 852, 3, []string{"iPhone 14 Pro", "iPhone 15 Pro", "iPhone 15", "iPhone 16"}},
	{390, 844, 3, []string{"iPhone 12", "iPhone 12 Pro", "iPhone 13", "iPhone 13 Pro", "iPhone 14"}},
	{375, 812, 3, []string{"iPhone X", "iPhone XS", "iPhone 11 Pro"}},
	// SE / small
	{375, 667, 2, []string{"iPhone 6/7/8", "iPhone SE 2", "iPhone SE 3"}},
	{320, 568, 2, []string{"iPhone SE 1", "iPhone 5s"}},
}

// iPad panels, for completeness.
var ipadScreens = []struct {
	W, H int
	DPR  float64
	Opts []string
}{
	{1024, 1366, 2, []string{"iPad Pro 12.9"}},
	{834, 1194, 2, []string{"iPad Pro 11"}},
	{820, 1180, 2, []string{"iPad Air 10.9"}},
	{810, 1080, 2, []string{"iPad 10.2"}},
	{768, 1024, 2, []string{"iPad 9.7", "iPad mini"}},
}

// InferDeviceModel returns a readable model string for the platform, using the
// screen profile when the UA could not provide one.
//
// uaModel is whatever the caller already knows (client hints or UA parsing); if
// it is a real model name it wins, because it is first-hand.
func InferDeviceModel(uaModel, platform, os string, width, height int, dpr float64) ScreenProfile {
	p := ScreenProfile{Width: width, Height: height, DPR: dpr}

	// A real model from client hints or the UA is better than any inference.
	if isRealModel(uaModel) {
		p.Model = uaModel
		p.Note = "จากข้อมูลที่อุปกรณ์ส่งมา"
		return p
	}

	// Portrait dimensions, but a rotated device reports them swapped.
	w, h := width, height
	if w > h {
		w, h = h, w
	}
	if w == 0 || h == 0 {
		p.Note = "ไม่มีข้อมูลหน้าจอ"
		return p
	}

	lowerOS := strings.ToLower(os)
	lowerPlat := strings.ToLower(platform)

	if strings.Contains(lowerOS, "ios") || strings.Contains(lowerPlat, "iphone") ||
		strings.Contains(lowerOS, "ipados") || strings.Contains(lowerPlat, "ipad") {
		table := iphoneScreens
		if h >= 1000 || strings.Contains(lowerPlat, "ipad") {
			table = ipadScreens
		}
		for _, row := range table {
			if row.W == w && row.H == h && dprMatches(row.DPR, dpr) {
				p.Options = row.Opts
				if len(row.Opts) == 1 {
					p.Model = row.Opts[0]
					p.Note = "อนุมานจากขนาดหน้าจอ"
				} else {
					p.Note = "อนุมานจากขนาดหน้าจอ (รุ่นที่เป็นไปได้)"
				}
				return p
			}
		}
		p.Note = fmt.Sprintf("ขนาดหน้าจอ %d×%d @%gx ไม่ตรงรุ่นที่รู้จัก", w, h, dpr)
		return p
	}

	// Android screens overlap heavily between models, so a resolution table would
	// be guesswork. Report the profile and let the fingerprint stand on its own.
	p.Note = "Android ไม่มีตารางรุ่นที่แม่นพอ — ใช้ client hints แทน"
	return p
}

// Describe renders the profile as one report line.
func (p ScreenProfile) Describe() string {
	if p.Model != "" {
		if p.Note != "" {
			return p.Model + " (" + p.Note + ")"
		}
		return p.Model
	}
	if len(p.Options) > 0 {
		return "คาดว่าเป็น " + strings.Join(p.Options, " / ")
	}
	if p.Note != "" {
		return p.Note
	}
	return "ไม่ทราบ"
}

func isRealModel(s string) bool {
	v := strings.TrimSpace(s)
	if v == "" {
		return false
	}
	lower := strings.ToLower(v)
	// UA parsing produces these placeholders when it has nothing real.
	// Bare Apple family names are also placeholders: iOS Safari may say only
	// "iPhone" even though the screen profile narrows the model substantially.
	for _, junk := range []string{"unknown", "ไม่ทราบ", "k", "mobile", "generic", "iphone", "ipad", "ipod"} {
		if lower == junk {
			return false
		}
	}
	// A model with no digits and no brand word is usually noise.
	return true
}

func dprMatches(expected, actual float64) bool {
	if actual == 0 {
		return false
	}
	diff := expected - actual
	if diff < 0 {
		diff = -diff
	}
	return diff < 0.25
}
