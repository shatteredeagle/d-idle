# SPDX-License-Identifier: GPL-3.0-or-later
"""piercepack: list the Missiles.txt rows with Pierce 1 and the flags that pick the last-unit rule
(srvdofunc, LastCollide, NextHit, CollideKill, ToHit, pSrvHitFunc). Run: bash tools/emu/run-py.sh pp_rows.py"""
import drops
import emu

o = drops.Oracle(); e = o.e
rows = drops.txt_rows(e, "Missiles")
print("rows", len(rows))
keys = ["Missile", "Id", "pCltDoFunc", "pSrvDoFunc", "pSrvHitFunc", "Pierce", "LastCollide", "NextHit", "NextDelay", "CollideKill", "ToHit", "CollideFriend", "Explosion"]
print("\t".join(keys))
for r in rows:
    if r.get("Pierce") == "1":
        print("\t".join(r.get(k, "?") for k in keys))
