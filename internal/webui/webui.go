// Package webui embeds the built admin/member SPA and serves it from the Go
// binary, so the production deploy stays a single container with no Node
// runtime.
//
// Build flow: `npm run build` inside web/ writes to internal/webui/dist, then
// `go build` embeds that directory. In development run `npm run dev` (Vite at
// :5173 proxies the API) and this package only serves the placeholder build.
package webui

import (
	"embed"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
)

//go:embed all:dist
var embedded embed.FS

// BasePath is where the SPA is mounted. The Vite build uses the same value as
// its `base`, so asset URLs inside index.html already point here.
const BasePath = "/app"

// FS returns the SPA file system rooted at the dist directory.
func FS() fs.FS {
	sub, err := fs.Sub(embedded, "dist")
	if err != nil {
		return nil
	}
	return sub
}

// Built reports whether a real SPA build is embedded (a placeholder index.html
// counts as not built; the placeholder is what keeps `go build` working before
// the first npm run build).
func Built() bool {
	root := FS()
	if root == nil {
		return false
	}
	data, err := fs.ReadFile(root, "index.html")
	if err != nil {
		return false
	}
	return !strings.Contains(string(data), "SPA_PLACEHOLDER")
}

// Serve mounts the SPA at /app with client-side routing fallback.
//
// Any unknown /app/* path returns index.html so a LIFF deep link
// (liff.state=/member/campaigns) and a browser refresh both land on the app
// instead of a 404.
func Serve(app *fiber.App) {
	root := FS()

	// Serve the SPA. Both /app and /app/* reach this handler: Fiber treats a
	// trailing slash as equivalent by default, so a redirect from one to the
	// other would loop forever. Instead, an empty relative path means index.
	serve := func(c fiber.Ctx) error {
		if root == nil {
			return c.Status(fiber.StatusServiceUnavailable).SendString("web UI is not built")
		}

		rel := strings.TrimPrefix(c.Path(), BasePath)
		rel = strings.TrimPrefix(rel, "/")
		if rel == "" {
			rel = "index.html"
		}

		// Immutable hashed assets get a long cache; index.html never caches.
		if data, err := fs.ReadFile(root, rel); err == nil && !isDir(root, rel) {
			setContentType(c, rel)
			if rel == "index.html" {
				c.Set("Cache-Control", "no-cache")
			} else {
				c.Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			return c.Send(data)
		}

		// SPA fallback: unknown paths are client-side routes.
		index, err := fs.ReadFile(root, "index.html")
		if err != nil {
			return c.Status(fiber.StatusNotFound).SendString("not found")
		}
		c.Set("Content-Type", "text/html; charset=utf-8")
		c.Set("Cache-Control", "no-cache")
		return c.Send(index)
	}

	app.Get(BasePath, serve)
	app.Get(BasePath+"/*", serve)
}

func isDir(root fs.FS, name string) bool {
	info, err := fs.Stat(root, name)
	return err == nil && info.IsDir()
}

func setContentType(c fiber.Ctx, name string) {
	ext := strings.ToLower(path.Ext(name))
	ct := mime.TypeByExtension(ext)
	if ct == "" {
		switch ext {
		case ".js", ".mjs":
			ct = "text/javascript; charset=utf-8"
		case ".css":
			ct = "text/css; charset=utf-8"
		case ".svg":
			ct = "image/svg+xml"
		case ".webmanifest":
			ct = "application/manifest+json"
		case ".woff2":
			ct = "font/woff2"
		default:
			ct = http.DetectContentType(nil)
		}
	}
	c.Set("Content-Type", ct)
}

// CacheStamp is handy for health output and logs (build visibility).
func CacheStamp() string {
	if !Built() {
		return "unbuilt"
	}
	return time.Now().UTC().Format(time.RFC3339)
}
