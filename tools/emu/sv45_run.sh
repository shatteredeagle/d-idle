#!/bin/bash
# decomp45: fresh game.exe SkeletonMage and Vampire think cases replayed against upstream main's d2d (act1refresh recipe, two AIs).
#   sv45_run.sh SEED N     (uses ~/.cache/act1refresh/{up,build}: the act1refresh checkout and Release build; writes /tmp/sv45_SEED)
# Output: counts.txt (mf1_count.py) and acts.txt (sv45_acts.py: the act kinds game.exe answered, per AI).
set -e
S=${1:-20261208}; N=${2:-3000}; R=~/.cache/act1refresh; UPX=$R/up; BLD=$R/build
here=$(cd "$(dirname "$0")" && pwd); W=/tmp/sv45_$S
. ~/d2d-lab/emu/env.sh
mkdir -p "$W/c/act1" "$W/c/pace"
export PYTHONPATH=$UPX/tools/emu:$EMU D2_MPQ_DIR=$D2_MPQ_DIR
( cd "$W" && nice -n 19 $PY $UPX/tools/emu/mon_ais_act1.py SkeletonMage,Vampire $N $S --dump $W/c/act1/mon_ais_act1_cases.inc > gen.log 2>&1 )
: > "$W/c/pace/mon_ais_pace_cases.inc"
cp "$W/c/act1/mon_ais_pace_names.inc" "$W/c/pace/mon_ais_pace_names.inc"
"$here/ar1_replay.sh" "$UPX" "$BLD" "$W/c" "$W"
mkdir -p "$W/act1" "$W/pace"; cp "$W/c/act1/mon_ais_act1_cases.inc" "$W/act1/"; cp "$W/c/pace/mon_ais_pace_cases.inc" "$W/pace/"
( cd "$W" && python3 -I "$here/mf1_count.py" > counts.txt; python3 -I "$here/sv45_acts.py" > acts.txt )
cat "$W/counts.txt" "$W/acts.txt"
