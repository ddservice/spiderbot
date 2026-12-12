"""Full system smoke test — defensive version.

Walks every user-facing path in the order an operator uses it and reports PASS/FAIL per
step. Written to survive a malformed response so the rest of the run still reports: the
purpose is to find what is broken, not to stop at the first thing.
"""

import json
import sys
import time
import urllib.error
import urllib.request

BASE = "https://id-verifyth.com"
RESULTS = []


def http(method, path, body=None, cookie=None, timeout=30):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(BASE + path, data=data, method=method)
    if data is not None:
        req.add_header("Content-Type", "application/json")
    if cookie:
        req.add_header("Cookie", cookie)
    try:
        resp = urllib.request.urlopen(req, timeout=timeout)
        return resp.status, resp.read().decode()
    except urllib.error.HTTPError as exc:
        return exc.code, exc.read().decode()
    except Exception as exc:  # noqa: BLE001
        return 0, str(exc)


def as_json(raw):
    """Parse a response, returning {} rather than raising."""
    try:
        parsed = json.loads(raw)
        return parsed if isinstance(parsed, dict) else {}
    except Exception:  # noqa: BLE001
        return {}


def data_of(raw):
    """The data object of an envelope, or {}."""
    out = as_json(raw).get("data")
    return out if isinstance(out, dict) else {}


def data_list(raw):
    out = as_json(raw).get("data")
    return out if isinstance(out, list) else []


def check(name, ok, detail=""):
    RESULTS.append((name, bool(ok), detail))
    print(f"  [{'PASS' if ok else 'FAIL'}] {name}" + (f"  — {detail}" if detail else ""))
    return bool(ok)


def page(url, timeout=20):
    try:
        resp = urllib.request.urlopen(urllib.request.Request(url), timeout=timeout)
        return resp.status, resp.read().decode()
    except Exception:  # noqa: BLE001
        return 0, ""


def section(title):
    print()
    print("=" * 66)
    print(f" {title}")
    print("=" * 66)


section("SECTION 1 — AUTH & SHELL")

cookie = ""
try:
    req = urllib.request.Request(
        BASE + "/api/auth/login",
        data=json.dumps({"username": "admin", "password": "admin123"}).encode(),
        method="POST",
    )
    req.add_header("Content-Type", "application/json")
    resp = urllib.request.urlopen(req, timeout=30)
    cookie = resp.headers.get("Set-Cookie", "").split(";")[0]
    check("login", resp.status == 200 and bool(cookie))
except Exception as exc:  # noqa: BLE001
    check("login", False, str(exc))
    sys.exit(1)

for path in ["/health", "/app/admin/dashboard", "/app/admin/hits", "/app/admin/zero-click",
             "/app/admin/templates", "/app/admin/templates/import", "/app/admin/devices",
             "/app/admin/analytics", "/app/admin/media"]:
    st, _ = page(BASE + path)
    check(f"page {path}", st == 200, f"http={st}")

section("SECTION 2 — PHISHING: templates & campaigns")

st, raw = http("GET", "/api/phishing/templates", cookie=cookie)
templates = data_list(raw)
check("list templates", st == 200 and len(templates) > 0, f"{len(templates)} rows")

by_cat = {}
for t in templates:
    if isinstance(t, dict):
        by_cat.setdefault(t.get("category"), []).append(t)
bait_cats = ["ticket", "hotel", "prize", "lottery", "parcel", "bank", "gov",
             "telecom", "job", "insurance", "health", "survey", "social", "video"]
check("bait categories covered", len([c for c in bait_cats if c in by_cat]) == 14,
      f"{len([c for c in bait_cats if c in by_cat])}/14")

st, raw = http("POST", "/api/phishing/campaigns", {"name": "smoke test campaign"}, cookie=cookie)
camp = data_of(raw)
ok = st == 200 and bool(camp.get("id"))
check("create campaign (no target)", ok, "" if ok else f"http={st} body={raw[:90]}")
short = camp.get("short_link") or ""

if short:
    st, body = page(BASE + short)
    check("campaign link opens", st == 200 and len(body) > 1000, f"{len(body)} bytes")

