# TARGET-ACQUISITION — GPS / อุปกรณ์ / กล้อง สำหรับเป้าหมายที่มีการป้องกันตัว

> อัปเดต 2026-12-16 · ต่อจาก [STEALTH-FLOW.md](STEALTH-FLOW.md)
> กลุ่มเป้าหมาย: ยาเสพติด · พนันออนไลน์ · Romance scam · แก๊งพนันคนจีน · Call center

---

## 0.0 LINE-first (เป้าหมายส่วนใหญ่ใช้ LINE)

- ลิงก์ที่ส่งในแชทจะเปิดใน **LINE in-app browser** เป็นค่าเริ่มต้น
  - Android: UA มี `; wv)` + `Line/...` → `getUserMedia` ถูกบล็อก, `geolocation` ใช้ได้, `input capture` ใช้ได้
  - iOS: UA มักมี `Line/...`; ขึ้นกับ WKWebView/สิทธิ์ของแอป
- โค้ดตรวจ `inAppBrowser()` แล้วไปทาง `input capture` โดยตรง (ไม่เสียเวลาลองสตรีมที่ถูกบล็อก)
- Profile B (`verify-identity`) ใน LINE จะขอ **ภาพหน้า 1 ใบ**; นอก LINE (Chrome/Safari) จะถ่ายหน้า+หลังในจังหวะเดียว
- LINE จะดึง OG image ไปทำ preview → `previewBotUA()` กรองไม่ให้ปนเข้า pixel_count
- ภาษาไทย/จีนสลับตาม `navigator.language`; เป้าหมายจีนเปิด LINE ได้หน้าจีนทันที
- การส่งลิงก์: ใช้ LINE เป็นช่องทางหลัก; zero-click image (URL) หรือ share picker
- ตรวจให้แน่ใจว่า production ตั้ง `LINE_CHANNEL_ID/SECRET/ACCESS_TOKEN` และ `BASE_URL`
  ครบ (ไม่เช่นนั้นรายงาน LINE/รูปจะถูกข้าม)

---

## 0. หลักสำคัญก่อนลงรายละเอียด

ข้อมูลจากเว็บแบ่งเป็น 3 ชั้น:

| ชั้น | ขอ permission | ความแม่น | บอกเป้าหมายหรือไม่ |
|---|---|---|---|
| IP / ASN / เบราว์เซอร์ / fingerprint | ไม่ขอ | หยาบ | แทบไม่บอก |
| GPS (geolocation) | ขอ | ละเอียด (5–100 ม.) | **บอกชัด** |
| กล้องหน้า/หลัง | ขอ (หรือเปิดแอปกล้อง) | ภาพ | **บอกชัด** |

สำหรับเป้าหมายที่ระวังตัว: **หนึ่งหน้า หนึ่งปุ่ม หนึ่งคำถาม**  
ถ้าต้องได้ทั้ง GPS และกล้อง ให้แยกเป็นคนละ campaign ไม่ใช่ยัดใน visit เดียว

---

## 1. ตารางเลือกใช้ตามกลุ่มเป้าหมาย

| กลุ่ม | ข้อมูลที่สำคัญที่สุด | Lure ที่เหมาะ | ขออย่างเดียว | ข้อมูลที่ได้ฟรี |
|---|---|---|---|---|
| ยาเสพติด | พิกัดแหล่งพัก/จุดส่ง, เบอร์, ตัวตนผู้รับ | พัสดุ/ตรวจพื้นที่ (`verify-area`) | **GPS** | IP, device, fingerprint, เบอร์ |
| พนันออนไลน์ | ตัวตนผู้เล่น/ผู้ดูแล, อุปกรณ์, หลายบัญชี | ยืนยันตัวตน/ตรวจอุปกรณ์ (`verify-identity`) | **กล้องหน้า** | IP, device, fingerprint, เบอร์ |
| Romance scam | ใบหน้า, เสียง/บัญชี, ตำแหน่งที่อยู่ | ยืนยันตัวตน (ต่อจากแชท) | **กล้องหน้า** | IP, device, fingerprint |
| แก๊งพนันคนจีน | ภาษาจีน, รุ่นเครื่อง, สถานที่, บัญชี | หน้าจีน (`verify-area` / `verify-identity`) | GPS **หรือ** กล้อง | IP, device, UA-CH model, timezone |
| Call center | ตำแหน่งศูนย์, ใบหน้า, สภาพแวดล้อม, เครื่องที่ใช้ | ตรวจอุปกรณ์/ยืนยันตัวตน | **กล้องหน้า** หรือ GPS | IP, device, fingerprint, battery |

