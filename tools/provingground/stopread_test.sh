#!/bin/bash
# Offline test of stopread.sh with fake results.json files (card stopread).
set -u
here=$(cd "$(dirname "$0")" && pwd); s=$here/stopread.sh
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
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
[ $fail -eq 0 ] && echo "stopread_test: all ok"
exit $fail
