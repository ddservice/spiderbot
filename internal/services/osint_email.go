package services

import (
	"context"
	"net"
	"strings"
	"time"
)

// Email intelligence.
//
// When a victim types an address, three questions matter and all of them can be
// answered offline or with a cheap DNS lookup:
//
//   - Is the domain real and does it accept mail?   (MX records)
//   - Is it a throwaway mailbox?                   (known disposable domains)
//   - Is it a shared role account?                 (admin@, info@, support@)
//
// What this deliberately does NOT do is claim the mailbox exists: only a delivery
// attempt proves that, and sending mail from the platform would put the domain on
// blocklists. The report says what was verified and nothing more.

// EmailIntel is what can honestly be said about a captured address.
type EmailIntel struct {
	Raw        string
	Local      string
	Domain     string
	Valid      bool
	HasMX      bool
	MXHosts    []string
	Disposable bool
	Role       bool
	Note       string
}

// disposableDomains are the throwaway providers seen most often in this market.
// Not exhaustive: the point is to catch the common ones, and an unknown domain is
// reported as unknown rather than as suspect.
var disposableDomains = map[string]bool{
	"mailinator.com": true, "guerrillamail.com": true, "tempmail.com": true,
	"10minutemail.com": true, "throwawaymail.com": true, "yopmail.com": true,
	"sharklasers.com": true, "getnada.com": true, "temp-mail.org": true,
	"dispostable.com": true, "maildrop.cc": true, "trashmail.com": true,
	"fakeinbox.com": true, "mytemp.email": true, "emailondeck.com": true,
	"moakt.com": true, "tempr.email": true, "byom.de": true,
	"0-mail.com": true, "mailnesia.com": true,
}

// roleAccounts are shared mailboxes, not a person.
var roleAccounts = map[string]bool{
	"admin": true, "administrator": true, "info": true, "support": true,
	"contact": true, "sales": true, "help": true, "helpdesk": true,
	"office": true, "hr": true, "billing": true, "accounts": true,
	"webmaster": true, "postmaster": true, "noreply": true, "no-reply": true,
	"service": true, "marketing": true, "team": true,
}

// AnalyzeEmail parses an address and, when allowed, checks its MX records.
//
// lookupMX is separate from parsing so tests can run without DNS, and so a slow
// resolver can be skipped in the report path if it ever becomes a problem.
func AnalyzeEmail(raw string, lookupMX bool) EmailIntel {
	intel := EmailIntel{Raw: strings.TrimSpace(raw)}
	if intel.Raw == "" {
		return intel
	}

	at := strings.LastIndex(intel.Raw, "@")
	if at <= 0 || at == len(intel.Raw)-1 {
		intel.Note = "รูปแบบอีเมลไม่ถูกต้อง"
		return intel
	}
	intel.Local = strings.ToLower(intel.Raw[:at])
	intel.Domain = strings.ToLower(strings.TrimSuffix(intel.Raw[at+1:], "."))

	if !strings.Contains(intel.Domain, ".") || strings.ContainsAny(intel.Domain, " \t") {
		intel.Note = "ชื่อโดเมนไม่ถูกต้อง"
		return intel
	}
	intel.Valid = true

	intel.Disposable = disposableDomains[intel.Domain]
	base := intel.Local
	if i := strings.IndexAny(base, "+"); i > 0 {
		base = base[:i] // plus-addressing hides a role account
	}
	intel.Role = roleAccounts[base]

	if lookupMX {
		intel.MXHosts, intel.HasMX = lookupMXRaw(intel.Domain)
	}

	switch {
	case intel.Disposable:
		intel.Note = "อีเมลชั่วคราว (ใช้แล้วทิ้ง)"
	case !intel.HasMX && lookupMX:
		intel.Note = "โดเมนไม่มี MX — รับอีเมลไม่ได้"
	case intel.Role:
		intel.Note = "เป็นอีเมลส่วนกลาง ไม่ใช่ของบุคคล"
	case lookupMX:
		intel.Note = "โดเมนรับอีเมลได้ (ยืนยันเฉพาะโดเมน ไม่ได้ยืนยันว่ามีกล่องนี้จริง)"
	default:
		intel.Note = "ตรวจเฉพาะรูปแบบ (ไม่ได้ตรวจ MX)"
	}
	return intel
}

// Describe renders the email lines for the report.
func (e EmailIntel) Describe() []string {
	if e.Raw == "" {
		return nil
	}
	lines := []string{"- อีเมล: " + e.Raw}
	if e.Domain != "" {
		detail := "โดเมน " + e.Domain
		if !e.Valid {
			detail = "รูปแบบไม่ถูกต้อง"
		} else if e.HasMX {
			detail += " · MX: " + strings.Join(e.MXHosts, ", ")
		}
		lines = append(lines, "  ("+detail+")")
	}
	if e.Note != "" {
		lines = append(lines, "  "+e.Note)
	}
	return lines
}

// lookupMXRaw resolves MX records with a short timeout. Returns the hosts in
// preference order (up to three) and whether any exist.
func lookupMXRaw(domain string) ([]string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	records, err := net.DefaultResolver.LookupMX(ctx, domain)
	if err != nil || len(records) == 0 {
		return nil, false
	}

	hosts := make([]string, 0, 3)
	for i := 0; i < len(records) && i < 3; i++ {
		host := strings.TrimSuffix(records[i].Host, ".")
		if host != "" {
			hosts = append(hosts, host)
		}
	}
	return hosts, len(hosts) > 0
}

// emailFromFormData extracts an address the victim typed.
func emailFromFormData(formData string) string {
	if !strings.Contains(formData, "mail") {
		return ""
	}
	for _, key := range []string{`"email":"`, `"e-mail":"`, `"mail":"`} {
		idx := strings.Index(formData, key)
		if idx < 0 {
			continue
		}
		rest := formData[idx+len(key):]
		end := strings.Index(rest, `"`)
		if end <= 0 {
			continue
		}
		value := strings.TrimSpace(rest[:end])
		if strings.Contains(value, "@") {
			return value
		}
	}
	return ""
}
