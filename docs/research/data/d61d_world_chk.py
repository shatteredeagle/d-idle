import sys,collections
for fn in sys.argv[1:]:
    st={}; n=bad=hits=blk=swings=0; ev=collections.Counter()
    for l in open(fn):
        w=l.split()
        if not w: continue
        if w[0]=='row': hdr=l.strip()
        if w[0]=='USE': st[w[2]]={'landed':False,'k':0}; swings+= w[8]=='156'
        if w[0]=='FH':
            s=st.setdefault(w[2],{'landed':False,'k':0}); d=dict(zip(w[1::2],w[2::2]))
            a1,s1,used=int(d['a1']),int(d['s1']),int(d['used']); bonus=None
            exp_a1 = not s['landed']
            if int(d['landed'])!=int(s['landed']): bad+=1
            # used = base + bonus, same bonus each roll: compare the base it chose
            base=a1 if exp_a1 else s1
            s.setdefault('bonus', used-base)
            if used-base!=s['bonus'] or used-(s1 if exp_a1 else a1)==s['bonus'] and a1!=s1: bad+=1; print('BAD',l.strip())
            if d['hit']=='1': s['landed']=True; hits+=1
            blk+=d['blocked']=='1'; n+=1; ev[s['k']]+=1; s['k']+=1
    print(fn, hdr, 'fire-hit casts',swings,'strikes',n,'by roll',dict(ev),'hits',hits,'blocked',blk,'violations',bad)
