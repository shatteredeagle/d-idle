#!/bin/sh
# decomp71: skill-point cap, game.exe vs d2d vs our bot rule. Worker host or any box with the emulator image and the act1refresh scratch build.
#   tools/emu/sk71_run.sh OUTDIR     (writes OUTDIR/game.txt fns.txt d2d.txt bot.txt and prints the three comparisons)
set -e
out=${1:?usage: sk71_run.sh OUTDIR}; mkdir -p "$out"
here=$(cd "$(dirname "$0")" && pwd)
up=${UP:-$HOME/.cache/act1refresh/up}
emu=${D2_EMU_DIR:-$HOME/d2d-lab/emu}
export D2_MPQ_DIR=${D2_MPQ_DIR:-$emu/mpq} D2_PATCH_INSTALLER=${D2_PATCH_INSTALLER:-$emu/patch/LODPatch_114d.exe}
py=${PY:-$emu/venv/bin/python}; tab=${MMTAB:-$HOME/mmtab}
cp "$here/sk71_cap.py" "$up/tools/emu/"
( cd "$up/tools/emu" && for m in game fns bot cases; do PYTHONPATH=. nice -n 19 "$py" sk71_cap.py $m "$tab" "$out/$m.txt"; done )
OUT="$out/bin" nice -n 19 "$here/sk71_build.sh" >/dev/null
"$out/bin/sk71_d2d" "$out/cases.txt" 2>/dev/null | grep -E '^[A-Za-z_]+ [0-9]+ [0-9]+ [01] [0-9] ' > "$out/d2d.txt"
# the handler answers 2 (a message) at the maximum and 3 elsewhere: both are a refusal; compare accepted (0) against refused
norm() { grep -v '^#' "$1" | awk '{ $5 = ($5 == 0) ? 0 : 3; print $1, $2, $3, $4, $5, $6, $7 }'; }
for other in d2d bot; do
  norm "$out/game.txt" > "$out/game.n"; norm "$out/$other.txt" > "$out/$other.n"
  echo "$other: cases $(wc -l < "$out/game.n"), accepted by game.exe $(awk '$5==0' "$out/game.n" | wc -l), mismatches $(diff "$out/game.n" "$out/$other.n" | grep -c '^<')"
done
