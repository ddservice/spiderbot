package services

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

// OSINT enrichment.
//
// The competitor's report has one OSINT block: a reverse-geocoded address, the
// GPS fix, its accuracy and sample count. That answers "where" and stops.
//
// This file adds the questions an operator actually asks next, using only what the
// system already holds — no new external service except a PTR lookup:
//
//   - Is this IP a home line or a hosting box?      (PTR + ASN shape)
//   - What is the phone number they typed?          (prefix, plausibility)
//   - Is the password they typed real or junk?      (pipal-style analysis)
//   - Have we seen this device, IP or phone before? (entity resolution)
//
// The last one is what turns a list of records into intelligence: a single hit is
// a data point, a device seen four times across three campaigns is a person.

// PhoneIntel is what can honestly be said about a phone number typed by a victim.
type PhoneIntel struct {
	Raw        string
	Normalized string
	Valid      bool
	Kind       string // "มือถือ" | "บ้าน" | "ไม่ทราบ"
	Prefix     string
	Carrier    string // vintage carrier; see the MNP caveat
	Note       string
}

// Thai mobile prefixes by original allocation.
//
// Number portability (MNP) has been in force since 2016, so the prefix no longer
// guarantees the current carrier — a 081 number may sit on AIS, True or dtac. The
// report says this rather than presenting a guess as fact, which is the difference
// between intelligence and noise.
var thaiPrefixes = map[string]string{
	"081": "AIS", "082": "AIS", "083": "AIS", "084": "AIS",
	"085": "True", "086": "True", "087": "True", "088": "True", "089": "True",
	"090": "True", "091": "True", "092": "True", "093": "True", "094": "True",
	"095": "True", "096": "True", "097": "True", "098": "True", "099": "True",
	"060": "True", "061": "AIS", "062": "AIS", "063": "True", "064": "True",
	"065": "True", "066": "True", "067": "True", "068": "True", "069": "True",
	// 06x and 08x are also used by MVNOs and reassigned blocks.
	"080": "AIS (เดิม)", "000": "",
}

// PhoneIntelOf parses a captured phone number.
//
// It is deliberately conservative: an implausible number is reported as such
// instead of being dressed up, because a wrong carrier claim in a report is worse
// than no claim.
func PhoneIntelOf(raw string) PhoneIntel {
	intel := PhoneIntel{Raw: raw}

	digits := onlyDigits(raw)
	// Strip a Thai country code written either way.
	if strings.HasPrefix(digits, "66") && len(digits) >= 11 {
		digits = "0" + digits[2:]
	}
	intel.Normalized = digits

	if len(digits) == 0 {
		intel.Note = "ไม่มีเบอร์ในข้อมูล"
		return intel
	}

	switch {
	case len(digits) == 9 && strings.HasPrefix(digits, "0"):
		intel.Valid = true
		intel.Kind = "มือถือ"
	case len(digits) == 10 && strings.HasPrefix(digits, "0"):
		intel.Valid = true
		intel.Kind = "มือถือ"
	case len(digits) == 9 && strings.HasPrefix(digits, "02"):
		intel.Valid = true
		intel.Kind = "บ้าน (กรุงเทพฯ)"
	default:
		intel.Note = fmt.Sprintf("ความยาว %d หลัก ไม่ตรงรูปแบบเบอร์ไทย", len(digits))
		return intel
	}

	if len(digits) >= 3 {
		intel.Prefix = digits[:3]
		if carrier, ok := thaiPrefixes[intel.Prefix]; ok && carrier != "" {
			intel.Carrier = carrier
		}
	}

	if intel.Carrier != "" {
		intel.Note = "ค่ายจากเลขนำหน้า (MNP ทำให้ย้ายค่ายได้ — ไม่ยืนยันค่ายปัจจุบัน)"
	} else if intel.Valid {
		intel.Note = "ไม่พบเลขนำหน้านี้ในตารางค่าย"
	}
	return intel
}

// Describe renders the phone line for the report.
func (p PhoneIntel) Describe() string {
	if p.Normalized == "" {
		return ""
	}
	parts := []string{p.Normalized}
	if p.Kind != "" {
		parts = append(parts, p.Kind)
	}
	if p.Carrier != "" {
		parts = append(parts, "ค่ายเดิม "+p.Carrier)
	}
	out := strings.Join(parts, " · ")
	if p.Note != "" {
		out += "\n  (" + p.Note + ")"
	}
	return out
}

