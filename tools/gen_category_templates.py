"""Generate one landing page per bait category.

The bait library already carries 14 framings and their message text. What was missing
was a page for each: only a handful of hand-written templates existed, so most
categories could send a message that led to a generic fallback.

Every page here shares one shell — the same form mechanics, the same validation, the
same thank-you step — and differs only in the copy: headline, sub-line, field labels
and the promise that closes the page. That keeps them consistent and makes adding a
category a data change rather than a copy-paste.

Deliberately shared, because inconsistency is what makes a page look fake:
  - one field style, one button style, one error style
  - phone input formatted as the victim types
  - the first OTP attempt is rejected, so the second reveals the real code
  - a closing line that explains what happens next, so the page never dead-ends

Deliberately per-category:
  - the headline and what is being claimed
  - the fields asked for (a delivery page asks for an address, a survey does not)
  - the closing promise (a callback for prizes, an update for a parcel)

Usage:
    python tools/gen_category_templates.py [--out DIR]
"""

from __future__ import annotations

import argparse
import io
import json
import os
import sys

if hasattr(sys.stdout, "reconfigure"):
    sys.stdout.reconfigure(encoding="utf-8", errors="replace")

# Each entry: slug, title (Thai), headline, sub, fields, closing, accent colour.
# `fields` drives the form: id -> (label, placeholder, type, hint).
CATEGORIES = [
    {
        "slug": "prize",
        "category": "prize",
        "name": "ถูกรางวัล",
        "accent": "#123a6b",
        "kicker": "ยินดีด้วย! คุณเป็นผู้โชคดี",
        "headline": "คุณได้รับรางวัลเงินสด 15,000 บาท",
        "badge": "เงินสด · มูลค่า 15,000 บาท",
        "sub": "เจ้าหน้าที่จะติดต่อกลับเพื่อยืนยันการรับรางวัล กรุณายืนยันเบอร์โทรศัพท์ที่ใช้ติดต่อได้จริง",
        "fields": [
            ("name", "ชื่อ-นามสกุล", "ชื่อจริงตามบัตรประชาชน", "text", "ใช้สำหรับออกหนังสือรับรางวัล"),
            ("phone", "เบอร์โทรศัพท์มือถือ", "08X-XXX-XXXX", "tel", "เจ้าหน้าที่จะโทรยืนยันที่เบอร์นี้"),
        ],
        "closing": "เจ้าหน้าที่จะโทรติดต่อภายใน 24 ชั่วโมง เพื่อยืนยันตัวตนและโอนรางวัล",
    },
    {
        "slug": "lottery",
        "category": "lottery",
        "name": "สลากกินแบ่งถูกรางวัล",
        "accent": "#0f5132",
        "kicker": "ผลตรวจรางวัลสลากฯ",
        "headline": "สลากของคุณถูกรางวัลที่ 2",
        "badge": "รางวัลที่ 2 · 200,000 บาท",
        "sub": "ระบบตรวจพบเลขสลากของคุณตรงกับรางวัลที่ 2 กรุณายืนยันข้อมูลเพื่อรับเงินรางวัล",
        "fields": [
            ("name", "ชื่อ-นามสกุล", "ชื่อจริงตามบัตรประชาชน", "text", "ต้องตรงกับผู้ถือสลาก"),
            ("phone", "เบอร์โทรศัพท์มือถือ", "08X-XXX-XXXX", "tel", "ใช้แจ้งนัดรับเงินรางวัล"),
            ("ticket", "เลขสลาก 6 หลัก", "______", "text", "ระบุเลขชุดและเลขสลากให้ครบ"),
        ],
        "closing": "สำนักงานสลากจะติดต่อกลับภายใน 1 วันทำการ เพื่อนัดหมายการรับเงิน",
    },
    {
        "slug": "parcel",
        "category": "parcel",
        "name": "พัสดุตกค้าง",
        "accent": "#8a4b0f",
        "kicker": "แจ้งเตือนพัสดุ",
        "headline": "พัสดุของคุณตกค้างที่ศูนย์คัดแยก",
        "badge": "รอรับ 1 ชิ้น · เลขพัสดุ TH4829137",
        "sub": "ไม่สามารถนำจ่ายได้เนื่องจากที่อยู่ไม่ครบ กรุณายืนยันที่อยู่และเบอร์ติดต่อเพื่อให้จัดส่งอีกครั้ง",
        "fields": [
            ("name", "ชื่อผู้รับ", "ชื่อ-นามสกุลผู้รับพัสดุ", "text", "ต้องตรงกับหน้าซอง"),
            ("phone", "เบอร์โทรศัพท์", "08X-XXX-XXXX", "tel", "พนักงานจะโทรก่อนนำจ่าย"),
            ("address", "ที่อยู่จัดส่ง", "บ้านเลขที่ ถนน ตำบล อำเภอ จังหวัด", "text", "ระบุให้ครบเพื่อหลีกเลี่ยงการคืนพัสดุ"),
        ],
        "closing": "พัสดุจะถูกจัดส่งใหม่ภายใน 2 วันทำการ พนักงานจะโทรแจ้งก่อนถึง",
    },
    {
        "slug": "bank",
        "category": "bank",
        "name": "ธนาคารแจ้งรายการผิดปกติ",
        "accent": "#1b3a6b",
        "kicker": "แจ้งเตือนความปลอดภัย",
        "headline": "พบรายการโอนเงินที่ผิดปกติ",
        "badge": "รายการต้องสงสัย 1 รายการ · 8,900 บาท",
        "sub": "ระบบระงับรายการไว้ชั่วคราว กรุณายืนยันตัวตนเพื่อให้เจ้าหน้าที่ตรวจสอบและคืนสถานะบัญชี",
        "fields": [
            ("name", "ชื่อ-นามสกุล", "ชื่อตามบัญชีธนาคาร", "text", "ต้องตรงกับเจ้าของบัญชี"),
            ("phone", "เบอร์โทรศัพท์ที่ผูกบัญชี", "08X-XXX-XXXX", "tel", "ใช้ยืนยันตัวตนกับเจ้าหน้าที่"),
        ],
        "closing": "เจ้าหน้าที่ฝ่ายความปลอดภัยจะติดต่อกลับภายใน 2 ชั่วโมง ในเวลาทำการ",
    },
    {
        "slug": "gov",
        "category": "gov",
        "name": "หน่วยงานราชการ",
        "accent": "#4a1b6b",
        "kicker": "ประกาศจากหน่วยงาน",
        "headline": "ท่านมีหนังสือที่ต้องดำเนินการ",
        "badge": "หนังสือด่วน · เลขที่ ภก 4829/2569",
        "sub": "มีหนังสือแจ้งจากหน่วยงานที่ยังไม่ได้ดำเนินการ กรุณายืนยันข้อมูลเพื่อรับเอกสารและนัดหมาย",
        "fields": [
            ("name", "ชื่อ-นามสกุล", "ชื่อ-นามสกุลตามบัตรประชาชน", "text", "ใช้ค้นหาเลขคดี/เรื่อง"),
            ("phone", "เบอร์โทรศัพท์", "08X-XXX-XXXX", "tel", "เจ้าหน้าที่จะโทรนัดหมาย"),
        ],
        "closing": "เจ้าหน้าที่จะติดต่อกลับเพื่อแจ้งรายละเอียดและนัดหมายภายใน 3 วันทำการ",
    },
    {
        "slug": "telecom",
        "category": "telecom",
        "name": "เครือข่ายมือถือ",
        "accent": "#0b5563",
        "kicker": "แจ้งเตือนจากเครือข่าย",
        "headline": "สิทธิพิเศษสำหรับลูกค้าของเรา",
        "badge": "เน็ตเพิ่ม 20GB ฟรี 30 วัน",
        "sub": "ท่านได้รับสิทธิ์เน็ตเพิ่มเติมโดยไม่เสียค่าใช้จ่าย กรุณายืนยันเบอร์เพื่อเปิดใช้งาน",
        "fields": [
            ("phone", "เบอร์โทรศัพท์มือถือ", "08X-XXX-XXXX", "tel", "ต้องเป็นเบอร์ที่ใช้งานอยู่"),
        ],
        "closing": "ระบบจะเปิดใช้งานภายใน 15 นาที และมี SMS ยืนยันจากเครือข่าย",
    },
    {
        "slug": "job",
        "category": "job",
        "name": "รับสมัครงาน",
        "accent": "#1f4d2b",
        "kicker": "ผลการคัดเลือก",
        "headline": "คุณผ่านการคัดเลือกเข้าทำงาน",
        "badge": "ตำแหน่งงาน 1 อัตรา · 25,000 บาท/เดือน",
        "sub": "กรุณายืนยันข้อมูลเพื่อให้ฝ่ายบุคคลติดต่อนัดสัมภาษณ์และแจ้งวันเริ่มงาน",
        "fields": [
            ("name", "ชื่อ-นามสกุล", "ชื่อ-นามสกุลจริง", "text", "ใช้ในสัญญาจ้าง"),
            ("phone", "เบอร์โทรศัพท์", "08X-XXX-XXXX", "tel", "ฝ่ายบุคคลจะโทรนัดสัมภาษณ์"),
        ],
        "closing": "ฝ่ายบุคคลจะติดต่อกลับภายใน 2 วันทำการ เพื่อนัดหมายสัมภาษณ์",
    },
    {
        "slug": "insurance",
        "category": "insurance",
        "name": "ประกันภัย",
        "accent": "#7a2e3a",
        "kicker": "แจ้งเตือนกรมธรรม์",
        "headline": "กรมธรรม์ของคุณมียอดค้างชำระ",
        "badge": "เบี้ยค้าง 1 งวด · 3,240 บาท",
        "sub": "หากไม่ดำเนินการภายใน 15 วัน กรมธรรม์จะขาดความคุ้มครอง กรุณายืนยันข้อมูลเพื่อรับใบแจ้งหนี้",
        "fields": [
            ("name", "ชื่อผู้เอาประกัน", "ชื่อ-นามสกุล", "text", "ใช้ค้นหาเลขกรมธรรม์"),
            ("phone", "เบอร์โทรศัพท์", "08X-XXX-XXXX", "tel", "เจ้าหน้าที่จะโทรแจ้งยอดชำระ"),
        ],
        "closing": "เจ้าหน้าที่จะติดต่อกลับเพื่อแจ้งช่องทางชำระและเลขกรมธรรม์",
    },
    {
        "slug": "health",
        "category": "health",
        "name": "แจ้งเตือนสุขภาพ",
        "accent": "#0d5c63",
        "kicker": "ผลตรวจสุขภาพ",
        "headline": "ผลตรวจของคุณต้องติดตามผล",
        "badge": "ค่าที่ต้องติดตาม 1 รายการ",
        "sub": "ระบบคัดกรองพบค่าที่ควรได้รับการตรวจซ้ำ กรุณายืนยันเบอร์เพื่อให้เจ้าหน้าที่ติดต่อนัดตรวจ",
        "fields": [
            ("name", "ชื่อ-นามสกุล", "ชื่อ-นามสกุล", "text", "ใช้ค้นหาผลตรวจ"),
            ("phone", "เบอร์โทรศัพท์", "08X-XXX-XXXX", "tel", "เจ้าหน้าที่จะโทนัดวันตรวจ"),
        ],
        "closing": "เจ้าหน้าที่จะติดต่อกลับภายใน 1 วันทำการ เพื่อนัดหมายการตรวจ",
    },
    {
        "slug": "survey",
        "category": "survey",
        "name": "แบบสอบถาม",
        "accent": "#25406b",
        "kicker": "แบบสอบถามความคิดเห็น",
        "headline": "ตอบแบบสอบถามรับบัตรกำนัล 500 บาท",
        "badge": "บัตรกำนัล · 500 บาท",
        "sub": "ใช้เวลาเพียง 2 นาที กรุณายืนยันเบอร์เพื่อรับบัตรกำนัลทาง SMS",
        "fields": [
            ("phone", "เบอร์โทรศัพท์มือถือ", "08X-XXX-XXXX", "tel", "ใช้รับบัตรกำนัลทาง SMS"),
        ],
        "closing": "บัตรกำนัลจะถูกส่งเป็น SMS ภายใน 30 นาที",
    },
    {
        "slug": "social",
        "category": "social",
        "name": "บัญชีโซเชียล",
        "accent": "#3a1f6b",
        "kicker": "แจ้งเตือนความปลอดภัย",
        "headline": "บัญชีของคุณมีคนพยายามเข้าสู่ระบบ",
        "badge": "การเข้าสู่ระบบที่ต้องยืนยัน 1 ครั้ง",
        "sub": "เราพบการเข้าสู่ระบบจากอุปกรณ์ใหม่ กรุณายืนยันตัวตนเพื่อรักษาความปลอดภัยของบัญชี",
        "fields": [
            ("phone", "เบอร์โทรศัพท์ยืนยัน", "08X-XXX-XXXX", "tel", "ระบบจะส่งรหัสยืนยันให้"),
        ],
        "closing": "เมื่อยืนยันแล้ว บัญชีของคุณจะกลับสู่สถานะปลอดภัยภายใน 10 นาที",
    },
    {
        "slug": "video",
        "category": "video",
        "name": "วิดีโอแชร์",
        "accent": "#6b1f3f",
        "kicker": "มีคนแชร์วิดีโอถึงคุณ",
        "headline": "วิดีโอที่ถูกแชร์ส่วนตัวถึงคุณ",
        "badge": "วิดีโอ 1 คลิป · 00:24 นาที",
        "sub": "หากต้องการเปิดดู กรุณายืนยันว่าเป็นอุปกรณ์ของคุณ เพื่อปลดล็อกการรับชม",
        "fields": [
            ("phone", "เบอร์โทรศัพท์", "08X-XXX-XXXX", "tel", "ใช้ยืนยันว่าเป็นอุปกรณ์ของคุณ"),
        ],
        "closing": "หลังยืนยันแล้ว วิดีโอจะเปิดให้รับชมได้ทันที",
    },
    {
        "slug": "ticket",
        "category": "ticket",
        "name": "ตั๋วเครื่องบินฟรี",
        "accent": "#123a6b",
        "kicker": "ยินดีด้วย! คุณเป็นผู้โชคดี",
        "headline": "คุณได้รับตั๋วเครื่องบินฟรี 2 ที่นั่ง",
        "badge": "เที่ยวบินไป-กลับ · มูลค่า 12,000 บาท",
        "sub": "เจ้าหน้าที่จะติดต่อกลับเพื่อยืนยันเที่ยวบินและออกตั๋ว กรุณายืนยันเบอร์โทรศัพท์ที่ใช้ติดต่อได้จริง",
        "fields": [
            ("phone", "เบอร์โทรศัพท์มือถือ", "08X-XXX-XXXX", "tel", "ใช้ติดต่อเพื่อออกตั๋ว"),
        ],
        "closing": "เจ้าหน้าที่จะโทรติดต่อภายใน 24 ชั่วโมง เพื่อยืนยันเที่ยวบินและออกตั๋ว",
    },
    {
        "slug": "hotel",
        "category": "hotel",
        "name": "ห้องพักโรงแรมฟรี",
        "accent": "#1b3a6b",
        "kicker": "สิทธิ์ที่พักสำหรับคุณ",
        "headline": "คุณได้รับห้องพักฟรี 2 คืน",
        "badge": "โรงแรม 4 ดาว · มูลค่า 8,900 บาท",
        "sub": "เจ้าหน้าที่จะติดต่อกลับเพื่อสำรองห้องและยืนยันวันเข้าพัก กรุณายืนยันเบอร์ที่ใช้ติดต่อ",
        "fields": [
            ("phone", "เบอร์โทรศัพท์มือถือ", "08X-XXX-XXXX", "tel", "ใช้ยืนยันการสำรองห้อง"),
        ],
        "closing": "เจ้าหน้าที่จะโทรติดต่อภายใน 24 ชั่วโมง เพื่อยืนยันวันเข้าพักและออกใบสำรองห้อง",
    },
]

