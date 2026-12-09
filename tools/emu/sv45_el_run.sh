#!/bin/sh
# decomp45: owner elemental pair of the Skeleton Mage and Vampire rows, game.exe's code against d2d's monster_stats.
#   tools/emu/sv45_el_run.sh game|cmp ...   (game: OUT; cmp: OUT D2D_OUT; sv45_build.sh builds the d2d side)
# Runs from a checkout of upstream tools/emu (UP, default the act1refresh one) with MMTAB (tables + emu mpq dir with a game.exe link).
up=${UP:-$HOME/.cache/act1refresh/up}
here=$(cd "$(dirname "$0")" && pwd)
cp "$here/sv45_el.py" "$up/tools/emu/"
cd "$up/tools/emu"
mmtab=${MMTAB:-$HOME/mmtab}
export D2_MPQ_DIR=${D2_MPQ_DIR:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/mpq} D2_PATCH_INSTALLER=${D2_PATCH_INSTALLER:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/patch/LODPatch_114d.exe}
case "$1" in
  game) shift; exec nice -n 19 "${PY:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/venv/bin/python}" sv45_el.py game "$mmtab" "$@" ;;
  *) exec "${PY:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/venv/bin/python}" sv45_el.py "$@" ;;
esac
