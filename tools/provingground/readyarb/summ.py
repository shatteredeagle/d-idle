#!/usr/bin/env python3
"""summarize readyarb rows: summ.py OUTDIR... ; prints one row per run and per-arm sums"""
import sys,glob,json,re,os,collections
rows=[]
for d in sys.argv[1:]:
    for f in sorted(glob.glob(d+'/*.bot.log')):
        b=os.path.basename(f)[:-8]
        m=re.match(r'(ready(?:inc)?)\.(\w+?)\.?(.*)_(\w+)_(\d+)$',b) or re.match(r'(ready)\.(\w+)_(\w+)_(\d+)$',b)
        arm=b.split('.')[1].split('_')[0]
        cls,seed=b.rsplit('_',2)[1:]
        mins=0;clvl=0;t20=None;deaths=0;pots=0;kills=0;gold=0;restarts=0;diverge=0;died=0
        inv=collections.Counter()
        for line in open(f,errors='replace'):
            if '"msg":"minute"' in line:
                try: j=json.loads(line)
                except: continue
                mins+=1;clvl=j.get('clvl',clvl);deaths=j.get('deaths',deaths);pots=j.get('potionsUsed',pots);kills=j.get('killsGame',kills);gold=j.get('gold',gold);restarts=j.get('restarts',restarts)
                if clvl>=20 and t20 is None:t20=mins
            elif '"msg":"invariant ' in line:
                inv[re.search(r'"msg":"invariant ([^"]+)"',line).group(1)]+=1
            elif '"msg":"arbiter shadow"' in line: diverge+=1
            elif '"msg":"character died' in line: died+=1
        st='?'
        jf=f[:-8]+'.json'
        if os.path.exists(jf): st=json.load(open(jf)).get('status','?')
        rows.append(dict(id=b,arm=arm,cls=cls,seed=seed,mins=mins,clvl=clvl,t20=t20,deaths=max(deaths,died),pots=pots,kills=kills,gold=gold,restarts=restarts,div=diverge,inv=dict(inv),invn=sum(inv.values()),st=st))
for r in rows: print(r['id'].replace('questy-',''),r['cls'][:4],'min',r['mins'],'clvl',r['clvl'],'t20',r['t20'],'deaths',r['deaths'],'pots',r['pots'],'kills',r['kills'],'gold',r['gold'],'div',r['div'],'inv',r['invn'],r['inv'],r['st'])
print('--- per arm')
agg=collections.defaultdict(lambda:collections.defaultdict(float))
for r in rows:
    k=(r['arm'],r['cls'])
    a=agg[k];a['n']+=1;a['deaths']+=r['deaths'];a['pots']+=r['pots'];a['inv']+=r['invn'];a['div']+=r['div'];a['mins']+=r['mins']
    a['reach20']+=r['t20'] is not None;a['t20sum']+=r['t20'] or 0
    for n,c in r['inv'].items(): a['inv:'+n]+=c
for k in sorted(agg): print(k,{x:int(y) for x,y in agg[k].items()})
