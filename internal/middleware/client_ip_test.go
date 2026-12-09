package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestClientIP(t *testing.T) {
	app := fiber.New()
	app.Get("/ip", func(c fiber.Ctx) error {
		return c.SendString(ClientIP(c))
	})

	cases := []struct {
		name    string
		headers map[string]string
		want    string
	}{
		{
			name:    "cloudflare header wins",
			headers: map[string]string{"CF-Connecting-IP": "203.0.113.7", "X-Real-IP": "10.0.0.2"},
			want:    "203.0.113.7",
		},
		{
			name:    "x-real-ip used by nginx",
			headers: map[string]string{"X-Real-IP": "198.51.100.9"},
			want:    "198.51.100.9",
		},
		{
			name:    "first x-forwarded-for hop",
			headers: map[string]string{"X-Forwarded-For": "198.51.100.23, 10.0.0.1, 172.16.0.1"},
			want:    "198.51.100.23",
		},
		{
			name:    "ipv4-mapped ipv6 is unwrapped",
			headers: map[string]string{"X-Real-IP": "::ffff:192.0.2.55"},
			want:    "192.0.2.55",
		},
		{
			name:    "port is stripped",
			headers: map[string]string{"X-Real-IP": "192.0.2.44:5555"},
			want:    "192.0.2.44",
		},
		{
			name:    "falls back to socket address",
			headers: map[string]string{},
			want:    "0.0.0.0",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/ip", nil)
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			defer resp.Body.Close()

			buf := make([]byte, 64)
			n, _ := resp.Body.Read(buf)
			got := string(buf[:n])
			if got != tc.want {
				t.Fatalf("ClientIP() = %q, want %q", got, tc.want)
			}
		})
	}
}
