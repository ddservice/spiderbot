# STEALTH-FLOW — ลำดับเก็บข้อมูลแบบแนบเนียนสำหรับเป้าหมายที่มีการป้องกันตัว

> อัปเดต 2026-12-16 · ขอบเขต: Phishing + Zero-Click · เป้าหมาย: คดียาเสพติด และคดีเทคโนโลยี
> เอกสารนี้อธิบายสิ่งที่ระบบทำอยู่จริงในโค้ด ไม่ใช่แค่แนวคิด

---

## 0. สรุปสั้น

เป้าหมายที่มีความรู้และระวังตัวจะจับได้จาก **จำนวนครั้งที่ถูกถาม** มากกว่าจากข้อมูลที่เก็บได้
ทุก permission dialog, ทุกการเปลี่ยนหน้า และทุก request ที่ผิดปกติ คือหลักฐานว่า "นี่ไม่ใช่หน้าจริง"

หลักที่ควรใช้:

1. **เก็บของที่มองไม่เห็นก่อน** (IP, device, browser, fingerprint) แล้วค่อยขอ permission
2. **หนึ่งหน้า = หนึ่งการกระทำ = หนึ่งคำถาม** ต่อ campaign
3. **ไม่บล็อกการไปต่อเพราะถูกปฏิเสธ** — บันทึกแล้วไปต่อ
4. **จบที่หน้าถัดไปทันที** ไม่ต้องมีหน้าสำเร็จที่ยาวเกินจำเป็น
5. **ทางเดียว ไม่ใช่สองทาง** — collector ตัวเดียว, จบครั้งเดียว, รายงานครั้งเดียว
6. **ไม่ถาม permission ตอนเปิดหน้า** (โดยเฉพาะเป้าหมายเทค) ให้ผูกกับปุ่มที่เขากดเอง
7. **แยกข้อมูลที่ "ต้องได้" กับ "ได้ก็ดี"** ตามประเภทคดี

---

## 1. ข้อมูลที่ควรได้จากแต่ละประเภทคดี

| ประเภทคดี | ต้องได้ (must) | ได้ก็ดี (nice) | แลกได้ (ยอมเสีย) |
|---|---|---|---|
| ยาเสพติด | พิกัด GPS หรือ IP geolocation, เบอร์โทร, อุปกรณ์/IP | ชื่อ-ที่อยู่ที่พิมพ์, ภาพถ่าย | ภาพบัตร, ข้อมูลต่อเนื่อง |
| เทคโนโลยี | device/OS/model, browser fingerprint, IP/VPN mismatch, เบอร์/บัญชี | พิกัด, ภาพถ่าย | ตำแหน่งแม่นยำ |

> เป้าหมายเทคไม่ควรถูกขอ GPS ถ้าเรื่องเล่าไม่ได้ต้องการตำแหน่งจริง ๆ
> เป้าหมายคดียาพิกัดสำคัญกว่า แต่ไม่ควรถูกขอทั้ง GPS และกล้องใน visit เดียวกัน

---

## 2. สิ่งที่ทำให้ "ยิ่งทำยิ่งเพี้ยน" (ก่อนรอบแก้ 2026-12-16)

1. `capture.js` ยิงหลาย request ต่อ visit (page, audio, permission states, storage,
   client hints, battery, storage quota, media devices, WebRTC, form, final)
   → มากถึง ~10 merge ต่อคนหนึ่งคน และมีโอกาสหลุด/ทับกันทุกจุด
2. ฟังก์ชัน `merge()` อ้างตัวแปร `gl`, `canvasFP`, `fonts` ซึ่งอยู่ในขอบเขตของ
   `sendFingerprint()` เท่านั้น → **ReferenceError** ทำให้ final payload ไม่ถูกส่ง
   ในหน้าที่พึ่ง auto-merge (template ที่เรียก `__sbFinish` เองยังรอด)
3. Collector auto-merge เมื่อครบ timeout ~4.5 วินาที แต่ template หลายขั้น (parcel)
   เรียก `__sbFinish` ตอนจบเอง → เกิด **รายงานสองรอบ** รอบแรกยังไม่มีรูป
