#!/bin/sh
# decomp68: game.exe's room population (upstream tools/emu monsters.py) for one level and difficulty, over map seeds.
#   tools/emu/d68_mon.sh LEVEL DIFF FIRST LAST OUTDIR      (one <seed>.txt each, about 60 s per seed on first boot)
here=$(cd "$(dirname "$0")" && pwd)
up=${UP:-$HOME/.cache/act1refresh/up}
export D2_MPQ_DIR=${D2_MPQ_DIR:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/mpq} D2_PATCH_INSTALLER=${D2_PATCH_INSTALLER:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/patch/LODPatch_114d.exe}
lv=$1; df=$2; a=$3; b=$4; out=$5; mkdir -p "$out"
cd "$up/tools/emu" || exit 1
cp "$here/d68_mon.py" .
s=$a
while [ "$s" -le "$b" ]; do
  nice -n 19 "${PY:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/venv/bin/python}" d68_mon.py "$s" "$lv" "$df" > "$out/L${lv}_d${df}_s$s.txt" 2>"$out/err_L${lv}_d${df}_s$s.txt"
  s=$((s+1))
done
