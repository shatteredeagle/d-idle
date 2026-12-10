#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp68: monsters.py's room population for a level, with the quest records stubbed as diff_drlg.py does for Travincal
(the Council asks a quest). Copy next to monsters.py in upstream tools/emu and run there: d68_mon.py SEED LEVEL [DIFFICULTY]"""
import sys

import drlg
import monsters
import objgroups

seed, lid = int(sys.argv[1], 0), int(sys.argv[2])
diff = int(sys.argv[3]) if len(sys.argv) > 3 else 0
print(objgroups.quest_stubbed(drlg.boot(), monsters.dump, seed, lid, diff))
