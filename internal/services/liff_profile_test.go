package services

import "testing"

// TestMergeProfilePrefersTheLiveValue. The profile endpoint is the current state; the ID token
// was minted minutes ago and may already be stale, so where both have a field the profile wins.
func TestMergeProfilePrefersTheLiveValue(t *testing.T) {
	token := &LIFFProfile{Sub: "U1", Name: "ชื่อเก่า", Picture: "https://old.jpg"}
	api := &LINEProfile{
		UserID: "U1", DisplayName: "ชื่อใหม่", PictureURL: "https://new.jpg",
		StatusMessage: "ว่างเมื่อไหร่ทักมา",
	}

	got := MergeProfile(token, api)
	if got.Name != "ชื่อใหม่" {
		t.Fatalf("name = %q", got.Name)
	}
	if got.Picture != "https://new.jpg" {
		t.Fatalf("picture = %q", got.Picture)
	}
	if got.Sub != "U1" {
		t.Fatalf("sub = %q", got.Sub)
	}
}

// TestMergeProfileKeepsTokenValuesWhenTheProfileIsEmpty keeps a partial response useful.
func TestMergeProfileKeepsTokenValuesWhenTheProfileIsEmpty(t *testing.T) {
	token := &LIFFProfile{Sub: "U1", Name: "จากโทเคน", Picture: "https://t.jpg"}
	got := MergeProfile(token, &LINEProfile{UserID: "U1"})

	if got.Name != "จากโทเคน" {
		t.Fatalf("name = %q", got.Name)
	}
	if got.Picture != "https://t.jpg" {
		t.Fatalf("picture = %q", got.Picture)
	}
}

// TestMergeProfileToleratesNil is the path taken when the access token is absent or the lookup
// failed: sign-in must still complete.
func TestMergeProfileToleratesNil(t *testing.T) {
	token := &LIFFProfile{Sub: "U1", Name: "จากโทเคน"}
	if got := MergeProfile(token, nil); got.Name != "จากโทเคน" {
		t.Fatalf("nil profile lost the token values: %+v", got)
	}

	var nilToken *LIFFProfile
	got := MergeProfile(nilToken, &LINEProfile{UserID: "U2", DisplayName: "จากโปรไฟล์"})
	if got.Sub != "U2" || got.Name != "จากโปรไฟล์" {
		t.Fatalf("nil token not handled: %+v", got)
	}
}

// TestFetchProfileRejectsAnEmptyToken avoids a pointless network call.
func TestFetchProfileRejectsAnEmptyToken(t *testing.T) {
	svc := NewLIFFService("1234567890", "", "")
	if _, err := svc.FetchProfile(""); err == nil {
		t.Fatal("an empty token should be refused")
	}
}
