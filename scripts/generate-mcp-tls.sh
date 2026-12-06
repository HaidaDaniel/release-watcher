#!/usr/bin/env bash
# Generate or reissue the Release Watcher MCP CA and leaf certificate.
# All private keys stay on disk with 0600; nothing is printed or committed.
set -Eeuo pipefail
umask 077

repo=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
ca_cnf="$repo/deploy/hermes/tls/ca.cnf"
leaf_cnf_default="$repo/deploy/hermes/tls/leaf.cnf"

usage() {
  cat >&2 <<'USAGE'
usage: generate-mcp-tls.sh --out DIR [--mode fresh|ca-only|leaf-only]
                           [--leaf-cnf FILE] [--ca-key FILE]
                           [--leaf-key FILE] [--leaf-csr FILE]
                           [--days N] [--ca-days N] [--force]

  --out DIR          target directory (created with 0700)
  --mode fresh       generate a new CA key and a new leaf key/cert (default)
  --mode ca-only     reissue the CA certificate from an existing CA key
  --mode leaf-only   issue/reissue the leaf from an existing CA
  --leaf-cnf FILE    leaf OpenSSL config (default: deploy/hermes/tls/leaf.cnf)
  --ca-key FILE      existing CA key for ca-only/leaf-only
  --leaf-key FILE    existing leaf key for leaf-only (default: reuse or generate)
  --leaf-csr FILE    existing leaf CSR for leaf-only (reuses subject and public key)
  --days N           leaf validity in days (default: 3650)
  --ca-days N        CA validity in days (default: 3650)
  --force            overwrite existing outputs in --out
USAGE
  exit 2
}

out=""
mode=fresh
leaf_cnf="$leaf_cnf_default"
ca_key_in=""
leaf_key_in=""
leaf_csr_in=""
days=3650
ca_days=3650
force=false

while [[ $# -gt 0 ]]; do
  case "$1" in
    --out) out=${2:?}; shift 2 ;;
    --mode) mode=${2:?}; shift 2 ;;
    --leaf-cnf) leaf_cnf=${2:?}; shift 2 ;;
    --ca-key) ca_key_in=${2:?}; shift 2 ;;
    --leaf-key) leaf_key_in=${2:?}; shift 2 ;;
    --leaf-csr) leaf_csr_in=${2:?}; shift 2 ;;
    --days) days=${2:?}; shift 2 ;;
    --ca-days) ca_days=${2:?}; shift 2 ;;
    --force) force=true; shift ;;
    -h|--help) usage ;;
    *) usage ;;
  esac
done

[[ -n "$out" ]] || usage
[[ "$mode" == "fresh" || "$mode" == "ca-only" || "$mode" == "leaf-only" ]] || usage
[[ "$days" =~ ^[0-9]+$ && "$ca_days" =~ ^[0-9]+$ ]] || usage
command -v openssl >/dev/null || { echo 'generate-mcp-tls: openssl is required' >&2; exit 1; }
[[ -f "$ca_cnf" ]] || { echo "generate-mcp-tls: missing $ca_cnf" >&2; exit 1; }
[[ -f "$leaf_cnf" ]] || { echo "generate-mcp-tls: missing $leaf_cnf" >&2; exit 1; }

mkdir -p "$out"
chmod 0700 "$out"
ca_key="$out/mcp-ca.key"
ca_crt="$out/mcp-ca.crt"
ca_srl="$out/mcp-ca.srl"
leaf_key="$out/mcp-server.key"
leaf_csr="$out/mcp-server.csr"
leaf_crt="$out/mcp-server.crt"

generate_leaf_csr() {
  local subject=${LEAF_SUBJECT:-/CN=192.168.0.94}
  openssl req -new -sha256 -key "$leaf_key" -subj "$subject" -out "$leaf_csr"
}

check_absent() {
  local f=$1
  if [[ -e "$f" && "$force" != true ]]; then
    echo "generate-mcp-tls: $f exists; use --force to overwrite" >&2
    exit 1
  fi
}

case "$mode" in
  fresh)
    check_absent "$ca_key"
    check_absent "$ca_crt"
    check_absent "$leaf_key"
    check_absent "$leaf_crt"
    openssl genrsa -out "$ca_key" 4096
    openssl req -new -x509 -sha256 -days "$ca_days" \
      -key "$ca_key" -config "$ca_cnf" -extensions ca_ext -out "$ca_crt"
    printf '01\n' > "$ca_srl"
    openssl genrsa -out "$leaf_key" 2048
    generate_leaf_csr
    openssl x509 -req -sha256 -days "$days" -in "$leaf_csr" \
      -CA "$ca_crt" -CAkey "$ca_key" -CAserial "$ca_srl" \
      -extfile "$leaf_cnf" -extensions leaf_ext -out "$leaf_crt"
    ;;
  ca-only)
    [[ -n "$ca_key_in" ]] || { echo 'generate-mcp-tls: --ca-key required' >&2; exit 2; }
    [[ -f "$ca_key_in" ]] || { echo 'generate-mcp-tls: CA key not found' >&2; exit 1; }
    check_absent "$ca_crt"
    cp "$ca_key_in" "$ca_key"
    openssl req -new -x509 -sha256 -days "$ca_days" \
      -key "$ca_key" -config "$ca_cnf" -extensions ca_ext -out "$ca_crt"
    printf '01\n' > "$ca_srl"
    ;;
  leaf-only)
    [[ -n "$ca_key_in" ]] || { echo 'generate-mcp-tls: --ca-key required' >&2; exit 2; }
    [[ -f "$ca_key_in" ]] || { echo 'generate-mcp-tls: CA key not found' >&2; exit 1; }
    [[ -f "$ca_crt" ]] || { echo 'generate-mcp-tls: mcp-ca.crt missing in --out' >&2; exit 1; }
    [[ -f "$ca_key" ]] || { echo 'generate-mcp-tls: mcp-ca.key missing in --out' >&2; exit 1; }
    check_absent "$leaf_crt"
    if [[ -n "$leaf_csr_in" ]]; then
      [[ -f "$leaf_csr_in" ]] || { echo 'generate-mcp-tls: leaf CSR not found' >&2; exit 1; }
      cp "$leaf_csr_in" "$leaf_csr"
      if [[ -n "$leaf_key_in" && -f "$leaf_key_in" ]]; then
        cp "$leaf_key_in" "$leaf_key"
      elif [[ -f "$leaf_key" ]]; then
        :
      else
        echo 'generate-mcp-tls: leaf key required to pair with CSR' >&2
        exit 1
      fi
    else
      if [[ -n "$leaf_key_in" && -f "$leaf_key_in" ]]; then
        cp "$leaf_key_in" "$leaf_key"
      elif [[ -f "$leaf_key" ]]; then
        :
      else
        openssl genrsa -out "$leaf_key" 2048
      fi
      generate_leaf_csr
    fi
    if [[ ! -f "$ca_srl" ]]; then
      printf '01\n' > "$ca_srl"
    fi
    openssl x509 -req -sha256 -days "$days" -in "$leaf_csr" \
      -CA "$ca_crt" -CAkey "$ca_key" -CAserial "$ca_srl" \
      -extfile "$leaf_cnf" -extensions leaf_ext -out "$leaf_crt"
    ;;
esac

chmod 0600 "$ca_key" "$leaf_key" 2>/dev/null || true
chmod 0644 "$ca_crt" "$leaf_crt" 2>/dev/null || true
chmod 0644 "$leaf_csr" 2>/dev/null || true
echo "generate-mcp-tls: wrote TLS artifacts to $out (mode=$mode)"
