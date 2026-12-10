#!/usr/bin/env bash
# One-command smoke or soak of the Windows bundle of a GitHub release on the owner's Windows PC (card winsmoke,
# docs/process/windows-soak.md). Runs on the head box; the PC only runs the bundle (natively, no WSL) and a sampler.
#   tools/winsoak.sh smoke [opts]            30 minutes: 30 samples, one a minute
#   tools/winsoak.sh soak --hours N [opts]   N hours, one sample every 10 minutes
#   tools/winsoak.sh --dry-run ...           print the plan, touch nothing
# Options: --release TAG (didle-v0.1.6)  --repo OWNER/NAME (shatteredeagle/d-idle)  --zip FILE (a local zip, skips the download;
#          --sums FILE then names its SHA256SUMS)  --name Hero (Winsoak)  --class Sorceress  --out DIR (default ~/winsoak-STAMP)
#          --keep (do not delete the drill folder on the PC; for debugging)
# Config (env, never in the repo): WINSOAK_SSH (ssh alias of the PC, default $LABWIN_SSH, from ~/.config/d2lab/labwin.env), WINSOAK_ROOT (a short folder
# on the PC in ssh/scp form, default C:/d2lab), WINSOAK_GAME (the game files already on the PC, default C:/d2lab/game),
# WINSOAK_WOL_MAC and WINSOAK_WOL_BCAST (wake-on-LAN, both needed to wake a sleeping PC; unset = no wake attempt).
# Steps: download + sha256 check of the zip (untrusted data, own empty dir) -> wake/reach the PC -> copy, hash again there,
# Expand-Archive into a fresh drill folder -> copy ONLY the six game files the validator needs (no default.key) -> a scheduled task
# of the owner (an ssh session's children die with it) runs tools/winsoak-win.ps1, which starts `didle.exe --background`,
# samples like macsoak.sh and ends with `didle.exe stop` -> the head box fetches samples.log every few minutes and judges it with
# `tools/macsoak.sh --verdict-only` (the TRIP_* tripwires; a FAIL stops the run early) -> collect logs -> remove task and folder.
# Exit: 0 pass, 1 smoke/verdict failed, 2 usage or input, 3 PC unreachable, 4 download or hash problem, 5 a step on the PC failed.
set -u
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/.." && pwd)
mode="" hours=0 release=didle-v0.1.6 grepo=shatteredeagle/d-idle zip="" sums="" name=Winsoak class=Sorceress out="" keep=0 dry=0
while [ $# -gt 0 ]; do
  case $1 in
    smoke|soak) mode=$1 ;;
    --hours) shift; hours=${1:-} ;;
    --release) shift; release=${1:-} ;;
    --repo) shift; grepo=${1:-} ;;
    --zip) shift; zip=${1:-} ;;
    --sums) shift; sums=${1:-} ;;
    --name) shift; name=${1:-} ;;
    --class) shift; class=${1:-} ;;
    --out) shift; out=${1:-} ;;
    --keep) keep=1 ;;
    --dry-run) dry=1 ;;
    -h|--help) sed -n '2,22p' "$0"; exit 0 ;;
    *) echo "winsoak: unknown argument $1" >&2; exit 2 ;;
  esac
  shift
