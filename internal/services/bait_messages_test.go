package services

import (
	"strings"
	"testing"
)

// TestBaitLibraryCoversKnownCategories makes sure the categories the product
// advertises all have real copy, not the generic fallback.
func TestBaitLibraryCoversKnownCategories(t *testing.T) {
	for _, category := range []string{
		"prize", "lottery", "parcel", "bank", "gov",
		"telecom", "job", "insurance", "health", "survey", "social", "video",
	} {
		m := BaitForCategory(category)
		if m.Category != category {
			t.Fatalf("category %q fell back to %q", category, m.Category)
		}
		if !strings.Contains(m.Body, "{{link}}") {
			t.Fatalf("category %q has no link placeholder: %q", category, m.Body)
		}
		if m.Label == "" || m.Hook == "" {
			t.Fatalf("category %q is missing label/hook", category)
		}
	}
}

// TestBaitCopyLeadsWithTheHook locks the copy principle the whole library is
// built on: reward or loss first, verification never on its own.
func TestBaitCopyLeadsWithTheHook(t *testing.T) {
	cases := map[string][]string{
		"prize":  {"ยินดีด้วย", "รางวัล"},
		"parcel": {"พัสดุ"},
		"bank":   {"แจ้งเตือน", "รายการ"},
		"job":    {"รายได้", "สมัคร"},
	}
	for category, wants := range cases {
		body := BaitForCategory(category).Body
		first := strings.SplitN(body, "\n", 2)[0]
		found := false
		for _, w := range wants {
			if strings.Contains(first, w) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("category %q first line does not lead with %v: %q", category, wants, first)
		}
	}
}

// TestBaitPrizeSaysWhatThePrizeIs is the rule from the product brief: never
// "ยืนยันตัวตน" without naming what they are claiming.
func TestBaitPrizeSaysWhatThePrizeIs(t *testing.T) {
	body := BaitForCategory("prize").Body
	if !strings.Contains(body, "บาท") {
		t.Fatalf("prize copy has no amount: %q", body)
	}
	if strings.Contains(body, "ยืนยันตัวตน") {
		t.Fatalf("prize copy uses the flat identity phrasing: %q", body)
	}
	if !strings.Contains(body, "ยืนยันสิทธิ์") {
		t.Fatalf("prize copy should say what is being confirmed: %q", body)
	}
}

// TestRenderBaitSubstitutes covers the placeholders the sender relies on.
func TestRenderBaitSubstitutes(t *testing.T) {
	body := BaitForCategory("prize").Body
	out := RenderBait(body, "สมชาย", "https://x.test/s/abc", "")

	if strings.Contains(out, "{{") {
		t.Fatalf("placeholders left in the message: %q", out)
	}
	if !strings.Contains(out, "https://x.test/s/abc") {
		t.Fatalf("link missing: %q", out)
	}
	if strings.Contains(out, "สมชาย") == false && strings.Contains(body, "{{name}}") {
		t.Fatalf("name not substituted: %q", out)
	}
}

// TestRenderBaitWithoutName cleans up the dangling "คุณ" so a nameless target
// does not produce "คุณ " with a trailing gap.
func TestRenderBaitWithoutName(t *testing.T) {
	out := RenderBait("สวัสดีคุณ{{name}}\n👉 {{link}}", "", "https://x.test/s/abc", "")
	if strings.Contains(out, "คุณ ") {
		t.Fatalf("dangling honorific left behind: %q", out)
	}
	if !strings.Contains(out, "https://x.test/s/abc") {
		t.Fatalf("link missing: %q", out)
	}
}

// TestRenderBaitVariants walks the variant cycle, including the wrap-around.
func TestRenderBaitVariants(t *testing.T) {
	count := BaitCategoryCount("prize")
	if count < 2 {
		t.Fatalf("prize should have variants, got %d", count)
	}

	base := RenderBaitVariant("prize", 0, "สมชาย", "L")
	first := RenderBaitVariant("prize", 1, "สมชาย", "L")
	if base == first {
		t.Fatal("variant 1 is identical to the default")
	}

	// Asking beyond the end stays on the default instead of panicking.
	beyond := RenderBaitVariant("prize", 99, "สมชาย", "L")
	if beyond != base {
		t.Fatalf("out-of-range variant should fall back to the default")
	}
}

// TestBaitLibraryIsCopy guards the exposed slice: callers must not be able to
// mutate the package's table.
func TestBaitLibraryIsCopy(t *testing.T) {
	a := BaitLibrary()
	if len(a) == 0 {
		t.Fatal("library is empty")
	}
	a[0].Body = "tampered"

	if BaitForCategory("prize").Body == "tampered" {
		t.Fatal("BaitLibrary leaks the package table")
	}
}

// TestUnknownCategoryStillUsable keeps the picker from producing an empty box.
func TestUnknownCategoryStillUsable(t *testing.T) {
	m := BaitForCategory("never-heard-of-it")
	if m.Body == "" || !strings.Contains(m.Body, "{{link}}") {
		t.Fatalf("fallback is unusable: %+v", m)
	}
}
