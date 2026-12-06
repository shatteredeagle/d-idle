#!/bin/bash
# act3fid: monster mode rate (FUN_00623f50) of the Act 3 classes, game.exe vs d2d (mode_rates.py of the fork head's tools/emu).
#   mf3_modes.sh OUT [N] [SEED]    needs ~/d2d-lab/monfid1/run/t2/mode_rates (built from the fork head's test_mode_rates) and OUT/act3_rows.txt
. ~/d2d-lab/emu/env.sh
H=${EMU_COPY:-$HOME/d2d-lab/monfid1/run/emu/tools/emu}
OUT=${1:?out}; N=${2:-100000}; SEED=${3:-20261206}
export D2_GAME_EXE=$GAMEEXE PYTHONPATH=$H:$EMU D2_MPQ_DIR
cd $H
PYTHONPATH=$H:$HOME/code/d2lod-wt/act3fid/tools/emu:$EMU $PY $HOME/code/d2lod-wt/act3fid/tools/emu/mf3_modegen.py $N $SEED $OUT/act3_rows.txt > $OUT/mr_cases.txt
nice $PY mode_rates.py game < $OUT/mr_cases.txt > $OUT/mr_game.txt 2> $OUT/mr_game.err
echo "game rc=$?" >> $OUT/modes.status
$HOME/d2d-lab/monfid1/run/t2/mode_rates --mode-rates < $OUT/mr_cases.txt 2> $OUT/mr_d2d.err | grep ' | ' > $OUT/mr_d2d.txt
echo "d2d rc=$?" >> $OUT/modes.status
$PY mode_rates.py compare $OUT/mr_game.txt $OUT/mr_d2d.txt > $OUT/mr_compare.txt 2>&1
echo "compare rc=$?" >> $OUT/modes.status
