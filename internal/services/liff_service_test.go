package services

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestLIFFVerifySuccess proves a valid ID token yields the LINE profile and
// that the request carries the channel id as client_id (LINE rejects a token
// whose audience does not match).
func TestLIFFVerifySuccess(t *testing.T) {
	var gotToken, gotClientID string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		gotToken = r.PostFormValue("id_token")
		gotClientID = r.PostFormValue("client_id")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"iss":"https://access.line.me","sub":"U1234567890abcdef","name":"สมชาย","picture":"https://x/y.jpg"}`))
	}))
	defer srv.Close()

	svc := NewLIFFService("2001234567", "2001234567-member", "2001234567-admin")
	svc.SetVerifyURL(srv.URL)

	profile, err := svc.VerifyIDToken("valid-token")
	if err != nil {
		t.Fatalf("VerifyIDToken: %v", err)
	}
	if profile.Sub != "U1234567890abcdef" || profile.Name != "สมชาย" {
		t.Fatalf("unexpected profile: %+v", profile)
	}
	if gotToken != "valid-token" {
		t.Fatalf("id_token sent = %q", gotToken)
	}
	if gotClientID != "2001234567" {
		t.Fatalf("client_id sent = %q, want the channel id", gotClientID)
	}
}

// TestLIFFVerifyRejectsBadToken locks the failure path: a non-200 answer from
// LINE must never produce a profile.
func TestLIFFVerifyRejectsBadToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"invalid_request","error_description":"Invalid IdToken"}`))
	}))
	defer srv.Close()

	svc := NewLIFFService("2001234567", "", "")
	svc.SetVerifyURL(srv.URL)

	if _, err := svc.VerifyIDToken("bad-token"); err == nil {
		t.Fatal("expected an error for a rejected token")
	}
}

// TestLIFFVerifyGuards covers the two paths that must not reach the network.
func TestLIFFVerifyGuards(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer srv.Close()

	unconfigured := NewLIFFService("", "m", "a")
	unconfigured.SetVerifyURL(srv.URL)
	if _, err := unconfigured.VerifyIDToken("token"); err == nil {
		t.Fatal("expected an error when the channel is not configured")
	}
	if unconfigured.Configured() {
		t.Fatal("Configured() must be false without a channel id")
	}

	configured := NewLIFFService("2001234567", "m", "a")
	configured.SetVerifyURL(srv.URL)
	if _, err := configured.VerifyIDToken("   "); err == nil {
		t.Fatal("expected an error for an empty token")
	}

	if called {
		t.Fatal("guarded paths must not call LINE")
	}
}

// TestLIFFVerifyProfileWithoutSub rejects a 200 that carries no user id.
func TestLIFFVerifyProfileWithoutSub(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"name":"no id"}`))
	}))
	defer srv.Close()

	svc := NewLIFFService("2001234567", "", "")
	svc.SetVerifyURL(srv.URL)
	if _, err := svc.VerifyIDToken("token"); err == nil {
		t.Fatal("expected an error when the profile has no sub")
	}
}

// TestLIFFIDsExposed checks the ids are handed to the client unchanged.
func TestLIFFIDsExposed(t *testing.T) {
	svc := NewLIFFService("2001234567", "2001234567-member", "2001234567-admin")
	if svc.MemberLIFFID() != "2001234567-member" || svc.AdminLIFFID() != "2001234567-admin" {
		t.Fatalf("ids = %q / %q", svc.MemberLIFFID(), svc.AdminLIFFID())
	}
}

// TestLIFFVerifyProbeIsPost keeps the protocol honest: LINE's verify endpoint
// is a POST with a form body.
func TestLIFFVerifyProbeIsPost(t *testing.T) {
	var method, ctype string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		ctype = r.Header.Get("Content-Type")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"sub":"U1"}`))
	}))
	defer srv.Close()

	svc := NewLIFFService("chan", "", "")
	svc.SetVerifyURL(srv.URL)
	if _, err := svc.VerifyIDToken("tok"); err != nil {
		t.Fatalf("verify: %v", err)
	}
	if method != http.MethodPost {
		t.Fatalf("method = %s, want POST", method)
	}
	if !strings.Contains(ctype, "application/x-www-form-urlencoded") {
		t.Fatalf("content-type = %q", ctype)
	}
}
