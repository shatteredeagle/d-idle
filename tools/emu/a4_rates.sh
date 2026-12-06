#!/bin/bash
# act4fid: animation rate of each Act 4 monster class in every mode, game.exe (mode_rates.py game, FUN_00623f50) vs d2d (test_mode_rates).
#   tools/agentrun.sh act4fid --ttl 3000 -- bash tools/emu/a4_rates.sh WORK SEED [GEN]    worker host, nice 19, no game
# ROWS = hcIdx of the Act 4 Normal classes (levels 104..108 plus Diablo, Izual, Hephasto's row); GEN cases are generated, only these rows kept.
. ~/d2d-lab/emu/env.sh
export D2_GAME_EXE=$GAMEEXE
W=${1:?work}; SEED=${2:?seed}; GEN=${3:-400000}
ROWS="403 404 153 301 302 303 194 184 82 298 299 300 304 305 306 307 308 309 310 311 312 360 361 362 120 14 140 72 189 243 256 409"
EMUT=${MR_EMU:-$HOME/d2d-lab/monfid1/run/emu/tools/emu}
BIN=${MR_BIN:-$HOME/d2d-lab/monfid1/run/t2/mode_rates}
mkdir -p "$W"; cd "$EMUT"; export PYTHONPATH=$PWD:$EMU D2_MPQ_DIR
nice -n 19 $PY mode_rates.py gen $GEN $SEED > "$W/all.txt"
awk -v rows="$ROWS" 'BEGIN{n=split(rows,a," ");for(i=1;i<=n;i++)r[a[i]]=1} ($1 in r)' "$W/all.txt" > "$W/cases.txt"
wc -l < "$W/cases.txt" > "$W/n.txt"
nice -n 19 $PY mode_rates.py game < "$W/cases.txt" > "$W/game.txt" 2> "$W/game.err"
nice -n 19 "$BIN" --mode-rates < "$W/cases.txt" 2> "$W/d2d.err" | grep ' | ' > "$W/d2d.txt"
nice -n 19 $PY mode_rates.py compare "$W/game.txt" "$W/d2d.txt" > "$W/compare.txt" 2>&1; echo "rc=$?" >> "$W/compare.txt"
