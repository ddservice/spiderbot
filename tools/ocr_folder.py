"""OCR every screenshot in a folder and print the text in a readable order.

The harness model cannot take image input, so the competitor's screenshots are
read with Tesseract (tha+eng). Each page is upscaled 2x first: the screenshots are
591x1280 phone captures and the Thai glyphs are small.
"""

import io
import os
import re
import subprocess
import sys

from PIL import Image

if hasattr(sys.stdout, "reconfigure"):
    sys.stdout.reconfigure(encoding="utf-8", errors="replace")

SRC = sys.argv[1] if len(sys.argv) > 1 else r"M:\ex"
TMP = r"M:\PZ\.gotmp\ocr"
TESS = r"C:\Program Files\Tesseract-OCR\tesseract.exe"
os.makedirs(TMP, exist_ok=True)


def sort_key(name):
    """Order by the (n) suffix so the screenshots read in capture order."""
    m = re.search(r"\((\d+)\)", name)
    return int(m.group(1)) if m else 0


def ocr(path, lang="tha+eng"):
    im = Image.open(path).convert("L")
    w, h = im.size
    im = im.resize((w * 2, h * 2), Image.LANCZOS)
    up = os.path.join(TMP, "up.png")
    im.save(up)

    out = subprocess.run(
        [TESS, up, "stdout", "-l", lang, "--psm", "6"],
        capture_output=True,
    )
    return out.stdout.decode("utf-8", "replace")


def main():
    files = sorted(
        [f for f in os.listdir(SRC) if f.lower().endswith((".jpg", ".jpeg", ".png"))],
        key=sort_key,
    )
    for f in files:
        path = os.path.join(SRC, f)
        text = ocr(path)
        lines = [ln.strip() for ln in text.splitlines() if ln.strip()]
        print("=" * 70)
        print(f"# {f}")
        print("=" * 70)
        for ln in lines:
            print(ln)
        print()


if __name__ == "__main__":
    main()