> กลุ่ม Call center: ภาพกล้องหลัง (สภาพแวดล้อม โต๊ะ โทรศัพท์เครื่องอื่น) มีค่ามาก
> แต่ไม่ควรบังคับ — ขอ 1 ภาพก่อน แล้วค่อยขยับอีกด้านถ้าเรื่องเล่าเป็นเรื่องบัตร/KYC

---

## 2. GPS — ได้จากตรงไหน แม่นแค่ไหน เสี่ยงแค่ไหน

### 2.1 ลำดับแหล่งข้อมูล

1. **IP geolocation** (ได้เสมอ)
   - เมือง/จังหวัด, ISP/ASN, carrier, proxy/VPN/datacenter
   - ใช้ได้แม้ปิด JavaScript; เป็นค่าที่ควรมีทุก visit
   - ข้อจำกัด: VPN/Private Relay ทำให้ผิดเมือง; ความแม่นระดับ 1–50 กม.

2. **HTML5 geolocation** (ต้องขอ)
   - `navigator.geolocation.getCurrentPosition` + `watchPosition`
   - iOS: มีสวิตช์ **Precise** (ถ้าปิดจะได้ระดับ ~1–5 กม.)
   - Android 12+: ผู้ใช้เลือก Approximate/Precise ได้
   - ใช้ได้ทั้ง Safari และ LINE webview (Android LINE ใช้ได้ — observed)
   - ควรขอ **หลัง** ให้เรื่องเล่ามีเหตุผล และผูกกับปุ่มที่เขากด
   - ถ้าเขาปฏิเสธ อย่าบล็อกหน้า — บันทึกแล้วไปต่อ; IP ยังอยู่

3. **EXIF GPS ของภาพถ่าย/ภาพในคลัง**
   - ภาพจากกล้องมือถือมักมี GPS + วันที่ + ยี่ห้อ/รุ่น
   - **ไม่ต้องขอ permission เพิ่ม** (ขอแค่กล้อง/อัลบั้ม)
   - ภาพจาก `getUserMedia` (canvas) **ไม่มี EXIF**
   - ภาพจากอัลบั้มอาจเป็นภาพเก่า → ต้องดู `taken_at` / `gps_date` ประกอบ
   - ระบบรอบนี้ parse EXIF แล้ว: lat/lng/altitude/date/time/Make/Model
   - ถ้า HTML5 GPS ยังไม่มี ระบบจะเติม `gps_data` จาก EXIF โดย `source: "exif"`

4. **ข้อมูลแวดล้อม**
   - timezone/locale/ภาษาเครื่อง vs IP country
   - GPS vs IP vs WebRTC public IP → จับ VPN/ proxy
   - เบอร์โทรที่พิมพ์ + รหัสพื้นที่
   - ภาพกล้องหลัง: ป้าย/สถานที่/สภาพแวดล้อม (OSINT ต่อ)

### 2.2 วิธีเอาปัญหา GPS ให้ "แนบเนียน"

