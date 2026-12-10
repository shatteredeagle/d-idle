#!/bin/sh
# decomp77: run a d77_*.py of this directory inside a checkout of upstream tools/emu (UP, default the act1refresh one).
#   tools/emu/d77_run.sh d77_units.py 1 40 OUT        (about 60 s)
#   tools/emu/d77_run.sh d77_graph.py 1 40 OUT        (about 6 min; D66_STRICT=1 for the no-corner-squeeze variant)
#   tools/emu/d77_run.sh d77_padspot.py 1 10 OUT      (about 5 min)
# D2_BUILD must name a build dir holding tools/drlg-dump/drlg-dump and tools/mpq-cat/mpq-cat (diff_drlg.py needs them; the d77 scripts only need the emulator).
up=${UP:-$HOME/.cache/act1refresh/up}
here=$(cd "$(dirname "$0")" && pwd)
s=$1; shift
cp "$here/$s" "$up/tools/emu/"
cd "$up/tools/emu"
export D2_MPQ_DIR=${D2_MPQ_DIR:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/mpq} D2_PATCH_INSTALLER=${D2_PATCH_INSTALLER:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/patch/LODPatch_114d.exe}
exec nice -n 19 "${PY:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/venv/bin/python}" "$s" "$@"
