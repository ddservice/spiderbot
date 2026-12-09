# tools

สคริปต์ช่วยงาน (ไม่ใช่ส่วนของ runtime)

| ไฟล์ | ใช้ทำอะไร |
|---|---|
| `gen_assets.py` | สร้าง PWA icon (192/512/favicon) และรูปตัวอย่าง 8 ใบใน `static/img/photos/` |

```bash
python tools/gen_assets.py
# หรือ
make assets
```

ต้องใช้ Pillow: `pip install pillow`
