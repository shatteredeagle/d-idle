#!/bin/sh
# decomp61: the attack-rating differential, game.exe against d2d, for every Fire Hit / Jab row. Needs the emulator image (D2_EMU_DIR, default ~/d2d-lab/emu),
# the MPQ tables dumped to TABLES (monstats.txt, skills.txt, monlvl.txt ...: mpq-cat of the patched stack) and a built d2d tree (BUILD_DIR, default the act1refresh one).
#   tools/emu/d61_ar_run.sh OUTDIR [TABLES] [BUILD_DIR]       prints the counts; run it once per d2d build (before / after a change) with a different OUTDIR
set -e
out=${1:?usage: d61_ar_run.sh OUTDIR [TABLES] [BUILD_DIR]}; tables=${2:-$HOME/mmtab}; B=${3:-$HOME/.cache/act1refresh/build}; mkdir -p "$out"
here=$(cd "$(dirname "$0")" && pwd)
emu=${D2_EMU_DIR:-$HOME/d2d-lab/emu}
export D2_MPQ_DIR=${D2_MPQ_DIR:-$emu/mpq} D2_PATCH_INSTALLER=${D2_PATCH_INSTALLER:-$emu/patch/LODPatch_114d.exe}
[ -s "$out/game.txt" ] || "$here/d61_run.sh" d61_ar_game.py "$tables" "$out/game.txt" > /dev/null
OUT="$out/bin" "$here/d61_build.sh" "$B" > /dev/null
"$out/bin/d61_ar_d2d" 2>/dev/null | grep -E '^[0-2] ' > "$out/d2d.txt"
python3 "$here/d61_ar_cmp.py" "$out/game.txt" "$out/d2d.txt" "$out/diffs.txt"
