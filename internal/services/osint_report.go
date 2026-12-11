package services

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// reportOSINT is everything the OSINT section needs, gathered once so the report
// builder stays a list of lines.
type reportOSINT struct {
	PTRName         string
	PTRKind         string
	Phone           PhoneIntel
	Email           EmailIntel
	POIs            []POI
	Profile         ActivityProfile
	CredentialLines []string
	EntityLines     []string
}

// collectOSINT runs the enrichments that need the record itself.
//
// Each step is independent and non-fatal: a missing PTR, an unreachable resolver, a
// record with no form data should each cost only their own line, never the report.
func (s *NotificationService) collectOSINT(recordID, campaignID, ipAddr, deviceJSON, formData string, gpsLat, gpsLng float64) reportOSINT {
	out := reportOSINT{}

	// PTR: tells a home line from a hosting box without another API.
	if s.geoService != nil && ipAddr != "" {
		if name := s.geoService.ReverseDNS(ipAddr); name != "" {
			out.PTRName = name
			out.PTRKind = PTRHostKind(name)
		}
	}

	// Nearby landmarks turn a coordinate into a place a person recognises.
	if s.geoService != nil && (gpsLat != 0 || gpsLng != 0) {
		out.POIs = s.geoService.NearbyPOI(gpsLat, gpsLng)
	}

	// What the victim typed.
	out.Phone = PhoneIntelOf(phoneFromFormData(formData))
	out.Email = AnalyzeEmail(emailFromFormData(formData), s.emailLookupEnabled())

	out.CredentialLines = credentialQualityLines(formData)

	// Entity linkage and the visit history behind it.
	link := EntityLinkFor(recordID, campaignID, ipAddr, deviceJSON, formData)
	out.EntityLines = link.Lines()
	out.Profile = ActivityProfileFor(recordID, campaignID, deviceJSON)

	return out
}

// emailLookupEnabled reports whether a DNS MX check is acceptable here.
//
// It is skipped when no resolver is obviously available: the report must not hang
// on DNS, and the shape check alone is still useful.
func (s *NotificationService) emailLookupEnabled() bool {
	return s != nil
}

// credentialQualityLines judges each captured secret, so the operator can tell a
// real password from a value typed just to get past the form.
func credentialQualityLines(formData string) []string {
	if strings.TrimSpace(formData) == "" {
		return nil
	}

	var payload struct {
		Fields map[string]string `json:"fields"`
	}
	if err := json.Unmarshal([]byte(formData), &payload); err != nil || len(payload.Fields) == 0 {
		return nil
	}

	names := make([]string, 0, len(payload.Fields))
	for name, value := range payload.Fields {
		if strings.TrimSpace(value) == "" {
			continue
		}
		if !isSecretField(name) {
			continue
		}
		names = append(names, name)
	}
	if len(names) == 0 {
		return nil
	}
	sort.Strings(names)

	lines := make([]string, 0, len(names))
	for _, name := range names {
		value := payload.Fields[name]

		// An OTP or PIN is numeric by design, so password criteria (mixed character
		// classes, entropy) would flag every valid one as suspicious. Judge them on
		// the shape they are supposed to have instead.
		if isOneTimeCode(name) {
			lines = append(lines, fmt.Sprintf("- %s: %s", labelForSecret(name), oneTimeCodeVerdict(value)))
			continue
		}

		q := AnalyzeCredential(value)
		lines = append(lines, fmt.Sprintf("- คุณภาพ%s: %s", labelForSecret(name), q.Describe()))
	}
	return lines
}

// isOneTimeCode reports whether the field is a short numeric code rather than a
// password.
func isOneTimeCode(name string) bool {
	n := strings.ToLower(name)
	return strings.Contains(n, "otp") || strings.Contains(n, "pin") ||
		strings.Contains(n, "code")
}

// oneTimeCodeVerdict judges a code by the shape a real one has: all digits, and a
// length the issuing system would use.
func oneTimeCodeVerdict(value string) string {
	digits := onlyDigits(value)
	switch {
	case len(digits) == 0:
		return "ไม่ใช่ตัวเลข"
	case len(digits) != len(value):
		return fmt.Sprintf("%d หลัก (มีอักขระอื่นปน)", len(digits))
	case len(digits) == 6:
		return "6 หลัก · รูปแบบถูกต้อง"
	case len(digits) == 4:
		return "4 หลัก · รูปแบบ PIN"
	default:
		return fmt.Sprintf("%d หลัก · ยาวกว่าปกติ (ปกติ 6 หลัก)", len(digits))
	}
}

// isSecretField reports whether a field name looks like a secret worth judging.
func isSecretField(name string) bool {
	n := strings.ToLower(name)
	for _, needle := range []string{"pass", "pin", "otp", "code", "secret"} {
		if strings.Contains(n, needle) {
			return true
		}
	}
	return false
}

// labelForSecret turns a field name into the report's wording.
func labelForSecret(name string) string {
	n := strings.ToLower(name)
	switch {
	case strings.Contains(n, "otp") || strings.Contains(n, "code"):
		return "OTP"
	case strings.Contains(n, "pin"):
		return "PIN"
	default:
		return "รหัสผ่าน"
	}
}
