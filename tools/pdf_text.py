"""Extract text from a PDF, page by page, to a readable text file.

Usage: python tools/pdf_text.py <file.pdf> [out.txt]
"""

import io
import sys

from pypdf import PdfReader

if hasattr(sys.stdout, "reconfigure"):
    sys.stdout.reconfigure(encoding="utf-8", errors="replace")


def main():
    src = sys.argv[1]
    out = sys.argv[2] if len(sys.argv) > 2 else ""

    reader = PdfReader(src)
    total = len(reader.pages)
    print(f"pages: {total}", file=sys.stderr)

    chunks = []
    for i, page in enumerate(reader.pages, 1):
        try:
            text = page.extract_text() or ""
        except Exception as e:  # noqa: BLE001 - one bad page should not stop the run
            text = f"[extract failed: {e}]"
        text = text.strip()
        chunks.append(f"\n{'=' * 70}\n# PAGE {i}/{total}\n{'=' * 70}\n{text}")

    joined = "\n".join(chunks)
    if out:
        io.open(out, "w", encoding="utf-8").write(joined)
        print(f"written: {out} ({len(joined)} chars)", file=sys.stderr)
    else:
        print(joined)


if __name__ == "__main__":
    main()
