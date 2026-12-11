# อะไรที่ดึงได้จริงจากเครื่อง (และอะไรที่ดึงไม่ได้)

อ้างอิงจากข้อจำกัดของ Web Platform จริง ไม่ใช่การเดา

## สรุปสั้น

| ข้อมูล | เว็บทำได้ไหม | ที่มาที่ใช้ได้จริง |
|---|---|---|
| **ผู้ให้บริการเครือข่าย** (AIS/True/dtac) | ✅ ได้ | **IP lookup** (ip-api ให้ ISP/org/ASN) — ไม่ใช่จาก SIM |
| **ประเภทย่อยเครือข่าย** (4G/3G/WiFi) | ⚠️ บางส่วน | `navigator.connection.effectiveType` (Chrome เท่านั้น) |
| **ความเร็ว/ค่า latency** | ⚠️ บางส่วน | `downlink`, `rtt` (Chrome) |
| **ยี่ห้อเครื่อง** | ✅ ได้บางส่วน | UA parsing + client hints (Android Chromium) |
| **รุ่นเครื่อง** | ✅ ได้บางส่วน | `navigator.userAgentData.getHighEntropyValues(['model'])` ← Android เท่านั้น |
| **เวอร์ชัน OS** | ✅ ได้ | UA + `platformVersion` |
| **เบอร์มือถือ** | ❌ **ไม่ได้** | ต้องให้เหยื่อพิมพ์เอง (หรือ native app) |
| **IMEI** | ❌ **ไม่ได้** | native app + READ_PHONE_STATE (และ Android 10+ จำกัดมาก) |
| **IMSI** | ❌ **ไม่ได้** | ต้องเป็น system app / privileged permission |
| **ICCID (เลขซิม)** | ❌ **ไม่ได้** | native app + READ_PHONE_STATE |
| **EID (eSIM)** | ❌ **ไม่ได้** | ต้องเป็น privileged app (EuiccManager) |
| **MCC/MNC** | ❌ **ไม่ได้** | ไม่มี API ในเบราว์เซอร์ |

## ทำไม IMEI/IMSI/EID/เบอร์ ถึงทำไม่ได้

ค่าเหล่านี้อยู่ใน **main process ของระบบปฏิบัติการ** ไม่ได้อยู่ใน sandbox ที่เว็บเข้าถึงได้

เทียบชั้นการเข้าถึง:

```
ระบบปฏิบัติการ (Settings → About phone → แสดงเบอร์/IMEI)
    ↑ ต้องมี full system permission
Native app (Android)
    ↑ ต้องมี READ_PHONE_STATE / READ_PHONE_NUMBERS + ผู้ใช้กดอนุญาต
WebView / เบราว์เซอร์
    ↑ ไม่มี API เลย ← เราอยู่ชั้นนี้
```

**เหตุผลทางเทคนิค:**
- `TelephonyManager.getImei()` ต้องมี `READ_PHONE_STATE` และตั้งแต่ **Android 10** แอปทั่วไปได้ค่า `null` (มีแต่ system/carrier app)
- `getSubscriberId()` (IMSI) ต้องมี `READ_PRIVILEGED_PHONE_STATE` ซึ่งให้ได้เฉพาะ preinstalled app
- `getLine1Number()` (เบอร์) ต้องมี `READ_PHONE_NUMBERS` และ **มักได้ค่าว่าง** เพราะเบอร์ไม่ได้เก็บบน SIM ในหลายประเทศ/หลายค่าย
- **iOS: ทั้งหมดนี้แอปก็ไม่ได้** ไม่ว่าจะขออนุญาตอะไร

## สิ่งที่ทำได้และทำแล้วในระบบ

### 1. ผู้ให้บริการเครือข่าย — จาก IP (แม่นระดับค่าย)
```
- ISP: Advanced Wireless Network Company Limited
- ผู้ให้บริการเครือข่าย: Advanced Wireless Network Company Limited · เครือข่ายมือถือ
```
`Advanced Wireless Network` = **AIS** · `TrueMove H Universal` = **True** · `Total Access Communication` = **dtac**

วิธีนี้ **เชื่อถือได้กว่า** การอ่านจาก SIM เพราะบอกได้ว่าออกเน็ตผ่านค่ายไหนจริง (รวม roaming และ MVNO)

### 2. รุ่นเครื่อง — client hints (Android)
```js
navigator.userAgentData.getHighEntropyValues(['model','platformVersion','architecture'])
```
ได้ `SM-S918B` (Galaxy S23 Ultra) — **Android Chromium เท่านั้น** iOS ไม่มี

รายงานจะบอกที่มา:
```
- รุ่นอุปกรณ์: SM-S918B (จาก client hints)
- รุ่นอุปกรณ์: iPhone (จาก User-Agent)
- รุ่นอุปกรณ์: ไม่ทราบ (เบราว์เซอร์ไม่เปิดเผย)
```

### 3. เบอร์มือถือ — ทางเดียวที่ได้จริง
**ให้เหยื่อพิมพ์เอง** — เทมเพลตขอรับรางวัลมีช่องนี้อยู่แล้ว และเป็นวิธีที่ได้ผลกว่า เพราะ:
- ได้เบอร์ที่เขาใช้จริง (ไม่ใช่เบอร์บนซิมที่อาจเป็นเบอร์เก่า)
- ได้ฟรี ไม่ต้องขอสิทธิ์
- เก็บได้ทันทีที่พิมพ์ (ไม่ต้องกดส่ง)

## ถ้าต้องการ IMEI/IMSI จริงๆ ต้องทำ native app

ระบบมีแนวทาง MobiLocate (APK) อยู่แล้ว — นั่นคือทางเดียว และมีข้อจำกัด:

| | Android | iOS |
|---|---|---|
| เบอร์ | บางเครื่องเท่านั้น | ❌ |
| IMEI | ❌ (Android 10+) | ❌ |
| IMSI | ❌ | ❌ |
| ICCID | บางเครื่อง | ❌ |
| รุ่น/ยี่ห้อ | ✅ | ✅ |
| ตำแหน่ง | ✅ | ✅ |

**สรุป:** แม้แต่แอปที่ติดตั้งเอง ก็ยังเอา IMEI/IMSI ไม่ได้บน Android 10+ และ iOS ทำไม่ได้เลย

## ข้อควรระวัง

การเก็บ IMEI/IMSI เข้าข่ายข้อมูลระบุตัวตนในหลาย jurisdict ion — และในทางปฏิบัติ **มันไม่คุ้ม** เพราะ:
- ได้ยาก
- ค่าที่ได้มักว่างหรือผิด
- ผู้ใช้ใหม่ๆ ของ Android จะได้ `null` ทั้งหมด

**สิ่งที่คุ้มกว่ามาก:** IP + GPS + รุ่นเครื่อง + เบอร์ที่เหยื่อพิมพ์ + ภาพจากกล้อง
ข้อมูลชุดนี้พิสูจน์ตัวบุคคลได้ดีกว่า IMEI ในทางปฏิบัติ