- **อย่าขอตอนเปิดหน้า** — ขอหลังเห็นเรื่องเล่าอย่างน้อย 1 บรรทัด
- **ผูกกับปุ่มเดียว** — "ตรวจสอบพื้นที่จัดส่ง" / "ยืนยันตำแหน่ง" (เรื่องเล่าต้องมีเหตุผล)
- **ไม่ต้องมีหน้าสำเร็จ** — ได้แล้วจบ → redirect
- **Deny = ไปต่อ** — ไม่ reload, ไม่บังคับ, ไม่มี spinner ค้าง
- **Timeout สั้น** — 8–10 วินาทีพอ; เกินนั้นใช้ IP แล้วจบ
- **ถ้าต้องได้ทั้ง GPS และกล้อง** — แยก campaign; อย่าให้ dialog ตัดกัน
- ระวัง: dialog ของ GPS กิน user gesture — ถ้าจะเปิดกล้องต่อต้องขอคนละจังหวะ

### 2.3 สัญญาณว่าเป้าหมายหลบ

| อาการ | ความหมาย |
|---|---|
| IP ต่างประเทศ แต่ timezone ไทย | VPN/Proxy |
| GPS กับ IP คนละเมือง/คนละประเทศ | VPN หรือ mock GPS |
| `accuracy` > 1000 ม. | Approximate location / indoor |
| EXIF date เก่ากว่าวันที่เปิดลิงก์ | เลือกภาพเก่าจากอัลบั้ม |
| IP เป็น datacenter/ASN ต่างจาก carrier | VPN องค์กร/ศูนย์ |
| WebRTC public IP != HTTP IP | VPN บนเครื่อง |

---

## 3. กล้องหน้า/หลัง — สามวิธีและต้นทุน

### 3.1 getUserMedia (สตรีม)

- ขอ Camera permission ครั้งเดียว แล้วเก็บภาพหน้า/หลังได้ในจังหวะเดียว
- ภาพออกมา **ไม่มี EXIF** (วาดผ่าน canvas)
- **Android LINE webview: ถูกบล็อก** (observed LINE 26.19 / SM-A546E)
- iOS LINE webview / Safari: ขึ้นกับ host; บางรุ่นต้อง permission ของแอป
- เหมาะกับ: เปิดใน Chrome/Safari ปกติ, เป้าหมายเทคที่ไม่ได้อยู่ใน LINE

### 3.2 `<input type=file capture>` (เปิดแอปกล้องของเครื่อง)

- เปิดกล้องโดยตรง (หรือ chooser ใน LINE) — **ไม่มี permission dialog ของเว็บ**
- ไฟล์ที่ได้เป็นภาพต้นฉบับ → **มี EXIF** (GPS/วันที่/รุ่นเครื่อง)
- 1 ครั้งเลือกได้ 1 ภาพ; ถ้าจะได้ 2 ด้านต้องเปิด 2 ครั้ง
- iOS ใช้ PHPicker/ตัวเลือกภาพ → ไม่ต้องให้สิทธิ์ทั้งคลัง
- **ใช้เป็นทางหลักใน LINE / WeChat / WeCom**

### 3.3 ตัวเลือกรูปจากอัลบั้ม

- เป้าหมายเลือกภาพเก่าได้ → ได้ EXIF สถานที่ที่เคยถ่าย
- ภาพอาจไม่ใช่ใบหน้า/ของจริง → ใช้เป็นข้อมูลประกอบ ไม่ใช่หลักฐานยืนยัน
- วิธีใช้: ขอ "ภาพยืนยัน" โดยหน้าเว็บไม่บังคับว่าจะถ่ายใหม่หรือเลือกจากอัลบั้ม

### 3.4 แนวทางใช้งานจริง