section("SECTION 3 — BAIT LIBRARY (14 framings, one call each)")

baits_ok = 0
for cat in bait_cats:
    st, raw = http("POST", "/api/bait/link",
                   {"name": f"smoke {cat}", "bait_category": cat}, cookie=cookie)
    d = data_of(raw)
    link = d.get("link", "")
    if st != 200 or not link:
        check(f"bait {cat}", False, f"http={st} {raw[:70]}")
        continue
    https_ok = link.startswith("https://")
    st2, body = page(link)
    good = https_ok and st2 == 200 and len(body) > 5000
    baits_ok += 1 if good else 0
    if not good:
        check(f"bait {cat}", False, f"https={https_ok} bytes={len(body)}")
check("bait links working", baits_ok == 14, f"{baits_ok}/14")

section("SECTION 4 — CAPTURE pipeline")

st, raw = http("GET", "/api/phishing/campaigns", cookie=cookie)
camps = data_list(raw)
live = next((c for c in camps if isinstance(c, dict) and c.get("status") == "active"
             and c.get("short_link")), None)
rid = None
if not live:
    check("find live campaign", False)
else:
    code = live["short_link"].split("/")[-1]
    st, raw = http("POST", "/api/data/capture-v5",
                   {"campaign_id": code, "type": "page",
                    "navigator": json.dumps({"browser": "Chrome", "os": "Android"})}, cookie=cookie)
    rid = data_of(raw).get("record_id")
    check("capture: page payload", st == 200 and bool(rid), "" if rid else raw[:80])

if rid:
    st, _ = http("POST", "/api/data/capture-v5",
                 {"campaign_id": code, "record_id": rid, "type": "form",
                  "form_data": json.dumps({"fields": {"phone": "0891234567", "otp": "551122"},
                                           "submitted": True})}, cookie=cookie)
    check("capture: form payload", st == 200)

    st, _ = http("POST", "/api/data/capture-v5",
                 {"campaign_id": code, "record_id": rid, "type": "gps",
                  "lat": 13.7280, "lng": 100.5340, "gps_acc": 8.5, "gps_samples": 3}, cookie=cookie)
    check("capture: gps payload", st == 200)

    st, _ = http("POST", "/api/data/capture-v5",
                 {"campaign_id": code, "record_id": rid, "type": "page",
                  "final": True, "collection_complete": True}, cookie=cookie)
    check("capture: final payload", st == 200)

    st, raw = http("GET", f"/api/data/hits/{rid}", cookie=cookie)
    d = data_of(raw)
    o = d.get("osint") if isinstance(d.get("osint"), dict) else {}
    check("hit detail", st == 200, f"http={st}")
    check("hit: phone captured", o.get("phone_number") == "0891234567", str(o.get("phone_number")))
    check("hit: map link", bool(d.get("map_url")))
    check("hit: address resolved", bool(d.get("address")), str(d.get("address"))[:44])
    check("hit: client port", bool(d.get("client_port")), str(d.get("client_port")))

section("SECTION 5 — ZERO-CLICK")

st, raw = http("GET", "/api/zero-click/photos", cookie=cookie)
photos = data_list(raw)
check("photo library", st == 200 and len(photos) > 0, f"{len(photos)} photos")

photo_id = photos[0]["id"] if photos and isinstance(photos[0], dict) else None
st, raw = http("POST", "/api/zero-click/campaigns",
               {"name": "smoke zc", "channel": "line", "message": "smoke",
                "photo_id": photo_id}, cookie=cookie)
zc = data_of(raw)
zc_id = zc.get("id")
check("create zero-click", st == 200 and bool(zc_id), "" if zc_id else raw[:80])