done
[ -n "$mode" ] || { echo "winsoak: say smoke or soak" >&2; exit 2; }
case $hours in *[!0-9]*|"") echo "winsoak: --hours is a whole number" >&2; exit 2 ;; esac
if [ "$mode" = soak ]; then [ "$hours" -ge 1 ] || { echo "winsoak: soak needs --hours N (N >= 1)" >&2; exit 2; }; interval=600; samples=$((hours * 6))
else interval=60; samples=30; fi
case $name$class in *[!A-Za-z0-9]*) echo "winsoak: --name and --class are letters and digits only" >&2; exit 2 ;; esac
case $release$grepo in *[!A-Za-z0-9._/-]*) echo "winsoak: bad --release or --repo" >&2; exit 2 ;; esac
envf=${LABWIN_ENV:-$HOME/.config/d2lab/labwin.env}; [ -z "${LABWIN_SSH:-}" ] && [ -f "$envf" ] && LABWIN_SSH=$(sed -n "s/^LABWIN_SSH=//p" "$envf" | head -n 1)
V=${WINSOAK_SSH:-${LABWIN_SSH:-}}; [ -n "$V" ] || { echo "winsoak: set WINSOAK_SSH (the ssh alias of the PC) or LABWIN_SSH" >&2; exit 2; }; ROOT=${WINSOAK_ROOT:-C:/d2lab}; GAME=${WINSOAK_GAME:-C:/d2lab/game}
stamp=$(date +%Y%m%d-%H%M); drill=$ROOT/ws$stamp; task=winsoak-$stamp
[ -n "$out" ] || out=$HOME/winsoak-$stamp
SSHO=(-o BatchMode=yes -o ConnectTimeout=10)
zipname=didle-${release#didle-v}-windows-x86_64.zip
GAMEFILES=(d2data.mpq d2exp.mpq d2char.mpq Patch_D2.mpq d2sfx.mpq D2.LNG)

say() { echo "winsoak: $*"; }
die() { say "$2" >&2; exit "$1"; }
# winps CMD: run a PowerShell command on the PC (stdin is not used). The command text is built here from checked values only.
winps() { local enc; enc=$(printf '%s' "\$ProgressPreference='SilentlyContinue'; $1" | iconv -f utf-8 -t utf-16le | base64 -w0); ssh "${SSHO[@]}" "$V" "powershell -NoProfile -NonInteractive -EncodedCommand $enc" 2>&1 | tr -d '\r' | grep -v -E 'post-quantum|store now, decrypt|server may need|^#< CLIXML|^<Objs |^$'; return "${PIPESTATUS[0]}"; }
up() { ssh "${SSHO[@]}" "$V" hostname >/dev/null 2>&1; }

if [ "$dry" = 1 ]; then
  cat <<EOF
would download $release ($zipname + SHA256SUMS) from $grepo into a new empty directory and check the sha256
would reach $V (wake-on-LAN only if WINSOAK_WOL_MAC and WINSOAK_WOL_BCAST are set), then on the PC:
  scp the zip to $drill, Get-FileHash it, Expand-Archive into $drill/bundle
  copy ${GAMEFILES[*]} from $GAME into $drill/game (no key file)
  register scheduled task $task (owner, interactive) running tools/winsoak-win.ps1: didle.exe --background --name $name --class $class,
  $samples samples every ${interval}s, then didle.exe stop
every 5 minutes: fetch samples.log, tools/macsoak.sh --verdict-only (tripwires; FAIL = stop early)
at the end: collect logs into $out, verify no process left, delete task $task and $drill
EOF
  exit 0
fi

[ ! -e "$out" ] || die 2 "$out exists; pick another --out"
mkdir -p "$out" && chmod 700 "$out"
rep=$out/winsoak.log; : > "$rep"
note() { printf '%s %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*" | tee -a "$rep"; }
dl=$(mktemp -d "${TMPDIR:-/tmp}/winsoak-dl.XXXXXX")   # new empty dir: the archive is untrusted data and nothing runs from here
cleanup() {
  rc=$?
  if [ "${pc_touched:-0}" = 1 ]; then
    winps "Unregister-ScheduledTask -TaskName $task -Confirm:\$false -ErrorAction SilentlyContinue" >/dev/null 2>&1
    if [ "$keep" = 1 ]; then note "kept $drill on the PC (--keep)"
    else winps "Remove-Item -LiteralPath '$drill' -Recurse -Force -ErrorAction SilentlyContinue; if (Test-Path '$drill') { 'LEFT' } else { 'removed' }" 2>&1 | tail -1 | sed 's/^/winsoak: drill folder: /'; fi
  fi
  rm -rf "$dl"; exit $rc
}
trap cleanup EXIT; trap 'exit 130' INT; trap 'exit 143' TERM

# 1. the release asset
if [ -n "$zip" ]; then
  [ -f "$zip" ] || die 2 "--zip $zip not found"
  cp -- "$zip" "$dl/$zipname"; [ -z "$sums" ] || cp -- "$sums" "$dl/SHA256SUMS"
else
  gh release download "$release" --repo "$grepo" -D "$dl" -p "$zipname" -p SHA256SUMS >>"$rep" 2>&1 || die 4 "download of $release failed (draft releases need gh auth)"
fi
want=$(awk -v n="$zipname" '$2==n || $2=="*"n {print $1}' "$dl/SHA256SUMS" 2>/dev/null | head -n 1)
have=$(sha256sum "$dl/$zipname" | cut -d' ' -f1)
[ -n "$want" ] || die 4 "no line for $zipname in SHA256SUMS"
[ "$want" = "$have" ] || die 4 "sha256 mismatch for $zipname: SHA256SUMS says $want, file is $have"
note "zip $zipname sha256 $have matches SHA256SUMS (V)"

# 2. reach the PC (wake it only through the documented WoL packet, no scanning)
if ! up; then
  if [ -n "${WINSOAK_WOL_MAC:-}" ] && [ -n "${WINSOAK_WOL_BCAST:-}" ]; then
    note "PC unreachable, sending wake-on-LAN"
    python3 -I - "$WINSOAK_WOL_MAC" "$WINSOAK_WOL_BCAST" <<'P'
import socket, sys
p = b"\xff" * 6 + bytes.fromhex(sys.argv[1].replace(":", "").replace("-", "")) * 16
s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM); s.setsockopt(socket.SOL_SOCKET, socket.SO_BROADCAST, 1)
for port in (9, 7): s.sendto(p, (sys.argv[2], port))
P
    for _ in $(seq 1 30); do sleep 10; up && break; done
  fi
  up || die 3 "$V is not reachable over ssh (asleep or off?). Nothing was started."
fi
pc_touched=1

# 3. copy, verify, extract, game files
winps "if (Test-Path '$drill') { 'EXISTS' } else { New-Item -ItemType Directory -Force '$drill' | Out-Null; 'ok' }" | grep -qx ok || die 5 "cannot create $drill on the PC"
scp -q "${SSHO[@]}" "$dl/$zipname" "$here/winsoak-win.ps1" "$V:$drill/" 2>>"$rep" || die 5 "scp to the PC failed"
pchash=$(winps "(Get-FileHash -Algorithm SHA256 '$drill/$zipname').Hash.ToLower()" | tail -n 1 | tr -d '\r ')
[ "$pchash" = "$have" ] || die 5 "sha256 on the PC differs after the copy ($pchash)"
note "zip copied to the PC, sha256 equal there (V)"
r=$(winps "Expand-Archive -LiteralPath '$drill/$zipname' -DestinationPath '$drill/x' -Force; \$d = Get-ChildItem '$drill/x' -Recurse -Filter didle.exe | Select-Object -First 1; if (\$d) { \$d.DirectoryName } else { 'NODIDLE' }" | tail -n 1 | tr -d '\r')
case $r in NODIDLE|"") die 5 "no didle.exe in the zip" ;; esac
bundle=$(printf '%s' "$r" | tr '\\' '/')
note "bundle folder on the PC: $bundle (path length $(printf '%s' "$bundle" | wc -c) + 23 must stay under 260)"
cp_cmd="New-Item -ItemType Directory -Force '$drill/game' | Out-Null; foreach (\$f in '${GAMEFILES[*]}'.Split(' ')) { Copy-Item -LiteralPath ('$GAME/' + \$f) -Destination '$drill/game/' -ErrorAction Stop }; (Get-ChildItem '$drill/game').Count"
n=$(winps "$cp_cmd" | tail -n 1 | tr -d '\r ')
[ "$n" = "${#GAMEFILES[@]}" ] || die 5 "game files: wanted ${#GAMEFILES[@]}, copied '$n' from $GAME"
note "game files copied: ${GAMEFILES[*]} (no key file)"
winps "& '$bundle/didle.exe' --version" | head -n 1 | tee -a "$rep" >/dev/null
winps "& '$bundle/didle.exe' --check --game '$drill/game' --name $name --class $class; 'exit=' + \$LASTEXITCODE" | tail -n 3 >> "$rep"