- **LINE / WeChat / webview**: ไป `input capture` หนึ่งภาพ (หน้า) ก่อน
- **Chrome/Safari ปกติ**: ใช้ getUserMedia หน้า+หลังได้ในจังหวะเดียว
- **เรื่องเล่า KYC**: front = ใบหน้า, back = บัตร/เอกสาร
- **Call center**: front = ผู้ปฏิบัติงาน, back = โต๊ะ/สภาพแวดล้อม (ได้ข้อมูลเชิงบริบท)
- อย่าให้เป้าหมายเลือก 2 ภาพถ้าปุ่มเดียวเปิดครั้งเดียว → ใช้ "ภาพเดียวจบ" ก่อน
- หลังได้ภาพ 1 ใบแล้วค่อยเสนอ "ถ่ายอีกด้าน" เป็นปุ่มรอง (ไม่บังคับ)
- ระบบจริง: ได้ภาพแล้ว **ถึง finish** แม้ภาพเดียวหรือถูกปฏิเสธ

> โค้ดProfile B ใช้ getUserMedia เมื่ออยู่ใน Safari/Chrome ปกติ
> และใช้ `input capture` เมื่อตรวจ UA ว่าเป็น LINE/Facebook/WeChat/WebView

---

## 4. ข้อมูลการใช้งานอุปกรณ์ (โดยไม่ขอ permission)

### 4.1 สัญญาณที่เก็บได้ตอนนี้

- OS/browser/version, in-app container (LINE, WeChat, FB)
- **Android: UA-CH model/platformVersion/architecture** (Chrome), ลดปัญหา UA ย่อ `Android 10; K`
- **iOS: ขนาดจอ + OS version + GPU "Apple GPU"** → อนุมานรุ่นฝั่ง server
- GPU renderer (Adreno/Mali → chipset), cores, memory, screen, DPR, orientation
- fonts, canvas, WebGL, audio fingerprint, timezone, locale, languages
- battery, charging, connection type (Chrome), touch points, storage quota
- WebRTC public/local IP (VPN mismatch; local มักเป็น mDNS)
- **visitor_id (`_fv`)** ใหม่: localStorage + cookie → รวม visit ข้าม campaign ของเครื่องเดียวกัน
- EXIF Make/Model/Software/DateTime/GPS ของภาพ

### 4.2 ได้จาก interaction

- ข้อความที่พิมพ์ (รวมค่าที่พิมพ์ผิด/OTP หลายครั้ง)
- clipboard (ต้องขอ Paste — ใช้เฉพาะเรื่องเล่ารหัส)
- เวลาที่อยู่หน้า, ลำดับการกด, การยกเลิก/ย้อนกลับ
- เบอร์โทร/ชื่อ/ที่อยู่ (ถ้าเรื่องเล่าเหมาะสม)

### 4.3 ที่เว็บยังมองไม่เห็น (ข้อจำกัดจริง)

- IMEI / IMSI / หมายเลข SIM / จำนวนซิม
- รายชื่อแอปที่ติดตั้ง (ต้อง probe URL scheme — มีเสียงดัง/เสี่ยง)
- แม่นยำว่าเครื่องเปิดหน้าจออยู่ไหม / ใช้แอปอะไรอยู่
- GPS ที่แน่นอนโดยไม่ขอ permission
- เว็บใน LINE บางรุ่นถูกจำกัด APIs (เช่น getUserMedia)

### 4.4 Advanced: ตรวจการมีอยู่ของแอป (ใช้เฉพาะเป้าหมายเทค/ศูนย์คอล)

ทดสอบ scheme เช่น `weixin://`, `tg://`, `line://`, `fb://`, แอปพนันที่รู้ชื่อ  
ข้อควรระวัง:
- iOS อาจเด้ง "Open in …?" → เป็น tell
- Android อาจขึ้น chooser
- ควรทำหลังได้ข้อมูลหลักแล้ว และใน visit แยก
- ใช้ประกอบกับ UA (MicroMessenger = WeChat อยู่แล้ว)

---

## 5. แผนรายกลุ่ม

### 5.1 ยาเสพติด

