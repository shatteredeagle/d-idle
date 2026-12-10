#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp61 (D, V read of the image): the function game.exe runs for each monster-carried skill: the start function table (0x732140, index = Skills.txt srvstfunc,
the word at skill row +0x2c) and the do function table (0x7322b0, index = srvdofunc, +0x2e). The dispatcher FUN_0056f640 reads the start table.
Run next to emu.py (any checkout of upstream tools/emu) with D2_MPQ_DIR / D2_PATCH_INSTALLER set:   d61_skilltab.py TABLES_DIR"""
import csv, os, struct, sys
import pefile
from emu import data_path
pe = pefile.PE(os.path.join(data_path(), "bin", "game.exe"), fast_load=True)
img = pe.get_memory_mapped_image(); base = pe.OPTIONAL_HEADER.ImageBase
w = lambda a: struct.unpack_from("<I", img, a - base)[0]
rd = lambda n: list(csv.DictReader(open(os.path.join(sys.argv[1], n), encoding="latin-1"), delimiter="\t"))
used = {}
for m in rd("monstats.txt"):
    for k in range(1, 9):
        n = m.get(f"Skill{k}")
        if n: used.setdefault(n, []).append((m["Id"], m.get(f"Sk{k}mode")))
print("skill id srvstfunc start_fn srvdofunc do_fn monsters_carrying first_example")
for s in rd("skills.txt"):
    if used.get(s["skill"]):
        st, do = int(s["srvstfunc"] or 0), int(s["srvdofunc"] or 0)
        print(s["skill"], s["Id"], st, f"{w(0x732140 + 4 * st):#x}", do, f"{w(0x7322b0 + 4 * do):#x}", len(used[s["skill"]]), used[s["skill"]][0])
