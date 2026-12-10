#!/bin/sh
# decomp64: Duriel's spawn, swing and think numbers, game.exe against d2d. Run on a box with the emulator image (~/d2d-lab/emu), the act1refresh scratch
# build of upstream and the tables in ~/mmtab (as decomp58 to 60).   tools/emu/d64_run_all.sh OUTDIR   (about 60 s, nice 19, no game)
set -e
out=${1:?usage: d64_run_all.sh OUTDIR}; mkdir -p "$out"
here=$(cd "$(dirname "$0")" && pwd)
emu=${D2_EMU_DIR:-$HOME/d2d-lab/emu}
export D2_MPQ_DIR=${D2_MPQ_DIR:-$emu/mpq} D2_PATCH_INSTALLER=${D2_PATCH_INSTALLER:-$emu/patch/LODPatch_114d.exe}
"$here/d64_run.sh" d64_lair_game.py "$out/lair_game.txt" 3
"$here/d64_run.sh" d64_swing_game.py "$out/swing_game.txt"
"$here/d64_run.sh" d64_think_game.py "${MMTAB:-$HOME/mmtab}" "$out/think_game.txt" 3000
"$here/d64_run.sh" d64_lair_units.py "$out/lair_units.txt" 1
OUT="$out/bin" nice -n 19 "$here/d64_build.sh" >/dev/null
"$out/bin/d64_lair_d2d" 2>/dev/null | grep -E '^(diff|swing)' > "$out/lair_d2d.txt"
python3 "$here/d64_cmp.py" "$out/lair_game.txt" "$out/swing_game.txt" "$out/lair_d2d.txt"
