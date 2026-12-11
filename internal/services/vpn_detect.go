package services

import (
	"math"
	"strconv"
	"strings"
)

// vpnIndicators are ISP/org/ASN names that mean the traffic is leaving through a
// VPN or a cloud egress, not the victim's own access network.
//
// This exists because the IP databases do not always set their own proxy flag:
// Cloudflare WARP addresses come back with proxy=false, so a report would claim
// "VPN/Proxy: ไม่พบ" while the coordinates and the IP city disagree by 700 km.
// The name is the reliable signal.
var vpnIndicators = []struct {
	Needles []string
	Label   string
}{
	{[]string{"cloudflare"}, "Cloudflare WARP"},
	{[]string{"warp"}, "Cloudflare WARP"},
	{[]string{"nordvpn"}, "NordVPN"},
	{[]string{"expressvpn"}, "ExpressVPN"},
	{[]string{"surfshark"}, "Surfshark"},
	{[]string{"protonvpn", "proton ag"}, "ProtonVPN"},
	{[]string{"mullvad"}, "Mullvad"},
	{[]string{"private internet access", "privateinternetaccess"}, "PIA"},
	{[]string{"ipvanish"}, "IPVanish"},
	{[]string{"cyberghost"}, "CyberGhost"},
	{[]string{"hotspot shield", "anchorfree"}, "Hotspot Shield"},
	{[]string{"tunnelbear"}, "TunnelBear"},
	{[]string{"windscribe"}, "Windscribe"},
	{[]string{"hide.me"}, "Hide.me"},
	{[]string{"psiphon"}, "Psiphon"},
	{[]string{"opera vpn", "opera software"}, "Opera VPN"},
	{[]string{"dziennik"}, "Dziennik VPN"},
	{[]string{"digitalocean"}, "DigitalOcean (cloud)"},
	{[]string{"linode", "akamai connected"}, "Linode (cloud)"},
	{[]string{"vultr", "choopa"}, "Vultr (cloud)"},
	{[]string{"hetzner"}, "Hetzner (cloud)"},
	{[]string{"ovh"}, "OVH (cloud)"},
	{[]string{"amazon", "aws"}, "AWS (cloud)"},
	{[]string{"google cloud", "google llc"}, "Google Cloud"},
	{[]string{"microsoft azure", "microsoft corporation"}, "Azure (cloud)"},
	{[]string{"alibaba"}, "Alibaba Cloud"},
	{[]string{"tencent"}, "Tencent Cloud"},
}

// VPNProvider names the VPN or cloud egress behind an IP, or "" when the names
// look like an ordinary consumer ISP.
func VPNProvider(names ...string) string {
	for _, raw := range names {
		name := strings.ToLower(strings.TrimSpace(raw))
		if name == "" {
			continue
		}
		for _, entry := range vpnIndicators {
			for _, needle := range entry.Needles {
				if strings.Contains(name, needle) {
					return entry.Label
				}
			}
		}
	}
	return ""
}

// VPNReport renders the VPN/Proxy line, preferring a named provider over the bare
// database flag and over the WebRTC comparison.
//
// The comparison alone is not enough: a full-tunnel VPN makes the WebRTC address
// match the connecting address, so "IPs are equal" would wrongly read as clean.
func VPNReport(databaseFlagged bool, isp, org, asn, publicIP, clientIP string) string {
	if provider := VPNProvider(isp, org, asn); provider != "" {
		return "พบ · " + provider
	}
	if databaseFlagged {
		return "พบ (ฐานข้อมูล IP ระบุ)"
	}
	if publicIP != "" && clientIP != "" && publicIP == clientIP {
		return "ไม่พบ (WebRTC IP ตรงกัน)"
	}
	if publicIP != "" && clientIP != "" && publicIP != clientIP {
		return "พบ · WebRTC ไม่ตรงกับ IP ขาเข้า"
	}
	return "ไม่พบ"
}

// LocationConflict reports a likely VPN when the GPS fix and the IP city are far
// apart. It returns "" when either side is missing or they agree closely enough.
//
// A 50 km threshold catches country-level or city-level mismatches (Bangkok vs
// Phuket is about 690 km) while tolerating the normal error of IP geolocation,
// which is accurate to a city at best.
func LocationConflict(gpsLat, gpsLng float64, ipLat, ipLng float64) string {
	if gpsLat == 0 && gpsLng == 0 {
		return ""
	}
	if ipLat == 0 && ipLng == 0 {
		return ""
	}
	km := haversineKm(gpsLat, gpsLng, ipLat, ipLng)
	if km < 50 {
		return ""
	}
	return "ตำแหน่ง GPS กับเมืองจาก IP ห่างกันประมาณ " + formatKm(km) + " กม. — อาจใช้ VPN"
}

// haversineKm is the great-circle distance between two points.
func haversineKm(lat1, lng1, lat2, lng2 float64) float64 {
	const earthKm = 6371.0
	toRad := func(d float64) float64 { return d * 3.141592653589793 / 180 }

	dLat := toRad(lat2 - lat1)
	dLng := toRad(lng2 - lng1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * earthKm * math.Asin(math.Sqrt(a))
}

// formatKm keeps the number short enough for a chat message.
func formatKm(km float64) string {
	if km >= 100 {
		return strconv.Itoa(int(km/10) * 10)
	}
	return strconv.Itoa(int(km))
}
