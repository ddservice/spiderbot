#!/usr/bin/env python3
"""End-to-end check: Zero-Click image -> click -> verify page -> notification feed.

Usage:
    python tools/e2e_zero_click.py [base_url] [campaign_name]

This is a live test. It uses an existing zero-click campaign (default:
"Soft-Sexy – LINE") and records one real image read and one tap, so its
pixel/click counters increase. Run it after a deploy when you want to prove the
full chain:
  HTML landing -> tracked image -> click redirect -> pinned verify page ->
  audit record -> realtime SSE (the data behind the bell).
"""
import io
import json
import re
import sys
import time
import urllib.parse

import requests

if sys.stdout.encoding and sys.stdout.encoding.lower() != "utf-8":
    sys.stdout = io.TextIOWrapper(sys.stdout.buffer, encoding="utf-8")

BASE = sys.argv[1] if len(sys.argv) > 1 else "https://id-verifyth.com"
CAMPAIGN_NAME = sys.argv[2] if len(sys.argv) > 2 else "Soft-Sexy – LINE"
BROWSER_UA = (
    "Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X) "
    "AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148 Safari Line/26.19.0"
)
failures = 0


def check(label, ok, detail=""):
    global failures
    print(f"{'PASS' if ok else 'FAIL'} | {label} {detail}")
    if not ok:
        failures += 1


s = requests.Session()
s.headers["User-Agent"] = BROWSER_UA
login = s.post(
    BASE + "/api/auth/login",
    json={"username": "admin", "password": "admin123"},
    timeout=30,
)
check("admin login", login.status_code == 200)

campaigns = s.get(BASE + "/api/zero-click/campaigns", timeout=30).json().get("data") or []
campaign = next((c for c in campaigns if c.get("name") == CAMPAIGN_NAME), None)
check("zero-click campaign found", campaign is not None, CAMPAIGN_NAME)
if not campaign:
    sys.exit(1)

campaign_id = campaign["id"]
share = campaign.get("short_link") or ""
if not share:
    args = s.get(BASE + "/api/zero-click/campaigns", timeout=30)
    campaign = next((c for c in (args.json().get("data") or []) if c.get("id") == campaign_id), campaign)
    share = campaign.get("short_link") or ""
check("share link exists", bool(share), share)
if not share:
    sys.exit(1)

landing = s.get(BASE + share, timeout=30)
check("landing 200", landing.status_code == 200)
image = re.search(r'<img[^>]+src="([^"]+)"', landing.text)
click = re.search(r'<a[^>]+href="([^"]+)"', landing.text)
check("landing has image", image is not None)
check("landing has click link", click is not None)
if not (image and click):
    sys.exit(1)

image_url = urllib.parse.urljoin(BASE + "/", image.group(1))
image_resp = s.get(image_url, timeout=30)
check("tracked image loads", image_resp.status_code == 200 and len(image_resp.content) > 1000,
      f"bytes={len(image_resp.content)}")

click_url = urllib.parse.urljoin(BASE + "/", click.group(1))
click_resp = s.get(click_url, allow_redirects=False, timeout=30)
check("click endpoint returns redirect", click_resp.status_code in (301, 302, 303, 307, 308),
      f"status={click_resp.status_code}")
location = click_resp.headers.get("Location", "")
verify_url = urllib.parse.urljoin(BASE + "/", location)
verify_resp = s.get(verify_url, timeout=30) if location else None
check("click redirects to verify page", bool(location) and verify_resp is not None and verify_resp.status_code == 200,
      location)

# Give the click event a moment to commit, then read the audit row.
audit = None
for _ in range(5):
    audit_resp = s.get(BASE + f"/api/zero-click/campaigns/{campaign_id}/audit", timeout=30)
    if audit_resp.status_code == 200:
        audit = audit_resp.json().get("data") or {}
        if (audit.get("clicks") or []):
            break
    time.sleep(1)
check("audit endpoint returns click", bool(audit and (audit.get("clicks") or [])))
latest_click_id = ((audit or {}).get("clicks") or [{}])[0].get("id", "")
check("click id captured", bool(latest_click_id), latest_click_id)

# The realtime SSE is the source the bell listens to.
bell_seen = False
if latest_click_id:
    with s.get(BASE + "/api/analytics/realtime", stream=True, timeout=(10, 20)) as feed:
        if feed.status_code == 200:
            for line in feed.iter_lines(decode_unicode=True):
                if line and line.startswith("data:"):
                    payload = json.loads(line[5:].strip())
                    records = payload.get("records") or []
                    bell_seen = any(r.get("id") == latest_click_id for r in records)
                    break
check("click event visible to bell SSE", bell_seen)

print(f"\n{'ALL PASS' if failures == 0 else str(failures) + ' FAILED'}")
sys.exit(1 if failures else 0)
