#!/usr/bin/env bash
# Soak skeleton for the macOS bundle (card macdeploy). Run it ON the Mac, inside the unpacked bundle's parent:
#   tools/macsoak.sh [--dry-run] --bundle ~/didle-X.Y.Z --game "<game folder>" --name Hero --class Sorceress [--hours 8] [--out DIR]
# Starts `didle --background`, samples `didle status --json` and `ps` every 10 minutes into DIR/samples.log,
# then runs `didle stop` and records the exit. Same shape as docs/probes/bundle-linux-soak-0.1.4-2026-12-03.md.
# The status JSON can name the dashboard link: the access token (?t=, &t=) is redacted before it is written, and
# samples.log is still mode 0600 and not to be shared unread.
# Each sample also gets (appended, the old lines are unchanged): `progress` (clvl area kills deaths xp from the last
# `minute` line of d2bot.log in status log_dir; the bot's own log, no API call and no token), `disk` (free MB of the
# data volume and of $HOME), `d2d pids=N` and `relaunch total=N`. At the end d2bot.log* is copied into the folder and
# verdict.txt gets one line per gate criterion (PASS/FAIL/UNKNOWN); the same line goes to samples.log.
# The bot log is found by search: newest <bundle>/data/instances/*/logs/bot.log* (JSON lines; `minute` line with
# clvl, area, kills, deaths, xp), else the old status log_dir/d2bot.log (key=value lines). Each sample also records
# `status level=.. attention=..` from the status JSON (no token). Copies land in the folder as d2bot.log*.
# Offline: --verdict-only DIR re-judges an existing folder; --samples N and --settle S shorten a rehearsal.
set -eu

dry=0 bundle="" game="" name="" class="" hours=8 out="" interval=600 samples_n="" settle=20 vonly="" logdir=""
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
    --samples) shift; samples_n=${1:-} ;;
    --settle) shift; settle=${1:-} ;;
    --logdir) shift; logdir=${1:-} ;;
    --verdict-only) shift; vonly=${1:-} ;;
    -h|--help) sed -n '2,16p' "$0"; exit 0 ;;
    *) echo "macsoak: unknown argument $1" >&2; exit 2 ;;
  esac
  shift
done

