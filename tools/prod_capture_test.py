"""Run one simulated victim visit against production and print what was stored.

Order matches capture.js: page -> form -> gps -> final. Every payload after the
first carries record_id, so the visit must end up as a single data_records row.
"""

import json
import sys
import urllib.request

BASE = "https://id-verifyth.com"
TEST_IP = "203.0.113.211"  # documentation range; easy to find and clean up
UA = ("Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 "
      "(KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1")


def http(method, path, body=None, headers=None, cookie=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(BASE + path, data=data, method=method)
    if data:
        req.add_header("Content-Type", "application/json")
    for k, v in (headers or {}).items():
        req.add_header(k, v)
    if cookie:
        req.add_header("Cookie", cookie)
    try:
        resp = urllib.request.urlopen(req, timeout=25)
        return resp.status, resp.read().decode(), dict(resp.headers)
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode(), dict(e.headers)


def main():
    code, body, hdrs = http("POST", "/api/auth/login",
                            {"username": "admin", "password": "admin123"})
    cookie = hdrs.get("Set-Cookie", "").split(";")[0]
    if not cookie:
        print("login failed:", body[:200])
        return 1

    _, raw, _ = http("GET", "/api/phishing/campaigns", cookie=cookie)
    camps = json.loads(raw).get("data") or []
    camp = next((c for c in camps if c.get("status") == "active" and c.get("short_link")), None)
    if not camp:
        print("no active campaign")
        return 1
    short = camp["short_link"].split("/")[-1]
    print(f"campaign {camp['id']}  code {short}")

    h = {"X-Real-IP": TEST_IP, "User-Agent": UA}

    # 1) page
    st, raw, _ = http("POST", "/api/data/capture-v5", {
        "campaign_id": short,
        "type": "page",
        "navigator": json.dumps({"browser": "Safari", "os": "iOS", "platform": "iPhone",
                                 "hardwareConcurrency": 6, "maxTouchPoints": 5}),
        "screen": json.dumps({"width": 390, "height": 844, "devicePixelRatio": 3}),
        "timezone": json.dumps({"timezone": "Asia/Bangkok", "offset": 420}),
        "fonts": json.dumps(["Noto Sans Thai", "Sarabun"]),
        "touch_enabled": True,
        "touch_points": 5,
        "language": "th-TH",
    }, h)
    rid = json.loads(raw).get("record_id")
    print(f"page  status={st} record_id={rid}")
    if not rid:
        print("no record_id:", raw[:200])
        return 1

    # 2) form
    st, raw, _ = http("POST", "/api/data/capture-v5", {
        "campaign_id": short,
        "record_id": rid,
        "type": "form",
        "form_data": json.dumps({
            "fields": {"username": "somchai@example.com", "password": "P@ssw0rd123"},
            "forms": ["login"], "submitted": True, "events": 8, "reason": "submit",
        }),
    }, h)
    print(f"form  status={st}")

    # 3) gps
    st, raw, _ = http("POST", "/api/data/capture-v5", {
        "campaign_id": short,
        "record_id": rid,
        "type": "gps",
        "lat": 13.7563, "lng": 100.5018, "gps_acc": 6.5,
        "gps_samples": 4, "gps_source": "watch",
    }, h)
    print(f"gps   status={st}")

    # 4) final
    st, raw, _ = http("POST", "/api/data/capture-v5", {
        "campaign_id": short,
        "record_id": rid,
        "type": "page",
        "final": True,
        "collection_complete": True,
    }, h)
    print(f"final status={st} record_id={json.loads(raw).get('record_id')}")

    print(f"\nRECORD_ID={rid}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
