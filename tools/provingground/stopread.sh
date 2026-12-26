#!/bin/bash
# Stop an arm group at the decision read (card stopread, process review R1 recommendation 3).
#   stopread.sh read ARMDIR [--sentinel] [--cap-min N]   one arm: ARMDIR/results.json (read-1 summary, keys below) at game minute >= 600
#   stopread.sh group GROUPDIR [--cap-min N]             every ARMDIR under GROUPDIR; the arm named in GROUPDIR/SENTINEL (else the
#                                                        first by name) is exempt and runs to the cap; prints the arm-hours saved
#   stopread.sh enforce GROUPDIR [--cap-min N]           `group`, then STOPS every non-sentinel arm whose read decided STOP: the arm
#                                                        launched as agentrun agent ${STOPREAD_AGENT_PREFIX:-andyrecert-}<ARMDIR name> is stopped through
#                                                        tools/agentreap.sh by its registered record (exact pid + starttime; no pkill, no pattern
#                                                        match); sentinels and arms that do not decide are never touched. Writes `STOP-ENFORCED` to the run's RUN.txt.
#   stopread.sh checklist SPEC.json                      group start checklist, exit 1 on any FAIL
# Input per arm (first found): ARMDIR/SIGNALS.min600.json, ARMDIR/*/SIGNALS.min600.json (rowmetrics.py --panel --write-signals, taken at minute 600),
# ARMDIR/results.json. The scenario results.json (didle.scenario-result/1) has none of the keys below and is only written at the run end.
# keys read: game_min, life_lost_per_kill, potions_bought_per_vh, boss_decisions, paused, stalled.
# Read 1 = life lost per kill, potions bought per vh and boss decisions at game hour 10 (= minute 600): the decision read of
# docs/decisions.md 2026-12-21 (sorcexp) and task-75253 criterion 3; read 2 (run on to the row budget) decides nothing.
# Writes one `READ1 ...` line and, for a stop, `STOP-READ1 reason` to ARMDIR/RUN.txt. It never kills a process: the driver
# acts on exit 10 (or `enforce` does). Exit: 0 continue (or sentinel), 10 stop, 11 not at minute 600 yet, 2 usage or unreadable results.json.
# Field names VERIFIED against SIGNALS.min600.json / SIGNALS.json of night-2026-12-24-AF/SXNC26403 (card capenforce, read-only): game_min,
# life_lost_per_kill, potions_bought_per_vh, boss_decisions, paused, stalled are top-level keys there; results.json does not carry them.
set -u
READ_MIN=600
usage() { sed -n 2,22p "$0"; exit 2; }

sigfile() { # ARMDIR: the read input, empty if none
	for c in "$1/SIGNALS.min600.json" "$1"/*/SIGNALS.min600.json "$1/results.json"; do [ -f "$c" ] && { echo "$c"; return; }; done
}

read_arm() { # ARMDIR SENTINEL(0|1) CAP_MIN
	d=$1; sent=$2; cap=$3; f=$(sigfile "$d")
	[ -n "$f" ] || { echo "stopread: $d/results.json not found" >&2; return 2; }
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
	[ -n "$s" ] || s=$(for a in "$g"/*/; do [ -n "$(sigfile "${a%/}")" ] && { basename "$a"; break; }; done)
	[ -n "$s" ] || { echo "stopread: no arm with results.json under $g" >&2; return 2; }
	stopped=0; rc=0; : > "${STOPPED_LIST:-/dev/null}"
	for a in "$g"/*/; do
		a=${a%/}; [ -n "$(sigfile "$a")" ] || continue
		n=$(basename "$a"); sf=0; [ "$n" = "$s" ] && sf=1
		read_arm "$a" "$sf" "$cap"; r=$?
		case $r in 10) stopped=$((stopped + 1)); echo "$n" >> "${STOPPED_LIST:-/dev/null}";; 2) rc=2;; esac
	done
	saved=$(python3 -I -c 'import sys; print("%.1f" % (int(sys.argv[1]) * (int(sys.argv[2]) - int(sys.argv[3])) / 60.0))' "$stopped" "$cap" "$READ_MIN")
	echo "group $(basename "$g"): sentinel $s, stopped $stopped, arm-hours saved (game time to the $cap min cap) $saved"
	return $rc
}

enforce() { # GROUPDIR CAP_MIN
	here=$(cd "$(dirname "$0")" && pwd); STOPPED_LIST=$(mktemp); export STOPPED_LIST
	group "$1" "$2"; rc=$?
	while read -r n; do
		[ -n "$n" ] || continue
		sf=$(sigfile "$1/$n"); echo "STOP-ENFORCED read 1 at minute $READ_MIN (agent ${STOPREAD_AGENT_PREFIX:-andyrecert-}$n)" >> "$(dirname "$sf")/RUN.txt"
		"$here/../agentreap.sh" "${STOPREAD_AGENT_PREFIX:-andyrecert-}$n" | sed "s|^|$n: |"
	done < "$STOPPED_LIST"
	rm -f "$STOPPED_LIST"; return $rc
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
enforce) enforce "$2" "$cap" ;;
checklist) checklist "$2" ;;
*) usage ;;
esac
