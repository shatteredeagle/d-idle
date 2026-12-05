#!/usr/bin/env python3
"""monfid1: kills per monster name from bot logs ("combat kill" lines, one JSON object per line).

    python3 -I tools/emu/mf1_killmix.py LOG [LOG ...]

Counts per (monster, boss flag) and the XP the log credits; the lab logs of 2026-12-04 (31 files, 95,912 kills) fed
docs/research/act1-monster-fidelity-2026-12-04.md section 3. Read only."""
import sys,json,collections,re
c=collections.Counter();x=collections.Counter();files=0
for p in sys.argv[1:]:
    files+=1
    for l in open(p,errors='replace'):
        if '"combat kill"' not in l: continue
        try:d=json.loads(l)
        except: continue
        if 'monster' not in d: continue
        k=(d['monster'],bool(d.get('boss')));c[k]+=1;x[k]+=d.get('xp',0)
t=sum(c.values());print('files',files,'kills',t)
for k,v in c.most_common(70):print(k[0],'boss' if k[1] else '',v,round(100*v/t,1),x[k])
