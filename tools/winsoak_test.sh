#!/usr/bin/env bash
# Offline test of tools/winsoak.sh (card winsmoke) with a fake gh, ssh and scp: no PC, no network, no game. Exit 0 when all match.
set -u
here=$(cd "$(dirname "$0")" && pwd)
fail() { echo "FAIL: $*" >&2; exit 1; }
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
export WINSOAK_SSH=fakepc
mkdir -p "$tmp/bin" "$tmp/pc"; export PATH="$tmp/bin:$PATH" TMPDIR=$tmp HOME=$tmp/home FAKE=$tmp; mkdir -p "$HOME"
# fake gh: writes the zip and a SHA256SUMS (wrong digest when FAKE_BADSUM is set)
cat > "$tmp/bin/gh" <<'G'
#!/bin/bash
while [ $# -gt 0 ]; do [ "$1" = -D ] && d=$2; shift; done
printf 'fake zip' > "$d/didle-0.1.6-windows-x86_64.zip"
h=$(sha256sum "$d/didle-0.1.6-windows-x86_64.zip" | cut -d' ' -f1); [ -z "${FAKE_BADSUM:-}" ] || h=0000
echo "$h  didle-0.1.6-windows-x86_64.zip" > "$d/SHA256SUMS"
G
# fake scp: a "host:path" source is served from $FAKE/pc, a "host:" destination is swallowed
cat > "$tmp/bin/scp" <<'G'
#!/bin/bash
a=(); sk=0; for x in "$@"; do if [ $sk = 1 ]; then sk=0; continue; fi; case $x in -o) sk=1 ;; -q) ;; *) a+=("$x");; esac; done
n=${#a[@]}; dst=${a[$((n-1))]}
case ${a[0]} in *:*) f=${a[0]#*:}; b=$(basename "$f"); for s in "$FAKE"/pc/$b; do [ -f "$s" ] && cp "$s" "$dst"; done; exit 0 ;; esac
case $dst in *:*) echo "scp $*" >> "$FAKE/calls"; exit 0 ;; esac
G
# fake ssh: decodes the -EncodedCommand and answers by what the command does
cat > "$tmp/bin/ssh" <<'G'
#!/bin/bash
[ -z "${FAKE_DOWN:-}" ] || exit 255
c=${@: -1}; if [ "${c%% *}" = powershell ]; then enc=${c##* }; c=$(printf '%s' "$enc" | base64 -d | iconv -f utf-16le -t utf-8); fi
echo "$c" >> "$FAKE/calls"
case $c in
  hostname) echo pc ;;
  *"Test-Path '"*"/out/done'"*) echo done ;;
  *"New-Item -ItemType Directory -Force '"*"ws"*"Out-Null; 'ok'"*) echo ok ;;
  *"Get-FileHash"*) sha256sum "$FAKE"/dl-zip 2>/dev/null | cut -d' ' -f1 || true ;;
  *Expand-Archive*) echo 'C:\d2lab\wsX\x\didle-0.1.6' ;;
  *Copy-Item*) echo 6 ;;
  *"--version"*) echo "didle 0.1.6 (bot commit abc)" ;;
  *Register-ScheduledTask*) echo started ;;
  *Win32_Process*"Count"*) echo 0 ;;
  *Remove-Item*) echo removed ;;
esac
G
chmod +x "$tmp/bin/"*
mkdir -p "$tmp/home"
# canned result of the PC side
cat > "$tmp/pc/samples.log" <<'S'
2026-12-09 11:00:00 start: Winsoak Sorceress game=/g plan=default
2026-12-09 11:00:00 start ts=1000
started in the background (pid 4)
2026-12-09 11:30:00 sample 30 of 30
{"running": true, "level": "needs-attention"}
2026-12-09 11:30:00 status level=needs-attention attention=2
2026-12-09 11:30:00 progress ts=2800 clvl=5 area=2 kills=140 deaths=0 xp=9
2026-12-09 11:30:00 d2d pids=1 relaunch total=0
2026-12-09 11:30:00 stop exit 0
2026-12-09 11:30:00 after stop: no bundle process left
S
printf 'x' > "$tmp/pc/d2bot.log"

o=$("$here/winsoak.sh" --dry-run smoke 2>&1) || fail "dry-run exit"
echo "$o" | grep -q 'would download didle-v0.1.6' || fail "dry-run text: $o"
"$here/winsoak.sh" soak 2>/dev/null && fail "soak without --hours must fail"; [ $? -ne 0 ] || true
"$here/winsoak.sh" smoke --name 'a b' 2>/dev/null && fail "bad name accepted"

FAKE_BADSUM=1 "$here/winsoak.sh" smoke --out "$tmp/o1" >"$tmp/o1.txt" 2>&1; rc=$?
[ $rc = 4 ] || fail "bad sha256 must exit 4, got $rc"; grep -q 'mismatch' "$tmp/o1.txt" || fail "no mismatch message"
[ ! -s "$tmp/calls" ] || fail "the PC was contacted after a bad hash"
FAKE_DOWN=1 "$here/winsoak.sh" smoke --out "$tmp/o2" >"$tmp/o2.txt" 2>&1; rc=$?
[ $rc = 3 ] || fail "unreachable PC must exit 3, got $rc"
grep -q 'Register-ScheduledTask' "$tmp/calls" 2>/dev/null && fail "a task was registered on an unreachable PC"
ls "$tmp"/winsoak-dl.* >/dev/null 2>&1 && fail "download dir left behind"

# happy path: the zip hash on the "PC" is served by the fake ssh from dl-zip
printf 'fake zip' > "$tmp/dl-zip"
"$here/winsoak.sh" smoke --out "$tmp/o3" >"$tmp/o3.txt" 2>&1; rc=$?
grep -q 'sha256 .* matches SHA256SUMS' "$tmp/o3.txt" || fail "no hash line: $(cat "$tmp/o3.txt")"
grep -q 'smoke PASS: clvl 5 > 1' "$tmp/o3.txt" || fail "smoke clvl: $(cat "$tmp/o3.txt")"
grep -q 'smoke PASS: kills 140 > 0' "$tmp/o3.txt" || fail "smoke kills"
grep -q 'smoke PASS: didle stop exit 0' "$tmp/o3.txt" || fail "smoke stop"
grep -q 'drill folder: removed' "$tmp/o3.txt" || fail "drill folder not removed"
grep -q 'Unregister-ScheduledTask' "$tmp/calls" || fail "task not unregistered"
grep -q 'default.key' "$tmp/calls" && fail "key file mentioned"
grep -q -- '--background' "$tmp/calls" && true
[ -f "$tmp/o3/samples.log" ] && [ -f "$tmp/o3/verdict.txt" ] || fail "result files missing"
echo "winsoak_test: ok"
