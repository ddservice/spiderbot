// Command richmenu creates a LINE rich menu from deploy/richmenu.json, uploads
// the matching image and sets it as the default menu for every follower.
//
//	LINE_ACCESS_TOKEN=xxx go run ./cmd/richmenu -dry-run
//	LINE_ACCESS_TOKEN=xxx go run ./cmd/richmenu
//	LINE_ACCESS_TOKEN=xxx go run ./cmd/richmenu -list
//
// Docs: https://developers.line.biz/en/reference/messaging-api/#rich-menu
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const (
	requiredWidth  = 2500
	requiredHeight = 1686
	maxAreas       = 20
)

type bounds struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

type action struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
	URI  string `json:"uri,omitempty"`
}

type area struct {
	Bounds bounds `json:"bounds"`
	Action action `json:"action"`
}

type size struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type menu struct {
	Size        size   `json:"size"`
	Selected    bool   `json:"selected"`
	Name        string `json:"name"`
	ChatBarText string `json:"chatBarText"`
	Areas       []area `json:"areas"`
}

var validActionTypes = map[string]bool{
	"message": true, "uri": true, "postback": true, "richmenuswitch": true, "datetimepicker": true,
}

// validateMenu catches the mistakes LINE would reject with an opaque 400, plus
// the ones it would happily accept but render wrong (areas outside the canvas).
func validateMenu(m *menu) error {
	if m.Size.Width != requiredWidth || m.Size.Height != requiredHeight {
		return fmt.Errorf("size must be %dx%d, got %dx%d",
			requiredWidth, requiredHeight, m.Size.Width, m.Size.Height)
	}
	if len(m.Areas) == 0 || len(m.Areas) > maxAreas {
		return fmt.Errorf("areas must be 1..%d, got %d", maxAreas, len(m.Areas))
	}
	if m.Name == "" {
		return errors.New("name is required")
	}

	for i, a := range m.Areas {
		if a.Bounds.Width <= 0 || a.Bounds.Height <= 0 {
			return fmt.Errorf("area %d: width/height must be positive", i+1)
		}
		if a.Bounds.X < 0 || a.Bounds.Y < 0 ||
			a.Bounds.X+a.Bounds.Width > m.Size.Width ||
			a.Bounds.Y+a.Bounds.Height > m.Size.Height {
			return fmt.Errorf("area %d: bounds exceed canvas", i+1)
		}
		if !validActionTypes[a.Action.Type] {
			return fmt.Errorf("area %d: unsupported action type %q", i+1, a.Action.Type)
		}
		switch a.Action.Type {
		case "message":
			if a.Action.Text == "" {
				return fmt.Errorf("area %d: message action needs text", i+1)
			}
		case "uri":
			if a.Action.URI == "" {
				return fmt.Errorf("area %d: uri action needs uri", i+1)
			}
		}
	}
	return nil
}

type client struct {
	token string
	http  *http.Client
	api   string
	data  string
}

func newClient(token string) *client {
	return &client{
		token: token,
		http:  &http.Client{Timeout: 30 * time.Second},
		api:   "https://api.line.me",
		data:  "https://api-data.line.me",
	}
}

func (c *client) do(method, url string, body io.Reader, contentType string) ([]byte, int, error) {
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return raw, resp.StatusCode, fmt.Errorf("%s %s -> %d: %s", method, url, resp.StatusCode, string(raw))
	}
	return raw, resp.StatusCode, nil
}

