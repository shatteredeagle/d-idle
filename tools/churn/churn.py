#!/usr/bin/env python3
"""Standing churn panel (card dtbaseline): one pass over bot.log(.zst) files, offline, read-only.

Promoted from the R4 waste scanner of the 2027-01-02 decision-tree review; it replaces
internal/churnmetric (which sees about 5% of town entries). Stdlib only.

  python3 -I tools/churn/churn.py [--json] [--group NAME] LOG [LOG...]   # bot.log or bot.log.zst (needs zstdcat)
  python3 -I tools/churn/churn.py --selftest

Per arm (one log) and pooled per group it prints: town entries per game minute, game minutes
in town by emitter, share of entries followed by another entry before a kill (all, and guard),
zero-spend share, belt (healing potions) at the guard decision, deaths per 100 game minutes and
deaths by gate. A game minute is one "minute" log line. Tags: the counts are V for the log they
read; the causal reading of any number is U.
"""
import sys, json, bisect, subprocess, collections, re, os

TOWN = {1, 40, 75, 103, 109}

def scan(path):
    if path.endswith(".zst"):
        p = subprocess.Popen(['zstdcat', path], stdout=subprocess.PIPE, text=True, errors='replace')
        lines = p.stdout
    else:
        lines = open(path, errors="replace")
    _tre = re.compile(r'"time":"[^T]*T(\d\d):(\d\d):(\d\d(?:\.\d+)?)')
    day = [0, None]  # day offset, last seconds-of-day: the log time has no date in the regex, unwrap midnight
    def T(l):
        m = _tre.search(l, 0, 80)
        if not m: return None
        v = int(m.group(1))*3600+int(m.group(2))*60+float(m.group(3))
        if day[1] is not None and v < day[1] - 43200: day[0] += 86400
        day[1] = v
        return v + day[0]

    NOISY = {'journal','killtime','combat kill','input path','step refused','status','state','combat combat fight start','combat fight.tick','combat obs dps','inv-tp-dump','area summary','worn at zone entry','loot: clicked','arrival','combat ignoring target','combat requeue target','combat evidence','minute','last line repeated'}
    def msgof(l):
        i = l.find('"msg":"')
        if i < 0: return None
        j = l.find('"', i+7)
        return l[i+7:j]

    minutes = []  # (t, area, rstate, step, deaths, gold, potionsUsed, clvl, xp, lifeLost)
    kt = collections.Counter(); ktn = collections.Counter()
    ktstate = collections.defaultdict(lambda: [0, 0.0, 0.0, 0.0, 0.0])
    entries = []  # dict per town visit
    cur = None
    lastdec = None   # last guard safety decision
    decs = collections.Counter()
    decs_area = collections.Counter()
    ring = collections.deque(maxlen=14)
    deaths = []
    merc = collections.Counter(); merc_t = {'died': [], 'revived': []}; merc_price = 0
    merc_events = []
    potion_drank = collections.Counter(); combat_potion = collections.Counter(); notdrink = collections.Counter()
    reflex = collections.Counter()
    bought = collections.Counter(); bought_gold = collections.Counter()
    boss = []
    misc = collections.Counter()
    kills = []  # times of combat kill
    zone_in = []  # (t, area, heal)
    lastmerc = None
    firstT = lastT = None
    pending_death = None
    notdrink_recent = collections.deque(maxlen=40)
    dec_recent = collections.deque(maxlen=40)
    cl = 0
    for l in lines:
        if not l or l[0] != '{': continue
        m = msgof(l)
        if m is None: continue
        t = T(l)
        if t is not None:
            if firstT is None: firstT = t
            lastT = t
        if m == 'minute':
            d = json.loads(l)
            minutes.append((t, d.get('area'), d.get('rstate'), d.get('step',''), d.get('deaths'), d.get('gold'), d.get('potionsUsed'), d.get('clvl'), d.get('xp'), d.get('lifeLost')))
            continue
        if m == 'killtime':
            d = json.loads(l)
            st = d.get('state','?')
            s = ktstate[st]; s[0]+=1; s[1]+=d.get('total',0); s[2]+=d.get('walk',0); s[3]+=d.get('cast',0); s[4]+=d.get('wait',0)
            continue
        if m == 'combat kill':
            kills.append(t)
            if pending_death is not None and pending_death.get('kill_t') is None:
                pending_death['kill_t'] = t
            if cur is not None and cur.get('kill_t') is None and cur.get('closed'):
                cur['kill_t'] = t
            continue
        if m in NOISY or m.startswith('nav.trace') or m.startswith('d2dworld') or m.startswith('nav'):
            continue
        # interesting lines
        if m == 'town entry':
            d = json.loads(l)
            if cur is not None and not cur.get('closed'):
                cur['closed'] = True; cur['t_out'] = t; cur['interrupted'] = True
            cur = dict(t=t, emitter=d.get('emitter'), cause=d.get('cause'), frm=d.get('from'), area=d.get('area'), spent_shop=0, spent_repair=0, revive=0, heal_in=None, heal_out=None, life_pct=None, dec_heal=None, bought={}, reason=None, closed=False, kill_t=None)
            if lastdec and t is not None and lastdec['t'] is not None and t - lastdec['t'] < 15 and d.get('emitter') == 'guard':
                cur['life_pct'] = lastdec['pct']; cur['dec_heal'] = lastdec['heal']; cur['dec_area'] = lastdec['area']
            entries.append(cur)
            ring.append((t, m, '%s/%s from %s' % (d.get('emitter'), d.get('cause'), d.get('from'))))
            continue
        if m == 'zone entry':
            d = json.loads(l)
            a = d.get('area'); heal = d.get('heal')
            zone_in.append((t, a, heal))
            if cur is not None:
                if not cur['closed']:
                    if a in TOWN:
                        if cur['heal_in'] is None: cur['heal_in'] = heal
                    else:
                        cur['closed'] = True; cur['t_out'] = t; cur['heal_out'] = heal; cur['out_area'] = a
            continue
        if m == 'safety decision':
            d = json.loads(l)
            em = d.get('emitter'); act = d.get('action')
            decs[(em, act, d.get('cause'))] += 1
            if act == 'town-portal':
                mx = d.get('maxLife') or 1
                lastdec = dict(t=t, pct=round(100*d.get('life',0)/mx), heal=d.get('heal'), area=d.get('area'), rule=d.get('cause'))
                decs_area[d.get('area')] += 1
            dec_recent.append((t, act, em, d.get('cause'), d.get('life'), d.get('maxLife'), d.get('heal')))
            ring.append((t, m, '%s %s life %s/%s heal %s area %s' % (act, em, d.get('life'), d.get('maxLife'), d.get('heal'), d.get('area'))))
            continue
        if m == 'shop: visit':
            d = json.loads(l)
            if cur is not None and not cur['closed']:
                cur['spent_shop'] += d.get('spent', 0) or 0
                for k, v in (d.get('bought') or {}).items():
                    cur['bought'][k] = cur['bought'].get(k, 0) + v
            continue
        if m == 'shop: bought':
            d = json.loads(l)
            bought[d.get('item')] += 1; bought_gold[d.get('item')] += d.get('price', 0) or 0
            continue
        if m == 'town budget':
            d = json.loads(l)
            bc = d.get('byChore') or {}
            if cur is not None and not cur['closed']:
                cur['spent_repair'] += -bc.get('repair', 0) if bc.get('repair', 0) < 0 else 0
                cur['budget_shop'] = cur.get('budget_shop', 0) + (-bc.get('shop', 0) if bc.get('shop', 0) < 0 else 0)
                cur['sold'] = cur.get('sold', 0) + (bc.get('sell', 0) or 0)
            continue
        if m == 'trip budget: trip done':
            d = json.loads(l)
            if cur is not None and not cur['closed']:
                cur['reason'] = d.get('reason'); cur['emergency'] = d.get('emergency')
            continue
        if m.startswith('merc: revived'):
            merc['revived'] += 1
            pm = re.search(r'price=(\d+)', m); pr = int(pm.group(1)) if pm else 0
            merc_price += pr; merc_t['revived'].append(t)
            if cur is not None and not cur['closed']: cur['revive'] += pr
            continue
        if m == 'merc: died':
            merc['died'] += 1; merc_t['died'].append(t)
            ring.append((t, m, '')); continue
        if m.startswith('merc: revive skipped'):
            k = 'skipped (gold)' if '(gold)' in m else ('skipped (died again soon)' if 'died again' in m else 'skipped other')
            merc[k] += 1; continue
        if m.startswith('merc: down in a crowd, leaving'):
            merc['down-leave'] += 1; ring.append((t, m, '')); continue
        if m.startswith('merc: down in a crowd, not leaving'):
            merc['down-notleaving'] += 1; continue
        if m.startswith('merc: seen'):
            lastmerc = m; continue
        if m.startswith('zone revive: merc_left_dead'):
            merc['zone-revive-left-dead'] += 1; continue
        if m == 'potion: drank':
            d = json.loads(l)
            potion_drank[(d.get('kind'), d.get('rule'), d.get('source'), d.get('from'))] += 1; continue
        if m == 'combat potion':
            d = json.loads(l)
            combat_potion[(d.get('kind'), d.get('emitter'), d.get('cause'))] += 1
            ring.append((t, m, '%s %s/%s life %s' % (d.get('kind'), d.get('emitter'), d.get('cause'), d.get('life')))); continue
        if m.startswith('potion: not drinking'):
            d = json.loads(l) if False else None
            why = 'no healing potion in belt' if 'no healing potion' in m else ('cooldown' if 'cooldown' in m else 'other')
            notdrink[why] += 1; notdrink_recent.append((t, why, m[:110]))
            ring.append((t, m[:80], '')); continue
        if m.startswith('guard: reflex drank'):
            st = re.search(r'state=(\w+)', m); reflex[st.group(1) if st else '?'] += 1; continue
        if m == 'character died':
            d = json.loads(l)
            # preceding evidence
            pre = [x for x in ring if x[0] is not None and t is not None and t - x[0] < 40]
            nd = [x for x in notdrink_recent if t - x[0] < 20]
            dr = [x for x in dec_recent if t - x[0] < 40]
            dd = dict(t=t, area=d.get('area'), killer=d.get('killer'), life_trail=d.get('lifeTrail10s'), heal=d.get('heal'), beltHP=d.get('beltHP'), packHP=d.get('packHP'), potions60s=d.get('potions60s'), tome=d.get('tome'), corpse=d.get('corpseValue'), merc=lastmerc, nd=collections.Counter(x[1] for x in nd), dec=[(round(t-x[0],1),)+x[1:] for x in dr][-4:], pre=[(round(t-x[0],1), x[1], x[2]) for x in pre][-10:], kill_t=None)
            deaths.append(dd); pending_death = dd
            continue
        if m == 'boss run':
            d = json.loads(l)
            boss.append((t, d.get('boss'), d.get('killed'), d.get('elapsed'), d.get('cause'), d.get('detail'), d.get('err')))
            continue
        if m.startswith('corpse: recovered'): misc['corpse recovered'] += 1; continue
        if m.startswith('corpse: abandoned'): misc['corpse abandoned'] += 1; continue
        if m.startswith('combat early portal skipped'):
            d = json.loads(l); misc['early portal skipped ' + str(d.get('gate'))] += 1
            ring.append((t, m, 'gate=%s life=%s' % (d.get('gate'), d.get('life')))); continue
        if m.startswith('no town portal: taking the waypoint'): misc['no portal: waypoint to town'] += 1; ring.append((t, m, '')); continue
        if m.startswith('d2d town: no portal opened'): misc['d2d town: no portal opened'] += 1; continue
        if m.startswith('d2d town portal: no portal source'): misc['no portal source'] += 1; continue
        if m.startswith('town loop: 3 arrivals'): misc['povchurn latch'] += 1; continue
        if m.startswith('invariant '):
            misc[m.split(':')[0][:40] if m.startswith('invariant:') else m[:40]] += 1; continue
        if m.startswith('back to field:'): misc[m[:70]] += 1; continue
        if m.startswith('town chore failed'): misc['town chore failed'] += 1; continue
        if m.startswith('town: leaving without healing'): misc['town: leaving without healing potion'] += 1; continue
        if m.startswith('recovery: kit gate on'): misc['kit gate on'] += 1; continue
        if m == 'act gate unmet: the board holds the boss back': misc['act gate unmet'] += 1; continue
        if m.startswith('arrival bounce'): misc['arrival bounce'] += 1; continue
        if m.startswith('town: no withdrawal'): misc['no withdrawal (stash 0)'] += 1; continue
        if m.startswith('town: portal source still empty'): misc['portal source empty after restock'] += 1; continue
        if m.startswith('quest board: hold needs_gold_farm'): misc['quest hold needs_gold_farm'] += 1; continue

    # ---- derive
    mt = [x[0] for x in minutes]
    def gm(t):
        if t is None or not mt: return None
        i = bisect.bisect_left(mt, t)
        if i <= 0: return 0.0
        if i >= len(mt): return float(len(mt))
        dt = mt[i] - mt[i-1]
        return i - 1 + ((t - mt[i-1]) / dt if dt > 0 else 0)

    out = {'file': path, 'first_t': firstT, 'last_t': lastT, 'game_min': len(minutes)}
    # minutes by state and area class
    by_r = collections.Counter(); by_area = collections.Counter(); by_step = collections.Counter(); xp_area = collections.Counter()
    prev_xp = None
    for i, (t, a, rs, st, dth, gold, pu, clvl, xp, ll) in enumerate(minutes):
        by_r[rs] += 1; by_area[a] += 1
        by_step[re.sub(r'\d+', 'N', (st or '').split(' in ')[0].split('(')[0])[:40]] += 1
        if prev_xp is not None and xp is not None: xp_area[a] += max(0, xp - prev_xp)
        prev_xp = xp
    out['minutes_by_rstate'] = by_r.most_common()
    out['minutes_in_town_area'] = sum(v for k, v in by_area.items() if k in TOWN)
    out['minutes_by_area'] = by_area.most_common(12)
    out['xp_by_area'] = xp_area.most_common(8)
    out['minutes_by_step'] = by_step.most_common(14)
    out['last_minute'] = minutes[-1] if minutes else None
    out['killtime'] = {k: dict(n=v[0], total_s=round(v[1]), walk_s=round(v[2]), cast_s=round(v[3]), wait_s=round(v[4])) for k, v in ktstate.items()}

    # visits
    ev = collections.defaultdict(lambda: dict(n=0, gm_town=0.0, gm_away=0.0, spent=0, zero_spent=0, belt_full_zero=0, heal_in=[], heal_out=[], revive=0, life=[], nokill=0))
    def cls(e): return '%s/%s' % (e['emitter'], e['cause'])
    for e in entries:
        c = ev[cls(e)]
        c['n'] += 1
        sp = e['spent_shop'] + e['spent_repair'] + e['revive']
        e['spent'] = sp
        c['spent'] += sp; c['revive'] += e['revive']
        if sp == 0: c['zero_spent'] += 1
        if e['heal_in'] is not None: c['heal_in'].append(e['heal_in'])
        if e['heal_out'] is not None: c['heal_out'].append(e['heal_out'])
        if e['life_pct'] is not None: c['life'].append(e['life_pct'])
        hi = e['heal_in'] if e['heal_in'] is not None else e['dec_heal']
        if sp == 0 and hi is not None and hi >= 8: c['belt_full_zero'] += 1
        if e.get('t_out') is not None:
            c['gm_town'] += gm(e['t_out']) - gm(e['t'])
        if e.get('kill_t') is not None:
            c['gm_away'] += gm(e['kill_t']) - gm(e['t'])
        else:
            c['nokill'] += 1
    def med(x):
        x = sorted(x); return x[len(x)//2] if x else None
    res = {}
    for k, c in sorted(ev.items(), key=lambda kv: -kv[1]['n']):
        res[k] = dict(n=c['n'], gm_in_town=round(c['gm_town'], 1), gm_entry_to_first_kill=round(c['gm_away'], 1), no_kill_after=c['nokill'], gold_spent=c['spent'], revive_gold=c['revive'], zero_spent=c['zero_spent'], zero_spent_and_belt_ge8=c['belt_full_zero'], med_belt_in=med(c['heal_in']), med_belt_out=med(c['heal_out']), med_life_pct_at_decision=med(c['life']))
    out['visits'] = res
    out['entries_total'] = len(entries)
    out['entries_zero_spent'] = sum(1 for e in entries if e['spent'] == 0)
    out['entries_zero_spent_belt8'] = sum(1 for e in entries if e['spent'] == 0 and (e['heal_in'] if e['heal_in'] is not None else (e['dec_heal'] or 0)) >= 8)
    out['trip_reasons'] = collections.Counter((e['reason'] or '-') for e in entries).most_common(14)
    # first-kill gap over all entries (game minutes from entry to first kill)
    out['gm_entry_to_first_kill_total'] = round(sum(gm(e['kill_t']) - gm(e['t']) for e in entries if e.get('kill_t')), 1)
    out['gm_in_town_total'] = round(sum(gm(e['t_out']) - gm(e['t']) for e in entries if e.get('t_out')), 1)
    out['gold_bought'] = {k: (bought[k], bought_gold[k]) for k in bought}
    out['safety_decisions'] = [(list(k), v) for k, v in decs.most_common(14)]
    out['guard_portal_area'] = decs_area.most_common(10)
    out['merc'] = dict(merc); out['merc_revive_gold'] = merc_price
    # merc revive->death interval in game min
    iv = []
    for r in merc_t['revived']:
        nxt = [d for d in merc_t['died'] if d > r]
        if nxt and r is not None: iv.append(gm(nxt[0]) - gm(r))
    out['merc_revive_to_death_gm_median'] = round(med(iv), 2) if iv else None
    out['potion_drank'] = [(list(k), v) for k, v in potion_drank.most_common(10)]
    out['combat_potion'] = [(list(k), v) for k, v in combat_potion.most_common(10)]
    out['notdrink'] = dict(notdrink); out['reflex_by_state'] = dict(reflex)
    out['misc'] = misc.most_common(30)
    out['boss_runs'] = boss
    # deaths
    for dd in deaths:
        dd['gm'] = gm(dd['t'])
        if dd.get('kill_t'): dd['gm_to_first_kill'] = round(gm(dd['kill_t']) - gm(dd['t']), 1)
        dd['nd'] = dict(dd['nd'])
    out['deaths'] = deaths
    out['kills'] = len(kills)
    # ---- panel metrics
    ks = sorted(x for x in kills if x is not None)
    def next_kill(t):
        i = bisect.bisect_right(ks, t)
        return ks[i] if i < len(ks) else None
    pm = dict(entries=len(entries), game_min=len(minutes))
    pm['entries_per_gm'] = round(len(entries) / len(minutes), 3) if minutes else None
    gm_by_emitter = collections.Counter(); n_by_emitter = collections.Counter()
    fol = collections.Counter(); den = collections.Counter()
    zero = collections.Counter(); gbelt = []
    for i, e in enumerate(entries):
        em = e['emitter'] or '?'
        n_by_emitter[em] += 1
        if e.get('t_out') is not None and e['t'] is not None:
            gm_by_emitter[em] += gm(e['t_out']) - gm(e['t'])
        nk = next_kill(e['t']) if e['t'] is not None else None
        nxt = entries[i+1]['t'] if i + 1 < len(entries) else None
        followed = nxt is not None and (nk is None or nxt < nk)
        for key in ('all', em):
            den[key] += 1
            if followed: fol[key] += 1
            if e['spent'] == 0: zero[key] += 1
        if em == 'guard' and e.get('dec_heal') is not None: gbelt.append(e['dec_heal'])
    pm['gm_in_town_by_emitter'] = {k: round(v, 1) for k, v in gm_by_emitter.most_common()}
    pm['entries_by_emitter'] = dict(n_by_emitter.most_common())
    pm['followed_by_entry_before_kill'] = {k: [fol[k], den[k]] for k in den}
    pm['zero_spend'] = {k: [zero[k], den[k]] for k in den}
    pm['guard_belt_at_decision'] = dict(n=len(gbelt), zero=sum(1 for b in gbelt if b == 0), full8=sum(1 for b in gbelt if b >= 8), median=med(gbelt))
    gates = collections.Counter()
    for dd in deaths:
        g = 'none'
        for (_, m, extra) in dd['pre'][::-1]:
            if m.startswith('combat early portal skipped'):
                mm = re.search(r'gate=(\S+)', extra); g = mm.group(1) if mm else '?'; break
        gates[g] += 1
    pm['deaths'] = len(deaths)
    pm['deaths_per_100gm'] = round(100 * len(deaths) / len(minutes), 2) if minutes else None
    pm['deaths_by_gate'] = dict(gates.most_common())
    pm['gm_entry_to_first_kill'] = out['gm_entry_to_first_kill_total']
    pm['in_town_gm'] = round(sum(gm_by_emitter.values()), 1)
    pm['in_town_gm_share'] = round(pm['in_town_gm'] / len(minutes), 3) if minutes else None
    out['panel'] = pm
    return out


def pct(a, b):
    return '%d/%d (%.1f%%)' % (a, b, 100.0 * a / b) if b else '0/0'

def pool(panels):
    """Sum the count fields of several arm panels into one group panel."""
    g = dict(entries=0, game_min=0, deaths=0, ek=0.0, gm_town=collections.Counter(), fol=collections.Counter(), den=collections.Counter(),
             zero=collections.Counter(), zden=collections.Counter(), gates=collections.Counter(), belt=dict(n=0, zero=0, full8=0))
    for p in panels:
        g['entries'] += p['entries']; g['game_min'] += p['game_min']; g['deaths'] += p['deaths']; g['ek'] += p['gm_entry_to_first_kill']
        g['gm_town'].update(p['gm_in_town_by_emitter'])
        for k, (a, b) in p['followed_by_entry_before_kill'].items(): g['fol'][k] += a; g['den'][k] += b
        for k, (a, b) in p['zero_spend'].items(): g['zero'][k] += a; g['zden'][k] += b
        g['gates'].update(p['deaths_by_gate'])
        for k in g['belt']: g['belt'][k] += p['guard_belt_at_decision'][k]
    return g

def fmt_row(label, entries, gmn, gm_town, fol, den, zero, zden, belt, deaths, gates, ek):
    tot = sum(gm_town.values())
    lines = ['%-14s entries %d over %d gm = %.3f/gm; in town %.0f gm (%.1f%% of gm), entry to first kill %.1f%% of gm, by emitter %s' % (
        label, entries, gmn, entries / gmn if gmn else 0, tot, 100 * tot / gmn if gmn else 0, 100 * ek / gmn if gmn else 0,
        ', '.join('%s %.0f' % kv for kv in sorted(gm_town.items(), key=lambda kv: -kv[1])) or '-')]
    lines.append('%-14s followed by an entry before a kill: all %s, guard %s; zero-spend: all %s, guard %s' % (
        '', pct(fol['all'], den['all']), pct(fol['guard'], den['guard']), pct(zero['all'], zden['all']), pct(zero['guard'], zden['guard'])))
    lines.append('%-14s guard belt at decision: n %d, belt 0 %s, belt>=8 %d; deaths %d (%.2f per 100 gm), by gate %s' % (
        '', belt['n'], pct(belt['zero'], belt['n']), belt['full8'], deaths, 100.0 * deaths / gmn if gmn else 0, dict(gates)))
    return lines

def arm_label(path):
    m = re.search(r'_(\d+)\.bot\.log', os.path.basename(path))
    return 'seed ' + m.group(1) if m else os.path.basename(path)[:14]

def panel_text(groups):
    out = []
    for name, arms in groups.items():
        out.append('== %s (%d arms)' % (name, len(arms)))
        for path, p in arms:
            out += fmt_row(arm_label(path), p['entries'], p['game_min'], collections.Counter(p['gm_in_town_by_emitter']),
                           collections.Counter({k: v[0] for k, v in p['followed_by_entry_before_kill'].items()}),
                           collections.Counter({k: v[1] for k, v in p['followed_by_entry_before_kill'].items()}),
                           collections.Counter({k: v[0] for k, v in p['zero_spend'].items()}),
                           collections.Counter({k: v[1] for k, v in p['zero_spend'].items()}),
                           p['guard_belt_at_decision'], p['deaths'], p['deaths_by_gate'], p['gm_entry_to_first_kill'])
        g = pool([p for _, p in arms])
        out += fmt_row('POOLED', g['entries'], g['game_min'], g['gm_town'], g['fol'], g['den'], g['zero'], g['zden'], g['belt'], g['deaths'], g['gates'], g['ek'])
        rates = [p['entries_per_gm'] for _, p in arms if p['entries_per_gm'] is not None]
        if rates: out.append('%-14s entries per gm per arm: min %.3f max %.3f' % ('', min(rates), max(rates)))
    return '\n'.join(out)

def selftest():
    here = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'testdata', 'synthetic.bot.log')
    p = scan(here)['panel']
    want = dict(entries=4, game_min=5, deaths=1)
    for k, v in want.items():
        assert p[k] == v, (k, p[k], v)
    assert p['followed_by_entry_before_kill']['all'] == [2, 4], p['followed_by_entry_before_kill']
    assert p['followed_by_entry_before_kill']['guard'] == [2, 3], p['followed_by_entry_before_kill']
    assert p['zero_spend']['all'] == [3, 4], p['zero_spend']
    assert p['guard_belt_at_decision'] == dict(n=2, zero=1, full8=1, median=8), p['guard_belt_at_decision']
    assert p['deaths_by_gate'] == {'staged': 1}, p['deaths_by_gate']
    assert p['gm_in_town_by_emitter'].get('guard', 0) > 0, p['gm_in_town_by_emitter']
    print('selftest ok')

def main(argv):
    if argv == ['--selftest']:
        return selftest()
    as_json = '--json' in argv
    name = 'group'
    rest = []
    it = iter(argv)
    for a in it:
        if a == '--json': continue
        if a == '--group': name = next(it); continue
        rest.append(a)
    if not rest:
        sys.exit(__doc__)
    arms = [(f, scan(f)) for f in rest]
    if as_json:
        json.dump({f: o for f, o in arms}, sys.stdout, default=str)
        return
    print(panel_text({name: [(f, o['panel']) for f, o in arms]}))

if __name__ == '__main__':
    main(sys.argv[1:])
