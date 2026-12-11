package services

import "strings"

// carrierBrand maps the legal entity names that IP databases return onto the
// brand a person actually recognises.
//
// This matters because the same connection is reported differently by different
// providers: 49.49.x.x is Triple T Broadband (3BB) in older MaxMind data and
// Advanced Wireless Network (AIS) in newer ip-api data, because AIS absorbed 3BB.
// Showing only the legal name leaves the operator unable to tell which network
// the victim was on.
var carrierBrand = []struct {
	Needles []string
	Brand   string
	Note    string
}{
	{[]string{"advanced wireless network", "ais.co.th", "ais fibre", "ais 3g"}, "AIS", ""},
	{[]string{"triple t broadband", "triplet", "3bb"}, "3BB", "ปัจจุบันรวมกับ AIS"},
	{[]string{"truemove", "true move", "true corporation", "true internet", "true.co.th"}, "True", ""},
	{[]string{"total access communication", "dtac", "dtac.co.th"}, "dtac", "ปัจจุบันรวมกับ True"},
	{[]string{"cat telecom", "national telecom"}, "NT (CAT/TOT)", ""},
	{[]string{"tot public", "tot.co.th"}, "TOT", "ปัจจุบันคือ NT"},
	{[]string{"finish line", "finnix"}, "FINNIX", ""},
	{[]string{"internet service provider", "ispeed"}, "ISP รายย่อย", ""},
	{[]string{"singtel"}, "Singtel", ""},
	{[]string{"starhub"}, "StarHub", ""},
	{[]string{"maxis"}, "Maxis", ""},
	{[]string{"celcom"}, "Celcom", ""},
	{[]string{"digi"}, "Digi", ""},
	{[]string{"viettel"}, "Viettel", ""},
	{[]string{"vinaphone"}, "Vinaphone", ""},
	{[]string{"mobifone"}, "MobiFone", ""},
	{[]string{"globe telecom"}, "Globe", ""},
	{[]string{"smart communications"}, "Smart", ""},
	{[]string{"telkomsel"}, "Telkomsel", ""},
}

// CarrierBrand resolves the operator brand from any of the names an IP database
// may return (ISP, org, AS name). Empty when nothing matches.
func CarrierBrand(names ...string) (brand, note string) {
	for _, raw := range names {
		name := strings.ToLower(strings.TrimSpace(raw))
		if name == "" {
			continue
		}
		for _, entry := range carrierBrand {
			for _, needle := range entry.Needles {
				if strings.Contains(name, needle) {
					return entry.Brand, entry.Note
				}
			}
		}
	}
	return "", ""
}

// CarrierReport renders the one line the report shows: brand first (what a person
// recognises), then the legal name, then the mobile/landline distinction.
func CarrierReport(isp, org, asn string, mobile bool) string {
	brand, note := CarrierBrand(isp, org, asn)

	name := strings.TrimSpace(isp)
	if name == "" {
		name = strings.TrimSpace(org)
	}

	var parts []string
	if brand != "" {
		if note != "" {
			parts = append(parts, brand+" ("+note+")")
		} else {
			parts = append(parts, brand)
		}
		if name != "" && !strings.Contains(strings.ToLower(name), strings.ToLower(brand)) {
			parts = append(parts, name)
		}
	} else if name != "" {
		parts = append(parts, name)
	}

	if len(parts) == 0 {
		parts = append(parts, "ไม่ทราบ (IP ไม่ระบุผู้ให้บริการ)")
	}
	if mobile {
		parts = append(parts, "เครือข่ายมือถือ")
	}
	return strings.Join(parts, " · ")
}
