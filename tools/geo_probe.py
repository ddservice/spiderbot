import json
import sys
import urllib.request

if hasattr(sys.stdout, "reconfigure"):
    sys.stdout.reconfigure(encoding="utf-8", errors="replace")

ip = sys.argv[1] if len(sys.argv) > 1 else "49.49.23.145"

for provider, url in [
    ("ip-api", f"http://ip-api.com/json/{ip}?fields=status,country,regionName,city,isp,org,as,asname,mobile,proxy,hosting"),
    ("ipwho.is", f"https://ipwho.is/{ip}"),
]:
    try:
        with urllib.request.urlopen(url, timeout=12) as r:
            d = json.load(r)
        if provider == "ip-api":
            print(f"{provider:9} ok={d.get('status')} {d.get('country')} / {d.get('regionName')} / {d.get('city')}")
            print(f"{'':9} isp={d.get('isp')} org={d.get('org')} as={d.get('as')} mobile={d.get('mobile')} proxy={d.get('proxy')}")
        else:
            print(f"{provider:9} ok={d.get('success')} {d.get('country')} / {d.get('region')} / {d.get('city')}")
            print(f"{'':9} connection={d.get('connection')} org={d.get('org')} asn={d.get('asn')}")
    except Exception as e:
        print(f"{provider:9} FAILED: {e}")
