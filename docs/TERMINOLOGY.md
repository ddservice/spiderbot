# มาตรฐานศัพท์เมนู (Menu terminology standard)

หลักการ: **คำอังกฤษเชิงเทคนิคคือชื่อทางการ** (canonical name) และ**ภาษาไทยคือคำอธิบาย**
(local label) — รูปแบบเดียวกับเครื่องมือความมั่นคงปลอดภัยสากล เช่นชุดเครื่องมือ Kali Linux
ที่จัดกลุ่มตามขั้นตอนการทำงาน (Information Gathering, Vulnerability Analysis,
Exploitation Tools, Sniffing & Spoofing, Post Exploitation, Forensics, Reporting Tools,
Social Engineering Tools, System Services) ไม่ใช่ตามชื่อผลิตภัณฑ์

ชื่อเมนูต้องบอก **งานที่ทำ** ไม่ใช่ชื่อเล่นของระบบ และต้องคงคำเทคนิคที่ช่างรักษาความปลอดภัย
รู้จักไว้เป็นภาษาอังกฤษ (Zero-Click, Webhooks, Analytics, A/B Testing)

## เมนูหลัก (canonical)

| กลุ่ม | ป้ายไทย | ชื่อทางการ (EN) | เส้นทาง | หน้าที่ |
|---|---|---|---|---|
| ภาพรวม | แดชบอร์ด | Dashboard | `/admin/dashboard` | ภาพรวมระบบและเหตุการณ์ล่าสุด |
| ปฏิบัติการ | แคมเปญ | Campaigns | `/admin/campaigns` | สร้าง/จัดการแคมเปญและลิงก์ติดตาม |
| ปฏิบัติการ | เทมเพลต | Templates | `/admin/templates` | หน้าเว็บปลอมที่เหยื่อเห็น (มี versioning) |
| ปฏิบัติการ | ทดสอบ A/B | A/B Testing | `/admin/ab-test` | เปรียบเทียบผลของสองเทมเพลต |
| ปฏิบัติการ | Zero-Click | Zero-Click | `/admin/zero-click` | ส่งภาพ/ลิงก์ผ่าน LINE, SMS, Telegram |
| ติดตาม | ติดตามอุปกรณ์ | Device Tracking (MobiLocate) | `/admin/mobilocate` | จับคู่อุปกรณ์, พิกัด GPS, เขตแจ้งเตือน |
| ข้อมูล | วิเคราะห์ | Analytics | `/admin/analytics` | สถิติ realtime, พื้นที่, อุปกรณ์, ไทม์ไลน์, export |
| ข้อมูล | คลังภาพ | Media Library | `/admin/photos` | คลังภาพสำหรับ Zero-Click |
| เชื่อมต่อ | Webhooks | Webhooks | `/admin/webhooks` | ส่งเหตุการณ์ออกระบบภายนอก |
| จัดการระบบ | ผู้ใช้ | Users | `/admin/users` | บัญชีและสิทธิ์ (admin/manager/operator/viewer) |
| จัดการระบบ | บันทึกกิจกรรม | Audit Log | `/admin/audit-log` | ทุก mutating request พร้อมผู้ใช้/IP |
| จัดการระบบ | ตั้งค่า | Settings | `/admin/settings` | การตั้งค่าระบบ |

## คำศัพท์ในเนื้อหา (glossary)

