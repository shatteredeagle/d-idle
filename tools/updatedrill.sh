#!/usr/bin/env bash
# Update-path drill (card drills, weekly review A-5): install the PREVIOUS release bundle in a throwaway HOME, run the
# NEW release through the real `didle --update` path against a loopback mirror, and assert that the hero survives.
#   tools/updatedrill.sh --old didle-0.1.5-linux-x86_64.tar.gz --assets DIR --new-version 0.1.6 [--tag didle-v0.1.6]
#                        [--prerelease] [--channel rc] [--hero Drillhero] [--out DIR] [--keep] [--timeout 180] [--start-timeout 20]
# --assets DIR  the SIGNED release assets of the new release (what the release job uploads: the archives, MANIFEST.json,
#               its .sig, MANIFEST-darwin.json ...), for example `gh release download <tag> -D DIR` of a draft. The drill
#               signs nothing: the client verifies them against the key embedded in the OLD bundle, as for a real user.
# The mirror is a stdlib python http.server on 127.0.0.1 serving /repos/<repo>/releases and /dl/<asset>;
# the client is pointed at it with DIDLE_DEV=1 DIDLE_UPDATE_BASE=http://127.0.0.1:PORT (docs/standalone-update.md), so
# nothing is published and no outside host is contacted. No game, no hero is started: the hero is a set of seeded files.
# Asserts (each prints PASS or FAIL, exit 0 only when all pass, 1 on a FAIL, 2 on usage/setup):
# --channel rc  seed update_channel=rc (needed when the new release's manifest has channel rc, e.g. 0.1.6)
#   1 old bundle reports the old version      2 `--update --check` names the new version and downloads nothing
#   3 `--update` (answering y) then one bounded `didle --console </dev/null` start leaves the new version
#   4 data/ (minus logs, update, patch, caches) hashes the same
#   5 every instance's active-char is byte-identical        6 `--rollback` returns the old version, data still the same
# Mac and Windows: docs/bundle-drills.md (same assertions, run by hand).
set -u
here=$(cd "$(dirname "$0")" && pwd)
old="" assets="" newv="" tag="" pre=0 hero=Drillhero channel="" out="" keep=0 tmo=180 start_tmo=20
while [ $# -gt 0 ]; do
  case $1 in
    --old) old=${2:-}; shift ;;
    --assets) assets=${2:-}; shift ;;
    --new-version) newv=${2:-}; shift ;;
    --tag) tag=${2:-}; shift ;;
    --prerelease) pre=1 ;;
    --channel) channel=${2:-}; shift ;;
    --hero) hero=${2:-}; shift ;;
    --out) out=${2:-}; shift ;;
    --keep) keep=1 ;;
    --timeout) tmo=${2:-}; shift ;;
    --start-timeout) start_tmo=${2:-}; shift ;;
    -h|--help) sed -n '2,20p' "$0"; exit 0 ;;
    *) echo "updatedrill: unknown argument $1" >&2; exit 2 ;;
  esac
  shift
done
[ -f "$old" ] && [ -d "$assets" ] && [ -n "$newv" ] || { echo "updatedrill: --old FILE, --assets DIR and --new-version are required" >&2; exit 2; }
case $tmo$start_tmo in ''|*[!0-9]*) echo "updatedrill: --timeout and --start-timeout are numbers of seconds" >&2; exit 2 ;; esac
command -v python3 >/dev/null && command -v curl >/dev/null || { echo "updatedrill: needs python3 and curl" >&2; exit 2; }
[ -n "$tag" ] || tag=didle-v$newv

work=$(mktemp -d "${TMPDIR:-/tmp}/updatedrill.XXXXXX"); chmod 700 "$work"
srvpid=""
cleanup() {
  [ -z "$srvpid" ] || kill "$srvpid" 2>/dev/null || true
  [ "$keep" = 1 ] || rm -rf "$work"
}
trap cleanup EXIT
[ -n "$out" ] || out=$work/report.txt
fails=0
say() { printf '%s\n' "$*" | tee -a "$out"; }
chk() { # chk NAME CONDITION-EXIT-CODE DETAIL
  if [ "$2" = 0 ]; then say "PASS $1"; else say "FAIL $1: $3"; fails=$((fails + 1)); fi
}
export HOME=$work/home; mkdir -p "$HOME"
tar xzf "$old" -C "$work" || { echo "updatedrill: cannot unpack $old" >&2; exit 2; }
bundle=$(dirname "$(find "$work" -maxdepth 3 -type f -name didle -perm -u+x | head -n 1)")
[ -x "$bundle/didle" ] || { echo "updatedrill: no executable didle in $old" >&2; exit 2; }
data=$bundle/data

