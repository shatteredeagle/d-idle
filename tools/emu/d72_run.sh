#!/bin/sh
# decomp72: Act 5 gates and the throne think, game.exe's real code under the emulator. Worker host or any box with the emulator image.
#   tools/emu/d72_run.sh OUTDIR     (writes OUTDIR/b1.txt b2.txt credit.txt throne.txt and prints each file's mismatch count / last line)
set -e
out=${1:?usage: d72_run.sh OUTDIR}; mkdir -p "$out"
here=$(cd "$(dirname "$0")" && pwd)
. "${D2_EMU_DIR:-$HOME/d2d-lab/emu}/env.sh"
export D62_EMU=$EMU
for m in b1 b2 credit; do nice -n 19 "$PY" -u "$here/d72_gates.py" --exe "$GAMEEXE" $m > "$out/$m.txt"; done
nice -n 19 "$PY" -u "$here/d72_throne.py" --exe "$GAMEEXE" > "$out/throne.txt"
for m in b1 b2 credit; do echo "$m: $(grep -c . "$out/$m.txt") lines, mismatches vs the rule: $(grep -c MISMATCH "$out/$m.txt" || true)"; done
echo "throne: $(grep -c . "$out/throne.txt") lines"