| ใช้แบบนี้ | ไม่ใช้ | เหตุผล |
|---|---|---|
| Zero-Click | Zero Click, Zeroclick | รูปมาตรฐานอุตสาหกรรม (มีขีด) |
| A/B Testing | AB Test, ABTesting | ชื่อทางการ |
| Media Library | Photos, รูปภาพ (เมื่อหมายถึงเมนู) | บอกว่าเป็นคลังสื่อ ไม่ใช่แค่รูป |
| Device Tracking | MobiLocate (เมื่อหมายถึง *งาน*) | MobiLocate คือชื่อผลิตภัณฑ์ย่อย งานคือติดตามอุปกรณ์ |
| Webhooks | Webhook, เว็บฮุก | พหูพจน์ตามหน้าจอจัดการ |
| Audit Log | Log, ประวัติ, Activity | เป็นศัพท์มาตรฐานของระบบ |
| Campaigns | งาน, โปรเจกต์, แคมเปญ (ภาษาอังกฤษในตาราง) | ตรงกับ API |
| Templates | Template, แม่แบบ, ธีม | ตรงกับ API |
| Targets | เป้าหมาย, เหยื่อ (ใน UI) | API ใช้ targets |
| Captures / Records | ข้อมูล, ดาต้า, แถวข้อมูล | ตรงกับ data_records |
| IP Address | ไอพี | ค่าคงที่ทางเทคนิค |
| GPS / Latitude / Longitude / accuracy | พิกัด, ละติจูด | ค่าคงที่ทางเทคนิค |
| Session | เซสชัน | ตรงกับ API |
| Geofence | เขตพื้นที่ | ใช้คู่กันได้: "เขตแจ้งเตือน (Geofence)" |

## สถานะ (status vocabulary)

| ค่า API | ป้ายแสดง | สี (app.css) |
|---|---|---|
| `active` | ใช้งาน | `.pill-active` (เขียว) |
| `pending` | รอตรวจ | `.pill-pending` (เหลืองอำพัน) |
| `expired` | หมดอายุ | `.pill-expired` (เทา) |
| `paused` | หยุดชั่วคราว | `.pill-muted` (เทา) |
| `deleted` | ลบแล้ว | `.pill-deleted` (เทา ขีดฆ่า) |
| `connected` / `tracking` | เชื่อมต่อแล้ว / ติดตามอยู่ | `.pill-active` |
| `disconnected` | ตัดการเชื่อมต่อ | `.pill-muted` |

## หลักการเขียน (copy rules)

1. ปุ่มบอกสิ่งที่เกิดขึ้น: "สร้างแคมเปญ", "บันทึก", "ส่ง" ไม่ใช่ "ตกลง" หรือ "ยืนยัน" ลอยๆ
2. ข้อผิดพลาดบอกปัญหา **และ** ทางแก้: "โหลดไม่สำเร็จ" + ปุ่ม "ลองใหม่"
3. ค่าที่ไม่รู้คือ `—` หรือ "ไม่ทราบ" ไม่ใช่การเดา
4. ไม่มี em-dash (—) ในข้อความ UI ใช้ช่องว่าง จุด หรือจุลภาค
5. ตัวเลขแสดงด้วย `tabular-nums` และคั่นหลักพันแบบไทย `toLocaleString('th-TH')`
6. วันที่ `toLocaleDateString('th-TH')` เวลา `toLocaleTimeString('th-TH')` หน่วยวินาทีสำหรับเหตุการณ์

## ที่มาของการจัดกลุ่ม

เทียบกับ Kali Linux:
- **Operations** ≈ Exploitation Tools / Social Engineering Tools (สิ่งที่ลงมือทำ)
- **Tracking** ≈ Post Exploitation / Sniffing & Spoofing (สิ่งที่เก็บจากเป้าหมาย)
- **Data** ≈ Reporting Tools (สิ่งที่ได้กลับมาและการวิเคราะห์)
- **Integrations** ≈ System Services (การเชื่อมต่อระบบภายนอก)
- **Administration** ≈ การจัดการบัญชีและการตั้งค่า

ต่างจาก Kali ตรงที่ผลิตภัณฑ์นี้เป็น *แพลตฟอร์มติดตามแบบมีศูนย์ควบคุม* ไม่ใช่ชุดคำสั่ง
ดังนั้นเมนูจึงเรียงตาม **งานที่ผู้ใช้ทำบ่อย** (แดชบอร์ด → แคมเปญ → ข้อมูล) ไม่ใช่ตามหมวด
เครื่องมือ
