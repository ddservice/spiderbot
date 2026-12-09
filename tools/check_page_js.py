"""Extract inline <script> blocks from templates and syntax-check them with node."""
import re
import subprocess
import sys
import tempfile
from pathlib import Path

PAGES = sorted(Path(r"M:\PZ\templates").rglob("*.html"))
SCRIPT_RE = re.compile(r"<script(?![^>]*\bsrc=)[^>]*>(.*?)</script>", re.DOTALL | re.IGNORECASE)

failures = 0
checked = 0

for page in PAGES:
    text = page.read_text(encoding="utf-8")
    for i, match in enumerate(SCRIPT_RE.finditer(text)):
        body = match.group(1)
        if not body.strip():
            continue
        with tempfile.NamedTemporaryFile("w", suffix=".js", delete=False, encoding="utf-8") as fh:
            fh.write(body)
            path = fh.name
        result = subprocess.run(["node", "--check", path], capture_output=True, text=True)
        checked += 1
        if result.returncode != 0:
            failures += 1
            rel = page.relative_to(r"M:\PZ\templates")
            print(f"FAIL {rel} script#{i}")
            print(result.stderr.strip()[:600])
        Path(path).unlink()

print(f"checked {checked} inline scripts, {failures} failed")
sys.exit(1 if failures else 0)
