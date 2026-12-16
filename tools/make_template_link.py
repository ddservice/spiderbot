"""Create a template from an HTML file and a campaign that uses it.

Usage:
    python tools/make_template_link.py <html-file> <slug> <name> [category] [display_url] [redirect_url]

Prints the test link and verifies the rendered page.
"""

import io
import json
import sys
import urllib.error
import urllib.request

if hasattr(sys.stdout, "reconfigure"):
    sys.stdout.reconfigure(encoding="utf-8", errors="replace")

BASE = "https://id-verifyth.com"


def http(method, path, body=None, cookie=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(BASE + path, data=data, method=method)
    if data:
        req.add_header("Content-Type", "application/json")
    if cookie:
        req.add_header("Cookie", cookie)
    try:
        resp = urllib.request.urlopen(req, timeout=30)
        return resp.status, resp.read().decode(), dict(resp.headers)
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode(), dict(e.headers)


def main():
    if len(sys.argv) < 4:
        print(__doc__)
        return 2

    html_file, slug, name = sys.argv[1], sys.argv[2], sys.argv[3]
    category = sys.argv[4] if len(sys.argv) > 4 else "bank"
    display_url = sys.argv[5] if len(sys.argv) > 5 else ""
    redirect = sys.argv[6] if len(sys.argv) > 6 else ""

    html = io.open(html_file, encoding="utf-8").read()

    code, body, hdrs = http("POST", "/api/auth/login",
                            {"username": "admin", "password": "admin123"})
    cookie = hdrs.get("Set-Cookie", "").split(";")[0]
    if not cookie:
        print("login failed:", body[:200])
        return 1

    payload = {
        "name": name,
        "slug": slug,
        "category": category,
        "html_body": html,
        "redirect_url": redirect,
        "display_url": display_url,
    }

    # PUT first. It updates every row that carries this slug, so campaigns already pointing at
    # an older row pick up the change; POST would add yet another row and leave the rest stale.
    code, body, _ = http("PUT", f"/api/phishing/templates/{slug}", payload, cookie)
    ok = code == 200 and json.loads(body).get("success")

    # A slug that does not exist yet is the only case that needs a create.
    if not ok:
        code, body, _ = http("POST", "/api/phishing/templates", payload, cookie)
        ok = code == 200 and json.loads(body).get("success")

    print(f"template {'ok' if ok else 'FAILED: ' + body[:200]} ({slug})")
    if not ok:
        return 1

    _, raw, _ = http("GET", "/api/phishing/templates", cookie=cookie)
    tpl = next((t for t in json.loads(raw).get("data", []) if t.get("slug") == slug), None)
    if not tpl:
        print("template not found")
        return 1

    _, raw, _ = http("GET", "/api/phishing/targets", cookie=cookie)
    targets = json.loads(raw).get("data") or []
    if not targets:
        print("no targets")
        return 1

    code, body, _ = http("POST", "/api/phishing/campaigns", {
        "name": name,
        "target_id": targets[0]["id"],
        "template_id": tpl["id"],
    }, cookie)
    result = json.loads(body)
    if not result.get("success"):
        print("campaign failed:", body[:200])
        return 1

    short = (result.get("data") or {}).get("short_link", "")
    print(f"\nLINK: {BASE}{short}\n")

    code, page, _ = http("GET", short)
    checks = {
        "status 200": code == 200,
        "not fallback": len(page) > 5000,
        "capture script": "/api/v1/events" in page or "/api/data/capture-v5" in page,
        "no placeholders": "{{" not in page and "%display_url%" not in page
        and "%redirect%" not in page and "%cid%" not in page,
        "video in dom": '<video' in page,
        "getUserMedia": "getUserMedia" in page,
    }
    if display_url:
        checks["display url"] = display_url in page
    if redirect:
        checks["redirect"] = redirect in page

    print(f"page: {len(page)} bytes")
    for k, v in checks.items():
        print(f"  {'PASS' if v else 'FAIL'}  {k}")
    return 0 if all(checks.values()) else 1


if __name__ == "__main__":
    sys.exit(main())
