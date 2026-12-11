#!/bin/sh
# decomp79: run d79_chest.py (the Khalim relic chests under the emulator, on the decomp74 rig). About 1 minute.
#   tools/emu/d79_chest_run.sh OUT
set -e
out=${1:?usage: d79_chest_run.sh OUT}
here=$(cd "$(dirname "$0")" && pwd)
. "${D2_EMU_DIR:-$HOME/d2d-lab/emu}/env.sh"
export D62_EMU=$EMU D2_MPQ_DIR=${D2_MPQ_DIR:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/mpq} D2_PATCH_INSTALLER=${D2_PATCH_INSTALLER:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/patch/LODPatch_114d.exe}
nice -n 19 "$PY" -u "$here/d79_chest.py" --exe "$GAMEEXE" > "$out"
tail -1 "$out"
