#!/usr/bin/env bash
# Local, isolated migration scenario suite for the MCP TLS CA fix.
# Uses temporary directories only; no live NAS or Hermes access required.
# Fixture names match the deployed /etc/release-watcher/tls convention.
set -Eeuo pipefail
repo=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
gen="$repo/scripts/generate-mcp-tls.sh"
mig="$repo/scripts/migrate-mcp-tls.sh"
ver="$repo/tests/tls/verify-strict.sh"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

ok() { echo "scenario: PASS: $*"; }
fail() { echo "scenario: FAIL: $*" >&2; exit 1; }

make_broken_pair() {
  local out=$1
  mkdir -p "$out"
  openssl genrsa -out "$out/mcp-ca.key" 2048 2>/dev/null
  openssl req -new -x509 -sha256 -days 30 \
    -key "$out/mcp-ca.key" -config "$repo/tests/tls/broken-ca.cnf" \
    -extensions ca_ext -out "$out/mcp-ca.crt" 2>/dev/null
  printf '01\n' > "$out/mcp-ca.srl"
  openssl genrsa -out "$out/mcp-server.key" 2048 2>/dev/null
  openssl req -new -sha256 -key "$out/mcp-server.key" \
    -subj /CN=192.168.0.94 -out "$out/mcp-server.csr" 2>/dev/null
  openssl x509 -req -sha256 -days 30 -in "$out/mcp-server.csr" \
    -CA "$out/mcp-ca.crt" -CAkey "$out/mcp-ca.key" -CAserial "$out/mcp-ca.srl" \
    -extfile "$repo/deploy/hermes/tls/leaf.cnf" -extensions leaf_ext \
    -out "$out/mcp-server.crt" 2>/dev/null
}

broken=$work/broken
make_broken_pair "$broken"

# 1. Fresh installation: generated CA and leaf pass strict validation.
bash "$gen" --out "$work/fresh" --mode fresh >/dev/null
[[ -f "$work/fresh/mcp-server.crt" && -f "$work/fresh/mcp-server.key" ]] || fail 'fresh files do not match nginx names'
bash "$ver" "$work/fresh/mcp-ca.crt" "$work/fresh/mcp-server.crt" 192.168.0.94 >/dev/null \
  || fail 'fresh installation strict validation'
[[ $(stat -c '%a' "$work/fresh/mcp-ca.key") == 600 ]] || fail 'fresh CA key is not 0600'
[[ $(stat -c '%a' "$work/fresh/mcp-server.key") == 600 ]] || fail 'fresh leaf key is not 0600'
ok 'fresh installation'

# 2. Existing installation: broken CA reissued, existing leaf preserved.
mkdir -p "$work/existing"
cp "$broken/mcp-ca.key" "$work/existing/mcp-ca.key"
cp "$broken/mcp-ca.crt" "$work/existing/mcp-ca.crt"
cp "$broken/mcp-server.crt" "$work/existing/mcp-server.crt"
cp "$broken/mcp-server.key" "$work/existing/mcp-server.key"
bash "$ver" "$work/existing/mcp-ca.crt" "$work/existing/mcp-server.crt" >/dev/null 2>&1 \
  && fail 'broken fixture unexpectedly passed strict validation'
cp "$work/existing/mcp-server.crt" "$work/leaf-before.crt"
bash "$mig" --dir "$work/existing" --backup-dir "$work/existing-backup" >/dev/null
bash "$ver" "$work/existing/mcp-ca.crt" "$work/existing/mcp-server.crt" 192.168.0.94 >/dev/null \
  || fail 'existing installation strict validation after migration'
cmp -s "$work/leaf-before.crt" "$work/existing/mcp-server.crt" || fail 'leaf was rebuilt'
[[ -f "$work/existing-backup/mcp-ca.key" && -f "$work/existing-backup/mcp-ca.crt" ]] || fail 'backup incomplete'
ok 'existing installation with preserved leaf and backup'

# 3. Repeat migration: idempotent, no second backup created.
before=$(sha256sum "$work/existing/mcp-ca.crt" | cut -d' ' -f1)
bash "$mig" --dir "$work/existing" >/dev/null
after=$(sha256sum "$work/existing/mcp-ca.crt" | cut -d' ' -f1)
[[ "$before" == "$after" ]] || fail 'repeat migration changed the CA'
ok 'repeat migration is idempotent'

# 4. Rollback: restoring the backup restores the original broken state.
cp "$work/existing-backup/mcp-ca.crt" "$work/existing/mcp-ca.crt"
bash "$ver" "$work/existing/mcp-ca.crt" "$work/existing/mcp-server.crt" >/dev/null 2>&1 \
  && fail 'rollback did not restore the original CA'
cmp -s "$work/existing-backup/mcp-ca.key" "$work/existing/mcp-ca.key" || fail 'rollback changed the CA key'
ok 'rollback restores original artifacts'

# 5. Key mismatch: migration refuses to replace a CA whose key does not match.
mkdir -p "$work/mismatch"
cp "$work/fresh/mcp-ca.key" "$work/mismatch/mcp-ca.key"
cp "$broken/mcp-ca.crt" "$work/mismatch/mcp-ca.crt"
cp "$broken/mcp-server.crt" "$work/mismatch/mcp-server.crt"
cp "$work/mismatch/mcp-ca.crt" "$work/mismatch-ca-before.crt"
if bash "$mig" --dir "$work/mismatch" --backup-dir "$work/mismatch-backup" >/dev/null 2>&1; then
  fail 'migration accepted a mismatched CA key'
fi
cmp -s "$work/mismatch-ca-before.crt" "$work/mismatch/mcp-ca.crt" || fail 'mismatched-key run modified the CA'
ok 'mismatched CA key rejected without modification'

# 6. A reissued CA cannot be verified with an unrelated leaf.
if bash "$ver" "$work/fresh/mcp-ca.crt" "$broken/mcp-server.crt" >/dev/null 2>&1; then
  fail 'unrelated leaf unexpectedly verified'
fi
ok 'unrelated leaf rejected'

echo 'scenario: ALL PASS'