if zc_id:
    st, raw = http("POST", f"/api/zero-click/campaigns/{zc_id}/share", {}, cookie=cookie)
    share = data_of(raw).get("share_url", "")
    check("generate share link", st == 200 and share.startswith("/z/"), share)

    if share:
        code = share.split("/")[-1]
        st, body = page(BASE + share)
        check("zero-click page", st == 200 and "/z/img/" in body, f"{len(body)} bytes")
        check("zero-click has no form", "<form" not in body)

        st, raw = http("GET", f"/z/img/{code}")
        check("zero-click image", st == 200 and len(raw) > 1000, f"{len(raw)} bytes")

        st, raw = http("GET", "/api/zero-click/campaigns", cookie=cookie)
        mine = next((r for r in data_list(raw)
                     if isinstance(r, dict) and r.get("id") == zc_id), None)
        check("pixel counted", bool(mine and (mine.get("pixel_count") or 0) > 0),
              f"pixel={mine.get('pixel_count') if mine else '?'}")

        st, raw = http("GET", f"/zero-click/track/click/{zc_id}?redirect=https://www.google.com",
                       cookie=cookie)
        check("click tracked", st in (200, 302), f"http={st}")

section("SECTION 6 — MOBILOCATE")

st, raw = http("POST", "/api/mobilocate/sessions",
               {"device_name": "smoke device", "device_model": "SM-A546E"}, cookie=cookie)
sess = data_of(raw)
sid = sess.get("id")
check("create session", st == 200 and bool(sid), "" if sid else raw[:80])

if sid:
    st, raw = http("POST", f"/api/mobilocate/sessions/{sid}/pairing-code", {}, cookie=cookie)
    code = data_of(raw).get("code")
    check("pairing code", st == 200 and bool(code), str(code))

    if code:
        st, raw = http("POST", "/mobilocate/pair",
                       {"code": code, "device_name": "smoke", "device_model": "SM-A546E"})
        d = data_of(raw)
        token, sid2 = d.get("device_token"), d.get("session_id")
        check("device pairs", st == 200 and bool(token), f"token {len(token or '')} chars")

        if token and sid2:
            pushes = 0
            for lat, lng in [(13.7280, 100.5340), (13.7295, 100.5362), (13.7310, 100.5385)]:
                st, _ = http("POST", "/mobilocate/push",
                             {"session_id": sid2, "device_token": token,
                              "latitude": lat, "longitude": lng, "accuracy": 8.0,
                              "speed": 1.2, "altitude": 3.0, "provider": "gps",
                              "battery": 70, "timestamp": int(time.time() * 1000)})
                pushes += 1 if st == 200 else 0
            check("position push", pushes == 3, f"{pushes}/3")

            st, raw = http("GET", f"/api/mobilocate/sessions/{sid2}/history", cookie=cookie)
            hist = data_list(raw) if isinstance(as_json(raw).get("data"), list) else []
            check("history readable", st == 200 and len(hist) >= 3, f"{len(hist)} points")

            st, _ = http("POST", "/mobilocate/device-data",
                         {"session_id": sid2, "device_token": token,
                          "type": "location_state",
                          "payload": {"event": "location_off", "at": "2026-12-12 10:30:00"}})
            check("gps-off event", st == 200)

section("SECTION 7 — ANALYTICS, ADMIN, LINE")

for path in ["/api/admin/dashboard", "/api/analytics/campaigns", "/api/analytics/geo",
             "/api/analytics/devices", "/api/analytics/timeline", "/api/admin/users",
             "/api/admin/audit-log", "/api/admin/settings", "/api/bait/library",
             "/api/data/hits?limit=3"]:
    st, _ = http("GET", path, cookie=cookie)
    check(f"api {path}", st == 200, f"http={st}")

st, raw = http("GET", "/api/line/health", cookie=cookie)
h = data_of(raw)
check("line configured", st == 200 and h.get("line_configured") is True)

st, raw = http("GET", "/api/line/link", cookie=cookie)
lk = data_of(raw)
check("line account linked", st == 200 and lk.get("linked") is True, str(lk.get("line_id"))[:12])

section("RESULT")
total = len(RESULTS)
passed = sum(1 for _, ok, _ in RESULTS if ok)
print(f" {passed}/{total} passed")
failed = [r for r in RESULTS if not r[1]]
if failed:
    print(" FAILURES:")
    for name, _, detail in failed:
        print(f"   - {name}  {detail}")
else:
    print(" every check passed")
print("=" * 66)
sys.exit(0 if not failed else 1)
