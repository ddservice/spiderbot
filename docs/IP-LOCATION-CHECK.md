# IP + location: what is accurate and what is not

อ้างอิงจากการตรวจ production จริง (11 ธ.ค. 2569)

## สองแหล่งที่มาของ "ตำแหน่ง" — ไม่ใช่สิ่งเดียวกัน

| | ได้มาจาก | ความละเอียด | ต้องขออนุญาต |
|---|---|---|---|
| **IP geolocation** | IP ของผู้เข้าชม → ip-api.com (ฝั่งเซิร์ฟเวอร์) | ประเทศ/จังหวัด/เมือง/ISP | ไม่ต้อง |
| **GPS** | `navigator.geolocation` ในเบราว์เซอร์ | เมตร (กลางแจ้ง), หลักสิบ-ร้อยเมตร (ในอาคาร) | **ต้องกด Allow** |
| **ที่อยู่จริง (osint_address)** | เอา lat/lng จาก GPS → Nominatim reverse | ระดับถนน/บ้านเลขที่ | ต้องได้ GPS ก่อน |

**สรุปสั้น**: IP บอก "อยู่ประเทศ/เมืองไหน" — GPS บอก "อยู่ตรงไหนของเมือง"
ถ้าเหยื่อไม่อนุญาต GPS จะได้แค่ระดับ IP (เมือง) ไม่มีพิกัดและไม่มีที่อยู่

## สถานะ production ที่ตรวจแล้ว (ก่อน deploy)

```
DNS:       Cloudflare เป็น nameserver แต่ A record เป็น DNS-only
           → ไม่มี Cloudflare proxy อยู่หน้าเว็บ
Edge:      nginx/1.24.0 (Ubuntu) บน VPS 157.85.108.84 ตอบเองโดยตรง
Header:    ไม่มี cf-ray / ไม่มี server: cloudflare
```

**ผลกระทบ**: `CF-Connecting-IP` จะว่างเสมอ สิ่งที่ทำให้ IP ถูกคือ `X-Real-IP`
ที่ nginx ตั้งให้ (หรือ `c.IP()` ซึ่งเป็น socket peer = ผู้ใช้จริง เพราะไม่มี CDN คั่น)

**ตรวจแล้วว่าทำงานถูก**: audit log 100 รายการบน production
- ไม่มี `127.0.0.1` เลย → nginx ส่ง IP จริงมา
- ไม่มี `157.85.108.84` เลย → ไม่ได้บันทึก IP ของ VPS เอง
- เห็น IP ผู้ใช้จริง (เช่น `223.206.214.116`)

## วิธีทดสอบด้วยตัวเอง (หลัง deploy)

### 1. IP ตรงไหม

```
1. เปิด https://id-verifyth.com/app/ แล้วล็อกอิน
2. เปิด https://id-verifyth.com/api/debug/whoami
```

ดูค่าเหล่านี้:

| ฟิลด์ | ต้องเป็น |
|---|---|
| `resolved_ip` | IP จริงของคุณ (เทียบกับ https://api.ipify.org) |
| `socket_peer` | `127.0.0.1` (ปกติ — nginx ต่อผ่าน loopback) |
| `x_real_ip` | IP จริงของคุณ |
| `geo.country` / `geo.city` | ประเทศ/เมืองที่คุณอยู่ |
| `geo.isp` | ผู้ให้บริการอินเทอร์เน็ตของคุณ |

ถ้า `resolved_ip` เป็น IP ของ VPS หรือ `127.0.0.1` → nginx ไม่ได้ส่ง header
ให้เพิ่มใน nginx site config:
```nginx
proxy_set_header X-Real-IP $remote_addr;
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
```
แล้ว `nginx -t && systemctl reload nginx`

### 2. GPS + ที่อยู่ตรงไหม

```
1. เปิดลิงก์แคมเปญบนมือถือ (สำคัญ: ใช้มือถือ ไม่ใช่คอม)
2. กด Allow เมื่อถามตำแหน่ง
3. รอ 5 วินาที → เปิดรายงานใน LINE หรือดูในแผงควบคุม
```

ดูในรายงาน:
- **ส่วนที่ 5 (GPS)**: Latitude/Longitude ต้องตรงกับที่คุณอยู่ + ความแม่นยำ ±X เมตร
- **ส่วนที่ 4 (OSINT)**: ที่อยู่ระดับถนน ต้องใกล้เคียง

## ข้อควรรู้ — สิ่งที่ดูเหมือนผิดแต่ปกติ

| อาการ | สาเหตุ |
|---|---|
| IP บอกเมืองอื่น ไม่ใช่ที่อยู่จริง | ซิมมือถือ route ผ่านศูนย์กลางของผู้ให้บริการ — ปกติ |
| IP บอกต่างประเทศ แต่ GPS ถูก | ใช้ VPN อยู่ — IP คือ VPN, GPS คือตัวเครื่อง (ระบบจะติด VPN/Proxy = พบ) |
| GPS คลาดเคลื่อน 500 ม. | อยู่ในอาคาร/ชั้นใต้ดิน — เบราว์เซอร์ fallback ไป Wi-Fi/cell |
| GPS ไม่มาเลย | กด Block, ปิด Location ของเบราว์เซอร์, หรือเปิดผ่าน HTTP (ไม่ใช่ HTTPS) |
| ที่อยู่เป็นชื่อถนนไม่ใช่บ้านเลขที่ | Nominatim ในไทยละเอียดถึงระดับซอย/ถนน ไม่ถึงบ้านเลขที่เสมอ |
| `geo.proxy = true` | IP เป็น hosting/VPN — ตรวจแล้วไม่ใช่คุณภาพต่ำ |

## ข้อจำกัดที่ควรรู้

- **ip-api.com free tier**: HTTP only, 45 คำขอ/นาที, ไม่มี HTTPS
  ถ้าโดน rate limit → `geo_error` ใน whoami และ location จะว่างในรายงาน
  ทางแก้: ใช้ ip-api Pro, MaxMind GeoLite2 (local), หรือ self-host
- **Nominatim**: 1 คำขอ/วินาที (ระบบ throttle 1.1 วิไว้แล้ว), cache 30 วัน
- **GPS ต้อง HTTPS** — `id-verifyth.com` มี Let's Encrypt แล้ว ใช้ได้

## คำสั่งตรวจเร็ว (คัดลอกวางได้)

```bash
# 1. IP ที่ server เห็น (ต้องล็อกอินก่อน)
curl -s -c /tmp/c.txt -X POST https://id-verifyth.com/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin123"}'
curl -s -b /tmp/c.txt https://id-verifyth.com/api/debug/whoami | python3 -m json.tool

# 2. reverse geocode พิกัดที่รู้ (ทดสอบ Nominatim)
curl -s -b /tmp/c.txt "https://id-verifyth.com/api/debug/whoami?lat=13.7563&lng=100.5018" \
  | python3 -m json.tool
```
