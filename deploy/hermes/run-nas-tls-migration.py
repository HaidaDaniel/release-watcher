#!/usr/bin/env python3
"""Operator-run NAS TLS migration for Release Watcher MCP.

Prompts for the SSH/sudo password with getpass. The password is never written
to a file, argument, environment variable, log or transcript. Runs the existing
runbook steps over SSH and saves a redacted transcript for APK evidence.

Usage:
  python3 deploy/hermes/run-nas-tls-migration.py [--repo-dir DIR] \
      [--host 192.168.0.94] [--user nodecall] [--tls-dir /etc/release-watcher/tls] \
      [--backup-dir DIR] [--transcript FILE]
"""
from __future__ import annotations

import argparse
import getpass
import os
import re
import select
import subprocess
import sys
import tempfile
import time

REPO_DEFAULT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))


def redact(text: str, password: str) -> str:
    if password:
        text = text.replace(password, "<redacted>")
    return re.sub(r"(?i)(password\s*:\s*)\S+", r"\1<redacted>", text)


class SSHSession:
    def __init__(self, host: str, user: str, password: str):
        self.host = host
        self.user = user
        self.password = password
        self.master: int = -1
        self.proc: subprocess.Popen | None = None
        self.buffer = ""
        self.lines: list[str] = []

    def open(self) -> None:
        master, slave = os.openpty()
        self.master = master
        self.proc = subprocess.Popen(
            ["ssh", "-tt", "-o", "StrictHostKeyChecking=accept-new",
             "-o", "ConnectTimeout=10", f"{self.user}@{self.host}", "bash"],
            stdin=slave, stdout=slave, stderr=slave, close_fds=True,
        )
        os.close(slave)

    def _drain(self, timeout: float, expect: str | None = None, duration: float = 0.7) -> str:
        deadline = time.monotonic() + timeout
        quiet = time.monotonic() + duration
        while time.monotonic() < deadline:
            r, _, _ = select.select([self.master], [], [], 0.2)
            if r:
                try:
                    data = os.read(self.master, 65536).decode("utf-8", "replace")
                except OSError:
                    break
                if not data:
                    break
                self.buffer += data
                quiet = time.monotonic() + duration
            elif time.monotonic() > quiet:
                break
            if expect and expect.lower() in self.buffer.lower():
                break
        out = self.buffer
        self.buffer = ""
        return out

    def authenticate(self) -> None:
        initial = self._drain(timeout=15, expect="password:", duration=0.5)
        self.lines.append(redact(initial, self.password))
        if "password:" in initial.lower():
            os.write(self.master, (self.password + "\n").encode())
            time.sleep(0.4)
        marker = "__RW_SSH_AUTH_OK__"
        os.write(self.master, (f"echo {marker}\n").encode())
        out = self._drain(timeout=20, expect=marker, duration=0.5)
        self.lines.append(redact(out, self.password))
        print(redact(out, self.password), end="")
        if marker not in out:
            raise RuntimeError("SSH authentication failed; see output above")
        self.buffer = ""

    def _send(self, command: str, timeout: float, duration: float) -> str:
        os.write(self.master, (command + "\n").encode())
        out = self._drain(timeout=timeout, duration=duration)
        self.lines.append(redact(f"$ {command}\n{out}", self.password))
        print(redact(out, self.password), end="")
        return out

    def sudo(self, command: str) -> tuple[int, str]:
        marker = f"__RW_SUDO_RC_{os.getpid()}_{int(time.time() * 1000)}__"
        os.write(self.master, (f"sudo -S -p '' bash -c {command!r}\n").encode())
        time.sleep(0.3)
        os.write(self.master, (self.password + "\n").encode())
        time.sleep(0.2)
        out = self._drain(timeout=90, duration=0.8)
        os.write(self.master, (f"echo {marker}$?\n").encode())
        rc_out = self._drain(timeout=15, expect=marker, duration=0.5)
        out += rc_out
        self.lines.append(redact(f"$ sudo {command}\n{out}", self.password))
        print(redact(out, self.password), end="")
        m = re.search(re.escape(marker) + r"(\d+)", rc_out)
        return (int(m.group(1)) if m else 1), out

    def close(self) -> None:
        if self.proc:
            try:
                os.write(self.master, b"exit\n")
            except OSError:
                pass
            try:
                self.proc.wait(timeout=5)
            except subprocess.TimeoutExpired:
                self.proc.kill()
        if self.master >= 0:
            os.close(self.master)
            self.master = -1

    def transcript(self) -> str:
        return "\n".join(self.lines)


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--repo-dir", default=REPO_DEFAULT)
    parser.add_argument("--host", default="192.168.0.94")
    parser.add_argument("--user", default="nodecall")
    parser.add_argument("--tls-dir", default="/etc/release-watcher/tls")
    parser.add_argument("--backup-dir", default="")
    parser.add_argument("--transcript", default="")
    args = parser.parse_args()

    password = getpass.getpass(f"SSH/sudo password for {args.user}@{args.host}: ")
    if not password:
        print("empty password", file=sys.stderr)
        return 2

    session = SSHSession(args.host, args.user, password)
    try:
        print(f"Connecting to {args.user}@{args.host} ...")
        session.open()
        session.authenticate()

        repo = args.repo_dir.rstrip("/")
        tls = args.tls_dir.rstrip("/")
        backup = args.backup_dir or f"{tls}/backup-operator-$(date -u +%Y%m%dT%H%M%SZ)"

        rc, _ = session.sudo(f"test -x {repo}/scripts/migrate-mcp-tls.sh")
        if rc != 0:
            print(
                f"\nERROR: repository scripts not found on NAS at {repo}.\n"
                "Copy the checkout there first, or rerun with --repo-dir pointing\n"
                "to the directory containing scripts/migrate-mcp-tls.sh.",
                file=sys.stderr,
            )
            return 2

        steps = [
            ("locate artifacts", f"ls -la {tls}; grep -R 'ssl_certificate' /etc/nginx/ 2>/dev/null | head -20"),
            ("endpoint leaf", "openssl s_client -connect 192.168.0.94:8742 -servername vdndisk </dev/null 2>/dev/null | openssl x509 -noout -subject -issuer -serial -dates -ext subjectAltName"),
            ("preflight (expect failure)", f"bash {repo}/scripts/migrate-mcp-tls.sh --dir {tls} --verify-only"),
            ("backup + migrate", f"bash {repo}/scripts/migrate-mcp-tls.sh --dir {tls} --backup-dir {backup}"),
            ("strict verify", f"bash {repo}/tests/tls/verify-strict.sh {tls}/mcp-ca.crt {tls}/mcp-server.crt 192.168.0.94"),
            ("curl HTTPS", f"curl --cacert {tls}/mcp-ca.crt https://192.168.0.94:8742/mcp -o /dev/null -w 'HTTP %{{http_code}}\\n'"),
            ("services", "systemctl is-active release-watcher-mcp.service release-watcher.timer; systemctl list-timers --all | grep release-watcher"),
            ("token unchanged", "stat -c '%a %U:%G %n' /etc/release-watcher/mcp.env"),
            ("backup contents", f"ls -la {backup}"),
        ]
        failed = []
        for name, cmd in steps:
            print(f"\n=== {name} ===")
            rc, _ = session.sudo(cmd)
            if rc != 0 and name != "preflight (expect failure)":
                failed.append((name, rc))

        transcript_path = args.transcript or os.path.join(
            tempfile.gettempdir(), "rw-nas-tls-migration-transcript.txt"
        )
        with open(transcript_path, "w", encoding="utf-8") as f:
            f.write(redact(session.transcript(), password))
        os.chmod(transcript_path, 0o600)

        print("\n=== summary ===")
        print(f"transcript: {transcript_path} (0600, password redacted)")
        if failed:
            print("FAILED steps:", ", ".join(f"{n} (rc={r})" for n, r in failed))
            return 1
        print("All migration and verification steps completed successfully.")
        print("Next: on the Hermes host, copy the new public CA and update trust.")
        return 0
    except Exception as exc:
        print(f"error: {exc}", file=sys.stderr)
        return 1
    finally:
        session.close()


if __name__ == "__main__":
    raise SystemExit(main())
