"""decomp54: per-AI mismatches of an Act 2 replay dir made by d54_replay.sh. Usage: CORP=GENDIR d54_count.py OUTDIR (TSV: AI, cases, mismatches, kinds, first differing case)."""
import sys,os,re,collections
out=sys.argv[1]; corp=os.environ['CORP']
names=[m.group(1) for m in (re.match(r'\s*\{\s*"([^"]+)"',l) for l in open(out+'/t/mon_ais_names.inc')) if m]
tot=collections.Counter()
for l in open(corp+'/act2/mon_ais_cases.inc'):
    m=re.match(r'"(\d+) (.*)",?\s*$',l)
    if m: tot[names[int(m.group(1))]]+=1
bad=collections.defaultdict(lambda: collections.defaultdict(list));cur=None
for l in open(out+'/t/replay.err'):
    m=re.match(r'mon_ais (\w+): (.*)$',l.rstrip())
    if m: cur=m.group(2); continue
    if cur and l.startswith('  '):
        t='ask' if 'ask' in l else 'effects' if 'effect' in l else 'act'
        bad[names[int(cur.split()[0])]][t].append(cur)
for k,n in sorted(tot.items()):
    b=bad.get(k,{}); allc=set().union(*[set(v) for v in b.values()]) if b else set()
    first=sorted(allc)[0] if allc else ''
    print(k,n,len(allc),dict((t,len(set(v))) for t,v in b.items()),first,sep='\t')