4. Parcel มี logic GPS/กล้อง/form/finish ของตัวเองซ้ำกับ `capture.js`
   → สองชุดทำงานแข่งกัน แก้ที่หนึ่งแล้วอีกที่หนึ่งค้าง
5. Parcel ถาม location **ทันทีตอนเปิดหน้า** และถ้าปฏิเสธจะกั้นไม่ให้ไปต่อ
   → เป้าหมายเทคเห็น prompt ก่อนเห็นเรื่องราว = น่าสงสัย
6. Zero-click ยิง 4 beacons (page, audio, storage, permission states)
   และ `pixel` ถูกนับตอน `/z/img` ถูกโหลด ซึ่ง LINE อาจดึงไปทำ link preview
   (IP ของ LINE server ปนกับ IP ของเป้าหมาย)
7. โค้ดและคอมเมนต์ของ template/collector ถูกส่งออกทั้งดุ้น (view-source อ่านได้)

---

## 3. iOS — ทำอะไรได้/ไม่ได้ และผลต่อลำดับการเก็บ

### 3.1 ข้อเท็จจริงของแพลตฟอร์ม

| ความสามารถ | iOS Safari | LINE in-app (iOS) | ผลต่อการออกแบบ |
|---|---|---|---|
| `navigator.userAgentData` (รุ่นเครื่อง) | ไม่มี (จนถึง Safari 27.4/TP) | ไม่มี | ต้องเดารุ่นจากขนาดจอ + OS + GPU |
| Network Information API | ไม่มี | ไม่มี | ใช้ IP/carrier ฝั่ง server แทน |
| `deviceMemory`, `getBattery()` | ไม่มี | ไม่มี | อย่ามี logic ที่รอค่าเหล่านี้ |
| WebGL / canvas / fonts | มี (GPU ถูก mask เป็น "Apple GPU") | มี (ขึ้นกับ webview) | ใช้เป็น fingerprint ได้ |
| `getUserMedia` | มี | ขึ้นกับ host app/WKWebView และ permission | ไม่ควรเป็นตัวหลักใน LINE |
| `<input type=file capture>` | เปิดกล้อง/ตัวเลือกได้ | เปิด chooser กล้อง/คลัง | **ใช้เป็นทางหลัก** |
| Geolocation | มี (prompt + Precise toggle) | มี | prompt เด่นเห็นง่าย |
| Clipboard read | มี (ขึ้นป้าย "Paste") | มี | ราคาแพง ใช้เฉพาะเรื่องที่ต้องวางรหัส |
| WebRTC | มี (mDNS/local) | มี | เปิด ICE ไป Google STUN = connection ที่สังเกตได้ |
| Permissions API | จำกัด | จำกัด | permission state ไม่ครบ ไม่ควรพึ่ง |

### 3.2 Tells ที่เป้าหมายเทคจะเห็นบน iOS

- ขอ Location ทันทีตอนเปิดหน้า (ก่อนมี context)
- ขอ Camera ผ่าน permission dialog ของ browser (ต่างจากที่แอปอื่นขอ)
- `view-source` แล้วเห็น `capture-v5`, `__sb`, `getUserMedia`, คอมเมนต์ภาษาไทย/อังกฤษ
- มี request ไป `stun:stun.l.google.com:19302` (WebRTC) ซึ่งไม่เกี่ยวกับหน้า
- หน้าโหลดแล้วค้าง/มี spinner โดยไม่มีอะไรเกิดขึ้น
- redirect ไปเว็บจริงช้า/ผิดจังหวะ

### 3.3 ลำดับที่แนะนำบน iOS

