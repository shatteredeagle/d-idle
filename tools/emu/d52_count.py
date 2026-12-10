"""decomp52: count mismatches per (corpus, AI) for a replay dir made by d52_replay.sh. Usage: d52_count.py OUTDIR  (prints TSV: corpus, AI, cases, mismatches, kinds)."""
import sys,os,re,collections
out=sys.argv[1]; corp=os.environ.get('CORP') or os.path.expanduser('~/d2d-lab/monfid1/run')
names=[m.group(1) for m in (re.match(r'\s*\{\s*"([^"]+)"',l) for l in open(out+'/t/mon_ais_names.inc')) if m]
files={'act1':corp+'/act1/mon_ais_act1_cases.inc','pace':corp+'/pace/mon_ais_pace_cases.inc'}
src={};tot=collections.Counter()
for f,p in files.items():
    for l in open(p):
        m=re.match(r'"(\d+) (.*)",?\s*$',l)
        if m: src[m.group(1)+' '+m.group(2)]=f; tot[(f,names[int(m.group(1))])]+=1
bad=collections.defaultdict(lambda: collections.defaultdict(set));cur=None
for l in open(out+'/t/replay.err'):
    m=re.match(r'mon_ais (\w+): (.*)$',l.rstrip())
    if m: cur=m.group(2); continue
    if cur and l.startswith('  '):
        t='ask' if 'ask' in l else 'effects' if 'effect' in l else 'act'
        bad[(src.get(cur,'?'),names[int(cur.split()[0])])][t].add(cur)
for k,n in sorted(tot.items()):
    b=bad.get(k,{}); allc=set().union(*b.values()) if b else set()
    print(k[0],k[1],n,len(allc),dict((t,len(v)) for t,v in b.items()),sep='\t')
