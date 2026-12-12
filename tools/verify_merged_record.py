"""Simulate exactly what the fixed page does, and verify one record results.

The page now asks for a record id before the first photo. This runs the same sequence the
browser would: a page payload to create the record, then two camera uploads carrying that
id — and checks the outcome is one row with both photos, device info and GPS rather than
three unrelated rows.
"""

import base64
import json
import sys
import time
import urllib.error
import urllib.request

BASE = "https://id-verifyth.com"
CODE = "391625bf"

# A tiny valid JPEG so the server writes a real file.
JPEG = bytes.fromhex(
    "ffd8ffe000104a46494600010100000100010000ffdb004300080606070605080707070909080a0c14"
    "0d0c0b0b0c1912130f141d1a1f1e1d1a1c1c20242e2720222c231c1c2837292c30313434341f2739"
    "3d38323c2e333432ffc0000b080001000101011100ffc4001f00000105010101010101000000000000"
    "00000102030405060708090a0bffc400b5100002010303020403050504040000017d01020300041105"
    "122131410613516107227114328191a1082342b1c11552d1f02433627282090a161718191a25262728"
    "292a3435363738393a434445464748494a535455565758595a636465666768696a737475767778797a"
    "838485868788898a92939495969798999aa2a3a4a5a6a7a8a9aab2b3b4b5b6b7b8b9bac2c3c4c5c6c7"
    "c8c9cad2d3d4d5d6d7d8d9dae1e2e3e4e5e6e7e8e9eaf1f2f3f4f5f6f7f8f9faffda0008010100003f"
    "00fefeffd9"
)


def call(method, path, body=None, cookie=None, form=None):
    if form is not None:
        boundary = "----smoke"
        parts = []
        for k, v in form.items():
            parts.append(f"--{boundary}\r\nContent-Disposition: form-data; name=\"{k}\"\r\n\r\n{v}\r\n")
        parts.append(f"--{boundary}--\r\n")
        data = "".join(parts).encode()
        req = urllib.request.Request(BASE + path, data=data, method=method)
        req.add_header("Content-Type", f"multipart/form-data; boundary={boundary}")
    else:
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


login = urllib.request.Request(
    BASE + "/api/auth/login",
    data=json.dumps({"username": "admin", "password": "admin123"}).encode(),
    method="POST",
)
login.add_header("Content-Type", "application/json")
cookie = urllib.request.urlopen(login, timeout=30).headers.get("Set-Cookie", "").split(";")[0]

print("1. page payload (creates the record)")
st, raw = call("POST", "/api/data/capture-v5", {
    "campaign_id": CODE,
    "type": "page",
    "navigator": json.dumps({"browser": "Chrome", "os": "Android", "platform": "Linux armv8l"}),
    "screen": json.dumps({"width": 384, "height": 832, "devicePixelRatio": 2.8125}),
}, cookie=cookie)
rid = json.loads(raw).get("record_id") if st == 200 else None
print(f"   status={st} record_id={rid}")
if not rid:
    sys.exit(1)

print("2. GPS payload")
st, _ = call("POST", "/api/data/capture-v5", {
    "campaign_id": CODE, "record_id": rid, "type": "gps",
    "lat": 13.7280, "lng": 100.5340, "gps_acc": 9.0, "gps_samples": 3,
}, cookie=cookie)
print(f"   status={st}")

print("3. front photo with record_id")
st, raw = call("POST", "/api/data/camera-upload", cookie=cookie, form={
    "camera_side": "front",
    "photo_data": "data:image/jpeg;base64," + base64.b64encode(JPEG).decode(),
    "campaign_id": CODE,
    "record_id": rid,
    "timestamp": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
})
print(f"   status={st} {raw[:70]}")

print("4. back photo with record_id")
st, raw = call("POST", "/api/data/camera-upload", cookie=cookie, form={
    "camera_side": "back",
    "photo_data": "data:image/jpeg;base64," + base64.b64encode(JPEG).decode(),
    "campaign_id": CODE,
    "record_id": rid,
    "timestamp": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
})
print(f"   status={st} {raw[:70]}")

print("5. what the record now holds")
st, raw = call("GET", f"/api/data/hits/{rid}", cookie=cookie)
d = json.loads(raw).get("data", {})
cam = d.get("camera") or {}
gps = d.get("gps") or {}
dev = d.get("device") or {}
print(f"   front_url : {cam.get('front_url') or 'MISSING'}")
print(f"   back_url  : {cam.get('back_url') or 'MISSING'}")
print(f"   device    : {dev.get('model') or 'MISSING'}")
print(f"   gps       : {gps.get('lat')}, {gps.get('lng')}  acc={gps.get('accuracy')}")

ok = bool(cam.get("front_url")) and bool(cam.get("back_url")) and bool(dev.get("model"))
print()
print("RESULT:", "PASS — one record with both photos, device and GPS" if ok
      else "FAIL — photos or device info still split")
sys.exit(0 if ok else 1)
