#!/usr/bin/env bash
# Scripted first hour of a FRESH bundle with a FRESH hero (card drills, weekly review A-5). tools/firsthour.sh already
# exists (it fills the container first-hour row from docker logs), so this one is firsthourcheck.sh.
#   tools/firsthourcheck.sh --bundle ~/didle-X.Y.Z --game "<game folder>" --name Hero --class Sorceress
#                           [--minutes 60] [--interval 300] [--out DIR] [--settle S]
#   tools/firsthourcheck.sh --verdict-only DIR      judge an existing samples folder, start nothing
# It runs tools/macsoak.sh (same sampling, same samples.log, TRIP_SHIPPED=1: the app's shipped config, no player) for the
# given minutes, then asserts on the folder:
#   1 starts         no `start failed`, and a sample saw "running": true
#   2 dashboard      a sample got an answer from the local API (a `plan name=` line, or a `playcap enabled=` value)
#   3 hero moves     clvl rose between the first and last progress line, or kills rose, OR the hero PARKED (a playcap
#                    line with parked=true, or the banner "Parked: waiting for you" in a copied bot log)
#   4 no crash       macsoak verdicts 1-no-crash and 5-clean-stop are PASS, no `panic` in the copied logs
#   5 no tripwire    macsoak did not abort (exit 3) on a tripwire
# Exit 0 all pass, 1 a check failed, 2 usage. The run needs the game and a real bundle: the self-test
# (tools/firsthourcheck_test.sh) uses fakes only. Writes after start: none (the sampler only reads).
set -u
here=$(cd "$(dirname "$0")" && pwd)
bundle="" game="" name="" class="" minutes=60 interval=300 out="" settle=20 vonly=""
while [ $# -gt 0 ]; do
  case $1 in
    --bundle) bundle=${2:-}; shift ;;
    --game) game=${2:-}; shift ;;
    --name) name=${2:-}; shift ;;
    --class) class=${2:-}; shift ;;
    --minutes) minutes=${2:-}; shift ;;
    --interval) interval=${2:-}; shift ;;
    --out) out=${2:-}; shift ;;
    --settle) settle=${2:-}; shift ;;
    --verdict-only) vonly=${2:-}; shift ;;
    -h|--help) sed -n '2,16p' "$0"; exit 0 ;;
    *) echo "firsthourcheck: unknown argument $1" >&2; exit 2 ;;
  esac
  shift
done

# judge DIR [MACSOAK_EXIT]: print one PASS/FAIL line per check, return the number of FAILs
judge() {
  d=$1; L=$d/samples.log; rcm=${2:-0}; nf=0
  [ -f "$L" ] || { echo "FAIL 0 samples.log missing in $d"; return 1; }
  p() { if [ "$2" = 0 ]; then echo "PASS $1"; else echo "FAIL $1: $3"; nf=$((nf + 1)); fi; }
  ! grep -q 'start failed' "$L" && grep -q '"running": *true' "$L"; p "1 starts" $? "start failed, or no sample saw running=true"
  { grep -E ' plan name=' "$L" | grep -qv unavailable; } || grep -qE 'playcap enabled=[a-z]' "$L"; p "2 dashboard answers" $? "no plan line and no playcap value: the local API never answered"
  first=$(grep ' progress ' "$L" | grep -v unavailable | head -n 1); last=$(grep ' progress ' "$L" | grep -v unavailable | tail -n 1)
  f() { printf '%s' "$2" | tr ' ' '\n' | sed -n "s/^$1=//p" | head -n 1; }
  moved=1
  if [ -n "$first" ]; then
    c0=$(f clvl "$first"); c1=$(f clvl "$last"); k0=$(f kills "$first"); k1=$(f kills "$last")
    { [ "${c1:-0}" -gt "${c0:-0}" ] 2>/dev/null || [ "${k1:-0}" -gt "${k0:-0}" ] 2>/dev/null; } && moved=0
  fi
  grep -q 'playcap .*parked=true' "$L" && moved=0
  grep -qs 'Parked: waiting for you' "$d"/d2bot.log* 2>/dev/null && moved=0
  p "3 hero levels or parks" $moved "clvl ${c0:-?} -> ${c1:-?}, kills ${k0:-?} -> ${k1:-?}, never parked"
  v=$(grep -h '^.* verdict ' "$L" | tail -n 1)
  [ -n "$v" ] || v=$("$here/macsoak.sh" --verdict-only "$d" 2>/dev/null | tail -n 1)
  case $v in *1-no-crash=PASS*5-clean-stop=PASS*) ok=0 ;; *) ok=1 ;; esac
  ! grep -qsi 'panic' "$d"/d2bot.log* 2>/dev/null || ok=1
  p "4 no crash, clean stop" $ok "verdict: $(printf '%s' "$v" | cut -c1-120)"
  p "5 no tripwire abort" $([ "$rcm" = 3 ] && echo 1 || echo 0) "macsoak exit 3 (ABORTED by tripwire)"
  return "$nf"
}

if [ -n "$vonly" ]; then judge "$vonly"; rc=$?; [ "$rc" = 0 ] && echo "firsthourcheck: ALL PASS" || echo "firsthourcheck: $rc FAIL"; [ "$rc" = 0 ]; exit $?; fi
for v in bundle game name class; do eval "val=\${$v}"; [ -n "$val" ] || { echo "firsthourcheck: --$v is required" >&2; exit 2; }; done
case $minutes$interval$settle in *[!0-9]*|"") echo "firsthourcheck: --minutes, --interval and --settle are whole numbers" >&2; exit 2 ;; esac
[ -n "$out" ] || out="$HOME/firsthour-$(date +%Y%m%d-%H%M)"
n=$(( minutes * 60 / interval )); [ "$n" -ge 1 ] || n=1
rcm=0
TRIP_SHIPPED=1 "$here/macsoak.sh" --bundle "$bundle" --game "$game" --name "$name" --class "$class" --hours 1 \
  --samples "$n" --interval "$interval" --settle "$settle" --out "$out" || rcm=$?
judge "$out" "$rcm" | tee "$out/firsthour.txt"; rc=${PIPESTATUS[0]}
if [ "$rc" = 0 ]; then echo "firsthourcheck: ALL PASS ($out)"; exit 0; fi
echo "firsthourcheck: $rc FAIL ($out)"; exit 1
