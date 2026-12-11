#!/bin/sh
# decomp75: run a d75_*.py with the lab emulator env at nice 19.  usage: d75_run.sh SCRIPT [args]
. "${D2_EMU_DIR:-$HOME/d2d-lab/emu}/env.sh"
here=$(cd "$(dirname "$0")" && pwd)
s=$1; shift
export PYTHONPATH="$here:$EMU:${PYTHONPATH:-}"
cd "$EMU" && exec nice -n 19 "$PY" -u "$here/$s" "$@"