# 4. run it as a scheduled task of the owner (hidden console)
win_drill=$(printf '%s' "$drill" | tr '/' '\\'); win_bundle=$(printf '%s' "$bundle" | tr '/' '\\')
winps "\$a = New-ScheduledTaskAction -Execute 'conhost.exe' -Argument '--headless powershell -NoProfile -ExecutionPolicy Bypass -File $win_drill\\winsoak-win.ps1 -Bundle $win_bundle -Game $win_drill\\game -Out $win_drill\\out -Name $name -Class $class -Samples $samples -Interval $interval'; Register-ScheduledTask -TaskName $task -Action \$a -Principal (New-ScheduledTaskPrincipal -UserId \$env:USERNAME -LogonType S4U -RunLevel Limited) -Force | Out-Null; Start-ScheduledTask -TaskName $task; 'started'" | grep -qx started || die 5 "cannot register or start the scheduled task (S4U task of the owner, no logon session needed)"
note "started task $task: $samples samples every ${interval}s (mode $mode)"

# 5. watch: fetch samples.log, judge with macsoak's tripwires
# Windows writes CRLF; the verdict compares exact field values, so strip CR and any stray NUL
fetch() { scp -q "${SSHO[@]}" "$V:$drill/out/samples.log" "$out/samples.log" 2>/dev/null && tr -d '\r\000' < "$out/samples.log" > "$out/samples.tmp" && mv "$out/samples.tmp" "$out/samples.log"; }
stopped=""; deadline=$(( $(date +%s) + samples * interval + 900 )); next=0
while [ "$(date +%s)" -lt "$deadline" ]; do
  sleep 30
  if [ "$(winps "if (Test-Path '$drill/out/done') { 'done' } else { 'running' }" | tail -n 1 | tr -d '\r ')" = done ]; then break; fi
  [ "$(date +%s)" -ge "$next" ] || continue
  next=$(( $(date +%s) + 300 ))
  fetch || continue
  # the first fetch can come before any sample exists; 'no sample' is a FAIL tripwire, so judge only from 3 samples on
  [ "$(grep -c ' status level=' "$out/samples.log" 2>/dev/null)" -ge 3 ] || continue
  vline=$("$here/macsoak.sh" --verdict-only "$out" 2>/dev/null | tail -n 1)
  case $vline in *8-tripwires=FAIL*) note "TRIPWIRE: $vline"; winps "New-Item -ItemType File '$drill/out/stop.now' | Out-Null" >/dev/null; stopped=1 ;; esac
