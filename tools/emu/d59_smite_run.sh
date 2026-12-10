#!/bin/sh
# decomp59: monster Smite stun record, game.exe vs d2d. Run on the worker host (emulator image, act1refresh scratch build, tables in ~/mmtab):
#   tools/emu/d59_smite_run.sh OUTDIR   (writes OUTDIR/smite_game.txt, smite_d2d.txt and prints the comparison)
set -e
out=${1:?usage: d59_smite_run.sh OUTDIR}; mkdir -p "$out"
here=$(cd "$(dirname "$0")" && pwd)
up=${UP:-$HOME/.cache/act1refresh/up}
emu=${D2_EMU_DIR:-$HOME/d2d-lab/emu}
export D2_MPQ_DIR=${D2_MPQ_DIR:-$emu/mpq} D2_PATCH_INSTALLER=${D2_PATCH_INSTALLER:-$emu/patch/LODPatch_114d.exe}
py=${PY:-$emu/venv/bin/python}
cp "$here/d59_smite_game.py" "$up/tools/emu/"   # needs mm_launch.py there (decomp56 / decomp58 rig)
( cd "$up/tools/emu" && nice -n 19 "$py" d59_smite_game.py game "${MMTAB:-$HOME/mmtab}" "$out/smite_game.txt" )
OUT="$out/bin" nice -n 19 "$here/d59_smite_build.sh" >/dev/null
"$out/bin/d59_smite_d2d" 2>/dev/null | grep -E '^(U|S) ' > "$out/smite_d2d.txt"
python3 "$here/d59_smite_cmp.py" "$out/smite_game.txt" "$out/smite_d2d.txt"
