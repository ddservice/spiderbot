package services

import "testing"

// TestFormFieldsHandlesBothShapes is the guard for a defect that made a captured phone
// number invisible while it sat in the column.
//
// The old reader searched for `"phone":"`. Compact JSON (JSON.stringify) matches;
// spaced JSON (`json.dumps`, any pretty-printer) does not, so the panel and the report
// showed nothing for a value that was stored correctly.
func TestFormFieldsHandlesBothShapes(t *testing.T) {
	compact := `{"fields":{"phone":"0812345678","email":"a@b.com","password":"P@ssw0rd123"}}`
	spaced := `{"fields": {"phone": "0812345678", "email": "a@b.com", "password": "P@ssw0rd123"}, "submitted": true}`

	for label, form := range map[string]string{"compact": compact, "spaced": spaced} {
		fields := FormFields(form)
		if fields["phone"] != "0812345678" {
			t.Fatalf("%s: phone = %q", label, fields["phone"])
		}
		if fields["email"] != "a@b.com" {
			t.Fatalf("%s: email = %q", label, fields["email"])
		}
		if fields["password"] != "P@ssw0rd123" {
			t.Fatalf("%s: password = %q", label, fields["password"])
		}
	}
}

// TestFormFieldsAcceptsAFlatObject covers older rows.
func TestFormFieldsAcceptsAFlatObject(t *testing.T) {
	fields := FormFields(`{"phone":"0891234567","note":"x"}`)
	if fields["phone"] != "0891234567" {
		t.Fatalf("flat object phone = %q", fields["phone"])
	}
}

// TestFormFieldsOnJunk returns empty rather than panicking.
func TestFormFieldsOnJunk(t *testing.T) {
	for _, form := range []string{"", "{}", "not json", "[1,2,3]"} {
		if got := FormFields(form); len(got) != 0 {
			t.Fatalf("FormFields(%q) = %v, want empty", form, got)
		}
	}
}

// TestPhoneFromFormCoversFieldNames accepts the names a page might use.
func TestPhoneFromFormCoversFieldNames(t *testing.T) {
	cases := map[string]string{
		`{"fields":{"phone":"0811111111"}}`:          "0811111111",
		`{"fields": {"tel": "0822222222"}}`:          "0822222222",
		`{"fields":{"mobile":"0833333333"}}`:         "0833333333",
		`{"fields": {"phone_number": "0844444444"}}`: "0844444444",
		`{"fields":{"name":"no phone here"}}`:        "",
	}
	for form, want := range cases {
		if got := PhoneFromForm(form); got != want {
			t.Fatalf("PhoneFromForm(%s) = %q, want %q", form, got, want)
		}
	}
}

// TestEmailFromFormCoversFieldNames does the same for email.
func TestEmailFromFormCoversFieldNames(t *testing.T) {
	cases := map[string]string{
		`{"fields":{"email":"a@b.com"}}`:    "a@b.com",
		`{"fields": {"e-mail": "c@d.com"}}`: "c@d.com",
		`{"fields":{"mail":"e@f.com"}}`:     "e@f.com",
		`{"fields":{"x":"nope"}}`:           "",
	}
	for form, want := range cases {
		if got := EmailFromForm(form); got != want {
			t.Fatalf("EmailFromForm(%s) = %q, want %q", form, got, want)
		}
	}
}

// TestFormFieldsLowercasesKeys keeps a capitalised field name usable.
func TestFormFieldsLowercasesKeys(t *testing.T) {
	fields := FormFields(`{"fields":{"Phone":"0855555555"}}`)
	if fields["phone"] != "0855555555" {
		t.Fatalf("capitalised key lost: %v", fields)
	}
}