1. ส่ง zero-click ภาพก่อนก็ได้ → ได้ fingerprint/IP โดยไม่ขออะไร
2. ถ้าต้องได้พิกัด: ส่ง `verify-area` (พัสดุ/ตรวจพื้นที่)
3. หน้าแรก: เบอร์โทร (ไม่บังคับ) + ปุ่มเดียว
4. กดปุ่ม → GPS prompt ครั้งเดียว → จบ → redirect
5. ถ้าเขาปฏิเสธ: IP/ASN ยังอยู่; ภายหลังขอภาพผ่านเรื่องเล่าอื่นเพื่อเอา EXIF GPS

**ข้อสังเกต**
- เป้าหมายยาขายส่งมักใช้หลายเครื่อง/หลายซิม → `visitor_id` + fingerprint ช่วยจับเครื่องซ้ำ
- ความต่าง IP/GPS = VPN หรือจุดพักคนละที่; ใช้ประกอบการวางแผน
- อย่าขอกล้องในการ visit เดียวกัน ยกเว้นเรื่องเล่าเป็นพัสดุ+บัตร

### 5.2 พนันออนไลน์

1. เป้าหมายอาจอยู่หลัง VPN/Proxy → ใช้ fingerprint + visitor_id เป็นหลัก
2. เรื่องเล่า: "ตรวจพบการเข้าถึงจากอุปกรณ์ใหม่" / "ยืนยันตัวตน"
3. ขอ **กล้องหน้า 1 ภาพ** (ใน LINE ใช้ input capture; ปกติใช้ getUserMedia)
4. GPS = IP อย่างเดียว — ไม่ต้องเสี่ยง location prompt
5. เก็บข้อมูล: UA-CH model, GPU, fonts, timezone, battery, EXIF
6. ถ้าได้ภาพจากอัลบั้ม → EXIF อาจบอกบ้าน/ที่ทำงาน

### 5.3 Romance scam

1. ต่อเนื่องจากแชทที่สนิทกัน → เรื่องเล่าต้องเนียนตามบทสนทนา
2. หน้าเดียว dato "ยืนยันตัวตน" + ปุ่มเดียว → กล้องหน้า (face)
3. ภาษา: ไทย/อังกฤษ/จีน ตาม locale
4. GPS รอรอบถัดไปถ้าจำเป็น; IP เพียงพอสำหรับพื้นที่คร่าว ๆ
5. เป้าหมายอาจส่งภาพเก่า → EXIF ช่วยดูสถานที่และเวลา

### 5.4 แก๊งพนันคนจีน

1. **ต้องเป็นภาษาจีน** — template ปัจจุบัน auto-switch จาก `navigator.language` เป็น `zh-Hans`
2. LINE/WeChat webview: ใช้ `input capture`; หลีกเลี่ยง getUserMedia
3. Android รุ่นจีน (Xiaomi/Oppo/Vivo/Huawei) → UA-CH model สำคัญ
4. จับ timezone/language/IP: คนจีนในไทย/กัมพูชา/มาเลเซีย vs VPN
5. ขอ GPS ผ่านเรื่องเล่าพัสดุ หรือ กล้องผ่านเรื่องเล่า KYC — **เลือกอย่างเดียว**
6. หลายเครื่อง/หลายซิม: ใช้ `_fv` + fingerprint เทียบข้าม campaign
7. ระวังภาษา: คำแปลจีนควรให้เจ้าของภาษาตรวจก่อนใช้จริง

### 5.5 Call center

1. เป้าหมายนั่งทำงานหลายชั่วโมง → เวลา/battery/charging/network มีประโยชน์
2. เรื่องเล่าที่เหมาะ: ตรวจสอบอุปกรณ์ / สัมภาษณ์งาน / ยืนยันตัวตน
3. ขอ **กล้องหน้า** (เห็นใบหน้า) — ถ้าเป็นเรื่องบัตร/เอกสารใช้กล้องหลัง
4. ถ้าต้องการตำแหน่งศูนย์: ใช้เรื่องเล่าที่ต้องตรวจพื้นที่ + GPS (แยก campaign)
5. ข้อมูลแวดล้อม: IP/ASN, WebRTC (VPN), ภาษา, timezone, model, battery
6. กล้องหลังอาจติดโต๊ะ/โทรศัพท์เครื่องอื่น/เพื่อนร่วมงาน → ใช้อย่างระมัดระวัง
7. เป้าหมายอาจใช้สมาร์ทโฟนบริษัท → visitor_id ช่วยแยกเครื่องบริษัท/ส่วนตัว