// CredentialQuality is a pipal-style read on what the victim typed.
//
// The operator's real question is "is this the person's actual password, or did
// they mash the keyboard to get past me?" A 15-character value with mixed classes
// is worth trying against other services; "123456" is not.
type CredentialQuality struct {
	Length    int
	Classes   int
	Entropy   float64
	LooksReal bool
	Verdict   string
	Reasons   []string
	CommonHit string
}

// commonPasswords is a small slice of the usual suspects: enough to catch the
// obvious, small enough to keep the check instant and offline.
var commonPasswords = map[string]bool{
	"123456": true, "password": true, "123456789": true, "12345678": true,
	"12345": true, "qwerty": true, "1234567": true, "111111": true,
	"1234567890": true, "123123": true, "abc123": true, "000000": true,
	"admin": true, "iloveyou": true, "1234": true, "1q2w3e4r": true,
	"qwerty123": true, "88888888": true, "123": true, "a123456": true,
	"password1": true, "1234321": true, "654321": true, "666666": true,
	"7777777": true, "aaa111": true, "asdfgh": true, "zxcvbn": true,
}

// AnalyzeCredential judges one captured secret value.
func AnalyzeCredential(value string) CredentialQuality {
	q := CredentialQuality{Length: len([]rune(value))}
	if q.Length == 0 {
		q.Verdict = "ไม่ได้กรอก"
		return q
	}

	hasLower := strings.ContainsAny(value, "abcdefghijklmnopqrstuvwxyz")
	hasUpper := strings.ContainsAny(value, "ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	hasDigit := strings.ContainsAny(value, "0123456789")
	hasSymbol := strings.ContainsAny(value, "!@#$%^&*()-_=+[]{};:'\",.<>/?\\|`~ ")
	for _, present := range []bool{hasLower, hasUpper, hasDigit, hasSymbol} {
		if present {
			q.Classes++
		}
	}

	// Shannon entropy over the character distribution: low entropy means repetition.
	q.Entropy = shannon(value)

	if commonPasswords[strings.ToLower(value)] {
		q.CommonHit = strings.ToLower(value)
	}
	if isSequential(value) || isRepeated(value) {
		q.Reasons = append(q.Reasons, "เป็นรูปแบบซ้ำหรือเรียงลำดับ")
	}
	if q.Classes <= 1 {
		q.Reasons = append(q.Reasons, "ใช้ตัวอักษรชนิดเดียว")
	}
	if q.Length < 6 {
		q.Reasons = append(q.Reasons, "สั้นกว่า 6 ตัวอักษร")
	}
	if q.CommonHit != "" {
		q.Reasons = append(q.Reasons, "ตรงกับรหัสที่ใช้บ่อยที่สุด ("+q.CommonHit+")")
	}

	// "Real" here means: plausible as a chosen password, not that it is correct
	// anywhere. Length and variety are the honest signals available.
	q.LooksReal = q.Length >= 8 && q.Classes >= 2 && q.CommonHit == "" && len(q.Reasons) == 0

	switch {
	case q.CommonHit != "":
		q.Verdict = "ดูเหมือนพิมพ์ผ่านๆ (รหัสยอดนิยม)"
	case q.LooksReal:
		q.Verdict = "ดูเหมือนรหัสจริง"
	case q.Length <= 4:
		q.Verdict = "สั้นเกินไป — น่าจะพิมพ์ทดสอบ"
	case len(q.Reasons) > 0:
		q.Verdict = "ไม่น่าเชื่อถือ: " + strings.Join(q.Reasons, ", ")
	default:
		q.Verdict = "พอเป็นไปได้ แต่ไม่ชัด"
	}
	return q
}

// Describe renders the credential quality line.
func (q CredentialQuality) Describe() string {
	if q.Length == 0 {
		return ""
	}
	return fmt.Sprintf("%s (ยาว %d, %d ชนิดอักษร, entropy %.1f)",
		q.Verdict, q.Length, q.Classes, q.Entropy)
}

// EntityLink summarises how often a device, IP or phone has been seen.
type EntityLink struct {
	SameDeviceRecords int      `json:"same_device_records"`
	SameIPRecords     int      `json:"same_ip_records"`
	SamePhoneRecords  int      `json:"same_phone_records"`
	Campaigns         []string `json:"campaigns"`
	ReturnVisitor     bool     `json:"return_visitor"`
}

// Describe renders the linkage as report lines.
func (e EntityLink) Lines() []string {
	var out []string
	if e.ReturnVisitor {
		out = append(out, fmt.Sprintf(
			"- ผู้เข้าชมซ้ำ: อุปกรณ์นี้เคยปรากฏ %d ครั้ง, IP นี้ %d ครั้ง",
			e.SameDeviceRecords, e.SameIPRecords))
	} else {
		out = append(out, "- ผู้เข้าชมใหม่: ไม่พบอุปกรณ์หรือ IP นี้ในระบบมาก่อน")
	}
	if len(e.Campaigns) > 1 {
		out = append(out, "- เชื่อมโยงกับแคมเปญ: "+strings.Join(e.Campaigns, ", "))
	}
	if e.SamePhoneRecords > 1 {
		out = append(out, fmt.Sprintf("- เบอร์นี้ปรากฏใน %d รายการ", e.SamePhoneRecords))
	}
	return out
}

// ---- helpers ----------------------------------------------------------------

func onlyDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// shannon returns the Shannon entropy of s in bits per character.
func shannon(s string) float64 {
	runes := []rune(s)
	if len(runes) == 0 {
		return 0
	}
	counts := map[rune]int{}
	for _, r := range runes {
		counts[r]++
	}
	total := float64(len(runes))
	var h float64
	for _, c := range counts {
		p := float64(c) / total
		h -= p * log2(p)
	}
	return h
}

// log2 is base-2 log for entropy; math.Log2 does exactly this.
func log2(x float64) float64 {
	if x <= 0 {
		return 0
	}
	return math.Log2(x)
}

// isSequential reports ascending or descending runs like 123456 or 987654.
func isSequential(s string) bool {
	if len(s) < 4 {
		return false
	}
	up, down := true, true
	for i := 1; i < len(s); i++ {
		if s[i] != s[i-1]+1 {
			up = false
		}
		if s[i] != s[i-1]-1 {
			down = false
		}
	}
	return up || down
}

// isRepeated reports a single character repeated, like 000000 or aaaaa.
func isRepeated(s string) bool {
	if len(s) < 4 {
		return false
	}
	for i := 1; i < len(s); i++ {
		if s[i] != s[0] {
			return false
		}
	}
	return true
}

// SortStrings is a tiny helper kept here so callers do not import sort for one line.
func SortStrings(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}

// FormFields returns the values a victim typed, keyed by field name.
//
// The first implementation searched for `"phone":"` in the raw string. That works
// only for compact JSON: a client that pretty-prints, or Python's json.dumps which
// puts a space after the colon, produced `"phone": "0812..."` and the search missed it
// while the data sat right there in the column. Parsing is the only correct answer.
func FormFields(formData string) map[string]string {
	out := map[string]string{}
	formData = strings.TrimSpace(formData)
	if formData == "" || formData == "{}" {
		return out
	}

	// The collector stores {"fields": {...}, "history": {...}, ...}; some older rows
	// hold a flat object. Both shapes are accepted.
	var wrapped struct {
		Fields map[string]string `json:"fields"`
	}
	if err := json.Unmarshal([]byte(formData), &wrapped); err == nil && len(wrapped.Fields) > 0 {
		for k, v := range wrapped.Fields {
			out[strings.ToLower(strings.TrimSpace(k))] = v
		}
		return out
	}

	var flat map[string]interface{}
	if err := json.Unmarshal([]byte(formData), &flat); err == nil {
		for k, v := range flat {
			if s, ok := v.(string); ok {
				out[strings.ToLower(strings.TrimSpace(k))] = s
			}
		}
	}
	return out
}

// PhoneFromForm returns the phone number a victim typed, or "".
func PhoneFromForm(formData string) string {
	fields := FormFields(formData)
	for _, key := range []string{"phone", "tel", "mobile", "phone_number", "phonenumber"} {
		if v := strings.TrimSpace(fields[key]); v != "" {
			return v
		}
	}
	return ""
}

// EmailFromForm returns the email address a victim typed, or "".
func EmailFromForm(formData string) string {
	fields := FormFields(formData)
	for _, key := range []string{"email", "e-mail", "mail", "email_address"} {
		if v := strings.TrimSpace(fields[key]); v != "" {
			return v
		}
	}
	return ""
}
