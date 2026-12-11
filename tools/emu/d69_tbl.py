#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp69: read the three words game.exe's Chaos seal code uses as the boss class ids (FUN_005b5750 reads
[0x744304]+0xb28, +0xb2a, +0xb2c) from the loaded data tables, and the superuniques rows 36..38."""
import drlg

e = drlg.boot()
t = e.r32(0x744304)
print("tables at", hex(t))
for off in (0xb28, 0xb2a, 0xb2c):
    print(hex(off), e.r16(t + off))
n = e.r32(t + 0xadc); base = e.r32(t + 0xad4)
print("superunique rows", n)
for i in (36, 37, 38):
    r = base + 0x34 * i
    print(i, [hex(e.r32(r + 4 * k)) for k in range(0, 13)])
