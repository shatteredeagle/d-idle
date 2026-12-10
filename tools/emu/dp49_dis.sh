#!/bin/bash
# decomp49: disassemble game.exe ranges with the upstream emulator's disasm.py. usage: dp49_dis.sh ADDR:COUNT ...
export D2_EMU_DIR=${D2_EMU_DIR:-$HOME/d2d-lab/emu}
export D2_MPQ_DIR=$D2_EMU_DIR/mpq D2_PATCH_INSTALLER=$D2_EMU_DIR/patch/LODPatch_114d.exe
cd "$D2_EMU_DIR/upstream/tools/emu" || exit 2
for a in "$@"; do echo "=== $a"; nice "$D2_EMU_DIR/venv/bin/python" disasm.py "${a%:*}" "${a#*:}" 2>&1; done