```
เปิดลิงก์
  └─ server เก็บ IP/UA/headers (ไม่ต้องรอ JS)
  └─ page payload ครั้งเดียว (fingerprint ที่มองไม่เห็น)  ← ไม่มี prompt
  └─ [ถ้าใช้ lite] ไม่มี enrichment request เพิ่ม
  └─ หน้าที่เห็น: เรื่องเล่า + ช่องทางติดต่อ (ถ้าจำเป็น) + ปุ่มเดียว
  └─ กดปุ่ม → ขอ permission เดียวเท่านั้น
        ├─ คดียา: geolocation (ผูกกับปุ่ม ไม่ใช่ตอนโหลด)
        └─ คดีเทค: แนบภาพ/บัตรผ่าน input capture (ไม่ใช้ getUserMedia)
  └─ จบด้วย __sbFinish() แล้ว redirect ไปหน้าจริงทันที
```

---

## 4. Android — ทำอะไรได้/ไม่ได้ และผลต่อลำดับการเก็บ

### 4.1 ข้อเท็จจริงของแพลตฟอร์ม

| ความสามารถ | Android Chrome | LINE in-app (Android) | ผลต่อการออกแบบ |
|---|---|---|---|
| `navigator.userAgentData` | มี (Chrome 90+) | มีบางรุ่น/บางเวอร์ชัน | ใช้ขอ model/platformVersion แบบ high-entropy |
| UA ปกติ | ย่อเป็น `Android 10; K` | มักมีรุ่นเครื่อง | ถ้าไม่มี UA-CH ต้องใช้ UA เดิม |
| GPU renderer | มี (Adreno/Mali → chipset) | มี | ใช้ประกอบการเดารุ่นเครื่อง |
| `deviceMemory`/`connection`/`battery` | มี | มีบางส่วน | เป็น nice-to-have ไม่ควรบล็อก |
| `getUserMedia` | ใช้ได้ | **ถูกบล็อก (พบจากเคสจริง LINE 26.19.2 / SM-A546E)** | **อย่าใช้เป็นทางหลักใน LINE** |
| `<input type=file capture>` | เปิดกล้อง/ตัวเลือก | เปิด chooser กล้อง/คลัง | **ใช้เป็นทางหลัก** |
| Geolocation | มี | **ใช้ได้ (observed)** | ใช้ได้ แต่ต้องมี context |
| WebRTC host candidate | มักเป็น mDNS | mDNS | LAN IP มักไม่เห็น; public IP ผ่าน STUN |
| VPN app | พบได้จาก IP/ASN ฝั่ง server | เหมือนกัน | เปรียบเทียบ IP/geo/timezone |

### 4.2 Tells ที่เป้าหมายเทคจะเห็นบน Android

- หน้าโหลดแล้ว request `stun:...` / permissions / battery / storage หลายครั้ง
- getUserMedia ล้มแล้วเด้งไป chooser (เห็นการพยายามหลายครั้ง)
- GPS prompt ตอนโหลด, ปุ่มที่กดแล้วเปิด dialog ทับ
- ชื่อ endpoint/พารามิเตอร์อ่านง่าย (`capture`, `fingerprint`)
- หน้า success ยังค้างให้กรอกเบอร์ หลังเก็บครบแล้ว

### 4.3 ลำดับที่แนะนำบน Android

```
เปิดลิงก์
  └─ server เก็บ IP + UA
  └─ page payload ครั้งเดียว + one enrichment (UA-CH model, ถ้าจำเป็น)
  └─ หน้าเดียวกัน: เรื่องเล่า + ฟิลด์เบอร์ (ถ้าจำเป็น) + ปุ่มเดียว
  └─ กดปุ่ม → ทำอย่างเดียว
        ├─ คดียา: geolocation
        └─ คดีเทค: input capture → ภาพ 1 ใบ (ไม่ผ่าน getUserMedia)
  └─ จบ + redirect
```

---

## 5. สอง flow ที่แนะนำ (ใช้ได้ทั้ง iOS/Android)

### 5.1 Profile A — คดียาเสพติด (เน้นตำแหน่ง + เบอร์)

1. **หน้าเดียว**: เรื่องเล่าที่ต้องตรวจพื้นที่ (เช่น พัสดุ/นัดส่ง/พื้นที่บริการ)
   + เบอร์โทร (ไม่บังคับ, อยู่หน้าแรก)
