"""Minimal SSH runner for the production VPS.

Windows OpenSSH + sshpass kept rejecting the password, so this uses paramiko,
which handles interactive keyboard-interactive auth the way the server expects.

Usage:
    python tools/vps.py "command"
    python tools/vps.py --check          # connectivity + identity only
"""

import io
import os
import sys

import paramiko

# SSH output can carry any UTF-8 (Thai addresses, docker tables with box drawing),
# but the Windows console defaults to cp874 and would crash mid-stream.
if hasattr(sys.stdout, "reconfigure"):
    try:
        sys.stdout.reconfigure(encoding="utf-8", errors="replace")
    except Exception:
        sys.stdout = io.TextIOWrapper(sys.stdout.buffer, encoding="utf-8", errors="replace")

HOST = os.environ.get("VPS_HOST", "157.85.108.84")
PORT = int(os.environ.get("VPS_PORT", "22"))
USER = os.environ.get("VPS_USER", "ddservice")
PASSWORD = os.environ.get("VPS_PASS", "!Atmin04910")


def connect(timeout=20):
    client = paramiko.SSHClient()
    client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    client.connect(
        hostname=HOST,
        port=PORT,
        username=USER,
        password=PASSWORD,
        timeout=timeout,
        banner_timeout=timeout,
        auth_timeout=timeout,
        look_for_keys=False,
        allow_agent=False,
    )
    return client


def run(client, command, timeout=1800):
    """Run a command, streaming output, and return (exit_code, output)."""
    transport = client.get_transport()
    chan = transport.open_session()
    chan.get_pty()
    chan.settimeout(timeout)
    chan.exec_command(command)

    out = io.StringIO()
    while True:
        if chan.recv_ready():
            data = chan.recv(65536).decode("utf-8", "replace")
            out.write(data)
            sys.stdout.write(data)
            sys.stdout.flush()
        if chan.exit_status_ready() and not chan.recv_ready():
            break
    while chan.recv_ready():
        data = chan.recv(65536).decode("utf-8", "replace")
        out.write(data)
        sys.stdout.write(data)

    code = chan.recv_exit_status()
    chan.close()
    return code, out.getvalue()


def main():
    if len(sys.argv) < 2:
        print(__doc__)
        return 2

    if sys.argv[1] == "--check":
        client = connect()
        code, out = run(
            client,
            "hostname; whoami; docker ps --format '{{.Names}}\t{{.Status}}' | head -10; "
            "echo ---; ls -la ~/spider-bot 2>/dev/null | head -5; "
            "echo ---; ls -la ~/spider-bot/docker-compose*.yml 2>/dev/null",
        )
        client.close()
        return code

    client = connect()
    try:
        code, _ = run(client, sys.argv[1])
    finally:
        client.close()
    return code


if __name__ == "__main__":
    sys.exit(main())
