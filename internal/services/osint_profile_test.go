package services

import (
	"strings"
	"testing"
	"time"
)

// TestBusiestHourPicksThePeak is the core of the profile: when are they online.
func TestBusiestHourPicksThePeak(t *testing.T) {
	counts := make([]int, 24)
	counts[20] = 5
	counts[21] = 3
	counts[9] = 2

	if got := busiestHour(counts); got != 20 {
		t.Fatalf("busiestHour = %d, want 20", got)
	}
}

// TestBusiestWindowsReadsAsRanges keeps the report from printing a bare hour that
// means little without context.
func TestBusiestWindowsReadsAsRanges(t *testing.T) {
	counts := make([]int, 24)
	for _, h := range []int{19, 20, 21, 22} {
		counts[h] = 2
	}
	counts[8] = 1

	windows := busiestWindows(counts)
	if len(windows) == 0 {
		t.Fatal("no windows produced")
	}
	if !strings.Contains(windows[0], "18:00–23:59") {
		t.Fatalf("top window = %q, want the evening range", windows[0])
	}
	if !strings.Contains(windows[0], "8 ครั้ง") {
		t.Fatalf("top window count wrong: %q", windows[0])
	}
	if len(windows) > 2 {
		t.Fatalf("returned %d windows, want at most 2", len(windows))
	}
}

// TestBusiestWindowsIgnoresEmptyWindows avoids listing a range nobody visited.
func TestBusiestWindowsIgnoresEmptyWindows(t *testing.T) {
	counts := make([]int, 24)
	counts[14] = 1
	windows := busiestWindows(counts)
	if len(windows) != 1 {
		t.Fatalf("windows = %v, want only the one with activity", windows)
	}
}

// TestProfileNeedsMoreThanOneVisit stops a single hit being dressed up as a history.
func TestProfileNeedsMoreThanOneVisit(t *testing.T) {
	one := ActivityProfile{Visits: 1}
	if one.HasData() {
		t.Fatal("one visit should not count as a profile")
	}
	if lines := one.Lines(); lines != nil {
		t.Fatalf("one visit produced lines: %v", lines)
	}

	many := ActivityProfile{Visits: 3, SpanDays: 2,
		FirstSeen:   time.Date(2026, 12, 10, 20, 0, 0, 0, time.Local),
		LastSeen:    time.Date(2026, 12, 11, 21, 0, 0, 0, time.Local),
		HourBuckets: []string{"18:00–23:59 (3 ครั้ง)"}}
	if !many.HasData() {
		t.Fatal("three visits should be a profile")
	}
	lines := strings.Join(many.Lines(), "\n")
	if !strings.Contains(lines, "3 ครั้ง") {
		t.Fatalf("visit count missing: %s", lines)
	}
	if !strings.Contains(lines, "18:00") {
		t.Fatalf("active window missing: %s", lines)
	}
}

// TestProfileMentionsMultipleNetworksAndCities only prints these when they differ,
// because one value repeated adds nothing.
func TestProfileMentionsMultipleNetworksAndCities(t *testing.T) {
	single := ActivityProfile{Visits: 2, SpanDays: 1,
		Networks: []string{"AIS"}, Cities: []string{"Bangkok"}}
	lines := strings.Join(single.Lines(), "\n")
	if strings.Contains(lines, "เครือข่ายที่เคยใช้") {
		t.Fatalf("single network should not be listed: %s", lines)
	}

	multi := ActivityProfile{Visits: 2, SpanDays: 1,
		Networks: []string{"AIS", "True"}, Cities: []string{"Bangkok", "Phuket"}}
	lines = strings.Join(multi.Lines(), "\n")
	if !strings.Contains(lines, "AIS, True") {
		t.Fatalf("multiple networks missing: %s", lines)
	}
	if !strings.Contains(lines, "Phuket") {
		t.Fatalf("multiple cities missing: %s", lines)
	}
}

// TestJSONHelpersReadBlobs covers the lightweight parsing the profile relies on.
func TestJSONHelpersReadBlobs(t *testing.T) {
	loc := `{"city":"Phuket","isp":"AIS","ip_lat":7.88,"ip_lng":98.39}`
	if got := jsonString(loc, "city"); got != "Phuket" {
		t.Fatalf("jsonString city = %q", got)
	}
	if got := jsonString(loc, "missing"); got != "" {
		t.Fatalf("missing key = %q", got)
	}
	if got := jsonFloat(loc, "ip_lat"); got < 7.87 || got > 7.89 {
		t.Fatalf("jsonFloat ip_lat = %v", got)
	}
	if got := jsonFloat(loc, "nope"); got != 0 {
		t.Fatalf("missing number = %v", got)
	}
	// A malformed blob must not panic.
	if got := jsonString(`{"city":`, "city"); got != "" {
		t.Fatalf("truncated blob = %q", got)
	}
}

// TestTopKeysIsStableAndCapped keeps report output identical between runs.
func TestTopKeysIsStableAndCapped(t *testing.T) {
	set := map[string]bool{"c": true, "a": true, "b": true, "": true, "  ": true}
	got := topKeys(set, 10)
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("topKeys = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("topKeys = %v, want %v (sorted, blanks dropped)", got, want)
		}
	}
	if capped := topKeys(set, 2); len(capped) != 2 {
		t.Fatalf("cap ignored: %v", capped)
	}
}

// TestProfileWithoutDatabaseIsEmpty must not panic before the DB is ready.
func TestProfileWithoutDatabaseIsEmpty(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("ActivityProfileFor panicked: %v", r)
		}
	}()
	if p := ActivityProfileFor("id", "camp", `{"model":"SM-A546E"}`); p.HasData() {
		t.Fatalf("unexpected profile: %+v", p)
	}
}
