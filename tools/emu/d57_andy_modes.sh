#!/bin/bash
# decomp57: Andariel's five monster modes, the animation rate game.exe FUN_00623f50 stores (V run, mode_rates.py of the fork at REF)
# against d2d's rules::monster_mode_rate (test_mode_rates of the upstream-main scratch build). Runs the cases of fids_modes_gen.py.
#   d57_andy_modes.sh OUT      worker host, nice 19; needs ~/d2d-lab/emu/env.sh, the fork checkout, the upstream scratch build
set -e
OUT=$1; [ -n "$OUT" ] || { echo "usage: d57_andy_modes.sh OUT"; exit 2; }
REF=${REF:-cbd04ef7b}; FORK=${FORK:-$HOME/d2d-lab/fork/src}
SRC=${SRC:-$HOME/d2d-lab/scratch-dp55}; BLD=${BLD:-$HOME/d2d-lab/scratch-dp55-build}
HERE=$(cd "$(dirname "$0")" && pwd)
. ~/d2d-lab/emu/env.sh
mkdir -p "$OUT/tree"
python3 -I "$HERE/fids_modes_gen.py" > "$OUT/andy.cases"
git -C "$FORK" archive "$REF" tools/emu docs/research/re | tar -x -C "$OUT/tree"
ln -sfn "$UP/build" "$OUT/tree/build"
H=$OUT/tree/tools/emu
( cd "$EMU" && PYTHONPATH=$H:$EMU D2_MPQ_DIR=$D2_MPQ_DIR nice -n 19 $PY "$H/mode_rates.py" game < "$OUT/andy.cases" > "$OUT/andy.game" 2> "$OUT/game.err" ) || echo "game side failed" >&2
echo game lines $(wc -l < "$OUT/andy.game") > "$OUT/status"
# d2d side: compile and link test_mode_rates.cpp by hand against the scratch build's libraries
IN=$(cd "$SRC/components" && find . -maxdepth 3 -type d | sed "s#^\.#-I$SRC/components#" | tr '\n' ' ')
nice -n 19 c++ -DD2D_TEST_SKIPPED=77 -DSTORMLIB_NO_AUTO_LINK -I"$SRC/tests" $IN -I"$BLD/_deps/stormlib-src/src" -O1 -std=c++23 -fPIE \
  -include "$SRC/cmake/no_near_far.hpp" -w -c "$SRC/tests/game/test_mode_rates.cpp" -o "$OUT/t.o"
nice -n 19 c++ "$OUT/t.o" -Wl,-rpath,"$BLD/tests" "$BLD/tests/libgame_shared.so" "$BLD/tests/liblog_shared.so" "$BLD/_deps/stormlib-build/libstorm.a" \
  /usr/lib/libz.so /usr/lib/libbz2.so "$BLD/components/log/liblog.a" "$BLD/tests/libdrlg_shared.so" "$BLD/tests/librules_shared.so" \
  "$BLD/tests/libtxtbin_shared.so" "$BLD/tests/libinstall_detect_shared.so" "$BLD/tests/libtbl_shared.so" -o "$OUT/test_mode_rates"
"$OUT/test_mode_rates" --mode-rates < "$OUT/andy.cases" | grep ' | ' > "$OUT/andy.d2d"
( cd "$EMU" && PYTHONPATH=$H:$EMU $PY "$H/mode_rates.py" compare "$OUT/andy.game" "$OUT/andy.d2d" ) > "$OUT/compare.txt" 2>&1 || true
cat "$OUT/compare.txt"
