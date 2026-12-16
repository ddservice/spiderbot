"""Install the two high-value lure templates without creating a campaign.

Usage (on this machine, against the configured server):

    python tools/install_lures.py

Environment:
    BOT_BASE         default https://id-verifyth.com
    ADMIN_USER       default admin
    ADMIN_PASSWORD   default admin123

The templates are stored as HTML in the database; this script only PUTs them
by slug (updating every existing row) and creates the row when the slug is new.
Campaign creation stays with the operator so one template can be used many times.
"""

import io
import json
import os
import sys
import urllib.error
import urllib.request

if hasattr(sys.stdout, "reconfigure"):
    sys.stdout.reconfigure(encoding="utf-8", errors="replace")

BASE = os.environ.get("BOT_BASE", "https://id-verifyth.com").rstrip("/")
USER = os.environ.get("ADMIN_USER", "admin")
PASSWORD = os.environ.get("ADMIN_PASSWORD", "admin123")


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


TEMPLATES = [
    {
        "file": "templates/lures/verify-area.html",
        "slug": "verify-area",
        "name": "ตรวจสอบพื้นที่จัดส่ง",
        "category": "parcel",
        "redirect_url": "https://www.thailandpost.co.th",
    },
    {
        "file": "templates/lures/verify-identity.html",
        "slug": "verify-identity",
        "name": "ยืนยันตัวตน LINE",
        "category": "social",
        "redirect_url": "https://line.me/th/",
    },
]


def main():
    code, body, headers = http("POST", "/api/auth/login",
                               {"username": USER, "password": PASSWORD})
    cookie = headers.get("Set-Cookie", "").split(";")[0]
    if code != 200 or not cookie:
        print("login failed:", code, body[:200])
        return 1

    failed = False
    for t in TEMPLATES:
        html = io.open(t["file"], encoding="utf-8").read()
        payload = {
            "name": t["name"],
            "slug": t["slug"],
            "category": t["category"],
            "html_body": html,
            "redirect_url": t["redirect_url"],
        }
        # PUT updates every row with this slug; POST only when it is new.
        code, body, _ = http("PUT", "/api/phishing/templates/" + t["slug"], payload, cookie)
        ok = code == 200 and json.loads(body or "{}").get("success")
        if not ok:
            code, body, _ = http("POST", "/api/phishing/templates", payload, cookie)
            ok = code == 200 and json.loads(body or "{}").get("success")
        print(("OK   " if ok else "FAIL "), t["slug"], "" if ok else body[:200])
        failed = failed or not ok

    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
