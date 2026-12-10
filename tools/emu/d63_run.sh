#!/bin/sh
# usage: d63_run.sh OUTDIR   (worker host or any box with the upstream emu checkout; sets nothing itself)
# Needs: PY (python with unicorn, pefile, capstone), GAMEEXE (stock 1.14d game.exe), D2_UP_EMU (upstream tools/emu dir,
# default ~/d2d-lab/emu/upstream/tools/emu), D2_MPQ_DIR and D2_PATCH_INSTALLER as the upstream emu setup writes them
# (source $D2_EMU_DIR/env.sh). About 2 minutes in all.
set -e
out=$(mkdir -p "${1:?outdir}" && cd "$1" && pwd)
here=$(cd "$(dirname "$0")" && pwd)
nice "${PY:?}" "$here/d63_search.py" > "$out/decomp63-search-run.txt"
nice "$PY" "$here/d63_quest_hook.py" > "$out/decomp63-quest-hook-run.txt"
nice "$PY" "$here/d63_death.py" --exe "${GAMEEXE:?}" > "$out/decomp63-death-run.txt"
nice "$PY" "$here/d63_spawn.py" > "$out/decomp63-spawn-run.txt"
tail -n 1 "$out/decomp63-search-run.txt"
