#!/usr/bin/env bash
# Soak skeleton for the macOS bundle (card macdeploy). Run it ON the Mac, inside the unpacked bundle's parent:
#   tools/macsoak.sh [--dry-run] --bundle ~/didle-X.Y.Z --game "<game folder>" --name Hero --class Sorceress [--hours 8] [--out DIR]
# Starts `didle --background`, samples `didle status --json` and `ps` every 10 minutes into DIR/samples.log,
# then runs `didle stop` and records the exit. Same shape as docs/probes/bundle-linux-soak-0.1.4-2026-12-03.md.
# The status JSON can name the dashboard link; samples.log is written mode 0600 and is not to be shared unread.
set -eu

dry=0 bundle="" game="" name="" class="" hours=8 out="" interval=600
while [ $# -gt 0 ]; do
  case $1 in
    --dry-run) dry=1 ;;
    --bundle) shift; bundle=${1:-} ;;
    --game) shift; game=${1:-} ;;
    --name) shift; name=${1:-} ;;
    --class) shift; class=${1:-} ;;
    --hours) shift; hours=${1:-} ;;
    --out) shift; out=${1:-} ;;
    --interval) shift; interval=${1:-} ;;
    -h|--help) sed -n '2,6p' "$0"; exit 0 ;;
    *) echo "macsoak: unknown argument $1" >&2; exit 2 ;;
  esac
  shift
done
for v in bundle game name class; do
  eval "val=\${$v}"
  [ -n "$val" ] || { echo "macsoak: --$v is required" >&2; exit 2; }
done
case $hours$interval in *[!0-9]*|"") echo "macsoak: --hours and --interval are whole numbers" >&2; exit 2 ;; esac
[ -n "$out" ] || out="$HOME/macsoak-$(date +%Y%m%d-%H%M)"
samples=$(( hours * 3600 / interval ))

if [ "$dry" = 1 ]; then
  echo "would create $out (mode 0700) with samples.log"
  echo "would run: $bundle/didle --background --game $game --name $name --class $class"
  echo "would sample $samples times, every ${interval}s: $bundle/didle status --json, ps of the bundle's processes"
  echo "would run: $bundle/didle stop, then ps again, and write the result to $out/samples.log"
  exit 0
fi

[ -x "$bundle/didle" ] || { echo "macsoak: $bundle/didle not found" >&2; exit 2; }
mkdir -p "$out"; chmod 700 "$out"
log=$out/samples.log
: > "$log"; chmod 600 "$log"
note() { printf '%s %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*" >> "$log"; }

"$bundle/didle" --version | head -n 1 >> "$log"
note "start: $name $class game=$game"
"$bundle/didle" --background --game "$game" --name "$name" --class "$class" >> "$log" 2>&1 || { note "start failed"; exit 1; }
i=0
while [ "$i" -lt "$samples" ]; do
  sleep "$interval"
  i=$((i + 1))
  note "sample $i of $samples"
  "$bundle/didle" status --json >> "$log" 2>&1 || note "status exit $?"
  ps -axo pid=,rss=,etime=,comm= | grep -F "$bundle" | grep -v grep >> "$log" || note "no bundle process"
done
note "stopping"
"$bundle/didle" stop >> "$log" 2>&1; note "stop exit $?"
sleep 20
ps -axo pid=,comm= | grep -F "$bundle" | grep -v grep >> "$log" || note "after stop: no bundle process left"
echo "macsoak: done, see $log"
