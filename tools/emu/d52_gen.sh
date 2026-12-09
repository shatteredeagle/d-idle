#!/bin/bash
# decomp52: fresh game.exe Act 1 think cases from the generators of a d2d head (V run, game.exe's own code in the emulator).
#   d52_gen.sh REF OUT [SEED]   REF = fork git ref whose tools/emu holds mon_ais*.py (git archive, read only); OUT = scratch dir
# Same generators and arguments as monfid1 (gen.sh, 2026-12-04). Needs the emulator setup ~/d2d-lab/emu/env.sh. Worker host, nice 19.
REF=$1; OUT=$2; SEED=${3:-20261204}; FORK=${FORK:-$HOME/d2d-lab/fork/src}
. ~/d2d-lab/emu/env.sh
mkdir -p "$OUT/tree" "$OUT/act1" "$OUT/pace"
git -C "$FORK" archive "$REF" tools/emu docs/research/re | tar -x -C "$OUT/tree"
H=$OUT/tree/tools/emu
cd "$EMU" && export PYTHONPATH=$H:$EMU D2_MPQ_DIR=$D2_MPQ_DIR
nice -n 19 $PY $H/mon_ais_act1.py all 3000 $SEED --dump $OUT/act1/mon_ais_act1_cases.inc > $OUT/act1.log 2>&1
echo act1 done rc=$? >> $OUT/gen.status
MAI2_CMD=none1 nice -n 19 $PY $H/mon_ais_pace.py all 3000 $SEED --dump $OUT/pace > $OUT/pace.log 2>&1
echo pace done rc=$? >> $OUT/gen.status
