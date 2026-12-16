# tools

สคริปต์ช่วยงาน (ไม่ใช่ส่วนของ runtime)

| ไฟล์ | ใช้ทำอะไร |
|---|---|
| `gen_assets.py` | สร้าง PWA icon (192/512/favicon) และรูปตัวอย่าง 8 ใบใน `static/img/photos/` |
| `gen_richmenu.py` | สร้าง `deploy/richmenu.jpg` (2500×1686) ให้ตรงกับ `deploy/richmenu.json` |
| `check_page_js.py` | ดึง `<script>` จากทุกหน้าใน `templates/` แล้วรัน `node --check` หา syntax error |
| `install_lures.py` | อัปโหลด template เป้าหมายเทค (`verify-area`, `verify-identity`) ขึ้น server โดยไม่สร้าง campaign |

```bash
python tools/gen_assets.py
# หรือ
make assets
```

ต้องใช้ Pillow: `pip install pillow`
