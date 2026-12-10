# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp76: the character-select difficulty box. game.exe's FUN_00439780 (ECX = the save's progression, EDX = the expansion bit
0x20 or 0) run natively from its real entry; every UI helper it calls is hooked and recorded. The claim is which buttons it
enables: control 0xaa (Hell) is switched on (FUN_004f96f0 with EDX = 1) only from progression 10 (expansion) / 8 (classic).
The caller's own gate (FUN_00439840, the box is asked for only from progression 5 / 4) is V read, not run here.
    D62_EMU=$EMU $PY d76_diffbox.py --exe $GAMEEXE
"""
import argparse
import os
import sys
from pathlib import Path

os.environ.setdefault("D62_EMU", str(Path.home() / "d2d-lab/emu/upstream/tools/emu"))
sys.path.insert(0, os.environ["D62_EMU"])
os.chdir(os.environ["D62_EMU"])
import emu  # noqa: E402
from unicorn.x86_const import UC_X86_REG_ECX, UC_X86_REG_EDX  # noqa: E402


def run(exe, p, expansion):
    e = emu.Emu(exe)
    log = []
    cx = lambda c: c.mu.reg_read(UC_X86_REG_ECX)
    dx = lambda c: c.mu.reg_read(UC_X86_REG_EDX)
    e.hook(0x42F3F0, lambda c: 0, 0)
    e.hook(0x42F3A0, lambda c: log.append(("ctl", cx(c))) or cx(c), 0)
    e.hook(0x4FA470, lambda c: log.append(("a470", c.arg(0), c.arg(1))) or 0, 2)
    e.hook(0x4FA420, lambda c: log.append(("a420", c.arg(0), c.arg(1))) or 0, 2)
    e.hook(0x524A30, lambda c: 0, 3)
    e.hook(0x4FC9B0, lambda c: 0, 0)
    e.hook(0x4F96F0, lambda c: log.append(("state", cx(c), dx(c))) or 0, 0)
    e.call(0x439780, ecx=p, edx=expansion, limit=100000)
    return [x[1:] for x in log if x[0] == "state"], [x[1] for x in log if x[0] == "ctl"]


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--exe", type=Path, required=True)
    a = ap.parse_args()
    bad = 0
    for exp in (0x20, 0):
        for p in range(0, 32):
            st, ctl = run(str(a.exe), p, exp)
            hell_on = (0xAA, 1) in st
            want = p >= (10 if exp else 8)
            ok = hell_on == want
            bad += 0 if ok else 1
            print(f"{'LoD' if exp else 'classic'} progression {p:2d}: Hell button enabled {hell_on}; controls touched {[hex(x) for x in ctl]} state calls {[(hex(a_), b) for a_, b in st]}{'' if ok else ' MISMATCH vs rule'}")
    print(f"# rule: Hell switched on iff progression >= 10 (LoD) / >= 8 (classic); mismatches {bad}")


if __name__ == "__main__":
    main()
