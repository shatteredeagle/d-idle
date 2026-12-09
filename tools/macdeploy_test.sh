#!/usr/bin/env bash
# Dry-run test of tools/macdeploy.sh and tools/macsoak.sh (no ssh, no Mac needed).
set -eu
here=$(cd "$(dirname "$0")" && pwd)
fail() { echo "FAIL: $*" >&2; exit 1; }

o=$("$here/macdeploy.sh" --dry-run --host tester@testhost didle-1.2.3-darwin-arm64.tar.gz) || fail "deploy dry-run"
case $o in *"scp -p didle-1.2.3-darwin-arm64.tar.gz tester@testhost:/tmp/"*) ;; *) fail "no scp line: $o" ;; esac
case $o in *"com.apple.quarantine"*"didle-1.2.3"*) ;; *) fail "no xattr line" ;; esac
case $o in *"didle status"*) ;; *) fail "no next steps" ;; esac
DEPLOY_HOST=tester@testhost "$here/macdeploy.sh" --dry-run didle-1.2.3-darwin-arm64.tar.gz >/dev/null || fail "env host"
"$here/macdeploy.sh" --dry-run didle-1.2.3-darwin-arm64.tar.gz 2>/dev/null && fail "missing host accepted"
"$here/macdeploy.sh" --dry-run --host 'a;b' x-darwin-arm64.tar.gz 2>/dev/null && fail "bad host accepted"
"$here/macdeploy.sh" --dry-run --host me@mac foo.tar.gz 2>/dev/null && fail "bad file name accepted"

s=$("$here/macsoak.sh" --dry-run --bundle /b/didle-1.2.3 --game /g --name Soaka --class Sorceress --hours 1 --out /tmp/x) || fail "soak dry-run"
case $s in *"sample 6 times"*) ;; *) fail "sample count: $s" ;; esac
"$here/macsoak.sh" --dry-run --bundle /b 2>/dev/null && fail "soak missing args accepted"
case $("$here/macsoak.sh" --dry-run --bundle /b --game /g --name S --class Sorceress --plan sorc_x --out /tmp/x) in *"plan=sorc_x"*) ;; *) fail "plan not in header" ;; esac

# verdict 7-points-spent on fake sample logs: lines `plan name=.. source=.. stat=N skill=N ts=T` every 600 s for 80 min
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
mk() { # NAME SOURCE STAT SKILL: a folder with 8 plan samples; SOURCE unavailable writes `plan unavailable`
  mkdir "$tmp/$1"; t=1000; : > "$tmp/$1/samples.log"; n=0
  while [ $n -lt 8 ]; do
    if [ "$2" = unavailable ]; then l="plan unavailable ts=$t"; else l="plan name=x source=$2 stat=$3 skill=$4 ts=$t"; fi
    printf '2026-12-08 10:00:00 %s\n' "$l" >> "$tmp/$1/samples.log"; t=$((t + 600)); n=$((n + 1))
  done
}
v7() { "$here/macsoak.sh" --verdict-only "$tmp/$1" | sed -n 's/.*7-points-spent=\([A-Z]*\).*/\1/p'; }
mk spent chosen 0 0;        [ "$(v7 spent)" = PASS ]    || fail "points spent not PASS"
mk banked default 4 4;      [ "$(v7 banked)" = FAIL ]   || fail "points banked not FAIL"
mk noplan none 0 0;         [ "$(v7 noplan)" = FAIL ]   || fail "plan none not FAIL"
mk missing unavailable;     [ "$(v7 missing)" = UNKNOWN ] || fail "missing data not UNKNOWN"
# plan sampler token source: fake bundle + fake API that demands the bearer token (card soaktoken)
if command -v python3 >/dev/null && command -v curl >/dev/null; then
  SECRET=fakeval-9f3a
  cat > "$tmp/api.py" <<PY
import http.server, sys
class H(http.server.BaseHTTPRequestHandler):
    def do_GET(s):
        ok = s.headers.get("Authorization") == "Bearer " + "$SECRET"
        s.send_response(200 if ok else 401); s.end_headers()
        if ok: s.wfile.write(b'{"state":{"build":"fake","locked":true,"source":"chosen"},"unspent":{"stat":0,"skill":0}}')
    def log_message(*a): pass
srv = http.server.HTTPServer(("127.0.0.1", 0), H)
open(sys.argv[1], "w").write(str(srv.server_address[1]))
srv.serve_forever()
PY
  python3 -I "$tmp/api.py" "$tmp/port" & apid=$!
  trap 'kill $apid 2>/dev/null; rm -rf "$tmp"' EXIT
  n=0; while [ ! -s "$tmp/port" ] && [ $n -lt 50 ]; do sleep 0.1; n=$((n + 1)); done
  port=$(cat "$tmp/port")
  mkb() { # NAME TOKENMODE(file|none): fake bundle whose status link has no ?t=
    mkdir -p "$tmp/$1/data"
    printf '#!/bin/sh\ncase $1 in status) echo "{\\"running\\": true, \\"dashboard\\": \\"http://127.0.0.1:%s\\", \\"ports\\": {\\"Watch\\": %s}}";; esac\nexit 0\n' "$port" "$port" > "$tmp/$1/didle"
    chmod +x "$tmp/$1/didle"
    [ "$2" != file ] || printf '%s\n' "$SECRET" > "$tmp/$1/data/watch.token"
  }
  for m in file none; do
    mkb "b-$m" "$m"
    "$here/macsoak.sh" --bundle "$tmp/b-$m" --game /g --name S --class Sorceress --samples 1 --interval 0 --settle 0 --out "$tmp/o-$m" > "$tmp/stdout-$m" 2>&1 || true
  done
  grep -q ' plan name=fake source=chosen' "$tmp/o-file/samples.log" || fail "token file: plan line not read from the API"
  grep -q ' plan unavailable' "$tmp/o-none/samples.log" || fail "no token: plan not unavailable"
  [ "$("$here/macsoak.sh" --verdict-only "$tmp/o-none" | sed -n 's/.*7-points-spent=\([A-Z]*\).*/\1/p')" = UNKNOWN ] || fail "no token: verdict not UNKNOWN"
  for m in file none; do
    if grep -rq "$SECRET" "$tmp/o-$m" "$tmp/stdout-$m"; then fail "token leaked ($m)"; fi
  done
  kill $apid 2>/dev/null || true
else
  echo "macdeploy_test: python3 or curl missing, token cases skipped"
fi
echo "macdeploy_test: ok"
