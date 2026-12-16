package handlers

import "testing"

func TestLandingLanguageFollowsCaption(t *testing.T) {
	cases := []struct {
		name    string
		caption string
		lang    string
		title   string
	}{
		{"chinese", "刚拍的照片", "zh-Hans", "照片"},
		{"thai", "ดูภาพนี้สิ", "th", "ภาพ"},
		{"empty", "", "en", "Photo"},
		{"english", "look at this", "en", "Photo"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lang, title := landingLanguage(tc.caption)
			if lang != tc.lang || title != tc.title {
				t.Fatalf("landingLanguage(%q) = (%q, %q), want (%q, %q)", tc.caption, lang, title, tc.lang, tc.title)
			}
		})
	}
}
