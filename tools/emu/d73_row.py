# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp73: the loaded objects.txt rows (FUN_00640e90) for the Act 4 objects, raw bytes 0x1b0..0x1b8 and the Selectable/Mode/OperateRange fields, plus the OperateFn / InitFn tables' entries."""
import os, sys, struct
EMU = os.environ.get("D2_UP_EMU", os.path.expanduser("~/d2d-lab/emu/upstream/tools/emu"))
sys.path.insert(0, EMU); os.chdir(EMU)
import drlg
e = drlg.boot()
for oid in (566, 392, 393, 394, 395, 396, 74, 78):
    r = e.call(0x640e90, oid)
    print(oid, hex(r), e.read(r + 0x1a0, 0x24).hex())
print("InitFn table 0x731bc0:", {i: hex(e.r32(0x731bc0 + 4 * i)) for i in (56, 78)})
print("OperateFn table 0x732d18:", {i: hex(e.r32(0x732d18 + 4 * i)) for i in (49, 52, 54, 55, 56, 73)})
for oid in (566, 392, 74):
    r = e.call(0x640e90, oid)
    print(oid, "row+0x128 =", e.read(r + 0x128, 1).hex(), " row+0xc4..: ", e.read(r + 0xc0, 12).hex())