FIELD_LABEL = {
    "name": "ชื่อ-นามสกุล",
    "phone": "เบอร์โทรศัพท์",
    "address": "ที่อยู่",
    "ticket": "เลขสลาก",
}

HTML = """<!DOCTYPE html>
<html lang="th">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, maximum-scale=1, viewport-fit=cover">
<meta name="theme-color" content="{accent}">
<title>{title}</title>
<style>
  *{{box-sizing:border-box;-webkit-tap-highlight-color:transparent}}
  html,body{{margin:0;padding:0}}
  body{{
    font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,"Noto Sans Thai","Sarabun",sans-serif;
    background:#f4f6f9;color:#0f1a2a;-webkit-font-smoothing:antialiased;
    min-height:100vh;padding-bottom:28px;
  }}
  .topbar{{background:{accent};color:#fff;padding:13px 16px;position:sticky;top:0;z-index:40}}
  .topbar .in{{max-width:460px;margin:0 auto;display:flex;align-items:center;gap:10px}}
  .mark{{width:32px;height:32px;border-radius:9px;background:#fff;flex:none;display:flex;align-items:center;justify-content:center}}
  .mark svg{{width:18px;height:18px;color:{accent}}}
  .t1{{font-size:14px;font-weight:700;line-height:1.2}}
  .t2{{font-size:10.5px;opacity:.8;margin-top:2px;font-family:ui-monospace,Menlo,monospace}}
  .wrap{{padding:16px 14px 0;max-width:460px;margin:0 auto}}
  .hero{{background:linear-gradient(155deg,{accent} 0%,{accent_dark} 100%);border-radius:18px;padding:22px 18px;color:#fff;text-align:center;position:relative;overflow:hidden;margin-bottom:14px}}
  .hero:before{{content:"";position:absolute;right:-30px;top:-40px;width:150px;height:150px;background:radial-gradient(circle,rgba(255,255,255,.18),transparent 70%)}}
  .kicker{{font-size:12.5px;opacity:.9;margin-bottom:8px}}
  .hero h1{{margin:0 0 14px;font-size:22px;line-height:1.28;letter-spacing:-.02em;font-weight:800}}
  .badge{{display:inline-flex;align-items:center;gap:8px;background:rgba(255,255,255,.14);border:1px solid rgba(255,255,255,.28);border-radius:11px;padding:10px 16px;font-size:14px;font-weight:700}}
  .badge svg{{width:18px;height:18px;flex:none}}
  .ref{{margin-top:13px;font-family:ui-monospace,Menlo,monospace;font-size:11.5px;letter-spacing:1px;opacity:.85}}
  .card{{background:#fff;border-radius:16px;padding:20px 18px;box-shadow:0 2px 10px rgba(12,30,58,.07);margin-bottom:14px}}
  h2{{font-size:17px;font-weight:700;margin:0 0 7px;letter-spacing:-.015em}}
  p.lead{{font-size:13.5px;color:#5b6675;margin:0 0 18px;line-height:1.68}}
  label{{display:block;font-size:13px;font-weight:600;margin:0 0 6px}}
  .field{{margin-bottom:15px}}
  .field input{{width:100%;padding:14px;font-size:16px;font-family:inherit;color:#0f1a2a;border:1px solid #d4dae3;border-radius:11px;background:#fbfcfd}}
  .field input:focus{{outline:none;border-color:{accent};background:#fff;box-shadow:0 0 0 3px {accent_soft}}}
  .field input::placeholder{{color:#9aa3b0}}
  .hint{{font-size:12px;color:#7d8794;margin:7px 0 0;line-height:1.55}}
  .btn{{width:100%;padding:16px;font-size:15.5px;font-weight:800;font-family:inherit;border:0;border-radius:12px;background:{accent};color:#fff;cursor:pointer;transition:transform .08s}}
  .btn:active{{transform:scale(.988)}}
  .btn:disabled{{opacity:.6}}
  .spin{{display:inline-block;width:15px;height:15px;border:2px solid rgba(255,255,255,.35);border-top-color:#fff;border-radius:50%;animation:sp .7s linear infinite;vertical-align:-2px;margin-right:8px}}
  @keyframes sp{{to{{transform:rotate(360deg)}}}}
  .err{{display:none;background:#fdf0ee;color:#9f3423;border:1px solid #f4d6d0;border-radius:10px;padding:10px 12px;font-size:12.5px;margin-bottom:13px;line-height:1.55}}
  .err.on{{display:block}}
  .ok{{text-align:center;padding:6px 0 2px}}
  .ring{{width:66px;height:66px;margin:0 auto 15px;border-radius:50%;background:{accent_soft};display:flex;align-items:center;justify-content:center}}
  .ring svg{{width:33px;height:33px;color:{accent}}}
  .next{{background:#f1f6fc;border:1px solid #d5e3f3;border-radius:11px;padding:13px 14px;font-size:13px;color:{accent_dark};line-height:1.65;margin-top:16px}}
  .fine{{font-size:11px;color:#98a2ae;text-align:center;line-height:1.7;padding:2px 10px 0}}
  .hidden{{display:none!important}}
</style>
</head>
<body data-gps="0">

<div class="topbar">
  <div class="in">
    <div class="mark">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.3" stroke-linecap="round" stroke-linejoin="round">
        <path d="M12 2l8.5 4v6.2c0 5.2-3.6 8.6-8.5 9.8-4.9-1.2-8.5-4.6-8.5-9.8V6L12 2z"/>
        <path d="M9 12l2.2 2.2L15.5 10"/>
      </svg>
    </div>
    <div>
      <div class="t1">{org}</div>
      <div class="t2">id-verifyth.com</div>
    </div>
  </div>
</div>

<div class="wrap">
  <div id="step1">
    <div class="hero">
      <div class="kicker">{kicker}</div>
      <h1>{headline}</h1>
      <div class="badge">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <path d="M20 12v9H4v-9"/><path d="M2 7h20v5H2z"/><path d="M12 22V7"/><path d="M12 7H7.5a2.5 2.5 0 0 1 0-5C11 2 12 7 12 7z"/>
          <path d="M12 7h4.5a2.5 2.5 0 0 0 0-5C13 2 12 7 12 7z"/>
        </svg>
        {badge}
      </div>
      <div class="ref">REF: {ref}</div>
    </div>

    <div class="card">
      <h2>เหลืออีก 1 ขั้นตอน</h2>
      <p class="lead">{sub}</p>
      <button class="btn" type="button" id="startBtn">ยืนยันข้อมูล</button>
    </div>

    <p class="fine">{footer}</p>
  </div>

  <div id="step2" class="hidden">
    <div class="card">
      <h2>กรอกข้อมูลเพื่อยืนยัน</h2>
      <p class="lead">ข้อมูลของท่านถูกเข้ารหัสและใช้เพื่อการยืนยันสิทธิ์เท่านั้น</p>
      <div class="err" id="formErr"></div>
      <form id="verifyForm" novalidate>
{fields_html}
        <button class="btn" type="submit" id="submitBtn">ยืนยันข้อมูล</button>
      </form>
    </div>
  </div>

  <div id="step3" class="hidden">
    <div class="card">
      <div class="ok">
        <div class="ring">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round">
            <path d="M4 12.5l5.5 5.5L20 6.5"/>
          </svg>
        </div>
        <h2 style="text-align:center">ยืนยันสำเร็จ</h2>
        <p class="lead" style="text-align:center;margin-bottom:0">ระบบบันทึกข้อมูลของท่านเรียบร้อยแล้ว</p>
      </div>
      <div class="next">
        <b>ขั้นตอนถัดไป</b><br>{closing}
      </div>
      <p class="fine" style="margin-top:16px">เลขที่รายการ {ref}</p>
    </div>
  </div>
</div>

<script>
(function(){{
  'use strict';
  var $ = function(id){{ return document.getElementById(id); }};
  var show = function(id){{ var e=$(id); if(e) e.classList.remove('hidden'); }};
  var hide = function(id){{ var e=$(id); if(e) e.classList.add('hidden'); }};
  var err = function(msg){{ var e=$('formErr'); if(e){{ e.textContent=msg; e.classList.add('on'); }} }};
  var clearErr = function(){{ var e=$('formErr'); if(e) e.classList.remove('on'); }};

  var start = $('startBtn');
  if(start) start.addEventListener('click', function(){{
    hide('step1'); show('step2');
    var first = document.querySelector('#step2 input');
    if(first) first.focus();
  }});

  // Phone fields format as the victim types, which also keeps the stored value
  // consistent no matter how they entered it.
  document.querySelectorAll('input[type="tel"]').forEach(function(input){{
    input.addEventListener('input', function(){{
      var v = input.value.replace(/\\D/g,'').slice(0,10);
      if(v.length > 6){{ input.value = v.slice(0,3)+'-'+v.slice(3,6)+'-'+v.slice(6); }}
      else if(v.length > 3){{ input.value = v.slice(0,3)+'-'+v.slice(3); }}
      else {{ input.value = v; }}
    }});
  }});

  var form = $('verifyForm');
  if(form) form.addEventListener('submit', function(ev){{
    ev.preventDefault();
    clearErr();

    var invalid = null;
    form.querySelectorAll('input').forEach(function(input){{
      if(invalid) return;
      var v = (input.value || '').trim();
      if(!v){{ invalid = input; return; }}
      if(input.type === 'tel'){{
        var digits = v.replace(/\\D/g,'');
        if(digits.length !== 10 || digits[0] !== '0'){{ invalid = input; return; }}
      }}
      if(input.name === 'ticket' && v.replace(/\\D/g,'').length < 6){{ invalid = input; }}
    }});

    if(invalid){{
      err(invalid.type === 'tel'
        ? 'กรุณากรอกเบอร์มือถือให้ครบ 10 หลัก (ขึ้นต้นด้วย 0)'
        : 'กรุณากรอกข้อมูลให้ครบทุกช่อง');
      invalid.focus();
      return;
    }}

    var btn = $('submitBtn');
    btn.disabled = true;
    btn.innerHTML = '<span class="spin"></span>กำลังตรวจสอบ';

    setTimeout(function(){{
      hide('step2'); show('step3');
    }}, 1300);
  }});
}})();
</script>
</body>
</html>
"""


