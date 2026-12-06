#!/bin/bash
# mf5 (card act5fid): fresh game.exe Act 5 think cases from the emulator, every case kept (the upstream --dump keeps at most 6 per
# outcome shape; this copy of mon_ais.py keeps all, so a mismatch count is over all cases).
#   mf5_gen.sh TREE OUTDIR [CASES] [SEED]   (TREE = fork worktree with tools/emu/mon_ais.py; worker host, nice 19, about 1 min per 3,000 cases x AI)
# Writes OUTDIR/mon_ais5_cases.inc and OUTDIR/mon_ais_names.inc, then mf5_replay.sh replays them through the tree's rules library.
set -e
. "${D2_EMU_DIR:-$HOME/d2d-lab/emu}/env.sh"
TREE=${1:?tree}; OUT=${2:?outdir}; N=${3:-3000}; SEED=${4:-20261206}
mkdir -p "$OUT"
sed -e 's/if len(rows) < 40 or key not in rows: rows.setdefault/if True: rows.setdefault/' -e 's/lines\[:6\]/lines/' "$TREE/tools/emu/mon_ais.py" > "$OUT/mon_ais_all.py"
AIS=ReanimatedHorde,SiegeBeast,Minion,SuicideMinion,Succubus,SuccubusWitch,Overseer,MinionSpawner,Imp,Catapult,FrozenHorror,BloodLord,CatapultSpotter,NpcBarb,GenericSpawner,DeathMauler,PutridDefiler,BaalTentacle,BaalMinion,Ancient,Nihlathak,ClawViperEx,BaalCrab,BaalCrabClone,UberIzual,UberMephisto,UberDiablo,UberBaal,ImpRide,SiegeTower,HighPriest,Megademon,GreaterMummy,Bighead
cd "$EMU"
export PYTHONPATH="$TREE/tools/emu:$EMU" D2_MPQ_DIR
exec nice -n 19 "$PY" "$OUT/mon_ais_all.py" "$AIS" "$N" "$SEED" --dump "$OUT/mon_ais5_cases.inc"
