#!/bin/sh
# decomp60: run a d60_*.py of this directory inside a checkout of upstream tools/emu (UP, default the act1refresh one).
#   tools/emu/d60_run.sh d60_sum_game.py OUT        (about 12 s, no game; the emulator image is ~/d2d-lab/emu)
up=${UP:-$HOME/.cache/act1refresh/up}
here=$(cd "$(dirname "$0")" && pwd)
s=$1; shift
cp "$here/$s" "$up/tools/emu/"
cd "$up/tools/emu"
export D2_MPQ_DIR=${D2_MPQ_DIR:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/mpq} D2_PATCH_INSTALLER=${D2_PATCH_INSTALLER:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/patch/LODPatch_114d.exe}
exec nice -n 19 "${PY:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/venv/bin/python}" "$s" "$@"