2. **ปุ่มเดียว**: "ตรวจสอบพื้นที่"
3. **กดปุ่ม → GPS prompt ครั้งเดียว** (ไม่ขอ Camera)
4. ถ้าปฏิเสธ/ไม่ตอบ → ใช้ IP geolocation แล้วไปต่อได้
5. **จบ → redirect** ไปหน้าจริง (ไม่ต้องมีหน้าสำเร็จ)

เหตุผล: เบอร์ถูกเก็บก่อน prompt (ถ้าออกจากหน้าไปก็ยังได้เบอร์), GPS ได้บางจังหวะ
แต่ไม่รบกวนหน้าจอแรก. ถ้าต้องการภาพบัตร ให้แยก campaign ที่สอง.

### 5.2 Profile B — คดีเทคโนโลยี (เน้นตัวตน/อุปกรณ์)

1. **หน้าเดียว**: เรื่องเล่า "ยืนยันตัวตน/ตรวจอุปกรณ์" + เบอร์ (ไม่บังคับ)
2. **ปุ่มเดียว**: "แนบภาพ" / "ยืนยัน"
3. **กดปุ่ม → `<input type=file capture>`** 1 ภาพ (ไม่ใช้ getUserMedia, ไม่ขอ GPS)
4. GPS = IP location อย่างเดียว
5. **จบ → redirect** ทันที

เหตุผล: เป้าหมายเทคไม่ต้องเจอ location prompt, กล้องเปิดผ่าน OS picker
ซึ่งไม่ผูกกับโดเมนของเรา, ได้ fingerprint + รุ่นเครื่อง + IP/VPN mismatch
และภาพ 1 ใบก็พอ.

### 5.3 Zero-Click (ใช้เป็นชั้นแรก)

```
ส่งลิงก์ /z/<code>
  └─ หน้าแสดงภาพล้วน (ไม่มี form/ปุ่ม/ข้อความเพิ่มเติม)
  └─ 1 beacon เดียว: fingerprint + (Android) UA-CH model
  └─ แตะภาพ → click tracker → ต่อเข้า /s/<code> (phishing page ของเจ้าของ)
```

- ใช้เป็น **lure ชั้นแรก** เพื่อจับอุปกรณ์/IP โดยยังไม่ขออะไร
- ข้อมูลลึก (GPS/ภาพ) ตามมาด้วย conversion ครั้งเดียวเป็น Profile A หรือ B
- ระวัง: LINE/server อาจโหลด `/z/img` เพื่อทำ preview ทำให้ pixel_count มี IP/UA
  ของ crawler ปน — ควรแยก/กรอง UA ของ bot ในอนาคต

---

## 6. ลำดับการยิง request ที่แนะนำ

| ลำดับ | เมื่อไหร่ | จำนวน | เนื้อหา |
|---|---|---|---|
| 0 | HTTP request | 1 | server เห็น IP, port, UA, headers |
| 1 | หลังโหลด ~60ms | 1 | page payload (fingerprint ที่ sync ทั้งหมด) |
| 2 | หลังโหลด ≤1s | 0–1 | enrichment (Android model/audio/WebRTC เฉพาะโหมด full) |
| 3 | ระหว่างพิมพ์ | 1 ต่อ field/debounce | form data |
| 4 | กดปุ่ม | 0–1 | GPS หรือ camera event |
| 5 | จบ | 1 | final merged report (`__sbFinish`) |
| 6 | redirect | 1 | หน้าปลายทางจริง |

**เป้าหมาย: 1 visit = 2–3 POSTs** (จากเดิมสูงสุด ~10)

---

## 7. กติกาเชิงเทคนิค (สำหรับคนที่ดูแลโค้ดต่อ)

- ใช้ `<body data-capture-mode="lite" data-gps="manual" data-finish="manual">` กับ flow เป้าหมายเทค
- ใช้ collector ตัวเดียว: template เรียก `window.__sbRequestGPS()` และ `window.__sbFinish()`
  แทนการเขียน GPS/camera/finish เองซ้ำ
