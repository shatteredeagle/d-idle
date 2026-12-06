#!/bin/bash
# act5fid: real Act 5 Normal unit stats (game.exe's maker, ms_spawn.py on Levels 110..131) against d2d's rows (ms_d2d_test, the monsterstats build).
#   mf5_pop.sh OUT [SEEDS]      worker host, nice, no game
set -e
here=$(cd "$(dirname "$0")" && pwd)
export OUT=${1:?outdir}; mkdir -p $OUT
BIN=$HOME/d2d-lab/pr/ms-out/ms_d2d_test
export D2_MPQ_DIR=${D2_MPQ_DIR:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/mpq}
export D2_PATCH_INSTALLER=${D2_PATCH_INSTALLER:-${D2_EMU_DIR:-$HOME/d2d-lab/emu}/patch/LODPatch_114d.exe}
for m in stats meta res players; do nice $BIN --$m > $OUT/$( [ $m = stats ] && echo d2d || echo $m ).tsv; done
LIDS=$(seq -s, 110 131)
bash $here/ms_pop.sh ${2:-1-12} "0" $LIDS