func (c *client) createRichMenu(m *menu) (string, error) {
	payload, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	raw, _, err := c.do(http.MethodPost, c.api+"/v2/bot/richmenu", bytes.NewReader(payload), "application/json")
	if err != nil {
		return "", err
	}
	var out struct {
		RichMenuID string `json:"richMenuId"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || out.RichMenuID == "" {
		return "", fmt.Errorf("unexpected create response: %s", string(raw))
	}
	return out.RichMenuID, nil
}

func (c *client) uploadImage(menuID, path string) error {
	img, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read image: %w", err)
	}
	contentType := "image/jpeg"
	if len(img) > 8 && img[0] == 0x89 && img[1] == 'P' {
		contentType = "image/png"
	}
	_, _, err = c.do(http.MethodPost, c.data+"/v2/bot/richmenu/"+menuID+"/content", bytes.NewReader(img), contentType)
	return err
}

func (c *client) setDefault(menuID string) error {
	_, _, err := c.do(http.MethodPost, c.api+"/v2/bot/user/all/richmenu/"+menuID, bytes.NewReader([]byte("{}")), "application/json")
	return err
}

func (c *client) list() error {
	raw, _, err := c.do(http.MethodGet, c.api+"/v2/bot/richmenu/list", nil, "")
	if err != nil {
		return err
	}
	var out struct {
		RichMenus []struct {
			RichMenuID  string `json:"richMenuId"`
			Name        string `json:"name"`
			ChatBarText string `json:"chatBarText"`
		} `json:"richmenus"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return fmt.Errorf("unexpected list response: %s", string(raw))
	}
	if len(out.RichMenus) == 0 {
		fmt.Println("no rich menus on this channel yet")
		return nil
	}
	for _, r := range out.RichMenus {
		fmt.Printf("%s  %-24s %s\n", r.RichMenuID, r.Name, r.ChatBarText)
	}
	return nil
}

func main() {
	menuPath := flag.String("menu", "deploy/richmenu.json", "rich menu definition")
	imagePath := flag.String("image", "deploy/richmenu.jpg", "2500x1686 image")
	dryRun := flag.Bool("dry-run", false, "validate and print the plan without calling LINE")
	list := flag.Bool("list", false, "list existing rich menus")
	token := flag.String("token", os.Getenv("LINE_ACCESS_TOKEN"), "channel access token (default $LINE_ACCESS_TOKEN)")
	flag.Parse()

	if *token == "" {
		fmt.Fprintln(os.Stderr, "missing LINE_ACCESS_TOKEN (env or -token)")
		os.Exit(2)
	}
	c := newClient(*token)

	if *list {
		if err := c.list(); err != nil {
			fmt.Fprintln(os.Stderr, "list failed:", err)
			os.Exit(1)
		}
		return
	}

	raw, err := os.ReadFile(*menuPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "read menu:", err)
		os.Exit(1)
	}
	var m menu
	if err := json.Unmarshal(raw, &m); err != nil {
		fmt.Fprintln(os.Stderr, "parse menu:", err)
		os.Exit(1)
	}
	if err := validateMenu(&m); err != nil {
		fmt.Fprintln(os.Stderr, "invalid menu:", err)
		os.Exit(1)
	}
	if _, err := os.Stat(*imagePath); err != nil {
		fmt.Fprintln(os.Stderr, "image not found:", err)
		os.Exit(1)
	}

	if *dryRun {
		fmt.Printf("menu OK: %s (%dx%d, %d areas)\n", m.Name, m.Size.Width, m.Size.Height, len(m.Areas))
		fmt.Println("would create -> upload", *imagePath, "-> set as default")
		return
	}

	fmt.Println("1/3 creating rich menu object...")
	id, err := c.createRichMenu(&m)
	if err != nil {
		fmt.Fprintln(os.Stderr, "create failed:", err)
		os.Exit(1)
	}
	fmt.Println("    richMenuId:", id)

	fmt.Println("2/3 uploading image...")
	if err := c.uploadImage(id, *imagePath); err != nil {
		fmt.Fprintln(os.Stderr, "image upload failed:", err)
		os.Exit(1)
	}

	fmt.Println("3/3 setting as default for all followers...")
	if err := c.setDefault(id); err != nil {
		fmt.Fprintln(os.Stderr, "set default failed:", err)
		os.Exit(1)
	}

	fmt.Println("done — rich menu is live")
}
