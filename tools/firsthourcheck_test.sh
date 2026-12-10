#!/usr/bin/env bash
# Self-test of tools/firsthourcheck.sh: synthetic samples folders judged with --verdict-only, plus one full run of a fake
# bundle (fake didle, fake local API served by python3, a growing fake bot log) through macsoak.sh. No game, no real bundle.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
fail() { echo "FAIL: $*" >&2; exit 1; }
tmp=$(mktemp -d); srv=""; trap '[ -z "$srv" ] || kill "$srv" 2>/dev/null; rm -rf "$tmp"' EXIT
J() { "$here/firsthourcheck.sh" --verdict-only "$tmp/$1" 2>&1 || true; }
# mkdir folder with a samples.log: args NAME RUNNING(1|0) PLAN(ok|unavailable) CLVL0 CLVL1 PARKED(true|false) STOP(ok|bad)
mk() {
  d=$tmp/$1; mkdir "$d"; L=$d/samples.log
  r='"running": true'; [ "$2" = 1 ] || r='"running": false'
  { echo "2026-12-10 10:00:00 start ts=1000"
    for i in 1 2; do
      c=$4; [ "$i" = 2 ] && c=$5
      echo "2026-12-10 10:0$i:00 sample $i of 2"; echo "  $r,"
      echo "2026-12-10 10:0$i:00 progress ts=$((1000 + i * 600)) clvl=$c area=2 kills=$((c * 10)) deaths=0 xp=$((c * 100))"
      if [ "$3" = ok ]; then echo "2026-12-10 10:0$i:00 plan name=x source=default stat=0 skill=0 ts=1"; else echo "2026-12-10 10:0$i:00 plan unavailable ts=1"; fi
      echo "2026-12-10 10:0$i:00 playcap enabled=true remainingSec=100 parked=$6"
    done
    if [ "$7" = ok ]; then echo "2026-12-10 10:09:00 stop exit 0"; echo "2026-12-10 10:09:00 after stop: no bundle process left"; else echo "2026-12-10 10:09:00 stop exit 1"; fi
  } > "$L"
  echo '{"msg":"minute","clvl":1}' > "$d/d2bot.log"
}
mk good 1 ok 1 3 false ok;       J good | grep -q 'ALL PASS' || fail "good folder: $(J good)"
mk parked 1 ok 5 5 true ok;      J parked | grep -q 'ALL PASS' || fail "parked hero: $(J parked)"
mk stuck 1 ok 5 5 false ok;      J stuck | grep -q 'FAIL 3 ' || fail "stuck hero not caught: $(J stuck)"
mk norun 0 ok 1 3 false ok;      J norun | grep -q 'FAIL 1 ' || fail "not running not caught"
mk noapi 1 unavailable 1 3 false ok; sed -i '/playcap/d' "$tmp/noapi/samples.log"; J noapi | grep -q 'FAIL 2 ' || fail "dead dashboard not caught"
mk crash 1 ok 1 3 false bad;     J crash | grep -q 'FAIL 4 ' || fail "unclean stop not caught"
mk panic 1 ok 1 3 false ok;      echo 'panic: boom' >> "$tmp/panic/d2bot.log"; J panic | grep -q 'FAIL 4 ' || fail "panic not caught"
mk bannr 1 ok 5 5 false ok;      echo 'state=Parked: waiting for you' >> "$tmp/bannr/d2bot.log"; J bannr | grep -q 'ALL PASS' || fail "banner in log should count as parked"
rc=0; "$here/firsthourcheck.sh" >/dev/null 2>&1 || rc=$?; [ "$rc" = 2 ] || fail "no args: want exit 2, got $rc"

# full run: fake bundle + fake API, three samples a second apart
command -v python3 >/dev/null || { echo "firsthourcheck_test: ok (python3 missing: full run skipped)"; exit 0; }
b=$tmp/bundle; mkdir -p "$b/data/instances/i0/logs"
cat > "$tmp/api.py" <<'PY'
import http.server, sys
class H(http.server.BaseHTTPRequestHandler):
    def log_message(self, *a): pass
    def do_GET(self):
        if self.path.startswith("/api/playcap"): body = b'{"enabled": true, "remainingSec": 3000, "parked": false}'
        elif self.path.startswith("/api/hero/build"): body = b'{"state": {"build": "sorc", "locked": true, "source": "default"}, "unspent": {"stat": 0, "skill": 0}}'
        else: body = b"{}"
        self.send_response(200); self.send_header("Content-Length", str(len(body))); self.end_headers(); self.wfile.write(body)
s = http.server.HTTPServer(("127.0.0.1", 0), H); open(sys.argv[1], "w").write(str(s.server_address[1])); s.serve_forever()
PY
python3 -I "$tmp/api.py" "$tmp/port" & srv=$!
k=0; while [ ! -s "$tmp/port" ] && [ $k -lt 50 ]; do sleep 0.1; k=$((k + 1)); done
port=$(cat "$tmp/port")
cat > "$b/didle" <<F
#!/bin/sh
b=\$(cd "\$(dirname "\$0")" && pwd)
case \$1 in
  --version) echo "didle 0.0.0 fake" ;;
  --background) echo started ;;
  status)
    n=\$(cat "\$b/n" 2>/dev/null || echo 0); n=\$((n + 1)); echo \$n > "\$b/n"
    printf '{"level":"running","running":true,"dashboard":"http://127.0.0.1:$port/?t=sekret","Watch":$port,"Answer":$port,"log_dir":""}\n'
    printf '{"msg":"minute","clvl":%s,"area":2,"kills":%s,"deaths":0,"xp":%s}\n' \$((n + 1)) \$((n * 20)) \$((n * 500)) >> "\$b/data/instances/i0/logs/bot.log" ;;
  stop) echo stopped ;;
esac
F
chmod +x "$b/didle"
rc=0; "$here/firsthourcheck.sh" --bundle "$b" --game /g --name H --class Sorceress --minutes 1 --interval 1 --settle 0 --out "$tmp/run" > "$tmp/run.out" 2>&1 || rc=$?
[ "$rc" = 0 ] || { cat "$tmp/run.out"; fail "full run: want exit 0, got $rc"; }
grep -q 'ALL PASS' "$tmp/run.out" || fail "full run: no ALL PASS"
grep -q sekret "$tmp/run/samples.log" && fail "token leaked into samples.log"
echo "firsthourcheck_test: ok"
