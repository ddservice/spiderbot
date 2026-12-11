# web/ — SPA สำหรับแผงผู้ดูแลและแอปสมาชิก

React 19 + TypeScript + Vite 8 + Tailwind 4 + TanStack Query + React Router 7 + `@line/liff`

## โครงสร้าง

```
web/
├── index.html            entry ของ Vite
├── vite.config.ts        base '/app/', proxy API ไป Go (:8080), outDir -> ../internal/webui/dist
├── src/
│   ├── main.tsx          bootstrap: restoreLiffState() -> providers -> App
│   ├── App.tsx           route trees + guards (admin / member)
│   ├── index.css         design tokens (@theme) + base + motion
│   ├── lib/
│   │   ├── api.ts        typed fetch client + domain types
│   │   ├── auth.ts       session (react-query) + password login + logout
│   │   ├── liff.tsx      LIFF provider: init -> login -> token exchange
│   │   └── liffState.ts  ?liff.state= deep-link restoration
│   ├── components/       Shell, nav config, Icons (SVG), ui primitives
│   └── pages/            admin/Login, admin/Dashboard, member/*, LegacyNotice
```

## LIFF workflow ที่รองรับ

สอง LIFF app ใช้ backend เดียวกัน เลือกจาก route แรกของ path:

| Path | LIFF app | ใช้เมื่อ |
|---|---|---|
| `/app/member/*` | `LIFF_ID` | สมาชิกเปิดจาก Rich Menu ของ LINE OA |
| `/app/admin/*` | `LIFF_ADMIN_ID` | ผู้ดูแลเปิดแผงควบคุมใน LINE (ไม่บังคับ) |

ลำดับการ boot (ตามด้วยกันเสมอ):

1. `?liff.state=/member/campaigns` ถูกแปลงกลับเป็น path จริง **ก่อน** router mount
   (LINE ส่ง path มาทาง query ไม่ได้ส่งมาตรงๆ)
2. `GET /api/liff/config` → รู้ว่ามี LIFF ID อะไร
3. `liff.init({ liffId })`
4. ถ้ายังไม่ login ใน LINE → `liff.login({ redirectUri })` (กลับมาพร้อม deep link เดิม)
5. `liff.getIDToken()` → `POST /api/liff/auth` → เซิร์ฟเวอร์ตรวจกับ LINE แล้วตั้ง cookie
6. ถ้าบัญชียังไม่อนุมัติ → แสดงหน้ารออนุมัติ (ไม่เข้าแอป)

เปิดในเบราว์เซอร์ปกติ (ไม่อยู่ใน LINE) → ข้าม LIFF ทั้งหมด แผง admin ยังใช้รหัสผ่านได้ตามปกติ

## คำสั่ง

```bash
npm install
npm run dev      # Vite :5173 (proxy /api ไป Go :8080)
npm run build    # tsc --noEmit && vite build -> internal/webui/dist
npm run preview
```

## Deploy

`npm run build` เขียนไฟล์เข้า `internal/webui/dist/` ซึ่งถูก `go:embed` เข้า binary
ตอน `go build` (ดู [Dockerfile](../Dockerfile)) ดังนั้น production ยังเป็น container
เดียว ไม่มี Node runtime

คำสั่ง deploy บน VPS ยังเหมือนเดิม:

```bash
cd ~/spider-bot && git pull --ff-only
docker compose -f docker-compose.prod.yml build
docker compose -f docker-compose.prod.yml up -d
```

## หมายเหตุ

- `internal/webui/dist/index.html` ที่ commit ไว้เป็น **placeholder** (ทำให้ `go build`
  ผ่านก่อน build จริง) ไฟล์ `.gitignore` ละเว้น dist ยกเว้นไฟล์นี้
- Auth ใช้ HttpOnly cookie (`jwt_token`) ทั้งจากรหัสผ่านและจาก LINE
- ตั้ง `LIFF_ID` / `LIFF_ADMIN_ID` และ Endpoint URL ใน LINE Developers Console
  เป็น `https://id-verifyth.com/app/` (และ `/app/member/` ถ้าแยกแอป)
