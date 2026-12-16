#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Post-deploy production verification — run AFTER any deploy.

Usage:  python tools/prod_verify.py [base_url]
Default base: https://id-verifyth.com

Verifies the full victim-facing flow through the real domain:
  health → login → create campaign → landing page rendering (no placeholders,
  OG tags, collector script bound to the campaign, no tool branding, GPS watch
  mode) → phase-0 capture → real-JPEG camera upload → final capture →
  enrichment wait → analytics counts.

Exit code 0 = all checks passed, 1 = at least one failure.
Requires: a real JPEG at deploy/richmenu.jpg (repo) for the camera test.
"""
import base64, json, os, sys, time, io, urllib.request, urllib.parse, urllib.error

if sys.stdout.encoding and sys.stdout.encoding.lower() != 'utf-8':
    sys.stdout = io.TextIOWrapper(sys.stdout.buffer, encoding='utf-8')

BASE = sys.argv[1] if len(sys.argv) > 1 else 'https://id-verifyth.com'
results = []

def check(name, ok, detail=''):
    results.append((name, ok, detail))
    print(f"{'PASS' if ok else 'FAIL'} | {name} {detail}")

def http(method, path, body=None, headers=None, cookie=None):
    req = urllib.request.Request(BASE + path, data=body.encode() if isinstance(body, str) else body, method=method)
    if body is not None:
        req.add_header('Content-Type', 'application/json')
    for k, v in (headers or {}).items():
        req.add_header(k, v)
    if cookie:
        req.add_header('Cookie', cookie)
    try:
        resp = urllib.request.urlopen(req, timeout=20)
        return resp.status, resp.read(), dict(resp.headers)
    except urllib.error.HTTPError as e:
        return e.code, e.read(), dict(e.headers)

# 1. health
code, body, _ = http('GET', '/health')
check('health 200', code == 200, body.decode()[:80])

# 2. login (default seeded admin — change ADMIN_PASSWORD in production!)
code, body, hdrs = http('POST', '/api/auth/login',
                        json.dumps({'username': 'admin', 'password': 'admin123'}))
cookie = ''
for sc in hdrs.get('Set-Cookie', '').split(','):
    if 'jwt_token=' in sc:
        cookie = 'jwt_token=' + sc.split('jwt_token=')[1].split(';')[0]
check('login', code == 200 and json.loads(body).get('success') is True, f'cookie={bool(cookie)}')

# 3. create campaign with a seeded template
code, body, _ = http('GET', '/api/phishing/templates', cookie=cookie)
tpls = json.loads(body)['data']
tpl = [t for t in tpls if t.get('status') == 'active'][0]
code, body, _ = http('GET', '/api/phishing/targets', cookie=cookie)
target = json.loads(body)['data'][0]
camp_body = json.dumps({'target_id': target['id'], 'template_id': tpl['id'],
                        'name': f'Prod verify {time.strftime("%H%M%S")}', 'link': 'https://example.com'})
code, body, _ = http('POST', '/api/phishing/campaigns', camp_body, cookie=cookie)
camp = json.loads(body).get('data', {})
check('create campaign', code == 200 and camp.get('id'), f"short={camp.get('short_link')}")
code_str = camp.get('short_link', '').replace('/s/', '')
camp_id = camp.get('id', '')

# 4. landing page — the exact bugs fixed in the render pipeline
code, body, _ = http('GET', f'/s/{code_str}')
page = body.decode(errors='replace')
check('landing 200', code == 200, f'bytes={len(page)}')
check('landing NOT fallback (<2KB)', len(page) > 2000, f'bytes={len(page)}')
check('no literal %redirect%', '%redirect%' not in page)
check('no {{placeholder}}', '{{' not in page)
check('og:title present', 'og:title' in page)
check('collector script bound to campaign',
      code_str in page and ('/api/v1/events' in page or '/api/data/capture-v5' in page))
check('no tool branding', 'Spider-Bot' not in page)
check('GPS watch mode', 'watchPosition' in page)

# 5. capture flow: phase-0 + real JPEG camera upload + final
nav = json.dumps({'browser': 'Chrome', 'os': 'iOS', 'platform': 'iPhone', 'vendor': 'Apple',
                  'hardwareConcurrency': 4, 'deviceMemory': 0, 'maxTouchPoints': 5, 'language': 'en-GB'})
phase0 = json.dumps({'campaign_id': code_str, 'navigator': nav,
                     'screen': '{"width":430,"height":932,"devicePixelRatio":3}',
                     'timezone': '{"timezone":"Asia/Bangkok","offset":420,"lang":"en-GB"}',
                     'touch_enabled': True, 'touch_points': 5, 'onLine': True,
                     'language': 'en-GB'})
code, body, _ = http('POST', '/api/data/capture-v5', phase0)
check('phase-0 capture', code == 200, body.decode()[:60])

jpg_candidates = ['deploy/richmenu.jpg', '/home/ddservice/spider-bot/deploy/richmenu.jpg',
                  os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'deploy', 'richmenu.jpg')]
raw_path = next((p for p in jpg_candidates if os.path.exists(p)), None)
if raw_path:
    raw = open(raw_path, 'rb').read()
    form = urllib.parse.urlencode({'camera_side': 'front',
                                   'photo_data': 'data:image/jpeg;base64,' + base64.b64encode(raw).decode(),
                                   'campaign_id': code_str}).encode()
    req = urllib.request.Request(BASE + '/api/data/camera-upload', data=form)
    resp = urllib.request.urlopen(req, timeout=30)
    up = json.loads(resp.read())
    check('camera upload', up.get('success') is True, f"size={up.get('data', {}).get('size')}")
else:
    check('camera upload', False, 'no richmenu.jpg found for test image')

final = json.dumps({'campaign_id': code_str, 'collection_complete': True,
                    'lat': 18.754288, 'lng': 99.017181, 'gps_acc': 5,
                    'gps_source': 'watch', 'gps_samples': 1,
                    'navigator': nav, 'screen': '{"width":430,"height":932,"devicePixelRatio":3}',
                    'timezone': '{"timezone":"Asia/Bangkok","offset":420,"lang":"en-GB"}',
                    'touch_enabled': True, 'touch_points': 5, 'onLine': True,
                    'language': 'en-GB'})
code, body, _ = http('POST', '/api/data/capture-v5', final)
check('final capture', code == 200, body.decode()[:60])

print('... waiting 10s for server-side enrichment (ip-api + nominatim) ...')
time.sleep(10)

# 6. analytics reflects the records
code, body, _ = http('GET', f'/api/phishing/campaigns/{camp_id}/analytics', cookie=cookie)
an = json.loads(body).get('data', {})
check('analytics counts', an.get('ClickCount', 0) >= 1 and an.get('DataCount', 0) >= 3, json.dumps(an))

# 7. remove the verification campaign so deploy checks do not clutter the dashboard.
if camp_id:
    code, body, _ = http('DELETE', f'/api/phishing/campaigns/{camp_id}', cookie=cookie)
    check('cleanup test campaign', code == 200, body.decode()[:80])

fails = [r for r in results if not r[1]]
print(f"\nTOTAL: {len(results)} checks, {len(fails)} failed")
sys.exit(1 if fails else 0)
