package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

// TestClientPortReadsTheForwardedHeader covers the normal case: nginx forwards
// $remote_port and the handler stores it.
func TestClientPortReadsTheForwardedHeader(t *testing.T) {
	app := fiber.New()
	app.Get("/x", func(c fiber.Ctx) error {
		return c.SendString(itoa(ClientPort(c)))
	})

	req := httptest.NewRequest("GET", "/x", nil)
	req.Header.Set("X-Client-Port", "51234")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if got := readBody(t, resp.Body); got != "51234" {
		t.Fatalf("ClientPort = %q, want 51234", got)
	}
}

// TestClientPortRejectsNonsense keeps a forged or broken header from being stored
// as evidence. A port outside 1..65535 is not a port.
func TestClientPortRejectsNonsense(t *testing.T) {
	cases := []string{"", "abc", "0", "-1", "70000", "12.5", "  ", "999999999"}
	for _, raw := range cases {
		app := fiber.New()
		app.Get("/x", func(c fiber.Ctx) error {
			return c.SendString(itoa(ClientPort(c)))
		})
		req := httptest.NewRequest("GET", "/x", nil)
		if raw != "" {
			req.Header.Set("X-Client-Port", raw)
		}
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("request for %q: %v", raw, err)
		}
		if got := readBody(t, resp.Body); got != "0" {
			t.Fatalf("ClientPort(%q) = %q, want 0", raw, got)
		}
	}
}

// TestClientPortAcceptsTrimmedValue handles a proxy that pads the header.
func TestClientPortAcceptsTrimmedValue(t *testing.T) {
	app := fiber.New()
	app.Get("/x", func(c fiber.Ctx) error {
		return c.SendString(itoa(ClientPort(c)))
	})
	req := httptest.NewRequest("GET", "/x", nil)
	req.Header.Set("X-Client-Port", "  443  ")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if got := readBody(t, resp.Body); got != "443" {
		t.Fatalf("ClientPort = %q, want 443", got)
	}
}

// TestClientPortFallsBackToAlternateHeader covers a proxy that names it differently.
func TestClientPortFallsBackToAlternateHeader(t *testing.T) {
	app := fiber.New()
	app.Get("/x", func(c fiber.Ctx) error {
		return c.SendString(itoa(ClientPort(c)))
	})
	req := httptest.NewRequest("GET", "/x", nil)
	req.Header.Set("X-Source-Port", "34567")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if got := readBody(t, resp.Body); got != "34567" {
		t.Fatalf("ClientPort = %q, want 34567", got)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}

func readBody(t *testing.T, r interface{ Read([]byte) (int, error) }) string {
	t.Helper()
	buf := make([]byte, 64)
	n, _ := r.Read(buf)
	return string(buf[:n])
}