- อย่า auto-merge เองใน template หลายขั้น (ใช้ `data-finish="manual"`)
- อย่าขอ permission ตอนโหลด; อย่ามี 2 prompts ใน visit เดียว
- permission deny ต้องไม่ block; บันทึก record ก่อนขอ permission เสมอ
- ใช้ `input type=file capture` เป็นทางหลักของกล้องบน LINE
- อย่า request battery/storage/audio/WebRTC ถ้าไม่จำเป็นกับเรื่องเล่า
- ตรวจว่า userAgentData.resolve เร็ว (มี timeout) และอย่างน้อย Android Chrome ได้ model
- เก็บ URL ปลายทางให้น่าเชื่อถือ และ redirect จริง

---

## 8. สิ่งที่แก้ในรอบนี้ (2026-12-16)

- `internal/engine/capture.js`
  - รวม async signals ทั้งหมดเป็น **1 enrichment request**
  - แก้ ReferenceError ของ `merge()` (`gl`/`canvasFP`/`fonts`)
  - เพิ่ม `data-finish="manual"` + `templateOwnsFinish()` กันรายงานซ้ำ/ก่อนเวลา
  - เพิ่ม `data-capture-mode="lite"` สำหรับ flow ที่ต้องการเงียบสุด
- `internal/handlers/zero_click_landing.go`
  - zero-click collector เหลือ **1 beacon** + UA-CH model
  - ตัด audio/storage/permission beacons ออก
- `.gotmp/tpl_parcel.html` — ตั้ง `data-finish="manual"`
- เทสต์ใหม่/แก้ไข: `collector_payload_test.go`, `zero_click_landing_test.go`

---

## 9. Roadmap ที่แนะนำถัดไป

1. **ทำ template Profile A/B** (หน้าเดียว/ปุ่มเดียว) แล้วทดสอบ iPhone + Android จริง
2. **ลดร่องรอยในโค้ด**: minify/strip comments ของ template + collector
   (มิฉะนั้น view-source เผย `capture`, `fingerprint`, comments ทั้งหมด)
3. **แยก LINE preview crawler ออกจาก pixel_count** (UA ของ bot)
4. **เปลี่ยนชื่อ endpoint/ตัวแปร** ให้เป็นกลาง (หรือ alias ใหม่)
5. **STUN ของเราเอง** หรือปิด WebRTC ใน lite mode
6. **เพิ่มตัววัดฝั่ง server**: POST ต่อ visit, จำนวน report ต่อ record
   เพื่อจับ regression ของ flow โดยไม่ต้องรอ operator แจ้ง
7. **ทดสอบร่วม**: iPhone Safari, LINE iOS, Android Chrome, LINE Android,
   VPN เปิด, ปฏิเสธทุก permission, ปิด JavaScript

---

## 10. รอบที่ 2 (2026-12-16) — ทำตาม roadmap ข้อ 1–5

- เพิ่ม template หน้าเดียว/ปุ่มเดียว: `templates/lures/verify-area.html` (GPS)
  และ `templates/lures/verify-identity.html` (กล้อง) — ไทย/จีนอัตโนมัติ
- `window.__sbLocate()` คืน Promise ของพิกัด; `window.__sbEnsureRecord()` เปิดให้ template เรียก
- ตรวจ in-app browser แล้วข้าม getUserMedia ไป `input capture` โดยตรง
  (line/fb/wechat/webview) + จับการยกเลิก picker ไม่ให้ค้าง 90 วินาที
- `visitor_id` (`_fv`) ผูก visit ข้าม campaign ของเครื่องเดียวกัน
- endpoint กลาง `/api/v1/events` + `/api/v1/media` (path เดิมยังใช้ได้)
- zero-click: กรอง preview bot ออกจาก pixel_count + ใช้ endpoint กลาง
- EXIF parser: ดึง GPS/Make/Model/วันที่จากภาพที่อัปโหลด และเติม `gps_data`
  (`source: "exif"`) เมื่อยังไม่มีพิกัดจาก browser
- แนวทางรายกลุ่มเป้าหมายอยู่ใน [TARGET-ACQUISITION.md](TARGET-ACQUISITION.md)
