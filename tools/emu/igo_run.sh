#!/bin/bash
# itemoracle-probe (G0a): run one of the igo_*.py item oracles on the worker host against the emulator image.
#   tools/agentrun.sh <agent> --ttl 900 -- bash tools/emu/igo_run.sh igo_probe.py rare ring 30 1-20
# The upstream emu modules (emu, drlg, drops, unicorn) come from the image's pinned upstream checkout (docs/emu-image.md).
HERE=$(cd "$(dirname "$0")" && pwd)
EMU=${D2_EMU_DIR:-$HOME/d2d-lab/emu}
UP=${IGO_UPSTREAM:-$EMU/upstream}
export D2_MPQ_DIR=${D2_MPQ_DIR:-$EMU/mpq}
export D2_PATCH_INSTALLER=${D2_PATCH_INSTALLER:-$EMU/patch/LODPatch_114d.exe}
export D2_BUILD=${D2_BUILD:-$UP/build}
export PYTHONPATH=$HERE:$UP/tools/emu
cd "$UP/tools/emu" || exit 2
script=$1
shift
exec nice -n 19 "$EMU/venv/bin/python" "$HERE/$script" "$@"
