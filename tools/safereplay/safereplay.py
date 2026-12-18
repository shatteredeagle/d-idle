#!/usr/bin/env python3 -I
"""safereplay: offline replay of finished bot logs, time left at each safety line.

Streams each *.bot.log line by line (never loads a file), keeps a 30 s ring of
(game clock, life percent) samples and writes one TSV row per death, per
completed portal trip and per cast-guard refusal. Then `--summary` prints the
medians and shares the probe doc quotes.

Game clock = journal "vtMs" (or nav.trace "t"), in ms. It runs much faster than
the wall clock in lab runs, so every time here is game time (tag V: read from the
log lines; the life reading is the journal "hp" field, percent of max life,
logged only while a fight is open, so a gap means no reading).

usage:
  safereplay.py scan OUTDIR LOG [LOG...]
  safereplay.py summary OUTDIR
"""
import collections, os, re, statistics, sys

RING_MS = 30000
CAST_MS = 6000          # bot.portalCastMs + bot.portalWalkMs (3000 + 3000)
TOWNS = {1, 40, 75, 103, 109}
RE_VT = re.compile(r'"(?:vtMs|t)":(\d{4,})')
RE_HP = re.compile(r'"hp":(\d+)')
RE_ACT = re.compile(r'"code":"preempted_by".*?"act":"([a-z-]+)"')
RE_MAXLIFE = re.compile(r'"maxLife":(\d+)')
RE_ZONE = re.compile(r'"msg":"zone entry".*?"area":(\d+).*?"life":"(\d+)/(\d+)"')
RE_REFUSE = re.compile(r'portal cast refused: expected damage (\d+) over [\d.]+ s.*?life=(\d+)%')
RE_FIGHT = re.compile(r'combat fight area=(\d+).*? damage=(\d+) minlife=(\d+).*? sec=(\d+)')
RE_TRAIL5 = re.compile(r'"life5s":(\d+)')
RE_KILLER = re.compile(r'"killer":"([^"]*)"')
RE_AREA = re.compile(r'"area":(\d+)')

def med(xs):
    return statistics.median(xs) if xs else float('nan')

def last_above(ring, thr, now):
    """seconds from the last reading above thr to now (None if none in the ring)."""
    for vt, hp in reversed(ring):
        if hp > thr:
            return (now - vt) / 1000.0
    return None

def scan(path, arm, out):
    ring = collections.deque()      # (vt, hp)
    acts = collections.deque()      # (vt, act, hp)
    refusals = collections.deque()  # vt of every cast-guard refusal
    pend_ref = []                   # [vt, N, hp_at, maxlife, resolved]
    last_taken = -10**9
    last_vt = 0
    maxlife = 0
    pending_portal = None           # [vt, hp]
    need_zone_vt = None             # [decision_vt, hp, area]
    run = os.path.basename(path).split('.bot.log')[0].rsplit('_', 1)[-1]
    with open(path, 'r', errors='replace') as fh:
        for line in fh:
            if '"vtMs"' in line or 'nav.trace click' in line:
                m = RE_VT.search(line)
                if m:
                    last_vt = int(m.group(1))
                    if need_zone_vt is not None:
                        d_vt, d_hp, area = need_zone_vt
                        need_zone_vt = None
                        out['trips'].append((arm, run, d_vt, d_hp, area, (last_vt - d_vt) / 1000.0))
                    h = RE_HP.search(line) if '"vtMs"' in line else None
                    if h:
                        hp = int(h.group(1))
                        ring.append((last_vt, hp))
                        while ring and ring[0][0] < last_vt - RING_MS:
                            ring.popleft()
                        while acts and acts[0][0] < last_vt - RING_MS:
                            acts.popleft()
                        while refusals and refusals[0] < last_vt - RING_MS:
                            refusals.popleft()
                        if 'preempted_by' in line:
                            a = RE_ACT.search(line)
                            if a:
                                acts.append((last_vt, a.group(1), hp))
                                if a.group(1) == 'town-portal' and (pending_portal is None or last_vt - pending_portal[0] > 20000):
                                    pending_portal = [last_vt, hp]
                        # resolve guard refusals that have a full 6 s of samples after them
                        for r in pend_ref:
                            if not r[4] and last_vt >= r[0] + 6000:
                                resolve(r, ring, out, arm, run, False)
            if '"msg":"zone entry"' in line:
                z = RE_ZONE.search(line)
                if z:
                    area, ml = int(z.group(1)), int(z.group(3))
                    maxlife = ml
                    if pending_portal is not None and area in TOWNS:
                        if last_vt - pending_portal[0] <= 20000:
                            need_zone_vt = [pending_portal[0], pending_portal[1], area]
                        pending_portal = None
            elif 'portal cast refused' in line:
                r = RE_REFUSE.search(line)
                if r:
                    refusals.append(last_vt)
                    if last_vt - last_taken > 10000 and maxlife:
                        last_taken = last_vt
                        pend_ref.append([last_vt, int(r.group(1)), int(r.group(2)), maxlife, False])
            elif 'combat fight area=' in line:
                f = RE_FIGHT.search(line)
                if f and int(f.group(4)) > 0:
                    out['fights'].append((arm, run, int(f.group(1)), int(f.group(2)), int(f.group(4)), maxlife))
            elif '"msg":"character died"' in line:
                die(line, ring, acts, refusals, pending_portal, last_vt, arm, run, out)
                for r in pend_ref:
                    if not r[4]:
                        resolve(r, ring, out, arm, run, True)
                pend_ref = []
                pending_portal = None
                need_zone_vt = None
            if len(pend_ref) > 64:
                pend_ref = [r for r in pend_ref if not r[4]]

