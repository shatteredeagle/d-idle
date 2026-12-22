#!/bin/bash
# Stop an arm group at the decision read (card stopread, process review R1 recommendation 3).
#   stopread.sh read ARMDIR [--sentinel] [--cap-min N]   one arm: ARMDIR/results.json (read-1 summary, keys below) at game minute >= 600
#   stopread.sh group GROUPDIR [--cap-min N]             every ARMDIR under GROUPDIR; the arm named in GROUPDIR/SENTINEL (else the
#                                                        first by name) is exempt and runs to the cap; prints the arm-hours saved
#   stopread.sh checklist SPEC.json                      group start checklist, exit 1 on any FAIL
# results.json keys read: game_min, life_lost_per_kill, potions_bought_per_vh, boss_decisions, paused, stalled.
# Read 1 = life lost per kill, potions bought per vh and boss decisions at game hour 10 (= minute 600): the decision read of
# docs/decisions.md 2026-12-21 (sorcexp) and task-75253 criterion 3; read 2 (run on to the row budget) decides nothing.
# Writes one `READ1 ...` line and, for a stop, `STOP-READ1 reason` to ARMDIR/RUN.txt. It never kills a process: the driver
# acts on exit 10. Exit: 0 continue (or sentinel), 10 stop, 11 not at minute 600 yet, 2 usage or unreadable results.json.
# Field names are U (not checked against a live results.json; the driver or rowmetrics --panel --json maps its numbers to them).
set -u
READ_MIN=600
usage() { sed -n 2,13p "$0"; exit 2; }

read_arm() { # ARMDIR SENTINEL(0|1) CAP_MIN
	d=$1; sent=$2; cap=$3; f=$d/results.json
	[ -f "$f" ] || { echo "stopread: $f not found" >&2; return 2; }
	out=$(python3 -I - "$f" "$READ_MIN" <<'PY'
import json, sys
try:
    r = json.load(open(sys.argv[1]))
except Exception as e:
    print("ERR unreadable results.json: %s" % e); sys.exit(0)
if not isinstance(r, dict):
    print("ERR results.json is not an object"); sys.exit(0)
g = r.get("game_min")
if not isinstance(g, (int, float)):
    print("ERR no game_min"); sys.exit(0)
if g < int(sys.argv[2]):
    print("WAIT %g" % g); sys.exit(0)
why = []
if r.get("paused"): why.append("paused")
if r.get("stalled"): why.append("stalled")
if not r.get("boss_decisions"): why.append("zero boss decisions")
f = lambda k: "na" if r.get(k) is None else r.get(k)
print("%s %g lifelost/kill=%s potions/vh=%s boss_decisions=%s|%s" % ("STOP" if why else "OK", g, f("life_lost_per_kill"), f("potions_bought_per_vh"), f("boss_decisions") if r.get("boss_decisions") is not None else 0, ", ".join(why)))
PY
)
	case $out in
	ERR*) echo "stopread: $d: ${out#ERR }" >&2; return 2 ;;
	WAIT*) echo "WAIT $(basename "$d") game_min ${out#WAIT } < $READ_MIN"; return 11 ;;
	esac
	body=${out%%|*}; why=${out#*|}; verdict=${body%% *}; body=${body#* }
	line="READ1 game_min $body"
	if [ "$sent" = 1 ]; then
		echo "$line SENTINEL runs to cap" | tee -a "$d/RUN.txt"; return 0
	fi
	if [ "$verdict" = STOP ]; then
		echo "$line" >> "$d/RUN.txt"; echo "STOP-READ1 $why (cap $cap min; $(( (cap - READ_MIN) )) game min not run)" | tee -a "$d/RUN.txt" | sed "s|^|$(basename "$d"): |"
		echo "$line"; return 10
	fi
	echo "$line continue" | tee -a "$d/RUN.txt"; return 0
}

group() { # GROUPDIR CAP_MIN
	g=$1; cap=$2; s=""; [ -f "$g/SENTINEL" ] && s=$(head -n1 "$g/SENTINEL" | tr -d ' \r')
	[ -n "$s" ] || s=$(for a in "$g"/*/; do [ -f "$a/results.json" ] && { basename "$a"; break; }; done)
	[ -n "$s" ] || { echo "stopread: no arm with results.json under $g" >&2; return 2; }
	stopped=0; rc=0
	for a in "$g"/*/; do
		a=${a%/}; [ -f "$a/results.json" ] || continue
		n=$(basename "$a"); sf=0; [ "$n" = "$s" ] && sf=1
		read_arm "$a" "$sf" "$cap"; r=$?
		case $r in 10) stopped=$((stopped + 1));; 2) rc=2;; esac
	done
	saved=$(python3 -I -c 'import sys; print("%.1f" % (int(sys.argv[1]) * (int(sys.argv[2]) - int(sys.argv[3])) / 60.0))' "$stopped" "$cap" "$READ_MIN")
	echo "group $(basename "$g"): sentinel $s, stopped $stopped, arm-hours saved (game time to the $cap min cap) $saved"
	return $rc
}

checklist() { python3 -I - "$1" <<'PY'
import json, sys
try:
    s = json.load(open(sys.argv[1]))
except Exception as e:
    print("FAIL cannot read spec: %s" % e); sys.exit(1)
bad = 0
def chk(ok, msg):
    global bad
    print(("PASS " if ok else "FAIL ") + msg)
    bad += (not ok)
req = s.get("required_knobs") or []
have = set(s.get("arm_knobs") or [])
miss = sorted(set(req) - have)
chk(not miss, "required knobs present" + ("" if not miss else ": missing " + ", ".join(miss)))
pin = set(s.get("pin_fixes") or [])
need = set(s.get("fixes_tested") or [])
nopin = sorted(need - pin)
chk(not nopin, "pin contains every fix the group tests" + ("" if not nopin else ": not in pin " + ", ".join(nopin)))
loop = s.get("last_group_death_loop")
opens = set(s.get("open_fixes") or [])
chk(not loop or loop not in opens, "no open fix for the loop the last group died in" + ("" if not loop or loop not in opens else ": %s still open" % loop))
chk(bool(s.get("sentinel")), "a sentinel arm is named" + ("" if s.get("sentinel") else " (field sentinel)"))
sys.exit(1 if bad else 0)
PY
}

cap=2400; sent=0; args=()
while [ $# -gt 0 ]; do
	case $1 in
	--cap-min) cap=${2:?}; shift 2 ;;
	--sentinel) sent=1; shift ;;
	*) args+=("$1"); shift ;;
	esac
done
set -- "${args[@]+"${args[@]}"}"
[ $# -eq 2 ] || usage
case $1 in
read) read_arm "$2" "$sent" "$cap" ;;
group) group "$2" "$cap" ;;
checklist) checklist "$2" ;;
*) usage ;;
esac
