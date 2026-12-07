#!/bin/bash
# act1refresh: replay fresh game.exe Act 1 think cases against a d2d tree built in BUILD (upstream main), counting mismatches.
#   ar1_replay.sh UP BUILD CASES_DIR WORK   (CASES_DIR holds act1/ and pace/ from ar1_gen.sh; BUILD has tests/librules_shared.so)
# Compile the patched test (ar1_patch.py) against the BUILD's shared rules library, run it, count with tools/emu/ar1_count.py.
set -e
UP=$1; B=$2; C=$3; W=$4; here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$W/t"
for f in "$UP"/tests/mon_ais*_cases.inc; do : > "$W/t/$(basename "$f")"; done
cp "$C/act1/mon_ais_act1_cases.inc" "$W/t/mon_ais_act1_cases.inc"
cp "$C/pace/mon_ais_pace_cases.inc" "$W/t/mon_ais_pace_cases.inc"
cp "$C/pace/mon_ais_pace_names.inc" "$W/t/mon_ais_names.inc"
python3 -I "$here/ar1_patch.py" "$UP" "$W/t"
cmd=$(cd "$B" && ninja -t commands tests/test_monster_ai | grep "test_monster_ai.cpp.o -c" | head -1)
cmd=${cmd#*c++ }; cmd=${cmd%% -o *}
( cd "$B" && nice -n 19 c++ $cmd -I"$W/t" -w -o "$W/t/t.o" -c "$W/t/test_monster_ai.cpp" )
nice -n 19 c++ -O3 "$W/t/t.o" -o "$W/t/replay" -Wl,-rpath,"$B/tests" "$B/tests/librules_shared.so"
( cd "$W" && ./t/replay > t/replay.out 2> t/replay.err; echo "exit $?" >> t/replay.out )
cp "$C/act1/mon_ais_act1_cases.inc" "$W/act1_cases.inc"
