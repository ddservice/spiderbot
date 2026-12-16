"""Generate Spider-BOT v5 static art: PWA icons + demo photo library.

Run:  python tools/gen_assets.py
Outputs:
  static/img/icon-192.png, icon-512.png, favicon.png
  static/img/photos/*.webp  (1080x1080 demo images used by the seed data)
"""

from __future__ import annotations

import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
IMG_DIR = os.path.join(ROOT, "static", "img")
PHOTO_DIR = os.path.join(IMG_DIR, "photos")

# name -> (slug, thai label, gradient start, gradient end, accent).
# Existing files are kept: the shipped gallery photos are real Wikimedia
# photographs, and running this script must not replace them with gradients.
PHOTOS = [
    ("gallery-robot", "หุ่นยนต์น่ารัก", (34, 211, 238), (99, 102, 241), (255, 255, 255)),
    ("gallery-tabby", "แมวลายเสือ", (251, 191, 36), (217, 119, 6), (255, 255, 255)),
    ("gallery-persian", "แมวขนฟู", (244, 114, 182), (147, 51, 234), (255, 255, 255)),
    ("gallery-baby", "เด็กน้อยยิ้ม", (253, 224, 71), (249, 115, 22), (255, 255, 255)),
    ("gallery-shiba", "มีมหมา", (250, 204, 21), (234, 88, 12), (255, 255, 255)),
    ("gallery-sunset", "พระอาทิตย์ตก", (249, 115, 22), (147, 51, 234), (255, 255, 255)),
    ("gallery-padthai", "อาหารไทย", (239, 68, 68), (245, 158, 11), (255, 255, 255)),
    ("gallery-matterhorn", "ภูเขาหิมะ", (96, 165, 250), (15, 23, 42), (255, 255, 255)),
]

FONT_CANDIDATES = [
    r"C:\Windows\Fonts\leelawadeeui.ttf",
    r"C:\Windows\Fonts\tahoma.ttf",
    r"C:\Windows\Fonts\segoeui.ttf",
]


def load_font(size: int) -> ImageFont.FreeTypeFont:
    for path in FONT_CANDIDATES:
        if os.path.exists(path):
            return ImageFont.truetype(path, size)
    return ImageFont.load_default()


def gradient(size: int, start: tuple[int, int, int], end: tuple[int, int, int]) -> Image.Image:
    img = Image.new("RGB", (size, size), start)
    draw = ImageDraw.Draw(img)
    for y in range(size):
        t = y / max(size - 1, 1)
        color = tuple(int(start[i] + (end[i] - start[i]) * t) for i in range(3))
        draw.line([(0, y), (size, y)], fill=color)
    return img


def centered(draw: ImageDraw.ImageDraw, text: str, font, size: int, y: int, fill) -> None:
    left, top, right, bottom = draw.textbbox((0, 0), text, font=font)
    draw.text(((size - (right - left)) / 2 - left, y), text, font=font, fill=fill)


def make_photo(slug: str, label: str, c1, c2, accent) -> None:
    size = 1080
    img = gradient(size, c1, c2)
    draw = ImageDraw.Draw(img, "RGBA")

    # soft geometric accents so thumbnails do not look like flat blocks
    for i, ratio in enumerate((0.62, 0.48, 0.34)):
        r = int(size * ratio)
        alpha = 26 + i * 12
        draw.ellipse(
            [size - r, size - r, size + r // 3, size + r // 3],
            fill=(255, 255, 255, alpha),
        )
    draw.ellipse([-size // 4, -size // 5, size // 2, size // 2], fill=(255, 255, 255, 24))

    centered(draw, label, load_font(96), size, int(size * 0.62), accent)
    centered(draw, "SPIDER-BOT", load_font(34), size, int(size * 0.78), (255, 255, 255, 200))

    img.save(os.path.join(PHOTO_DIR, f"{slug}.webp"), "WEBP", quality=88, method=6)


def make_icon(size: int, out: str) -> None:
    img = gradient(size, (15, 23, 42), (67, 56, 202))
    draw = ImageDraw.Draw(img, "RGBA")
    inset = size // 8
    draw.rounded_rectangle(
        [inset, inset, size - inset, size - inset],
        radius=size // 6,
        outline=(255, 255, 255, 90),
        width=max(2, size // 96),
    )
    centered(draw, "SB", load_font(int(size * 0.42)), size, int(size * 0.3), (255, 255, 255))
    img.save(os.path.join(IMG_DIR, out), "PNG")


def main() -> None:
    os.makedirs(PHOTO_DIR, exist_ok=True)
    for slug, label, c1, c2, accent in PHOTOS:
        if os.path.exists(os.path.join(PHOTO_DIR, f"{slug}.webp")):
            continue
        make_photo(slug, label, c1, c2, accent)
        print("photo:", slug)
    make_icon(192, "icon-192.png")
    make_icon(512, "icon-512.png")
    make_icon(32, "favicon.png")
    print("icons: 192/512/favicon")


if __name__ == "__main__":
    main()