# findlog BUNDLE LOGDIR: print the bot log directory (holding bot.log or d2bot.log), or nothing.
findlog() {
  f=$(ls -t "$1"/data/instances/*/logs/bot.log 2>/dev/null | head -n 1) || true
  if [ -n "$f" ]; then dirname "$f"; return 0; fi
  if [ -n "$2" ] && [ -f "$2/d2bot.log" ]; then printf '%s\n' "$2"; fi
}
# jv KEY: value of a JSON key ("k":123 or "k":"s") in the line on stdin
jv() { sed -n 's/.*"'"$1"'": *"\{0,1\}\([^",}]*\).*/\1/p' | head -n 1; }

# verdict DIR: judge the gate criteria from DIR/samples.log (and DIR/d2bot.log*). One line, PASS/FAIL/UNKNOWN each.
verdict() {
  d=$1; L=$d/samples.log
  [ -f "$L" ] || { echo "macsoak: $L not found" >&2; return 2; }
  tot=$(grep -c '^[0-9-]* [0-9:]* sample ' "$L" || true)
  run=$(grep -c '"running": *true' "$L" || true)
  badlog=$(cat "$d"/d2bot.log* 2>/dev/null | grep -ciE 'panic:|fatal error' || true)
  if [ "$tot" -eq 0 ]; then c1=UNKNOWN
  elif [ "$run" -lt "$tot" ] || [ "$badlog" -gt 0 ]; then c1=FAIL
  elif ls "$d"/d2bot.log* >/dev/null 2>&1; then c1=PASS; else c1=UNKNOWN; fi
  # 2 stall (kills+xp unchanged for over 1 h) and 4 deaths (max seen, U: counter resets with the bot process)
  eval "$(grep ' progress ' "$L" | awk '
    { ts=0;k="";x="";dd=""; for(i=1;i<=NF;i++){ split($i,a,"="); if(a[1]=="ts")ts=a[2]; if(a[1]=="kills")k=a[2]; if(a[1]=="xp")x=a[2]; if(a[1]=="deaths")dd=a[2] }
      if(k==""||x==""||ts==0) next
      n++; key=k "/" x
      if(n==1||key!=last){last=key;since=ts}
      if(ts-since>3600)stall=1
      if(dd!=""){ if(dd+0>dm)dm=dd+0; hd=1 } }
    END { printf "np=%d stall=%d hd=%d dm=%d\n", n, stall, hd, dm }')"
  if [ "${np:-0}" -lt 2 ]; then c2=UNKNOWN; elif [ "$stall" = 1 ]; then c2=FAIL; else c2=PASS; fi
  if [ "${hd:-0}" = 0 ]; then c4=UNKNOWN; elif [ "$dm" -ge 10 ]; then c4=FAIL; else c4=PASS; fi
  mx=$(awk '/\/d2d$/ && $2+0>m {m=$2+0} END{print m+0}' "$L")
  if [ "$mx" -eq 0 ]; then c3=UNKNOWN; elif [ "$mx" -ge 3145728 ]; then c3=FAIL; else c3=PASS; fi
  if grep -q 'stop exit 0$' "$L" && grep -q 'after stop: no bundle process left' "$L"; then c5=PASS
  elif grep -q 'stop exit' "$L"; then c5=FAIL; else c5=UNKNOWN; fi
  lk=$(grep -o ' logkb=[0-9]*' "$L" | tail -n 1 | cut -d= -f2)
  if [ -z "$lk" ]; then c6=UNKNOWN; elif [ "$lk" -gt 102400 ]; then c6=FAIL; else c6=PASS; fi
  echo "verdict 1-no-crash=$c1 2-no-stall=$c2 3-memory=$c3 4-deaths=$c4 5-clean-stop=$c5 6-disk=$c6 (deaths max ${dm:-?}, d2d max rss ${mx}kB, log ${lk:-?}kB)"
}

[ -z "$vonly" ] || { verdict "$vonly"; exit $?; }
for v in bundle game name class; do
  eval "val=\${$v}"
  [ -n "$val" ] || { echo "macsoak: --$v is required" >&2; exit 2; }
done
case $hours$interval$settle$samples_n in *[!0-9]*|"") echo "macsoak: --hours and --interval are whole numbers" >&2; exit 2 ;; esac
[ -n "$out" ] || out="$HOME/macsoak-$(date +%Y%m%d-%H%M)"
samples=$(( hours * 3600 / interval ))
[ -z "$samples_n" ] || samples=$samples_n

if [ "$dry" = 1 ]; then
  echo "would create $out (mode 0700) with samples.log"
  echo "would run: $bundle/didle --background --game $game --name $name --class $class"
  echo "would find the bot log under $bundle/data/instances/*/logs/bot.log*; would sample $samples times, every ${interval}s: $bundle/didle status --json, ps of the bundle's processes"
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
  st=$("$bundle/didle" status --json 2>&1) || note "status exit $?"
  printf '%s\n' "$st" | sed 's/\([?&]t=\)[^"& ]*/\1REDACTED/g' >> "$log"
  psout=$(ps -axo pid=,rss=,etime=,comm= | grep -F "$bundle" | grep -v grep) || true
  if [ -n "$psout" ]; then printf '%s\n' "$psout" >> "$log"; else note "no bundle process"; fi
  lg=$logdir
  [ -n "$lg" ] || lg=$(printf '%s' "$st" | sed -n 's/.*"log_dir": *"\([^"]*\)".*/\1/p' | head -n 1)
  ld=$(findlog "$bundle" "$lg")
  note "status level=$(printf '%s' "$st" | jv level) attention=$(printf '%s' "$st" | jv attention)"
  prog=""; rel=0; lkb=""
  if [ -n "$ld" ]; then
    if [ -f "$ld/bot.log" ]; then
      m=$(grep '"msg":"minute"' "$ld/bot.log" | tail -n 1)
      pv() { printf '%s' "$m" | jv "$1"; }
      rel=$(cat "$ld"/bot.log* 2>/dev/null | grep -c 'relaunch reason=' || true)
    else
      m=$(grep -E ' minute |msg=minute' "$ld/d2bot.log" | tail -n 1)
      pv() { printf '%s' "$m" | tr ' ' '\n' | sed -n "s/^$1=//p" | head -n 1; }
      rel=$(cat "$ld"/d2bot.log* 2>/dev/null | grep -c 'relaunch reason=' || true)
    fi
    [ -z "$m" ] || prog="clvl=$(pv clvl) area=$(pv area) kills=$(pv kills) deaths=$(pv deaths) xp=$(pv xp)"
    lkb=$(du -sk "$ld" | cut -f1)
  fi
  note "progress ts=$(date +%s) ${prog:-unavailable}"
  dfk() { df -Pk "$1" 2>/dev/null | awk 'NR==2{printf "%d", $4/1024}'; }
  dd_=${ld:+$(dirname "$ld")}
  note "disk datafreeMB=$(dfk "${dd_:-$HOME}") homefreeMB=$(dfk "$HOME") logkb=${lkb:-unknown}"
  note "d2d pids=$(printf '%s\n' "$psout" | grep -c '/d2d$' || true) relaunch total=$rel"
done
note "stopping"
"$bundle/didle" stop >> "$log" 2>&1; note "stop exit $?"
sleep "$settle"
ps -axo pid=,comm= | grep -F "$bundle" | grep -v grep >> "$log" || note "after stop: no bundle process left"
lg=$logdir
[ -n "$lg" ] || lg=$(printf '%s' "${st:-}" | sed -n 's/.*"log_dir": *"\([^"]*\)".*/\1/p' | head -n 1)
ld=$(findlog "$bundle" "$lg")
if [ -n "$ld" ]; then
  for f in "$ld"/bot.log* "$ld"/d2bot.log*; do
    [ -f "$f" ] || continue
    b=$(basename "$f"); cp "$f" "$out/d2bot.${b#*.}" 2>/dev/null || note "log copy failed: $b"
  done
  chmod 600 "$out"/d2bot.log* 2>/dev/null || true
  grep -h 'relaunch reason=' "$out"/d2bot.log* 2>/dev/null | sed -n 's/.*relaunch reason=\([^ ",]*\).*/\1/p' | sort | uniq -c | sed 's/^ */relaunch by reason: /' >> "$log" || true
fi
v=$(verdict "$out"); note "$v"; printf '%s\n' "$v" > "$out/verdict.txt"
echo "macsoak: done, see $log"; echo "$v"
