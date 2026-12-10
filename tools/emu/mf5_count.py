"""mf5 (card act5fid): per-AI mismatch counts from the stderr of mf5_replay.sh.

    python3 -I tools/emu/mf5_count.py WORK     # reads WORK/mon_ais_names.inc, WORK/mon_ais5_cases.inc, WORK/replay.err
Counts unique case lines per AI that the replay printed as a mismatch, split by kind (act, ask, effects)."""
import collections
import re
import sys

w = sys.argv[1]
names = [m.group(1) for m in (re.match(r'\s*\{\s*"([^"]+)"', l) for l in open(w + "/mon_ais_names.inc")) if m]
tot = collections.Counter()
src = {}
import glob
for f in sorted(glob.glob(w + "/mon_ais*_cases.inc")):
    tag = re.sub(r"^mon_ais_?|_cases.inc$", "", f.split("/")[-1]) or "base"
    for l in open(f):
        m = re.match(r'"(\d+) (.*)",\s*$', l)
        if m:
            tot[(tag, names[int(m.group(1))])] += 1
            src[m.group(1) + " " + m.group(2)] = tag
bad = collections.defaultdict(lambda: collections.defaultdict(set))
cur = None
for l in open(w + "/replay.err"):
    m = re.match(r"mon_ais (\w+): (.*)$", l.rstrip())
    if m:
        cur = m.group(2)
        continue
    if cur and l.startswith("  "):
        t = "ask" if "ask" in l else "effects" if "effect" in l else "act"
        bad[(src.get(cur, "?"), names[int(cur.split()[0])])][t].add(cur)
for (tag, ai), n in sorted(tot.items()):
    b = bad.get((tag, ai), {})
    allc = set().union(*b.values()) if b else set()
    print(ai, n, len(allc), {t: len(v) for t, v in b.items()}, "corpus", tag)
