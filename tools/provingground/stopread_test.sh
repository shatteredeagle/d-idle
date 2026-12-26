#!/bin/bash
# Offline test of stopread.sh with fake results.json files (card stopread).
set -u
here=$(cd "$(dirname "$0")" && pwd); s=$here/stopread.sh
t=$(mktemp -d)
fail=0
t1() { # name want-rc want-text cmd...
	n=$1 rc=$2 txt=$3; shift 3; out=$("$@" 2>&1); got=$?
	if [ $got -ne "$rc" ] || ! printf '%s' "$out" | grep -qF -- "$txt"; then echo "FAIL $n (rc $got): $out"; fail=1; else echo "ok   $n"; fi
}
mk() { mkdir -p "$t/$1"; printf '%s\n' "$2" > "$t/$1/results.json"; }
mk early '{"game_min":300,"boss_decisions":2}'
mk good '{"game_min":610,"life_lost_per_kill":0.4,"potions_bought_per_vh":1.5,"boss_decisions":3}'
mk paused '{"game_min":620,"boss_decisions":3,"paused":true}'
mk stalled '{"game_min":600,"boss_decisions":1,"stalled":true}'
mk zero '{"game_min":650,"boss_decisions":0}'
mkdir -p "$t/nores"; echo '{bad' > "$t/nores/results.json"
t1 early-waits 11 "WAIT early" "$s" read "$t/early"
t1 good-continues 0 "READ1 game_min 610" "$s" read "$t/good"
grep -q 'lifelost/kill=0.4' "$t/good/RUN.txt" || { echo "FAIL good RUN.txt"; fail=1; }
t1 paused-stops 10 "paused" "$s" read "$t/paused"
t1 stalled-stops 10 "stalled" "$s" read "$t/stalled"
t1 zero-stops 10 "zero boss decisions" "$s" read "$t/zero"
grep -q 'STOP-READ1' "$t/zero/RUN.txt" || { echo "FAIL zero RUN.txt"; fail=1; }
mk zero2 '{"game_min":650,"boss_decisions":0}'
t1 sentinel-runs-on 0 "SENTINEL runs to cap" "$s" read "$t/zero2" --sentinel
t1 bad-json 2 "unreadable" "$s" read "$t/nores"
t1 missing 2 "not found" "$s" read "$t/none"
g=$t/grp; mkdir -p "$g"
for a in a-sent b-zero c-paused d-ok; do mkdir -p "$g/$a"; done
echo '{"game_min":600,"boss_decisions":0}' > "$g/a-sent/results.json"
echo '{"game_min":600,"boss_decisions":0}' > "$g/b-zero/results.json"
echo '{"game_min":600,"boss_decisions":2,"paused":true}' > "$g/c-paused/results.json"
echo '{"game_min":600,"boss_decisions":2}' > "$g/d-ok/results.json"
t1 group-default-sentinel 0 "sentinel a-sent, stopped 2, arm-hours saved (game time to the 2400 min cap) 60.0" "$s" group "$g"
echo d-ok > "$g/SENTINEL"
t1 group-named-sentinel 0 "sentinel d-ok, stopped 3" "$s" group "$g" --cap-min 1200
cat > "$t/ok.json" <<'J'
{"required_knobs":["a.k"],"arm_knobs":["a.k","b.k"],"pin_fixes":["f1","f2"],"fixes_tested":["f1"],"last_group_death_loop":"loopX","open_fixes":[],"sentinel":"arm1"}
J
t1 checklist-pass 0 "PASS pin contains every fix" "$s" checklist "$t/ok.json"
sed 's/"a.k","b.k"/"b.k"/' "$t/ok.json" > "$t/k.json"
t1 checklist-knob 1 "FAIL required knobs present: missing a.k" "$s" checklist "$t/k.json"
sed 's/"f1","f2"/"f2"/' "$t/ok.json" > "$t/p.json"
t1 checklist-pin 1 "FAIL pin contains every fix the group tests: not in pin f1" "$s" checklist "$t/p.json"
sed 's/"open_fixes":\[\]/"open_fixes":["loopX"]/' "$t/ok.json" > "$t/o.json"
t1 checklist-openfix 1 "loopX still open" "$s" checklist "$t/o.json"
sed 's/,"sentinel":"arm1"//' "$t/ok.json" > "$t/s.json"
t1 checklist-nosentinel 1 "FAIL a sentinel arm is named" "$s" checklist "$t/s.json"
# --- card capenforce: enforced stop by exact registered pid, fake clock (game_min in the fixture, no waiting), stub sleepers we own ---
repo=$(cd "$here/../.." && pwd); ar=$repo/tools/agentrun.sh; reap=$repo/tools/agentreap.sh
export D2D_PROCS_DIR=$t/procs AGENTRUN_KILL_WAIT=1; mkdir -p "$D2D_PROCS_DIR"
wrappers=()
alive() { kill -0 "$1" 2>/dev/null; }
cleanup_sleepers() { for w in ${wrappers[@]+"${wrappers[@]}"}; do kill "$w" 2>/dev/null; done; "$reap" andyrecert-z-stop >/dev/null 2>&1; "$reap" andyrecert-z-sent >/dev/null 2>&1; "$reap" andyrecert-z-ok >/dev/null 2>&1; "$reap" andyrecert-z-early >/dev/null 2>&1; "$reap" bystander >/dev/null 2>&1; rm -rf "$t"; }
trap cleanup_sleepers EXIT
start_sleeper() { # AGENT: a registered stub sleeper; prints the registered pid
	"$ar" "$1" --ttl 600 -- sleep 300 >/dev/null 2>&1 &
	wrappers+=($!); i=0; while [ ! -d "$D2D_PROCS_DIR/$1" ] || [ -z "$(ls "$D2D_PROCS_DIR/$1" 2>/dev/null)" ]; do sleep 0.1; i=$((i + 1)); [ $i -lt 50 ] || break; done
	ls "$D2D_PROCS_DIR/$1" | head -1
}
eg=$t/egrp; mkdir -p "$eg"
for a in z-sent z-stop z-ok z-early; do mkdir -p "$eg/$a/row-1/out"; done
echo z-sent > "$eg/SENTINEL"
# real layout: SIGNALS.min600.json under the run folder, keys as rowmetrics writes them
echo '{"read":"min600","game_min":600,"boss_decisions":0,"paused":false,"stalled":false}' > "$eg/z-sent/row-1/SIGNALS.min600.json"
echo '{"read":"min600","game_min":600,"boss_decisions":0,"life_lost_per_kill":0.0,"potions_bought_per_vh":39.2,"paused":false,"stalled":false}' > "$eg/z-stop/row-1/SIGNALS.min600.json"
echo '{"read":"min600","game_min":600,"boss_decisions":12,"paused":false,"stalled":false}' > "$eg/z-ok/row-1/SIGNALS.min600.json"
echo '{"game_min":420,"boss_decisions":0}' > "$eg/z-early/row-1/results.json"
p_sent=$(start_sleeper andyrecert-z-sent); p_stop=$(start_sleeper andyrecert-z-stop); p_ok=$(start_sleeper andyrecert-z-ok); p_early=$(start_sleeper andyrecert-z-early); p_by=$(start_sleeper bystander)
for p in $p_sent $p_stop $p_ok $p_early $p_by; do alive "$p" || { echo "FAIL sleeper setup ($p)"; fail=1; }; done
t1 enforce-stops-nonsentinel 0 "z-stop: stopped agent=andyrecert-z-stop pid=$p_stop" "$s" enforce "$eg"
sleep 0.5
alive "$p_stop" && { echo "FAIL enforce: z-stop pid $p_stop still alive"; fail=1; } || echo "ok   stopped pid is gone"
for pair in "sentinel:$p_sent" "decides-continue:$p_ok" "before-minute-600:$p_early" "unregistered-bystander:$p_by"; do
	if alive "${pair#*:}"; then echo "ok   untouched: ${pair%%:*}"; else echo "FAIL enforce killed ${pair%%:*} (pid ${pair#*:})"; fail=1; fi
