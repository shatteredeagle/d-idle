#!/bin/sh
# decomp56: melee El1..3 side parts of every MonStats row, game.exe code (d56_el_game.py) against d2d monster_stats (d56_el_d2d, built by d56_build.sh).
#   tools/emu/d56_el_run.sh game OUT | cmp OUT D2D_OUT
# Runs from a checkout of upstream tools/emu (UP, default the act1refresh one) with MMTAB (tables + emu mpq dir with a game.exe link).
up=${UP:-$HOME/.cache/act1refresh/up}
here=$(cd "$(dirname "$0")" && pwd)
cp "$here/d56_el_game.py" "$up/tools/emu/"
cd "$up/tools/emu"
mmtab=${MMTAB:-$HOME/mmtab}
export D2_MPQ_DIR=${D2_MPQ_DIR:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/mpq} D2_PATCH_INSTALLER=${D2_PATCH_INSTALLER:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/patch/LODPatch_114d.exe}
case "$1" in
  game) shift; exec nice -n 19 "${PY:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/venv/bin/python}" d56_el_game.py game "$mmtab" "$@" ;;
  *) exec "${PY:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/venv/bin/python}" d56_el_game.py "$@" ;;
esac
