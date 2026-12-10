# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp73 A4-1: the operate dispatch FUN_00584420 (ECX game, EDX player, stack: type word, object id, out) from its real entry,
with object 566's REAL objects.txt row (FUN_00640e90 in a booted game): does the table route to FUN_005b5880, and does the dispatch
look at Selectable / OperateRange / the object's mode?  Reuses the d73_portal rig (callees hooked, quest bits real).
    python3 d73_disp.py
"""
import os, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
EMU = os.environ.get("D2_UP_EMU", os.path.expanduser("~/d2d-lab/emu/upstream/tools/emu"))
sys.path.insert(0, EMU); os.chdir(EMU)
import drlg, d73_portal
from unicorn.x86_const import UC_X86_REG_EDX

def main():
    e = drlg.boot()
    r = d73_portal.Rig.__new__(d73_portal.Rig)
    # build the rig on the booted emulator (same hooks)
    d73_portal.emu.Emu = lambda exe=None: e
    d73_portal.Rig.__init__(r, None)
    row = e.call(0x640E90, 566)
    print("objects row 566 bytes: InitFn", e.read(row + 0x1b1, 1)[0], "OperateFn", e.read(row + 0x1b3, 1)[0])
    od = e.alloc(0x40); e.w32(od, row)
    obj = r.obj; e.w32(obj, 2); e.w32(obj + 4, 566); e.w32(obj + 0x14, od)
    e.hook(0x552F60, lambda c: obj, 1)                      # unit lookup by (type, id)
    for mode in (0, 1, 2, 7):
        for (w26, w28) in ((0x2001, 0), (0, 0)):
            r.reset(expansion=1, w26=w26, w28=w28, act=3)
            e.w32(obj + 0x10, mode)
            out = e.alloc(8)
            e.w32(r.player, 0); e.mu.mem_write(r.player + 0x6c, b"\x00"); e.w32(r.player + 0x60, 0)
            e.mu.mem_write(r.pdata + 0x4c, bytes(4))
            ret = e.call(0x584420, 566 & 0, 0x1234, out, ecx=r.game, edx=r.player) & 0xFFFFFFFF
            print(f"object mode={mode} word26={w26:#06x}: dispatch ret={ret} out={e.r32(out)} calls={[x[0] for x in r.log]} moved={[x for x in r.log if x[0]=='move-to-level']}")
    # a player flagged busy (FUN_00554100's byte +0x6c nonzero): does the dispatch still operate?
    r.reset(expansion=1, w26=0x2001, w28=0, act=3); e.w32(obj + 0x10, 1)
    e.mu.mem_write(r.player + 0x6c, b"\x01")
    out = e.alloc(8)
    ret = e.call(0x584420, 0, 0x1234, out, ecx=r.game, edx=r.player) & 0xFFFFFFFF
    print(f"player byte +0x6c=1: ret={ret} calls={[x[0] for x in r.log]}")
main()
