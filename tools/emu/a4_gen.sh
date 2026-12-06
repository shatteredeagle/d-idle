#!/bin/bash
# act4fid: fresh game.exe think cases for the Act 4 Normal AIs (a4_gen.py), for the head's tests/monsters/test_monster_ai.cpp
# (replay: a4_replay.sh). Worker host, nice 19, no game.
#   tools/agentrun.sh act4fid --ttl 3000 -- bash tools/emu/a4_gen.sh OUTDIR SEED [CASES] [ai,ai]
. ~/d2d-lab/emu/env.sh
H=${TREE:-$HOME/d2d-lab/fork/wt-navtruth}/tools/emu
here=$(cd "$(dirname "$0")" && pwd)
OUT=${1:?outdir}; SEED=${2:?seed}; N=${3:-3000}; AIS=${4:-all}
mkdir -p "$OUT"
cd "$EMU"
export PYTHONPATH=$H:$EMU D2_MPQ_DIR=$D2_MPQ_DIR
nice -n 19 "$PY" "$here/a4_gen.py" "$AIS" "$N" "$SEED" --dump "$OUT/mon_ais_cases.inc"
