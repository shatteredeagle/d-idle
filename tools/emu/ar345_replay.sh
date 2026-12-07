#!/bin/bash
# act345refresh: replay fresh game.exe think cases for the Act 3/4/5 AIs against an upstream-main build, counting mismatches.
#   ar345_replay.sh UP BUILD CASES_DIR WORK   (CASES_DIR holds mon_ais_act1_cases.inc and mon_ais_pace_names.inc, written by mon_ais_act1.py --dump)
# TIE=1: the Ancient-spot edit of mf5_replay.sh tie. Same harness edits as ar1_replay.sh (ar1_patch.py); count afterwards with `python3 -I tools/emu/mf3_count.py WORK`.
set -e
UP=$1; B=$2; C=$3; W=$4; here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$W/t"
for f in "$UP"/tests/mon_ais*_cases.inc; do : > "$W/t/$(basename "$f")"; done
cp "$C/mon_ais_act1_cases.inc" "$W/t/mon_ais_act1_cases.inc"
cp "$C/mon_ais_pace_names.inc" "$W/t/mon_ais_names.inc"
python3 -I "$here/ar1_patch.py" "$UP" "$W/t"
if [ "${TIE:-}" = 1 ]; then   # the Ancient's target spot is put `dist` east of it (as mf5_replay.sh tie), so d2d's apart(spots) equals the dist game.exe read
python3 -I - "$W/t/test_monster_ai.cpp" <<'Q'
import sys
p = sys.argv[1]; s = open(p).read()
k = "input.picked = read() != 0;"
assert s.count(k) == 1
s = s.replace(k, k + '\n                        if (ai_of(which) == "Ancient") { input.target_x = input.self_x + input.dist; input.target_y = input.self_y; input.off_x = input.dist; input.off_y = 0; input.self_size = 0; input.target_size = 0; }')
open(p, "w").write(s)
Q
fi
cmd=$(cd "$B" && ninja -t commands tests/test_monster_ai | grep "test_monster_ai.cpp.o -c" | head -1)
cmd=${cmd#*c++ }; cmd=${cmd%% -o *}
( cd "$B" && nice -n 19 c++ $cmd -I"$W/t" -w -o "$W/t/t.o" -c "$W/t/test_monster_ai.cpp" )
nice -n 19 c++ -O3 "$W/t/t.o" -o "$W/t/replay" -Wl,-rpath,"$B/tests" "$B/tests/librules_shared.so"
( cd "$W" && ./t/replay > t/replay.out 2> t/replay.err; echo "exit $?" >> t/replay.out )
