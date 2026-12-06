#!/usr/bin/env bash
# Idempotent, backup-first migration of the Release Watcher MCP TLS CA.
# Reissues the CA certificate from the existing private key, preserving SKI so
# the current leaf certificate and the Release Watcher binary stay valid.
# Private keys are never printed or committed. Run as root on the NAS.
set -Eeuo pipefail
umask 077

repo=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
generator="$repo/scripts/generate-mcp-tls.sh"
verifier="$repo/tests/tls/verify-strict.sh"

usage() {
  cat >&2 <<'USAGE'
usage: migrate-mcp-tls.sh --dir DIR [--backup-dir DIR] [--verify-only] [--force]

  --dir DIR          live TLS directory (default: /etc/release-watcher/tls)
  --backup-dir DIR   backup destination (default: DIR/backup-<UTC timestamp>)
  --verify-only      run checks without changing anything
  --force            allow replacing an already-migrated CA certificate
USAGE
  exit 2
}

dir=/etc/release-watcher/tls
backup_dir=""
verify_only=false
force=false
while [[ $# -gt 0 ]]; do
  case "$1" in
    --dir) dir=${2:?}; shift 2 ;;
    --backup-dir) backup_dir=${2:?}; shift 2 ;;
    --verify-only) verify_only=true; shift ;;
    --force) force=true; shift ;;
    -h|--help) usage ;;
    *) usage ;;
  esac
done
command -v openssl >/dev/null || { echo 'migrate-mcp-tls: openssl is required' >&2; exit 1; }
[[ -f "$generator" && -f "$verifier" ]] || { echo 'migrate-mcp-tls: generator or verifier missing' >&2; exit 1; }
[[ -d "$dir" ]] || { echo "migrate-mcp-tls: TLS directory not found: $dir" >&2; exit 1; }

ca_key=""
for candidate in "$dir/mcp-ca.key" "$dir/ca.key"; do
  if [[ -f "$candidate" ]]; then
    ca_key=$candidate
    break
  fi
done
ca_crt=""
for candidate in "$dir/mcp-ca.crt" "$dir/ca.crt"; do
  if [[ -f "$candidate" ]]; then
    ca_crt=$candidate
    break
  fi
done
leaf_crt=""
for candidate in "$dir/mcp-server.crt" "$dir/server.crt"; do
  if [[ -f "$candidate" ]]; then
    leaf_crt=$candidate
    break
  fi
done
[[ -n "$ca_key" && -n "$ca_crt" && -n "$leaf_crt" ]] || {
  echo 'migrate-mcp-tls: expected mcp-ca.key|ca.key, mcp-ca.crt|ca.crt and mcp-server.crt|server.crt in --dir' >&2
  exit 1
}

current_ski=$(openssl x509 -in "$ca_crt" -noout -ext subjectKeyIdentifier 2>/dev/null \
  | grep -oE '[0-9A-Fa-f]{2}(:[0-9A-Fa-f]{2})+' | head -n1 | tr -d ':' || true)
[[ -n "$current_ski" ]] || { echo 'migrate-mcp-tls: cannot read CA SKI' >&2; exit 1; }

if bash "$verifier" "$ca_crt" "$leaf_crt" >/dev/null 2>&1; then
  echo 'migrate-mcp-tls: CA already strict-compliant; nothing to do'
  exit 0
fi

if $verify_only; then
  echo 'migrate-mcp-tls: current CA fails strict validation (verify-only)'
  exit 1
fi

if [[ -z "$backup_dir" ]]; then
  backup_dir="$dir/backup-$(date -u +%Y%m%dT%H%M%SZ)"
fi
if [[ -e "$backup_dir" ]]; then
  echo "migrate-mcp-tls: backup destination exists: $backup_dir" >&2
  exit 1
fi
mkdir -p "$backup_dir"
chmod 0700 "$backup_dir"
cp -a "$ca_key" "$ca_crt" "$leaf_crt" "$backup_dir"/
for extra in "$dir/mcp-server.key" "$dir/server.key" "$dir/mcp-ca.srl" "$dir/ca.srl"; do
  [[ -f "$extra" ]] && cp -a "$extra" "$backup_dir"/
done
echo "migrate-mcp-tls: backup written to $backup_dir"

stage="$dir/.migration-$(date -u +%Y%m%dT%H%M%SZ)"
trap 'rm -rf "$stage"' EXIT
mkdir -p "$stage"
bash "$generator" --out "$stage" --mode ca-only --ca-key "$ca_key" --force

new_ski=$(openssl x509 -in "$stage/mcp-ca.crt" -noout -ext subjectKeyIdentifier 2>/dev/null \
  | grep -oE '[0-9A-Fa-f]{2}(:[0-9A-Fa-f]{2})+' | head -n1 | tr -d ':')
[[ "$new_ski" == "$current_ski" ]] || {
  echo 'migrate-mcp-tls: reissued CA SKI changed; refusing to keep existing leaf' >&2
  exit 1
}
bash "$verifier" "$stage/mcp-ca.crt" "$leaf_crt" >/dev/null || {
  echo 'migrate-mcp-tls: existing leaf fails strict validation with reissued CA' >&2
  exit 1
}

install -m 0644 "$stage/mcp-ca.crt" "$ca_crt"
[[ -f "$dir/mcp-ca.srl" || -f "$dir/ca.srl" ]] || install -m 0644 "$stage/mcp-ca.srl" "$dir/mcp-ca.srl"
bash "$verifier" "$ca_crt" "$leaf_crt" >/dev/null || {
  echo 'migrate-mcp-tls: post-install validation failed; rolling back' >&2
  cp -a "$backup_dir/$(basename "$ca_crt")" "$ca_crt"
  exit 1
}
rm -rf "$stage"
trap - EXIT
echo 'migrate-mcp-tls: CA reissued in place; existing leaf preserved; no service restart required'
echo 'migrate-mcp-tls: update the trusted CA on Hermes from the new mcp-ca.crt, then verify MCP'
