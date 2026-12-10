#!/bin/bash
# decomp59: compile tools/emu/d59_smite_d2d.cpp with the flags of the act1refresh build's test_monster_missile and link it against that
# build's shared libraries (upstream main, Release). Writes $OUT/d59_smite_d2d (default /tmp/d59-out).
#   tools/emu/d59_smite_build.sh [BUILD_DIR]
set -e
here=$(cd "$(dirname "$0")" && pwd)
B=${1:-$HOME/.cache/act1refresh/build}; OUT=${OUT:-/tmp/d59-out}; mkdir -p "$OUT"
cmd=$(cd "$B" && ninja -t commands tests/test_monster_missile | grep "test_monster_missile.cpp.o -c" | head -1)
cmd=${cmd#*c++ }; cmd=${cmd%% -o *}
( cd "$B" && nice -n 19 c++ $cmd -w -o "$OUT/el.o" -c "$here/d59_smite_d2d.cpp" )
nice -n 19 c++ -O2 "$OUT/el.o" -o "$OUT/d59_smite_d2d" -Wl,-rpath,"$B/tests" "$B"/tests/lib*_shared.so
echo built "$OUT/d59_smite_d2d"
