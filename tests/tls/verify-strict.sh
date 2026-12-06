#!/usr/bin/env bash
# Strict X.509 validation of a Release Watcher MCP CA/leaf pair.
# No secrets are printed. Exit 0 only when every structural and chain check passes.
set -Eeuo pipefail

usage() {
  echo "usage: verify-strict.sh CA_CRT LEAF_CRT [EXPECTED_SAN]" >&2
  exit 2
}
[[ $# -ge 2 ]] || usage
ca=$1
leaf=$2
expected_san=${3:-}
command -v openssl >/dev/null || { echo 'verify-strict: openssl is required' >&2; exit 1; }
[[ -f "$ca" && -f "$leaf" ]] || { echo 'verify-strict: certificate file not found' >&2; exit 1; }

fail() { echo "verify-strict: FAIL: $*" >&2; exit 1; }
pass() { echo "verify-strict: ok: $*"; }

ca_text=$(openssl x509 -in "$ca" -noout -text)
leaf_text=$(openssl x509 -in "$leaf" -noout -text)

# CA: Basic Constraints critical CA:TRUE.
grep -q 'X509v3 Basic Constraints: critical' <<<"$ca_text" || fail 'CA Basic Constraints is not critical'
grep -A1 'X509v3 Basic Constraints: critical' <<<"$ca_text" | grep -q 'CA:TRUE' || fail 'CA Basic Constraints is not CA:TRUE'
pass 'CA Basic Constraints critical CA:TRUE'

# CA: Key Usage critical keyCertSign,cRLSign.
grep -q 'X509v3 Key Usage: critical' <<<"$ca_text" || fail 'CA Key Usage missing or not critical'
grep -A1 'X509v3 Key Usage: critical' <<<"$ca_text" | grep -q 'Certificate Sign' || fail 'CA Key Usage lacks keyCertSign'
grep -A1 'X509v3 Key Usage: critical' <<<"$ca_text" | grep -q 'CRL Sign' || fail 'CA Key Usage lacks cRLSign'
pass 'CA Key Usage critical keyCertSign,cRLSign'

# CA SKI/AKI present.
ca_ski=$(openssl x509 -in "$ca" -noout -ext subjectKeyIdentifier 2>/dev/null | grep -oE '[0-9A-Fa-f]{2}(:[0-9A-Fa-f]{2})+' | head -n1 | tr -d ':')
[[ -n "$ca_ski" ]] || fail 'CA SKI missing'
ca_aki=$(openssl x509 -in "$ca" -noout -ext authorityKeyIdentifier 2>/dev/null | grep -oE '[0-9A-Fa-f]{2}(:[0-9A-Fa-f]{2})+' | head -n1 | tr -d ':')
[[ -n "$ca_aki" ]] || fail 'CA AKI missing'
pass 'CA SKI/AKI present'

# Leaf: KU/EKU/SAN and CA:FALSE.
if grep -q 'X509v3 Basic Constraints' <<<"$leaf_text"; then
  grep -A1 'X509v3 Basic Constraints' <<<"$leaf_text" | grep -q 'CA:FALSE' || fail 'leaf is not CA:FALSE'
else
  echo 'verify-strict: info: leaf has no Basic Constraints (allowed for end-entity)'
fi
grep -q 'X509v3 Key Usage' <<<"$leaf_text" || fail 'leaf Key Usage missing'
grep -A1 'X509v3 Key Usage' <<<"$leaf_text" | grep -q 'Digital Signature' || fail 'leaf Key Usage lacks digitalSignature'
grep -A1 'X509v3 Key Usage' <<<"$leaf_text" | grep -q 'Key Encipherment' || fail 'leaf Key Usage lacks keyEncipherment'
grep -q 'TLS Web Server Authentication' <<<"$leaf_text" || fail 'leaf EKU lacks serverAuth'
grep -q 'X509v3 Subject Alternative Name' <<<"$leaf_text" || fail 'leaf SAN missing'
pass 'leaf CA:FALSE, KU/EKU/SAN present'

# Chain consistency: AKI matches CA SKI, issuer matches CA subject, serials stable.
leaf_aki=$(openssl x509 -in "$leaf" -noout -ext authorityKeyIdentifier 2>/dev/null | grep -oE '[0-9A-Fa-f]{2}(:[0-9A-Fa-f]{2})+' | head -n1 | tr -d ':')
[[ -n "$leaf_aki" && "$leaf_aki" == "$ca_ski" ]] || fail "leaf AKI does not match CA SKI ($leaf_aki vs $ca_ski)"
leaf_issuer=$(openssl x509 -in "$leaf" -noout -issuer | sed 's/^issuer=//')
ca_subject=$(openssl x509 -in "$ca" -noout -subject | sed 's/^subject=//')
[[ "$leaf_issuer" == "$ca_subject" ]] || fail "leaf issuer ($leaf_issuer) != CA subject ($ca_subject)"
ca_serial=$(openssl x509 -in "$ca" -noout -serial)
leaf_serial=$(openssl x509 -in "$leaf" -noout -serial)
[[ -n "$ca_serial" && -n "$leaf_serial" && "$ca_serial" != "$leaf_serial" ]] || fail 'missing or colliding serial numbers'
pass 'AKI/SKI, issuer and serial chain consistency'

if [[ -n "$expected_san" ]]; then
  openssl x509 -in "$leaf" -noout -ext subjectAltName | grep -q "$expected_san" || fail "SAN missing $expected_san"
  pass "SAN contains $expected_san"
fi

# Full strict chain validation with OpenSSL.
openssl verify -CAfile "$ca" -purpose sslserver -x509_strict "$leaf" >/dev/null || fail 'OpenSSL strict chain verification failed'
pass 'OpenSSL strict chain verification'

# Python 3.13+ strict TLS validation when available.
if command -v python3.13 >/dev/null 2>&1; then
  python3.13 - "$ca" "$leaf" <<'PY' || fail 'Python 3.13 strict chain verification failed'
import ssl, sys, tempfile, os, socket, threading
ca, leaf = sys.argv[1], sys.argv[2]
ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
ctx.load_verify_locations(cafile=ca)
ctx.verify_flags |= ssl.VERIFY_X509_STRICT
with tempfile.TemporaryDirectory() as d:
    cert, key = os.path.join(d, 'c.pem'), os.path.join(d, 'k.pem')
    open(cert, 'wb').write(open(leaf, 'rb').read())
    open(key, 'wb').write(open(leaf.replace('.crt', '.key'), 'rb').read())
    srv = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    srv.load_cert_chain(cert, key)
    ls = socket.socket(); ls.bind(('127.0.0.1', 0)); ls.listen(1)
    def serve():
        try:
            c, _ = ls.accept()
            with srv.wrap_socket(c, server_side=True) as s:
                s.recv(1)
        except OSError:
            pass
    t = threading.Thread(target=serve, daemon=True); t.start()
    c = socket.create_connection(ls.getsockname())
    with ctx.wrap_socket(c, server_hostname='vdndisk') as s:
        s.sendall(b'x')
    t.join(timeout=2)
PY
  pass 'Python 3.13 strict TLS handshake'
else
  echo 'verify-strict: info: python3.13 unavailable; OpenSSL strict verification used'
fi

echo 'verify-strict: PASS'