def resolve(r, ring, out, arm, run, died):
    r[4] = True
    vt0, n, hp0, ml, _ = r
    window = [hp for vt, hp in ring if vt0 <= vt <= vt0 + 6000]
    if not window:
        return
    lost_pct = max(0, hp0 - min(window))
    out['refusals'].append((arm, run, n, hp0, ml, lost_pct, lost_pct * ml / 100.0, int(died)))

def die(line, ring, acts, refusals, pending_portal, now, arm, run, out):
    ml = RE_MAXLIFE.search(line)
    ml = int(ml.group(1)) if ml else 0
    k = RE_KILLER.search(line)
    a = RE_AREA.search(line)
    five = [hp for vt, hp in ring if now - vt >= 5000]
    hp5 = five[-1] if five else -1
    loss5 = (hp5 / 100.0 * ml / 5.0) if hp5 >= 0 and ml else float('nan')
    port = [x for x in acts if x[1] == 'town-portal']
    drink = [x for x in acts if x[1].startswith('drink')]
    row = {
        'arm': arm, 'run': run, 'maxlife': ml,
        'killer': (k.group(1) if k else '').replace('\t', ' '),
        'area': a.group(1) if a else '',
        't40': last_above(ring, 40, now), 't25': last_above(ring, 25, now),
        't55': last_above(ring, 55, now),
        'drink_last': (now - drink[-1][0]) / 1000.0 if drink else None,
        'drinks10': sum(1 for x in drink if now - x[0] <= 10000),
        'portal_t': (now - port[-1][0]) / 1000.0 if port else None,
        'portal_hp': port[-1][2] if port else None,
        'refused10': sum(1 for v in refusals if now - v <= 10000),
        'loss5': loss5, 'samples': len(ring),
    }
    out['deaths'].append(row)

def fmt(x):
    if x is None:
        return ''
    if isinstance(x, float):
        return 'nan' if x != x else '%.2f' % x
    return str(x)

def write(out, d):
    os.makedirs(d, exist_ok=True)
    cols = ['arm', 'run', 'maxlife', 'area', 't40', 't25', 't55', 'drink_last', 'drinks10',
            'portal_t', 'portal_hp', 'refused10', 'loss5', 'samples']
    with open(os.path.join(d, 'deaths.tsv'), 'w') as f:
        f.write('\t'.join(cols) + '\n')
        for r in out['deaths']:
            f.write('\t'.join(fmt(r[c]) for c in cols) + '\n')
    with open(os.path.join(d, 'trips.tsv'), 'w') as f:
        f.write('arm\trun\tdecision_vt\thp_at_decision\tzone_area\tcast_to_zone_s\n')
        for t in out['trips']:
            f.write('\t'.join(fmt(x) for x in t) + '\n')
    with open(os.path.join(d, 'refusals.tsv'), 'w') as f:
        f.write('arm\trun\tpredicted\thp_at\tmaxlife\tlost_pct_6s\tlost_pts_6s\tdied\n')
        for t in out['refusals']:
            f.write('\t'.join(fmt(x) for x in t) + '\n')
    with open(os.path.join(d, 'fights.tsv'), 'w') as f:
        f.write('arm\trun\tarea\tdamage\tsec\tmaxlife\n')
        for t in out['fights']:
            f.write('\t'.join(fmt(x) for x in t) + '\n')

def read(d, name):
    with open(os.path.join(d, name)) as f:
        rows = [l.rstrip('\n').split('\t') for l in f]
    h = rows[0]
    return [dict(zip(h, r)) for r in rows[1:]]

def num(v):
    try:
        x = float(v)
        return None if x != x else x
    except (TypeError, ValueError):
        return None

def pct(xs, p):
    xs = sorted(xs)
    return xs[min(len(xs) - 1, int(len(xs) * p))] if xs else float('nan')

