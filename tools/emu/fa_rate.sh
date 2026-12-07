#!/bin/bash
# fetishaura (worker host): the Fetish and Blowgun classes' attack rate (FUN_00623f50, mode A1 = 4 and the blowgun's A1) with stat 68 (attackrate)
# at 100 (a plain monster, as fa_aura.py reads it) and at 100 + the FetishAura amount (115 / 120 / 125 for FetishAura level 2 / 3 / 4), game.exe vs d2d.
#   tools/emu/run-on-worker.sh --ttl 900 fa_rate.sh OUT_DIR
# Needs the fork head's tools/emu (mode_rates.py) and its t2/mode_rates binary, as mf3_modes.sh does. Prints the rates and the compare line.
. ~/d2d-lab/emu/env.sh
H=${EMU_COPY:-$HOME/d2d-lab/monfid1/run/emu/tools/emu}
OUT=${1:?out}; mkdir -p "$OUT"
export D2_GAME_EXE=$GAMEEXE PYTHONPATH=$H:$EMU D2_MPQ_DIR
cd $H
: > $OUT/fr_cases.txt
for cls in 142 143 144 397 398 399; do for r in 100 115 120 125 150; do
  # class mode skill speed vel frw fhr fbr held ias rate68 rate69 flags
  echo "$cls 4 0 256 75 0 0 0 0 0 $r 100 0" >> $OUT/fr_cases.txt
done; done
nice $PY mode_rates.py game < $OUT/fr_cases.txt > $OUT/fr_game.txt 2> $OUT/fr_game.err; echo "game rc=$?"
$HOME/d2d-lab/monfid1/run/t2/mode_rates --mode-rates < $OUT/fr_cases.txt 2> $OUT/fr_d2d.err | grep ' | ' > $OUT/fr_d2d.txt; echo "d2d rc=$?"
$PY mode_rates.py compare $OUT/fr_game.txt $OUT/fr_d2d.txt
cat $OUT/fr_game.txt
