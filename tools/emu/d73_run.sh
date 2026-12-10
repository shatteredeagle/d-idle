#!/bin/sh
# decomp73: run a d73_*.py with the lab emulator env at nice 19.  usage: d73_run.sh SCRIPT [args]  (output on stdout)
. "${D2_EMU_DIR:-$HOME/d2d-lab/emu}/env.sh"
here=$(cd "$(dirname "$0")" && pwd)
s=$1; shift
exec nice -n 19 "$PY" -u "$here/$s" "$@"