# The hero: a seeded instance with the active-char pointer and a save file. Instances the bundle already made are reused.
mkdir -p "$data/instances" "$data/save"
inst=$(ls "$data/instances" 2>/dev/null | head -n 1); [ -n "$inst" ] || inst=i0
mkdir -p "$data/instances/$inst"
printf '%s' "$hero" > "$data/instances/$inst/active-char"
# a release candidate is only offered to an install that opted in (data/didle.json update_channel, docs/standalone-update.md)
[ -z "$channel" ] || printf '{"update_channel":"%s"}\n' "$channel" > "$data/didle.json"
head -c 4096 /dev/urandom > "$data/save/$hero.d2s"
# hashes of what must survive: everything under data except logs, the updater's own state and backups, patches, caches
snap() { (cd "$data" && find . -type f ! -path './logs/*' ! -path '*/logs/*' ! -path './update/*' ! -path './patch/*' ! -path './cache/*' ! -name '*.lock' -print0 | sort -z | xargs -0 sha256sum 2>/dev/null); }
snap > "$work/data.before"
ac_before=$(cat "$data"/instances/*/active-char | sha256sum)

# the mirror
cat > "$work/mirror.py" <<'PY'
import http.server, json, os, socketserver, sys
assets, tag, pre, portfile = sys.argv[1], sys.argv[2], sys.argv[3] == "1", sys.argv[4]
class H(http.server.BaseHTTPRequestHandler):
    def log_message(self, *a): pass
    def do_GET(self):
        p = self.path.split("?")[0]
        if p.startswith("/repos/") and p.endswith("/releases"):
            base = "http://127.0.0.1:%d" % self.server.server_address[1]
            a = [{"name": n, "browser_download_url": base + "/dl/" + n} for n in sorted(os.listdir(assets)) if os.path.isfile(os.path.join(assets, n))]
            body = json.dumps([{"tag_name": tag, "draft": False, "prerelease": pre, "assets": a}]).encode()
            self.send_response(200); self.send_header("Content-Type", "application/json")
        elif p.startswith("/dl/") and os.path.isfile(os.path.join(assets, os.path.basename(p))):
            body = open(os.path.join(assets, os.path.basename(p)), "rb").read()
            self.send_response(200); self.send_header("Content-Type", "application/octet-stream")
        else:
            body = b"not found"; self.send_response(404)
        self.send_header("Content-Length", str(len(body))); self.end_headers(); self.wfile.write(body)
srv = http.server.ThreadingHTTPServer(("127.0.0.1", 0), H)
open(portfile, "w").write(str(srv.server_address[1]))
srv.serve_forever()
PY
python3 -I "$work/mirror.py" "$assets" "$tag" "$pre" "$work/port" &
srvpid=$!
k=0; while [ ! -s "$work/port" ] && [ "$k" -lt 50 ]; do sleep 0.1; k=$((k + 1)); done
[ -s "$work/port" ] || { echo "updatedrill: mirror did not start" >&2; exit 2; }
base=http://127.0.0.1:$(cat "$work/port")
export DIDLE_DEV=1 DIDLE_UPDATE_BASE=$base

# a bundle built before the DIDLE_UPDATE_BASE override (0.1.5 and older) would talk to the real GitHub, so refuse (exit 2)
grep -qa DIDLE_UPDATE_BASE "$bundle/didle" || { echo "updatedrill: $old has no DIDLE_UPDATE_BASE support (it would call the real release feed); use a bundle from 0.1.6 on as --old" >&2; exit 2; }
ver() { "$bundle/didle" --version 2>&1 | head -n 1; }
oldline=$(ver)
say "updatedrill: old=$oldline new=$newv mirror=$base hero=$hero instance=$inst"
case $oldline in *"$newv"*) chk "1 old bundle is not already the new version" 1 "$oldline" ;; *) chk "1 old bundle reports an older version" 0 "" ;; esac

co=$(timeout "$tmo" "$bundle/didle" --update --check 2>&1 < /dev/null); crc=$?
case $co in *"$newv"*) chk "2 --update --check names $newv" 0 "" ;; *) chk "2 --update --check names $newv" 1 "rc=$crc: $(printf '%s' "$co" | head -n 3 | tr '\n' ' ')" ;; esac
[ ! -d "$bundle/.upd" ] || [ -z "$(ls -A "$bundle/.upd" 2>/dev/null)" ]; chk "2b --update --check staged nothing" $? ".upd is not empty"

uo=$(printf 'y\n' | timeout "$tmo" "$bundle/didle" --update 2>&1); urc=$?
say "update output (rc=$urc): $(printf '%s' "$uo" | tail -n 4 | tr '\n' ' ')"
# a non-interactive --update only STAGES (offerApply needs a TTY); the swap happens at the next real start (startupApply,
# docs/probes/update-drill-standin-2026-12-10.md). One bounded start applies it; it may stop at the setup wizard, which is fine.
so=$(timeout "${start_tmo:-20}" "$bundle/didle" --console 2>&1 < /dev/null); src=$?
say "start to apply the staged update (rc=$src): $(printf '%s' "$so" | head -n 2 | tr '\n' ' ')"
newline=$(ver)
case $newline in *"$newv"*) chk "3 --update leaves version $newv" 0 "" ;; *) chk "3 --update leaves version $newv" 1 "version line: $newline" ;; esac

snap > "$work/data.after"
if cmp -s "$work/data.before" "$work/data.after"; then chk "4 data/ files unchanged by the update" 0 ""
else chk "4 data/ files unchanged by the update" 1 "$(diff "$work/data.before" "$work/data.after" | head -n 4 | tr '\n' ' ')"; fi
ac_after=$(cat "$data"/instances/*/active-char 2>/dev/null | sha256sum)
[ "$ac_before" = "$ac_after" ] && [ "$(cat "$data/instances/$inst/active-char" 2>/dev/null)" = "$hero" ]; chk "5 active-char intact ($hero)" $? "pointer changed or missing"

ro=$(timeout "$tmo" "$bundle/didle" --rollback 2>&1 < /dev/null); rrc=$?
rline=$(ver)
case $rline in *"$newv"*) chk "6 --rollback returns the old version" 1 "rc=$rrc version line: $rline" ;; *) chk "6 --rollback returns the old version" 0 "" ;; esac
snap > "$work/data.rb"
cmp -s "$work/data.before" "$work/data.rb"; chk "6b data/ unchanged after the rollback" $? "files differ"

if [ "$fails" = 0 ]; then say "updatedrill: ALL PASS (writes after start: 0, no game started)"; exit 0; fi
say "updatedrill: $fails FAIL"; [ "$keep" = 1 ] && say "workdir kept: $work"; exit 1