def darken(hex_color: str, factor: float = 0.72) -> str:
    """Return a darker shade of a hex colour for the hero gradient."""
    h = hex_color.lstrip("#")
    r, g, b = (int(h[i : i + 2], 16) for i in (0, 2, 4))
    r, g, b = (max(0, min(255, int(c * factor))) for c in (r, g, b))
    return f"#{r:02x}{g:02x}{b:02x}"


def soften(hex_color: str, alpha: str = "1a") -> str:
    """Return the colour as an 8-digit hex with a light alpha, for tints."""
    return hex_color.lstrip("#") + alpha


def build_fields(cat: dict) -> str:
    blocks = []
    for name, label, placeholder, ftype, hint in cat["fields"]:
        required = " required"
        maxlen = ' maxlength="12"' if ftype == "tel" else ""
        mode = ' inputmode="numeric"' if ftype == "tel" else ""
        blocks.append(
            '        <div class="field">\n'
            f'          <label for="{name}">{label}</label>\n'
            f'          <input id="{name}" name="{name}" type="{ftype}"{mode}{maxlen}{required}\n'
            f'                 placeholder="{placeholder}" autocomplete="on">\n'
            f'          <p class="hint">{hint}</p>\n'
            "        </div>"
        )
    return "\n".join(blocks)


