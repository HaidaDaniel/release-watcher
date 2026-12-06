# TLS/PKI recovery runbook for the Release Watcher MCP endpoint

This runbook covers the CA Key Usage defect that breaks Hermes clients on
Python 3.14 with `CERTIFICATE_VERIFY_FAILED: CA cert does not include key usage
extension`. The defect is in the CA certificate, not in the MCP application.

## 1. Confirm the defect

On the NAS (as root):

```sh
openssl x509 -in /etc/release-watcher/tls/mcp-ca.crt -noout -text \
  | grep -A2 'X509v3 Basic Constraints'
openssl x509 -in /etc/release-watcher/tls/mcp-ca.crt -noout -text \
  | grep -A2 'X509v3 Key Usage' || echo 'CA Key Usage MISSING'
```

A CA with `CA:TRUE` but no Key Usage is the affected state. With the repository
checkout on the NAS or on an operator machine with a copy of the public certs:

```sh
tests/tls/verify-strict.sh /etc/release-watcher/tls/mcp-ca.crt \
  /etc/release-watcher/tls/mcp-server.crt 192.168.0.94
```

The script exits non-zero and names the failed check.

## 2. Back up and migrate

The migration script performs its own timestamped backup before any change and
uses an explicit backup directory when requested:

```sh
sudo scripts/migrate-mcp-tls.sh --dir /etc/release-watcher/tls \
  --backup-dir /etc/release-watcher/tls/backup-20261206T000000Z
```

It refuses to run if the CA key does not match the installed CA certificate,
or if the reissued CA SKI does not match the existing leaf AKI. It re-verifies
strictly after replacement and restores the backup automatically if that fails.

Result: the CA certificate is reissued with critical `CA:TRUE` and critical
`keyCertSign,cRLSign`; the existing leaf certificate, the CA private key, the
nginx configuration, the Release Watcher binary and the systemd units are
unchanged. A repeat run is a no-op. Do not remove the backup until the Hermes
client has been verified.

## 3. Verify on the NAS

```sh
tests/tls/verify-strict.sh /etc/release-watcher/tls/mcp-ca.crt \
  /etc/release-watcher/tls/mcp-server.crt 192.168.0.94
curl --cacert /etc/release-watcher/tls/mcp-ca.crt \
  https://192.168.0.94:8742/mcp -o /dev/null -w '%{http_code}\n'
systemctl is-active release-watcher-mcp.service
systemctl list-timers --all | grep release-watcher
```

The MCP service and the daily timer should remain active with no restart.

## 4. Update Hermes CA trust

Copy only the **public** CA certificate:

```sh
scp <nas-user>@192.168.0.94:/etc/release-watcher/tls/mcp-ca.crt .
sudo cp mcp-ca.crt /usr/local/share/ca-certificates/release-watcher-mcp.crt
sudo update-ca-certificates
```

If Hermes uses its own Python trust store, set `SSL_CERT_FILE` to the copied
`mcp-ca.crt` for the Hermes process. Never use `ssl_verify: false`. Restart
Hermes so the new trust store is loaded. The MCP token does not change, so
`~/.hermes/.env` stays as-is.

## 5. Verify the real MCP handshake

On the Hermes host with the token loaded from its protected secret store:

```sh
hermes mcp list
hermes mcp test release_watcher
```

Confirm in order: TLS handshake succeeds without verification bypass,
`initialize` negotiates MCP `2026-07-28`, `tools/list` returns the expected
tools, and a read-only call such as `list_watches` returns real SQLite data.
Write tools must still require explicit confirmation. Separately confirm the
NAS daily monitoring run still succeeds and emits no false events.

## 6. Rollback

Copy the saved backup artifacts back over the live files:

```sh
sudo cp -a /etc/release-watcher/tls/backup-<timestamp>/mcp-ca.key \
  /etc/release-watcher/tls/mcp-ca.key
sudo cp -a /etc/release-watcher/tls/backup-<timestamp>/mcp-ca.crt \
  /etc/release-watcher/tls/mcp-ca.crt
sudo cp -a /etc/release-watcher/tls/backup-<timestamp>/mcp-server.crt \
  /etc/release-watcher/tls/mcp-server.crt
```

Then restore the previous CA certificate on Hermes and remove the updated CA
from its trust store. Rollback is only needed if the strict validation or the
Hermes handshake fails. No application restart or binary rebuild is part of
this procedure.

## 7. Fresh installation alternative

For a host without existing TLS artifacts:

```sh
sudo scripts/generate-mcp-tls.sh --out /etc/release-watcher/tls --mode fresh
sudo tests/tls/verify-strict.sh /etc/release-watcher/tls/mcp-ca.crt \
  /etc/release-watcher/tls/mcp-server.crt 192.168.0.94
```

This generates a new CA and leaf. It requires updating Hermes trust again and
is not necessary for the existing NAS deployment.
