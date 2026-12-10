#!/bin/sh
# decomp76: Baal's death, the party callback, the join slots and the character-select difficulty box, game.exe's real code under the emulator.
#   tools/emu/d76_run.sh OUTDIR   (writes OUTDIR/kill.txt party.txt join.txt diffbox.txt; prints each file's mismatch count)
set -e
out=${1:?usage: d76_run.sh OUTDIR}; mkdir -p "$out"
here=$(cd "$(dirname "$0")" && pwd)
. "${D2_EMU_DIR:-$HOME/d2d-lab/emu}/env.sh"
export D62_EMU=$EMU
for m in kill party join; do nice -n 19 "$PY" -u "$here/d76_baal.py" --exe "$GAMEEXE" $m > "$out/$m.txt"; done
nice -n 19 "$PY" -u "$here/d76_diffbox.py" --exe "$GAMEEXE" > "$out/diffbox.txt"
for m in kill party join diffbox; do echo "$m: $(grep -c . "$out/$m.txt") lines, mismatches vs the rule: $(grep -c MISMATCH "$out/$m.txt" || true)"; done
