#!/bin/bash
# act3fid: fresh game.exe think cases for the AIs Act 3 Normal uses (3,000 each), dumped for the replay.
#   mf3_gen.sh PART OUTDIR [SEED]   PART = a | b | c (two halves, run as two jobs); worker host, nice 19, no game.
# Uses the fork head's tools/emu/mon_ais_act1.py (it runs ANY AI of upstream's mon_ais.py list; its setup only specialises Act 1 AIs).
. ~/d2d-lab/emu/env.sh
H=${FORK_TREE:-$HOME/d2d-lab/fork/wt-navtruth}/tools/emu
PART=${1:?a|b}; OUT=${2:?outdir}; SEED=${3:-20261206}
A=Swarm,PinHead,Mummy,SandLeaper,ClawViper,Scarab,BatDemon,Baboon,SandRaider,GreaterMummy,SandMaggot,Vulture,BatDemonOther,SandMaggotOther,Mosquito,ThornHulk,WillOWisp
B=ZakarumZealot,ZakarumPriest,FrogDemon,FetishShaman,HighPriest,Hydra,FetishBlowgun,Mephisto,FrogDemonOther,FetishShamanOther,Vampire,CorruptArcher,Zombie,BloodHawk,Brute,Wraith,CorruptRogue,Arach,Fetish
C=Tentacle,TentacleHead,Skeleton,Trap-RightArrow,Trap-LeftArrow,CorruptRogue
case $PART in c) L=$C;; a) L=$A;; b) L=$B;; *) exit 2;; esac
mkdir -p "$OUT/$PART"
cd $EMU
export PYTHONPATH=$H:$EMU D2_MPQ_DIR=$D2_MPQ_DIR
nice -n 19 $PY $H/mon_ais_act1.py $L 3000 $SEED --dump "$OUT/$PART/mon_ais_act1_cases.inc" > "$OUT/$PART.log" 2>&1
echo "part $PART rc=$?" >> "$OUT/gen.status"
