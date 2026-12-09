package middleware

import (
	"net"
	"strings"

	"github.com/gofiber/fiber/v3"
)

// ClientIP resolves the real client address behind a reverse proxy.
//
// Order of preference:
//  1. CF-Connecting-IP   (Cloudflare)
//  2. X-Real-IP          (nginx `proxy_set_header X-Real-IP`)
//  3. X-Forwarded-For    (left-most entry = original client)
//  4. socket peer address
//
// Without this, every record captured through nginx is stored as 127.0.0.1.
func ClientIP(c fiber.Ctx) string {
	for _, header := range []string{"CF-Connecting-IP", "X-Real-IP", "True-Client-IP"} {
		if ip := normalizeIP(c.Get(header)); ip != "" {
			return ip
		}
	}

	if xff := c.Get("X-Forwarded-For"); xff != "" {
		// A chain Nginx -> Cloudflare may append several hops; the first
		// non-empty entry is the originating client.
		for _, part := range strings.Split(xff, ",") {
			if ip := normalizeIP(part); ip != "" {
				return ip
			}
		}
	}

	return normalizeIP(c.IP())
}

// normalizeIP trims whitespace/ports and unwraps IPv4-mapped IPv6 addresses.
func normalizeIP(raw string) string {
	ip := strings.TrimSpace(raw)
	if ip == "" {
		return ""
	}
	// Drop an optional port ("1.2.3.4:5678", "[::1]:80").
	if host, _, err := net.SplitHostPort(ip); err == nil {
		ip = host
	}
	ip = strings.Trim(ip, "[]")
	if parsed := net.ParseIP(ip); parsed != nil {
		if v4 := parsed.To4(); v4 != nil {
			return v4.String()
		}
		return parsed.String()
	}
	return ip
}

// AuditRequestIP is kept as an alias so handlers can read the IP the same way
// they read other request metadata.
func AuditRequestIP(c fiber.Ctx) string {
	return ClientIP(c)
}