done
grep -q '^STOP-ENFORCED' "$eg/z-stop/row-1/RUN.txt" || { echo "FAIL STOP-ENFORCED line"; fail=1; }
[ ! -e "$eg/z-sent/row-1/RUN.txt" ] || ! grep -q STOP-ENFORCED "$eg/z-sent/row-1/RUN.txt" || { echo "FAIL sentinel got STOP-ENFORCED"; fail=1; }
t1 enforce-twice-is-safe 0 "stopped 1" "$s" enforce "$eg"
alive "$p_by" && echo "ok   second enforce left the bystander" || { echo "FAIL bystander dead"; fail=1; }
# the cap sample (fake bot log, ns clock): below, at and past the cap, and no pace line yet
printf '{"msg":"pace","virtual":59000000000000}\n' > "$t/bot.log"
"$here/andyrecert.sh" capcheck "$t/bot.log" 1000 >/dev/null; [ $? -eq 0 ] && echo "ok   cap-below" || { echo "FAIL cap-below"; fail=1; }
t1 cap-reached 77 "CAPPED at virtual minute 983 (ANDY_CAP_VMIN 600)" "$here/andyrecert.sh" capcheck "$t/bot.log" 600
: > "$t/empty.log"; "$here/andyrecert.sh" capcheck "$t/empty.log" 600 >/dev/null; [ $? -eq 0 ] && echo "ok   cap-no-pace-yet" || { echo "FAIL cap-no-pace-yet"; fail=1; }
[ $fail -eq 0 ] && echo "stopread_test: all ok"
exit $fail
