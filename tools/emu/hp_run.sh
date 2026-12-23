#!/bin/bash
# HIREPACK: run hp_order.py for seeds 1..N in 4 chunks, modes game and d2d; then compare.
#   tools/agentrun.sh hirepack --ttl 3000 -- tools/emu/hp_run.sh 8500
set -u
N=${1:-8500}
here=$(cd "$(dirname "$0")" && pwd)
UP=${UP:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/upstream}
S=${D2_SCRATCH:-/tmp/hp}
mkdir -p "$S"
export D2_MPQ_DIR=${D2_MPQ_DIR:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/mpq}
export D2_PATCH_INSTALLER=${D2_PATCH_INSTALLER:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/patch/LODPatch_114d.exe}
export PYTHONPATH=$here:$UP/tools/emu
PY=${PY:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/venv/bin/python}
cd "$UP/tools/emu"
per=$(( (N + 3) / 4 ))
for mode in game d2d; do
  for c in 0 1 2 3; do
    a=$(( c * per + 1 )); b=$(( (c + 1) * per )); [ $b -gt $N ] && b=$N
    nice -n 19 "$PY" "$here/hp_order.py" $a-$b $mode > "$S/ord_$mode.$c.txt" 2> "$S/ord_$mode.$c.err" &
  done
  wait
done
cat "$S"/ord_game.[0-3].txt > "$S/ord_game.txt"; cat "$S"/ord_d2d.[0-3].txt > "$S/ord_d2d.txt"
python3 "$here/hp_compare.py" "$S/ord_game.txt" "$S/ord_d2d.txt"
