#!/usr/bin/env python3
"""act3fid: per-AI mismatch counts from the stderr of the patched replay (like mf1_count.py, one corpus).

    python3 -I tools/emu/mf3_count.py WORKDIR   # WORKDIR/t holds mon_ais_names.inc, mon_ais_act1_cases.inc, replay.err
Prints `AI cases mismatching {kind: n}`; a case line is counted once per kind (act, ask, effects)."""
import collections
import re
import sys

w = sys.argv[1] + "/t/"
names = [m.group(1) for m in (re.match(r'\s*\{\s*"([^"]+)"', l) for l in open(w + "mon_ais_names.inc")) if m]
tot = collections.Counter()
for l in open(w + "mon_ais_act1_cases.inc"):
    m = re.match(r'"(\d+) (.*)",?\s*$', l)
    if m:
        tot[names[int(m.group(1))]] += 1
bad = collections.defaultdict(lambda: collections.defaultdict(set))
cur = None
for l in open(w + "replay.err"):
    m = re.match(r"mon_ais (\w+): (.*)$", l.rstrip())
    if m:
        cur = m.group(2)
        continue
    if cur and l.startswith("  "):
        t = "ask" if "ask" in l else "effects" if "effect" in l else "act"
        bad[names[int(cur.split()[0])]][t].add(cur)
for ai, n in sorted(tot.items()):
    b = bad.get(ai, {})
    allc = set().union(*b.values()) if b else set()
    print(ai, n, len(allc), {t: len(v) for t, v in b.items()})
