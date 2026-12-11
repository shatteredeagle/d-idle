#!/bin/sh
# decomp58: Duriel's Holy Freeze, game.exe vs d2d. Run on the worker host (or any box with the emulator image and the act1refresh scratch build):
#   tools/emu/d58_hf_run.sh OUTDIR     (writes OUTDIR/hf_game.txt, hf_d2d.txt and prints the comparison)
set -e
out=${1:?usage: d58_hf_run.sh OUTDIR}; mkdir -p "$out"
here=$(cd "$(dirname "$0")" && pwd)
up=${UP:-$HOME/.cache/act1refresh/up}
emu=${D2_EMU_DIR:-$HOME/d2d-lab/emu}
export D2_MPQ_DIR=${D2_MPQ_DIR:-$emu/mpq} D2_PATCH_INSTALLER=${D2_PATCH_INSTALLER:-$emu/patch/LODPatch_114d.exe}
py=${PY:-$emu/venv/bin/python}
cp "$here/d58_hf_game.py" "$up/tools/emu/"
( cd "$up/tools/emu" && nice -n 19 "$py" d58_hf_game.py game "${MMTAB:-$HOME/mmtab}" "$out/hf_game.txt" )
OUT="$out/bin" nice -n 19 "$here/d58_hf_build.sh" >/dev/null
"$out/bin/d58_hf_d2d" 2>/dev/null | grep -E '^(L|D) ' > "$out/hf_d2d.txt"
python3 "$here/d58_hf_cmp.py" "$out/hf_game.txt" "$out/hf_d2d.txt"
