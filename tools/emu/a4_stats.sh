#!/bin/bash
# act4fid: game.exe's real unit stats of every plain monster of the Act 4 Normal levels (ms_spawn.py output, a4 pop file) against the
# fork head's rows (ms_d2d_test built against the head's libraries; own output dir, the shared ms-out binary is not touched).
#   tools/agentrun.sh act4fid --ttl 2400 -- bash tools/emu/a4_stats.sh WORK POPFILE
set -e
here=$(cd "$(dirname "$0")" && pwd)
W=${1:?work}; POP=${2:?pop}; mkdir -p "$W"
SRC=${TREE:-$HOME/d2d-lab/fork/wt-navtruth}; B=${BUILD:-$HOME/d2d-lab/fork/build-navtruth}
export D2_MPQ_DIR=${D2_MPQ_DIR:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/mpq}
export D2_PATCH_INSTALLER=${D2_PATCH_INSTALLER:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/patch/LODPatch_114d.exe}
IN="$(cd "$SRC" && find components -type d | grep -v build | sed "s|^|-I$SRC/|" | tr "\n" " ") -I$SRC/tests -I$SRC/tests/monsters"
LIBS=$(find "$B/components" -name "*.a" | tr '\n' ' ')
cd "$B"
nice -n 19 c++ -DD2D_TEST_SKIPPED=77 -DSTORMLIB_NO_AUTO_LINK $IN -I$B/_deps/stormlib-src/src -O1 -std=c++26 -include $SRC/cmake/no_near_far.hpp -Wno-missing-field-initializers -o "$W/ms_d2d_test" $here/ms_d2d_test.cpp -Wl,--start-group $LIBS $B/_deps/stormlib-build/libstorm.a -Wl,--end-group -lz -lbz2 -lpthread > "$W/build.log" 2>&1
BIN=$W/ms_d2d_test
"$BIN" --bin | grep -E '^[0-9]+ [0-9]+$' > "$W/bin.tsv"
nice "$BIN" --stats > "$W/d2d.tsv"; nice "$BIN" --meta > "$W/meta.tsv"; nice "$BIN" --res > "$W/res.tsv"
grep -E '^(U|#)' "$POP" > "$W/spawn0.tsv"
python3 "$here/ms_spawn_cmp.py" 0 "$W/spawn0.tsv" "$W/d2d.tsv" "$W/meta.tsv" "$W/res.tsv" "$W/bin.tsv" > "$W/cmp.txt" 2>&1 || true
tail -15 "$W/cmp.txt"
