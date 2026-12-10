#!/bin/sh
# usage: d62_run.sh OUTDIR   (worker or any box with the upstream emu checkout and a venv: see the decomp62 doc, section 2)
# Needs: D62_EMU (upstream tools/emu dir), PY (a python with unicorn, pefile, capstone), GAMEEXE (stock 1.14d game.exe),
# D2_MPQ_DIR and D2_PATCH_INSTALLER as the upstream emu setup script writes them.
set -e
out=$(mkdir -p "${1:?outdir}" && cd "$1" && pwd)
mkdir -p "$out"
here=$(cd "$(dirname "$0")" && pwd)
nice "${PY:?}" "$here/d62_mephisto_death.py" --exe "${GAMEEXE:?}" > "$out/decomp62-mephisto-run.txt"
cd "${D62_EMU:?}" && nice "$PY" quest_joins.py 0x14 > "$out/decomp62-guardian-join.txt"
tail -n 1 "$out/decomp62-mephisto-run.txt"
