#!/bin/bash
# decomp54: replay the game.exe Act 2 think corpus (d54_gen.sh) against one d2d head, counting instead of asserting (d52_replay.sh with the Act 2 file).
#   CORP=GENDIR d54_replay.sh REF OUT    (GENDIR holds act2/mon_ais_cases.inc and act2/mon_ais_names.inc; worker host, nice 19)
set -e
REF=$1; OUT=$2; FORK=${FORK:-$HOME/d2d-lab/fork/src}; CORP=${CORP:?}
HERE=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$OUT/src" "$OUT/t" "$OUT/obj"
git -C "$FORK" archive "$REF" components tests cmake | tar -x -C "$OUT/src"
git -C "$FORK" rev-parse "$REF" > "$OUT/REF.txt"
cd "$OUT/src"
IN=$(find components -type d | sed 's/^/-I/' | tr '\n' ' ')
FL="-std=c++26 -O0 -include cmake/no_near_far.hpp -Wno-missing-field-initializers -Wno-error $IN -Itests -Itests/monsters"
ls components/rules/*.cpp components/rules/*/*.cpp components/tbl/*.cpp components/log/*.cpp 2>/dev/null > "$OUT/srcs.txt"
< "$OUT/srcs.txt" xargs -P 4 -I{} sh -c 'o='"$OUT"'/obj/$(echo {} | tr / _).o; [ -f $o ] || nice -n 19 c++ '"$FL"' -c {} -o $o' 2> "$OUT/compile.err" || true
T=$OUT/t; cp "$CORP/act2/mon_ais_cases.inc" "$CORP/act2/mon_ais_names.inc" "$T/"
for n in 3 4 5; do : > "$T/mon_ais${n}_cases.inc"; done
for n in act1 baal coldworm imp_ride late pace uber unplaced; do : > "$T/mon_ais_${n}_cases.inc"; done
python3 -I "$HERE/d52_patch.py" tests/monsters/test_monster_ai.cpp "$T/test_monster_ai.cpp"
nice -n 19 c++ $FL -I"$T" -c "$T/test_monster_ai.cpp" -o "$T/test.o" > "$T/build.log" 2>&1
nice -n 19 c++ "$T/test.o" "$OUT"/obj/*.o -o "$T/replay" -lpthread >> "$T/build.log" 2>&1
cd "$T" && ./replay > replay.out 2> replay.err || true
echo done "$REF" > "$OUT/DONE"
