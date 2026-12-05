"""monfid1: per-AI mismatch counts from the stderr of the patched replay (mf1_replay.sh).

    python3 -I tools/emu/mf1_count.py   # run in the replay work dir: reads t/mon_ais_names.inc, act1/, pace/, t/replay.err
Counts unique case lines per (corpus, AI) that the replay printed as a mismatch, and the kind (act, ask, effects)."""
import re,collections
names=[m.group(1) for m in (re.match(r'\s*\{\s*"([^"]+)"',l) for l in open('t/mon_ais_names.inc')) if m]
src={}
tot=collections.Counter()
for f in ('act1','pace'):
    for l in open(f'{f}/mon_ais_{f}_cases.inc' if f=='act1' else 'pace/mon_ais_pace_cases.inc'):
        m=re.match(r'"(\d+) (.*)",?\s*$',l)
        if m:
            key=m.group(1)+' '+m.group(2); src[key]=f; tot[(f,names[int(m.group(1))])]+=1
bad=collections.defaultdict(lambda: collections.defaultdict(set));cur=None
for l in open('t/replay.err'):
    m=re.match(r'mon_ais (\w+): (.*)$',l.rstrip())
    if m:
        cur=m.group(2); continue
    if cur and l.startswith('  '):
        t='ask' if 'ask' in l else 'effects' if 'effect' in l else 'act'
        ai=names[int(cur.split()[0])]; f=src.get(cur,'?')
        bad[(f,ai)][t].add(cur)
for k,n in sorted(tot.items()):
    b=bad.get(k,{}); allc=set().union(*b.values()) if b else set()
    print(k[0],k[1],n,len(allc),{t:len(v) for t,v in b.items()})
