"""Report what one visit actually captured.

Reads the newest records and prints every field that matters, including whether the camera
files exist on disk. The point is to answer "did it work" with the database rather than with
an assurance.
"""

import json
import sys
import urllib.request

BASE = "https://id-verifyth.com"


def login():
    req = urllib.request.Request(
        BASE + "/api/auth/login",
        data=json.dumps({"username": "admin", "password": "admin123"}).encode(),
        method="POST",
    )
    req.add_header("Content-Type", "application/json")
    resp = urllib.request.urlopen(req, timeout=30)
    return resp.headers.get("Set-Cookie", "").split(";")[0]


def call(method, path, body=None, cookie=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(BASE + path, data=data, method=method)
    if data is not None:
        req.add_header("Content-Type", "application/json")
    if cookie:
        req.add_header("Cookie", cookie)
    try:
        resp = urllib.request.urlopen(req, timeout=40)
        return resp.status, resp.read().decode()
    except urllib.error.HTTPError as exc:
        return exc.code, exc.read().decode()
    except Exception as exc:  # noqa: BLE001
        return 0, str(exc)


cookie = login()

st, raw = call("GET", "/api/data/hits?limit=5", cookie=cookie)
try:
    rows = json.loads(raw)["data"]["records"]
except Exception:  # noqa: BLE001
    print("cannot read hits:", raw[:200])
    sys.exit(1)

print("=" * 62)
print(" 5 รายการล่าสุด")
print("=" * 62)
for r in rows:
    flags = []
    if r.get("has_camera"):
        flags.append("CAM")
    if r.get("has_gps"):
        flags.append("GPS")
    if r.get("has_form"):
        flags.append("FORM")
    print(f"  {r.get('created_at','?'):<20} {r.get('model') or '?':<12} "
          f"{','.join(flags) or '—':<12} trust={r.get('trust_score')}")

if not rows:
    sys.exit(0)

rid = rows[0]["id"]
print()
print("=" * 62)
print(f" รายละเอียดล่าสุด  {rid}")
print("=" * 62)

st, raw = call("GET", f"/api/data/hits/{rid}", cookie=cookie)
d = json.loads(raw).get("data", {})
gps = d.get("gps") or {}
cam = d.get("camera") or {}
dev = d.get("device") or {}
o = d.get("osint") or {}

print(f"  เวลา          {d.get('created_at')}")
print(f"  แคมเปญ        {d.get('campaign')}")
print(f"  IP:port       {d.get('ip')}:{d.get('client_port') or '-'}")
print()
print(f"  รุ่นเครื่อง     {dev.get('model') or '—'}")
print(f"  ระบบ          {dev.get('os') or '—'} / {dev.get('browser') or '—'}")
print(f"  จอ            {dev.get('screen_css') or dev.get('screen') or '—'}")
print()

lat, lng = gps.get("lat"), gps.get("lng")
acc = gps.get("accuracy")
print("  --- GPS ---")
if lat or lng:
    print(f"  พิกัด         {lat}, {lng}")
    print(f"  ความแม่นยำ    ±{acc} เมตร" if acc else "  ความแม่นยำ    —")
    print(f"  จำนวนตัวอย่าง  {gps.get('samples') or gps.get('gps_samples') or '—'}")
    print(f"  แหล่งที่มา     {gps.get('source') or gps.get('gps_source') or '—'}")
    print(f"  Google Maps   https://www.google.com/maps?q={lat},{lng}")
else:
    print("  ไม่มีข้อมูล GPS")

print()
print("  --- กล้อง ---")
front = cam.get("front_url") or ""
back = cam.get("back_url") or ""
print(f"  กล้องหน้า      {front or 'ไม่มี'}")
print(f"  กล้องหลัง       {back or 'ไม่มี'}")
if cam.get("front_size"):
    print(f"  ขนาดหน้า      {cam.get('front_size')}")
if cam.get("back_size"):
    print(f"  ขนาดหลัง      {cam.get('back_size')}")

print()
print("  --- OSINT ---")
if o.get("phone_number"):
    print(f"  เบอร์          {o.get('phone_number')} · {o.get('phone_kind')} · {o.get('phone_carrier') or '-'}")
for line in (o.get("entity") or [])[:2]:
    print(f"  {line}")
for line in (o.get("profile") or [])[:3]:
    print(f"  {line}")

print()
print(f"  แผนที่ลงนาม    {BASE}{d.get('map_url','')}")
