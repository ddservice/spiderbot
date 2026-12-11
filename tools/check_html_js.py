import io
import re
import subprocess
import sys

if hasattr(sys.stdout, "reconfigure"):
    sys.stdout.reconfigure(encoding="utf-8", errors="replace")

path = sys.argv[1] if len(sys.argv) > 1 else r"M:\PZ\.gotmp\tpl_receipt.html"
html = io.open(path, encoding="utf-8").read()

blocks = re.findall(r"(?s)<script>(.*?)</script>", html)
print("script blocks:", len(blocks))

ok_all = True
for i, js in enumerate(blocks, 1):
    if not js.strip():
        continue
    p = rf"M:\PZ\.gotmp\chk_{i}.js"
    io.open(p, "w", encoding="utf-8").write(js)
    r = subprocess.run(["node", "--check", p], capture_output=True)
    status = "OK" if r.returncode == 0 else "ERROR"
    print("  block %d: %s" % (i, status))
    if r.returncode:
        ok_all = False
        print(r.stderr.decode("utf-8", "replace")[:500])

print()
for marker in [
    "idleLabel", "permissionState", "pickImage", "pickBtn",
    "NotAllowedError", "explain(", "fail(msg[0]", "getUserMedia",
]:
    print("  %-20s x%d" % (marker, html.count(marker)))

sys.exit(0 if ok_all else 1)