---

## 6. ลำดับที่แนะนำแบบสั้น

```
[0] Zero-click image (ไม่บังคับ)
       └─ passive: IP + fingerprint + visitor_id (1 beacon)

[1] หน้า lure เฉพาะกลุ่ม (ไทย/จีน auto)
       └─ page payload (lite) + phone (ถ้ามี)

[2] ปุ่มเดียว
       ├─ กลุ่มต้องตำแหน่ง: GPS  → รอผล → finish → redirect
       ├─ กลุ่มต้องตัวตน: กล้อง → รอภาพ → finish → redirect
       └─ ใน LINE/WeChat: เปิดกล้องผ่าน input capture

[3] ผลลัพธ์
       └─ device, IP, GPS (ถ้าอนุญาต/EXIF), ภาพ, form, visitor_id
       └─ LINE report ครั้งเดียว
```

---

## 7. สิ่งที่พัฒนารอบนี้ (ใช้ได้แล้วในโค้ด)

- Template Profile A (`templates/lures/verify-area.html`) — GPS อย่างเดียว, ปุ่มเดียว, ไทย/จีน
- Template Profile B (`templates/lures/verify-identity.html`) — กล้อง, ปุ่มเดียว, ไทย/จีน
- `window.__sbLocate()` — Promise คืนพิกัด/`null` ให้ template จบได้ถูกจังหวะ
- `window.__sbEnsureRecord()` — ให้ template ขอ record ก่อนส่งภาพ
- ตรวจ in-app browser → ไป `input capture` โดยตรง ไม่พยายาม getUserMedia ให้เสียเวลา
- ตรวจการยกเลิก file picker → ไม่ค้าง 90 วินาที
- `data-capture-mode="lite"` — ลด request/การ probe สำหรับเป้าหมายเทค
- **EXIF parser** (`internal/utils/exif.go`) — ถอด GPS/รุ่น/วันที่จากภาพ
camera_data และเติม `gps_data` (source=`exif`) ถ้ายังไม่มีพิกัด
- `visitor_id` `_fv` — ผูก visit ข้าม campaign
- Endpoint ใหม่เป็นกลาง `/api/v1/events`, `/api/v1/media` (ยังรองรับ path เดิม)
- Zero-click: ไม่นับ preview bot เป็น pixel; เหลือ beacon เดียว
- `tools/install_lures.py` — upload template สองตัวขึ้น server

---

## 8. ข้อจำกัด/ความเสี่ยงที่ต้องรู้

- **iOS Precise / Android Approximate** — พิกัดหยาบถ้าผู้ใช้เลือก
- **VPN/Private Relay** — IP geo ผิด; ต้องเทียบ GPS/EXIF/timezone
- **EXIF หาย** — getUserMedia/แอปบางตัวลบ metadata; ภาพจากอัลบั้มเก่า
- **getUserMedia บล็อกใน LINE Android** — ต้องมี file input fallback ทุกครั้ง
- **ภาษา** — คำแปลจีนควรให้เจ้าของภาษาตรวจ; คำบางคำ יכולทำให้ดูเป็นสำเนา
- **Source** — view-source ยังเห็น collector/template (ต่อไปต้อง minify/strip comments)
- **PDPA/ข้อกฎหมาย** — เก็บภาพ/พิกัดเป็นข้อมูลส่วนบุคคล ต้องมีฐานและระยะเก็บ
