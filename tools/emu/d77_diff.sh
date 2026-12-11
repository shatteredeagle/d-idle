#!/bin/sh
# decomp77: diff_drlg.py (upstream tools/emu) over Act 3 levels: game.exe's generator against d2d's drlg-dump.
#   tools/emu/d77_diff.sh FIRST LAST OUT LEVEL...    (D2_BUILD = a build dir holding tools/drlg-dump and tools/mpq-cat)
up=${UP:-$HOME/.cache/act1refresh/up}
export D2_BUILD=${D2_BUILD:-$HOME/d2d-lab/fork/build-heroless}
export D2_MPQ_DIR=${D2_MPQ_DIR:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/mpq} D2_PATCH_INSTALLER=${D2_PATCH_INSTALLER:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/patch/LODPatch_114d.exe}
a=$1; b=$2; out=$3; shift 3
cd "$up/tools/emu" || exit 1
: > "$out"
for lv in "$@"; do
  echo "== level $lv seeds $a-$b" >> "$out"
  nice -n 19 "${PY:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/venv/bin/python}" diff_drlg.py "$a-$b" "$lv" ${D68_KINDS:-units monsters collision objgroups layout} >> "$out" 2>&1
  echo "exit $?" >> "$out"
done
