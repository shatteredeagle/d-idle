#!/bin/bash
# decomp54: fresh game.exe Act 2 think cases from the generators of a d2d head (V run, game.exe's own code in the emulator).
#   d54_gen.sh REF OUT [SEED]   REF = fork git ref whose tools/emu holds mon_ais.py (git archive, read only); OUT = scratch dir
set -e
REF=$1; OUT=$2; SEED=${3:-20261204}; FORK=${FORK:-$HOME/d2d-lab/fork/src}
. ~/d2d-lab/emu/env.sh
HERE=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$OUT/tree" "$OUT/act2"
git -C "$FORK" archive "$REF" tools/emu docs/research/re | tar -x -C "$OUT/tree"
H=$OUT/tree/tools/emu
cd "$EMU" && export PYTHONPATH=$H:$EMU D2_MPQ_DIR=$D2_MPQ_DIR
nice -n 19 $PY $HERE/d54_gen.py all 3000 $SEED $OUT/act2 > $OUT/act2.log 2>&1
echo act2 done rc=$? >> $OUT/gen.status