def summary(d):
    deaths, trips = read(d, 'deaths.tsv'), read(d, 'trips.tsv')
    refs = read(d, 'refusals.tsv')
    fights = read(d, 'fights.tsv') if os.path.exists(os.path.join(d, 'fights.tsv')) else []
    n = len(deaths)
    print('deaths', n, 'runs', len({(x['arm'], x['run']) for x in deaths}))
    def col(c):
        return [num(x[c]) for x in deaths if num(x[c]) is not None]
    for c, label in [('t55', 'last reading above 55 (drink line)'), ('t40', 'last reading above 40 (early portal)'),
                     ('t25', 'last reading above 25 (chicken)'), ('drink_last', 'last potion decision'),
                     ('portal_t', 'last portal decision')]:
        v = col(c)
        print('%-40s n=%d median %.2f p25 %.2f p75 %.2f' % (label, len(v), med(v), pct(v, .25), pct(v, .75)))
    nolim = {c: sum(1 for x in deaths if num(x[c]) is None) for c in ('t55', 't40', 't25', 'portal_t', 'drink_last')}
    print('no reading/decision in the 30 s ring', nolim)
    cz = [num(x['cast_to_zone_s']) for x in trips if num(x['cast_to_zone_s']) is not None]
    print('portal trips completed', len(cz), 'cast-to-zone median %.2f p25 %.2f p75 %.2f p90 %.2f max %.2f' %
          (med(cz), pct(cz, .25), pct(cz, .75), pct(cz, .9), max(cz) if cz else float('nan')))
    cz_low = [num(x['cast_to_zone_s']) for x in trips if num(x['hp_at_decision']) is not None and num(x['hp_at_decision']) <= 25]
    cz_hi = [num(x['cast_to_zone_s']) for x in trips if num(x['hp_at_decision']) is not None and num(x['hp_at_decision']) > 25]
    print('  decision at <=25%%: n=%d median %.2f; above 25%%: n=%d median %.2f' % (len(cz_low), med(cz_low), len(cz_hi), med(cz_hi)))
    for thr, c in ((6.0, 't40'), (6.0, 't25')):
        v = col(c)
        print('share of deaths (with a reading) with %s < %.1f s: %d of %d = %.1f%%' %
              (c, thr, sum(1 for t in v if t < thr), len(v), 100.0 * sum(1 for t in v if t < thr) / len(v) if v else 0))
    mc = med(cz)
    for c in ('t40', 't25'):
        v = col(c)
        print('share with %s < measured median cast-to-zone (%.2f s): %d of %d = %.1f%%' %
              (c, mc, sum(1 for t in v if t < mc), len(v), 100.0 * sum(1 for t in v if t < mc) / len(v) if v else 0))
    withp = [x for x in deaths if num(x['portal_t']) is not None]
    print('deaths with a portal decision in the last 30 s', len(withp), 'median hp at decision', med([num(x['portal_hp']) for x in withp]))
    pt = [num(x['portal_t']) for x in withp]
    print('  portal decision less than measured median cast-to-zone (%.2f s) before death: %d of %d' % (mc, sum(1 for t in pt if t < mc), len(pt)))
    print('  portal decision at or under 25%%: %d of %d; above 40%%: %d' % (
        sum(1 for x in withp if num(x['portal_hp']) <= 25), len(withp), sum(1 for x in withp if num(x['portal_hp']) > 40)))
    nodec = [x for x in deaths if num(x['portal_t']) is None]
    print('  deaths with no portal decision in the last 30 s: %d, with t40 median %.2f s' % (len(nodec), med([num(x['t40']) for x in nodec if num(x['t40']) is not None])))
    l5 = col('loss5')
    print('life lost per second over the 5 s before death (points): median %.1f p25 %.1f p75 %.1f' % (med(l5), pct(l5, .25), pct(l5, .75)))
    ml = col('maxlife')
    print('max life at death: median %.0f' % med(ml))
    # predicted vs observed
    rr = [x for x in refs if num(x['lost_pts_6s']) is not None]
    pr = [num(x['predicted']) for x in rr]
    ob = [num(x['lost_pts_6s']) for x in rr]
    print('guard refusals (first per 10 s): n', len(rr), 'predicted median %.0f, observed 6 s loss median %.1f points' % (med(pr), med(ob)))
    ratios = [p / o for p, o in zip(pr, ob) if o >= 1]
    print('  predicted/observed (observed>=1): n %d median %.1f p25 %.1f p75 %.1f' % (len(ratios), med(ratios), pct(ratios, .25), pct(ratios, .75)))
    over = sum(1 for p, x in zip(pr, rr) if p >= 0.5 * num(x['maxlife']) * num(x['hp_at']) / 100.0)
    print('  refusals where the prediction >= half of current life:', over, 'of', len(rr))
    print('  of those followed by death in the window:', sum(1 for x in rr if x['died'] == '1'))
    fr = []
    for x in fights:
        s, dmg = num(x['sec']), num(x['damage'])
        if s and dmg:
            fr.append(dmg / s)
    if fights:
      print('fights', len(fights), 'damage per second per fight with damage (points): median %.1f p75 %.1f p90 %.1f' % (med(fr), pct(fr, .75), pct(fr, .9)))

def main(argv):
    if len(argv) >= 3 and argv[1] == 'summary':
        summary(argv[2])
        return 0
    if len(argv) >= 4 and argv[1] == 'scan':
        out = {'deaths': [], 'trips': [], 'refusals': [], 'fights': []}
        for p in argv[3:]:
            arm = p.split('/')
            arm = next((s for s in arm if re.fullmatch(r'G[A-Z]+\d*', s)), 'x')
            scan(p, arm, out)
            print('scanned', arm, os.path.basename(p), len(out['deaths']), 'deaths so far', file=sys.stderr)
        write(out, argv[2])
        return 0
    print(__doc__)
    return 2

if __name__ == '__main__':
    sys.exit(main(sys.argv))
