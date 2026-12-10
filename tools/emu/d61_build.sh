#!/bin/bash
# decomp61: compile tools/emu/d61_ar_d2d.cpp with the flags of the act1refresh build's test_monster_missile and link it against that
# build's shared libraries (upstream main, Release). Writes $OUT/d61_ar_d2d (default /tmp/d61-out).
#   tools/emu/sv45_build.sh [BUILD_DIR]
set -e
here=$(cd "$(dirname "$0")" && pwd)
B=${1:-$HOME/.cache/act1refresh/build}; OUT=${OUT:-/tmp/d61-out}; mkdir -p "$OUT"
cmd=$(cd "$B" && ninja -t commands tests/test_monster_missile | grep "test_monster_missile.cpp.o -c" | head -1)
cmd=${cmd#*c++ }; cmd=${cmd%% -o *}
( cd "$B" && nice -n 19 c++ $cmd -w -o "$OUT/ar.o" -c "$here/d61_ar_d2d.cpp" )
nice -n 19 c++ -O2 "$OUT/ar.o" -o "$OUT/d61_ar_d2d" -Wl,-rpath,"$B/tests" "$B"/tests/lib*_shared.so
echo built "$OUT/d61_ar_d2d"
