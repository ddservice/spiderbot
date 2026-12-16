package services

import "testing"

// TestGenerateLIFFURLUsesMemberRoute covers the LINE-first entry: the URL the
// bot sends must be the LIFF gateway with the member path, not the old /liff
// path (which the SPA does not serve).
func TestGenerateLIFFURLUsesMemberRoute(t *testing.T) {
	withID := &LineBotService{cfg: &LineBotConfig{LIFFID: "2011162745-P6z4fez3"}}
	want := "https://liff.line.me/2011162745-P6z4fez3/member"
	if got := withID.generateLIFFURL(); got != want {
		t.Fatalf("generateLIFFURL() = %q, want %q", got, want)
	}

	withoutID := &LineBotService{}
	if got := withoutID.generateLIFFURL(); got != "https://id-verifyth.com/app/member" {
		t.Fatalf("fallback URL = %q", got)
	}
}
