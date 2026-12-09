"""Generate a LINE rich menu image that matches deploy/richmenu.json.

LINE requires exactly 2500x1686 (JPEG or PNG). Labels must line up with the
areas declared in the JSON, otherwise taps land on the wrong action.

Run:  python tools/gen_richmenu.py [--out deploy/richmenu.jpg]
"""

from __future__ import annotations

import argparse
import json
import os

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
MENU_JSON = os.path.join(ROOT, "deploy", "richmenu.json")
DEFAULT_OUT = os.path.join(ROOT, "deploy", "richmenu.jpg")

FONT_CANDIDATES = [
    r"C:\Windows\Fonts\leelawadeeui.ttf",
    r"C:\Windows\Fonts\tahoma.ttf",
    r"C:\Windows\Fonts\segoeui.ttf",
]

# One caption + icon per area, in the same order as the JSON.
CAPTIONS = [
    ("สมัครสมาชิก", "1", (37, 99, 235)),
    ("ต่ออายุ", "2", (16, 185, 129)),
    ("ย้าย LINE", "3", (139, 92, 246)),
    ("คู่มือการใช้งาน", "4", (245, 158, 11)),
    ("เมนูหลัก", "5", (14, 165, 233)),
    ("เปิดระบบ", "6", (100, 116, 139)),
]


def load_font(size: int) -> ImageFont.FreeTypeFont:
    for path in FONT_CANDIDATES:
        if os.path.exists(path):
            return ImageFont.truetype(path, size)
    return ImageFont.load_default()


def centered(draw: ImageDraw.ImageDraw, text: str, font, box, fill) -> None:
    left, top, right, bottom = draw.textbbox((0, 0), text, font=font)
    x = box[0] + (box[2] - box[0] - (right - left)) / 2 - left
    y = box[1] + (box[3] - box[1] - (bottom - top)) / 2 - top
    draw.text((x, y), text, font=font, fill=fill)


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--out", default=DEFAULT_OUT)
    args = parser.parse_args()

    with open(MENU_JSON, encoding="utf-8") as fh:
        menu = json.load(fh)

    width = menu["size"]["width"]
    height = menu["size"]["height"]
    if (width, height) != (2500, 1686):
        raise SystemExit(f"LINE requires 2500x1686, config says {width}x{height}")

    img = Image.new("RGB", (width, height), (15, 23, 42))
    draw = ImageDraw.Draw(img)

    for index, area in enumerate(menu["areas"]):
        x = area["bounds"]["x"]
        y = area["bounds"]["y"]
        w = area["bounds"]["width"]
        h = area["bounds"]["height"]
        caption, icon, color = CAPTIONS[index % len(CAPTIONS)]

        draw.rounded_rectangle([x + 18, y + 18, x + w - 18, y + h - 18], radius=36, fill=color)
        draw.ellipse([x + w // 2 - 110, y + 90, x + w // 2 + 110, y + 310], fill=(255, 255, 255))
        icon_font = load_font(150)
        centered(draw, icon, icon_font, (x, y + 60, x + w, y + 340), color)
        centered(draw, caption, load_font(96), (x, y + h - 380, x + w, y + h - 120), (255, 255, 255))
        centered(draw, "SPIDER-BOT", load_font(38), (x, y + h - 150, x + w, y + h - 60), (255, 255, 255, 200))

    os.makedirs(os.path.dirname(args.out), exist_ok=True)
    img.save(args.out, "JPEG", quality=90)
    print(f"rich menu image -> {args.out} ({width}x{height})")


if __name__ == "__main__":
    main()
