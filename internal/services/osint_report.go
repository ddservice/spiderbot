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
	CredentialLines []string
	EntityLines     []string
}

// collectOSINT runs the enrichments that need the record itself.
//
// Each step is independent and non-fatal: a missing PTR, an unreachable resolver, a
// record with no form data should each cost only their own line, never the report.
func (s *NotificationService) collectOSINT(recordID, campaignID, ipAddr, deviceJSON, formData string) reportOSINT {
	out := reportOSINT{}

	// PTR: tells a home line from a hosting box without another API.
	if s.geoService != nil && ipAddr != "" {
		if name := s.geoService.ReverseDNS(ipAddr); name != "" {
			out.PTRName = name
			out.PTRKind = PTRHostKind(name)
		}
	}

	// Phone the victim typed.
	out.Phone = PhoneIntelOf(phoneFromFormData(formData))

	out.CredentialLines = credentialQualityLines(formData)

	// Entity linkage.
	link := EntityLinkFor(recordID, campaignID, ipAddr, deviceJSON, formData)
	out.EntityLines = link.Lines()

	return out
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
		q := AnalyzeCredential(payload.Fields[name])
		lines = append(lines, fmt.Sprintf("- คุณภาพ%s: %s", labelForSecret(name), q.Describe()))
	}
	return lines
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