done
# wait for the stop and the copy of the logs (bounded)
for _ in $(seq 1 12); do [ "$(winps "if (Test-Path '$drill/out/done') { 'done' } else { 'running' }" | tail -n 1 | tr -d '\r ')" = done ] && break; sleep 10; done
fetch || die 5 "no samples.log on the PC"
scp -q "${SSHO[@]}" "$V:$drill/out/d2bot.*" "$out/" 2>/dev/null; chmod 600 "$out"/* 2>/dev/null
left=$(winps "@(Get-CimInstance Win32_Process | Where-Object { \$_.ExecutablePath -and \$_.ExecutablePath.StartsWith('$win_drill', [StringComparison]::OrdinalIgnoreCase) -and \$_.CommandLine -notmatch ' tray run\s*\$' }).Count" | tail -n 1 | tr -d '\r ')
[ "$left" = 0 ] && note "no process of the drill folder left except the by-design tray helper (V)" || note "WARNING: $left processes of the drill folder still run"
# always sweep the folder (the tray helper stays by design and would block its deletion)
if true; then winps "Get-CimInstance Win32_Process | Where-Object { \$_.ExecutablePath -and \$_.ExecutablePath.StartsWith('$win_drill', [StringComparison]::OrdinalIgnoreCase) } | ForEach-Object { Stop-Process -Id \$_.ProcessId -Force }" >/dev/null; fi

# 6. verdict (+ smoke checks)
v=$("$here/macsoak.sh" --verdict-only "$out" 2>&1 | tail -n 1); note "$v"; printf '%s\n' "$v" > "$out/verdict.txt"
rc=0
case $v in *FAIL*) rc=1 ;; esac
[ -z "$stopped" ] || rc=1
if [ "$mode" = smoke ]; then
  L=$out/samples.log
  chk() { if [ "$1" = ok ]; then note "smoke PASS: $2"; else note "smoke FAIL: $2"; rc=1; fi; }
  lastp=$(grep ' progress ts=' "$L" | grep -v unavailable | tail -n 1)
  clvl=$(printf '%s' "$lastp" | sed -n 's/.* clvl=\([0-9]*\).*/\1/p'); kills=$(printf '%s' "$lastp" | sed -n 's/.* kills=\([0-9]*\).*/\1/p')
  grep -q '^[0-9-]* [0-9:]* start: ' "$L" && grep -q 'started in the background' "$L" && chk ok "launched in the background" || chk bad "launched in the background"
  grep -q ' status level=[a-z-]' "$L" && chk ok "status --json answers (first-run state: $(grep -o ' status level=[a-z-]* attention=[0-9]*' "$L" | head -n 1))" || chk bad "status --json answers"
  [ -n "$lastp" ] && chk ok "hero created and played (a progress line exists)" || chk bad "hero created and played"
  grep -qE ' d2d pids=[1-9]' "$L" && chk ok "d2d alive in at least one sample" || chk bad "d2d alive"
  [ "${clvl:-0}" -gt 1 ] && chk ok "clvl $clvl > 1" || chk bad "clvl '${clvl:-}' > 1"
  [ "${kills:-0}" -gt 0 ] && chk ok "kills $kills > 0" || chk bad "kills '${kills:-}' > 0"
  grep -q 'stop exit 0$' "$L" && grep -q 'after stop: no bundle process left' "$L" && chk ok "didle stop exit 0, no process left" || chk bad "clean stop"
  # caps and config hash: the engine caps are not logged by the bundle (S); the head box's own effective-config hash is context
  h=$(cd "$repo" && go run ./cmd/effcfg --app 2>/dev/null | tr -d '\n' | sed -n 's/.*"hash": *"\([^"]*\)".*/\1/p'); note "effcfg --app hash (head box checkout, context only): ${h:-unavailable}"
fi
note "result: $([ $rc = 0 ] && echo PASS || echo FAIL); folder $out"
exit $rc
