#!/bin/bash
# decomp52: replay the stored game.exe Act 1 think corpora (seed 20261204, 3000 per AI, made by mon_ais_act1.py / mon_ais_pace.py
# on 2026-12-04, see mf1_replay.sh) against one d2d head, counting instead of asserting.
#   d52_replay.sh REF OUT     REF = fork git ref (read only, via git archive); OUT = scratch dir under ~/d2d-lab/scratch-dp52/
# Worker host, nice 19. Never touches the fork checkout. Result: OUT/replay.err, then `cd OUT && python3 -I d52_count.py`.
set -e
REF=$1; OUT=$2; FORK=${FORK:-$HOME/d2d-lab/fork/src}; CORP=${CORP:-$HOME/d2d-lab/monfid1/run}
HERE=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$OUT/src" "$OUT/t" "$OUT/obj"
git -C "$FORK" archive "$REF" components tests cmake | tar -x -C "$OUT/src"
git -C "$FORK" rev-parse "$REF" > "$OUT/REF.txt"
cd "$OUT/src"
IN=$(find components -type d | sed 's/^/-I/' | tr '\n' ' ')
FL="-std=c++26 -O0 -include cmake/no_near_far.hpp -Wno-missing-field-initializers -Wno-error $IN -Itests -Itests/monsters"
ls components/rules/*.cpp components/rules/*/*.cpp components/tbl/*.cpp components/log/*.cpp 2>/dev/null > "$OUT/srcs.txt"
# compile every rules/tbl/log source (O0, nice 19, 6 at a time)
< "$OUT/srcs.txt" xargs -P 6 -I{} sh -c 'o='"$OUT"'/obj/$(echo {} | tr / _).o; [ -f $o ] || nice -n 19 c++ '"$FL"' -c {} -o $o' 2> "$OUT/compile.err" || true
# the test source with the monfid1 edits, corpora in place
T=$OUT/t; cp "$CORP/act1/mon_ais_act1_cases.inc" "$CORP/pace/mon_ais_pace_cases.inc" "$T/"
cp "$CORP/act1/mon_ais_pace_names.inc" "$T/mon_ais_names.inc"
for n in 3 4 5; do : > "$T/mon_ais${n}_cases.inc"; done
for n in baal "" coldworm imp_ride late uber unplaced; do : > "$T/mon_ais${n:+_$n}_cases.inc"; done
python3 -I "$HERE/d52_patch.py" tests/monsters/test_monster_ai.cpp "$T/test_monster_ai.cpp"
nice -n 19 c++ $FL -I"$T" -c "$T/test_monster_ai.cpp" -o "$T/test.o" > "$T/build.log" 2>&1
nice -n 19 c++ "$T/test.o" "$OUT"/obj/*.o -o "$T/replay" -lpthread >> "$T/build.log" 2>&1
cd "$T" && ./replay > replay.out 2> replay.err || true
echo done "$REF" > "$OUT/DONE"
