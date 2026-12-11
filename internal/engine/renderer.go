package engine

import (
	"embed"
	"encoding/json"
	"fmt"
	"html"
	"strings"
)

// captureJS is the client collection layer. Keeping it in a real .js file means
// it can be linted and syntax-checked (node --check) instead of living as an
// unreadable Go string literal.
//
//go:embed capture.js
var captureFiles embed.FS

const captureAsset = "capture.js"

// Renderer คือเครื่องยนต์ที่ใช้จัดการ Dynamic Template
type Renderer struct {
	capture string
}

// NewRenderer สร้าง instance ใหม่ของ Renderer
func NewRenderer() *Renderer {
	js, err := captureFiles.ReadFile(captureAsset)
	if err != nil {
		// A missing asset is a build mistake, not a runtime condition: fail
		// loudly at construction instead of silently rendering uncollected pages.
		panic("engine: capture.js is missing from the embedded assets: " + err.Error())
	}
	return &Renderer{capture: string(js)}
}

// Render คือฟังก์ชันหลักที่ทำหน้าที่จัดการ Dynamic Template
// มันจะทำหน้าที่: 1. แทนที่ตัวแปร 2. ฉีด Meta Tags 3. ฉีด Script (GPS/Camera/Pixel)
func (r *Renderer) Render(html string, data map[string]interface{}, meta map[string]string) string {
	// 1. แทนที่ตัวแปร {{variable}} และ %variable%
	rendered := r.replaceVariables(html, data)

	// 2. ฉีด Meta Tags เข้าไปใน <head>
	rendered = r.injectMetaTags(rendered, meta)

	// 3. ฉีด Scripts (GPS, Camera, Pixel) — ต้องรู้ cid และ redirect_url
	//    เพื่อส่งข้อมูลกลับSERVERให้ถูกแคมเปญ
	cid, _ := data["cid"].(string)
	redirectURL, _ := data["redirect_url"].(string)
	rendered = r.injectScripts(rendered, cid, redirectURL)

	return rendered
}

// replaceVariables ทำหน้าที่เปลี่ยน {{key}} และ %key% เป็นค่าจริง (String replacement)
func (r *Renderer) replaceVariables(html string, data map[string]interface{}) string {
	result := html
	for k, v := range data {
		placeholder := "{{" + k + "}}"
		altPlaceholder := "%" + k + "%"
		var valueStr string

		// แปลงค่าใน map ให้เป็น string เพื่อการแทนที่
		switch val := v.(type) {
		case string:
			valueStr = val
		case float64:
			valueStr = fmt.Sprintf("%v", val)
		case int:
			valueStr = fmt.Sprintf("%d", val)
		case bool:
			valueStr = fmt.Sprintf("%t", val)
		default:
			valueStr = fmt.Sprintf("%v", v)
		}
		result = strings.ReplaceAll(result, placeholder, valueStr)
		result = strings.ReplaceAll(result, altPlaceholder, valueStr)
	}
	return result
}

// injectMetaTags จัดการเรื่อง OG Tags (Open Graph) สำหรับ Social Media
func (r *Renderer) injectMetaTags(doc string, meta map[string]string) string {
	var metaTags []string
	for k, v := range meta {
		// Escape防止破 tag เมื่อค่ามี Quote/ampersand
		escaped := html.EscapeString(v)
		metaTags = append(metaTags, fmt.Sprintf("<meta property=\"og:%s\" content=\"%s\">", k, escaped))
	}

	if len(metaTags) == 0 {
		return doc
	}

	metaContent := "\n" + strings.Join(metaTags, "\n")
	if strings.Contains(doc, "</head>") {
		return strings.Replace(doc, "</head>", metaContent+"</head>", 1)
	}
	// Fallback: template ไม่มี </head> (อาจเป็น fragment) — เติม <head> ให้
	// OG tags ทำงานกับ LINE/Facebook preview
	if strings.Contains(strings.ToLower(doc), "<body") {
		return strings.Replace(doc, "<body", "<head><meta charset=\"utf-8\">"+metaContent+"\n</head><body", 1)
	}
	return metaContent + "\n" + doc
}

// injectScripts ฉีด client collection layer เข้าไปก่อนปิด </body>
//
// cid และ redirectURL ถูกส่งเข้าไปเป็นค่าจริง (JSON-escaped) เพื่อให้สคริปต์
// ส่งข้อมูลกลับผูกกับแคมเปญถูกต้อง และ redirect ไปเว็บจริงหลังเก็บข้อมูลเสร็จ
// สคริปต์เองอยู่ใน capture.js (embed) เพื่อให้ตรวจสอบ/แก้ไขได้ง่าย
func (r *Renderer) injectScripts(doc string, cid string, redirectURL string) string {
	cidJSON, err := json.Marshal(cid)
	if err != nil {
		cidJSON = []byte(`""`)
	}
	redirJSON, err := json.Marshal(redirectURL)
	if err != nil {
		redirJSON = []byte(`""`)
	}

	// Replace the placeholders once, in the asset, not in the whole document:
	// a template that happens to contain __CID__ must not be rewritten.
	script := r.capture
	script = strings.ReplaceAll(script, "__CID__", string(cidJSON))
	script = strings.ReplaceAll(script, "__REDIRECT__", string(redirJSON))

	wrapped := "<script>\n" + script + "\n</script>\n"

	if strings.Contains(doc, "</body>") {
		return strings.Replace(doc, "</body>", wrapped+"</body>", 1)
	}
	// Fallback: template fragment ไม่มี </body> — ต่อท้ายเอกสาร
	return doc + wrapped
}