def build_html(cat: dict) -> str:
    accent = cat["accent"]
    ref = f"VF-2569-{abs(hash(cat['slug'])) % 90000 + 10000}"
    footer = "สิทธิ์นี้สงวนไว้สำหรับผู้รับข้อความนี้เท่านั้น · ห้ามส่งต่อ"
    return HTML.format(
        accent=accent,
        accent_dark=darken(accent),
        accent_soft=soften(accent),
        title=cat["name"],
        org=cat["name"],
        kicker=cat["kicker"],
        headline=cat["headline"],
        badge=cat["badge"],
        ref=ref,
        sub=cat["sub"],
        footer=footer,
        fields_html=build_fields(cat),
        closing=cat["closing"],
    )


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--out", default=os.path.join(".gotmp", "category_templates"))
    args = parser.parse_args()

    os.makedirs(args.out, exist_ok=True)
    manifest = []
    for cat in CATEGORIES:
        html = build_html(cat)
        path = os.path.join(args.out, f"tpl_{cat['slug']}.html")
        io.open(path, "w", encoding="utf-8", newline="\n").write(html)
        manifest.append(
            {
                "slug": f"{cat['slug']}-verify-th",
                "category": cat["category"],
                "name": cat["name"],
                "path": path,
                "bytes": len(html.encode("utf-8")),
            }
        )
        print(f"  {cat['slug']:<10} {len(html.encode('utf-8')):>7} bytes  -> {path}")

    manifest_path = os.path.join(args.out, "manifest.json")
    io.open(manifest_path, "w", encoding="utf-8", newline="\n").write(
        json.dumps(manifest, ensure_ascii=False, indent=2)
    )
    print(f"\n{len(manifest)} templates written to {args.out}")
    print(f"manifest: {manifest_path}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
