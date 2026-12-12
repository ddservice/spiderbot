import json
import time
import urllib.error
import urllib.request

BASE = "https://id-verifyth.com"


def http(method, path, body=None, cookie=None, token=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(BASE + path, data=data, method=method)
    if data is not None:
        req.add_header("Content-Type", "application/json")
    if cookie:
        req.add_header("Cookie", cookie)
    if token:
        req.add_header("X-Device-Token", token)
    try:
        resp = urllib.request.urlopen(req, timeout=30)
        return resp.status, resp.read().decode()
    except urllib.error.HTTPError as exc:
        return exc.code, exc.read().decode()


# Login, capturing the cookie from the response headers.
req = urllib.request.Request(
    BASE + "/api/auth/login",
    data=json.dumps({"username": "admin", "password": "admin123"}).encode(),
    method="POST",
)
req.add_header("Content-Type", "application/json")
resp = urllib.request.urlopen(req, timeout=30)
cookie = resp.headers.get("Set-Cookie", "").split(";")[0]
print("login cookie:", "ok" if cookie else "MISSING")

st, raw = http("POST", "/api/mobilocate/sessions",
               {"device_name": "dbg", "device_model": "SM-A546E"}, cookie)
sid = json.loads(raw)["data"]["id"]
st, raw = http("POST", f"/api/mobilocate/sessions/{sid}/pairing-code", {}, cookie)
code = json.loads(raw)["data"]["code"]
st, raw = http("POST", "/mobilocate/pair",
               {"code": code, "device_name": "dbg", "device_model": "SM-A546E"})
data = json.loads(raw).get("data", {})
token, sid2 = data.get("device_token"), data.get("session_id")
print("pair:", st, "token chars:", len(token or ""))

st, raw = http("POST", "/mobilocate/push", {
    "session_id": sid2,
    "latitude": 13.728,
    "longitude": 100.534,
    "accuracy": 8.0,
    "speed": 1.4,
    "altitude": 3.5,
    "provider": "gps",
    "battery": 76,
    "timestamp": int(time.time() * 1000),
}, token)
print("push status:", st)
print("push body  :", raw[:280])

st, raw = http("POST", "/mobilocate/device-data", {
    "session_id": sid2, "kind": "location_state",
    "payload": {"event": "location_off", "at": "2026-12-12 10:30:00"},
}, token)
print("device-data:", st, raw[:200])
