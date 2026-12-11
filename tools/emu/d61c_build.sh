#!/bin/bash
# decomp61c: compile d61c_flurry_d2d.cpp with the flags of a d2d test build (the tests/test_monster_missile target) and link it against that build's shared libraries.
#   EXTRA=-DD61C_OLD builds against a tree without the flag (the unfixed line).
#   OUT=DIR tools/emu/d61c_build.sh [BUILD_DIR]      writes $OUT/d61c_flurry_d2d (default /tmp/d61c-out); BUILD_DIR must hold tests/lib*_shared.so and have test_monster_missile configured
set -e
here=$(cd "$(dirname "$0")" && pwd)
B=${1:-$HOME/.cache/decomp61c/build}; OUT=${OUT:-/tmp/d61c-out}; mkdir -p "$OUT"
cmd=$(cd "$B" && ninja -t commands tests/test_monster_missile | grep "test_monster_missile.cpp.o -c" | head -1)
cmd=${cmd#*c++ }; cmd=${cmd%% -o *}
( cd "$B" && nice -n 19 c++ $cmd -w ${EXTRA:+$EXTRA} -o "$OUT/fl.o" -c "$here/d61c_flurry_d2d.cpp" )
nice -n 19 c++ -O2 "$OUT/fl.o" -o "$OUT/d61c_flurry_d2d" -Wl,-rpath,"$B/tests" "$B"/tests/lib*_shared.so
echo built "$OUT/d61c_flurry_d2d"
