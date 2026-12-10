#!/bin/sh
# decomp74: the Act 3 orb, the Council death slot, the Durance stairs and the mist hit under the emulator (worker host or any
# box with the emulator image). The real 1.14d tables are booted, so each mode takes about 6 s.
#   tools/emu/d74_run.sh OUTDIR     (writes OUTDIR/orb.txt council.txt stairs.txt mist.txt and prints each mismatch count)
set -e
out=${1:?usage: d74_run.sh OUTDIR}; mkdir -p "$out"
here=$(cd "$(dirname "$0")" && pwd)
. "${D2_EMU_DIR:-$HOME/d2d-lab/emu}/env.sh"
export D62_EMU=$EMU D2_MPQ_DIR=${D2_MPQ_DIR:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/mpq} D2_PATCH_INSTALLER=${D2_PATCH_INSTALLER:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/patch/LODPatch_114d.exe}
for m in orb council stairs mist; do nice -n 19 "$PY" -u "$here/d74_orb.py" --exe "$GAMEEXE" $m > "$out/$m.txt"; done
for m in orb council stairs; do echo "$m: $(grep -c . "$out/$m.txt") lines; $(tail -1 "$out/$m.txt" | grep -o 'mismatches [0-9]*')"; done
tail -3 "$out/mist.txt"
