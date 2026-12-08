// The Plan page's pieces (card uiplanpage, replaces the Build cards of card buildcards): pure DOM builders, so a node test can look at
// them. The road (done, you are here, next, ahead, milestones), the attribute row, the plan list with its folded community orders, the one
// Auto-spend switch, and the plan confirm sheet. No stars, pros or cons (owner decision 2026-12-08). Text goes through textContent only.
// Classic script: window.dBuildCards, or module.exports for node.
(function (g) {
  'use strict';

  function mk(doc, tag, cls, text) {
    const e = doc.createElement(tag);
    if (cls) e.className = cls;
    if (text !== undefined) e.textContent = text;
    return e;
  }
  const num = (n) => String(n).replace(/\B(?=(\d{3})+(?!\d))/g, ',');
  // "Around level 12 the hero is hitting hard" -> "The hero is hitting hard" (the level sits in its own label)
  const see = (t) => String(t).replace(/^(Around|By) level \d+ /, '').replace(/^./, (c) => c.toUpperCase());
  const what = (r) => (r.skills || []).concat(r.stats || []).join(', ');

  // Plain words for a plan that is newer and less proven; the table id never shows as text.
  const NEWER = 'Newer plan, less tested: skills it has not proven yet are saved for you to spend by hand.';

  // The road: past steps folded, the current step marked, the next few open, the rest folded, the end of the table and what follows.
  // road = GET /api/hero/build "road"; facts = the plan's /api/plans facts (or null): its "You will see" lines at 12, 18 and 30 become
  // milestones on the road. o.open = how many entries stay open after the first undone one (default 6).
  function roadNode(doc, road, facts, o) {
    o = o || {};
    const box = mk(doc, 'div', 'pr');
    const rows = (road && road.road) || [];
    if (!rows.length) {
      box.append(mk(doc, 'p', 'd-hint pr-empty', 'No plan is chosen, so there is no road yet. Pick a plan below and every level of it appears here.'));
      return box;
    }
    const level = (road.meter && road.meter.level) || 0;
    const items = rows.map((r, i) => ({ clvl: r.clvl, kind: 'row', state: r.state, text: what(r), i }));
    for (const m of (facts && facts.youWillSee) || []) items.push({ clvl: m.clvl, kind: 'milestone', state: m.clvl <= level ? 'done' : 'ahead', text: see(m.text), i: 1e6 + m.clvl });
    items.sort((a, b) => a.clvl - b.clvl || a.i - b.i);
    let at = items.findIndex((x) => x.kind === 'row' && (x.state === 'current' || x.state === 'held'));
    if (at < 0) at = items.findIndex((x) => x.kind === 'row' && x.state === 'ahead');
    if (at < 0) at = items.length;
    const opened = items.slice(at, at + (o.open || 6)), later = items.slice(at + (o.open || 6)), past = items.slice(0, at);
    const li = (x, isNext) => {
      const e = mk(doc, 'li', 'pr-row');
      e.dataset.state = x.state;
      e.dataset.kind = x.kind;
      if (isNext) e.dataset.next = '1';
      e.append(mk(doc, 'span', 'pr-lv', 'Level ' + x.clvl), mk(doc, 'span', 'pr-what', x.text));
      const tag = x.kind === 'milestone' ? 'You will see' : x.state === 'held' ? 'Held' : isNext && x.state === 'current' ? 'You are here' : isNext ? 'Next' : x.state === 'done' ? 'Done' : '';
      if (tag) e.append(mk(doc, 'span', 'pr-tag', tag));
      return e;
    };
    const list = (xs, firstIsNext) => { const ol = mk(doc, 'ol', 'pr-list'); xs.forEach((x, k) => ol.append(li(x, firstIsNext && k === 0 && x.kind === 'row'))); return ol; };
    const fold = (cls, text, xs) => {
      const d = mk(doc, 'details', 'pr-fold ' + cls);
      d.append(mk(doc, 'summary', 'pr-sum', text), list(xs, false));
      return d;
    };
    const lo = (xs) => xs.length ? xs[0].clvl + (xs[xs.length - 1].clvl !== xs[0].clvl ? ' to ' + xs[xs.length - 1].clvl : '') : '';
    const count = (xs) => xs.filter((x) => x.kind === 'row').length;
    if (past.length) box.append(fold('pr-past', 'Done: level ' + lo(past) + ' (' + count(past) + (count(past) === 1 ? ' step' : ' steps') + ')', past));
    if (opened.length) {
      // the first row at or after "at" is the highlighted one; milestones are never marked as the next point
      const first = opened.findIndex((x) => x.kind === 'row');
      const ol = mk(doc, 'ol', 'pr-list');
      opened.forEach((x, k) => ol.append(li(x, k === first)));
      box.append(ol);
    } else {
      box.append(mk(doc, 'p', 'd-hint pr-alldone', 'Every step of this plan is done.'));
    }
    if (later.length) box.append(fold('pr-later', count(later) + ' more ' + (count(later) === 1 ? 'step' : 'steps') + ', level ' + lo(later), later));
    const last = rows[rows.length - 1].clvl;
    const goes = facts && facts.continuesTo ? 'The plan goes on to level ' + facts.continuesTo + ' by itself.' : 'The list ends at level ' + last + '.';
    box.append(mk(doc, 'p', 'd-hint pr-end', goes));
    if (road.handoff && road.handoff.label) box.append(mk(doc, 'p', 'd-hint pr-handoff', road.handoff.label));
    return box;
  }

  // The attributes as one row. o.byHand = show the plus buttons (only when the player spends by hand); o.onAdd(key, button).
  function attrsNode(doc, sheet, o) {
    o = o || {};
    const ul = mk(doc, 'ul', 'pa-row');
    for (const r of (sheet && sheet.stats) || []) {
      const li = mk(doc, 'li', 'pa-stat');
      li.dataset.stat = r.key;
      li.append(mk(doc, 'span', 'pa-name', r.name), mk(doc, 'b', 'pa-now', String(r.now)));
      if (o.byHand && sheet.enabled && r.canAdd) {
        const b = mk(doc, 'button', 'd-btn pa-plus', '+');
        b.type = 'button';
        b.setAttribute('aria-label', 'Add one point to ' + r.name);
        b.addEventListener('click', () => { if (o.onAdd) o.onAdd(r.key, b); });
        li.append(b);
      }
      ul.append(li);
    }
    return ul;
  }

  function chip(doc, text) { return mk(doc, 'span', 'd-chip pl-chip', text); }

  // One plan of the list: names, one sentence each, chips with its facts, "Look" with the You will see lines, and Choose.
  function planItem(doc, p, o) {
    const f = p.facts || {};
    const li = mk(doc, 'li', 'pl-item');
    li.dataset.plan = p.id;
    li.dataset.group = p.group || 'vetted';
    const current = !!o.current && p.name === o.current;
    if (current) li.dataset.current = '1';
    li.append(mk(doc, 'h3', 'pl-name', p.group === 'community' ? p.name : (f.shortName || p.name)));
    if (current) li.append(mk(doc, 'p', 'pl-now', 'This is your plan.'));
    const sentence = p.group === 'community' ? p.description : (f.playsLike || f.sentence || p.identity);
    if (sentence) li.append(mk(doc, 'p', 'pl-sentence', sentence));
    const chips = mk(doc, 'p', 'pl-chips');
    if (f.fromLevel && f.toLevel) chips.append(chip(doc, 'Levels ' + f.fromLevel + ' to ' + f.toLevel));
    if (f.continuesTo) chips.append(chip(doc, 'Goes on to level ' + f.continuesTo));
    for (const r of f.respecs || []) chips.append(chip(doc, 'Re-spend at level ' + r));
    if (f.proof && f.proof.text) chips.append(chip(doc, f.proof.text));
    if (p.group === 'community') chips.append(chip(doc, 'Not tested by us'));
    if (chips.children.length) li.append(chips);
    if ((f.youWillSee || []).length) {
      const d = mk(doc, 'details', 'pl-look');
      d.append(mk(doc, 'summary', 'pl-sum', 'Look: what you will see'));
      const ul = mk(doc, 'ul', 'pl-see');
      for (const m of f.youWillSee) ul.append(mk(doc, 'li', '', 'Level ' + m.clvl + ': ' + see(m.text)));
      d.append(ul);
      li.append(d);
    }
    if (!current) {
      const b = mk(doc, 'button', 'd-btn pl-choose', 'Choose this plan');
      b.type = 'button';
      if (o.reason) {
        b.disabled = true;
        b.setAttribute('aria-describedby', o.reasonId);
      }
      b.addEventListener('click', () => { if (!b.disabled && o.onChoose) o.onChoose(p, b); });
      li.append(b);
    }
    return li;
  }

  // The plan switcher: the vetted plans (data = GET /api/plans), the community orders folded behind one summary, and ONE line that says
  // why choosing is closed (o.reason: an already chosen plan means a respec, with its price and the gold balance from road.gold).
  // o = { current: plan name, reason: sentence or '', onChoose(plan, button) }.
  function planListNode(doc, data, o) {
    o = o || {};
    const box = mk(doc, 'div', 'pl');
    const plans = (data && data.plans) || [], orders = (data && data.community) || [];
    if (!plans.length && !orders.length) {
      box.append(mk(doc, 'p', 'd-hint pl-empty', 'No plans are listed for this class yet.'));
      return box;
    }
    const reasonId = 'pl-why';
    if (o.reason) { const w = mk(doc, 'p', 'd-hint pl-why', o.reason); w.id = reasonId; box.append(w); }
    const opt = { current: o.current, reason: o.reason, reasonId, onChoose: o.onChoose };
    const ul = mk(doc, 'ul', 'pl-list');
    for (const p of plans) ul.append(planItem(doc, p, opt));
    box.append(ul);
    if (orders.length) {
      const d = mk(doc, 'details', 'pl-community');
      d.append(mk(doc, 'summary', 'pl-sum', 'Community orders (' + orders.length + ')'));
      d.append(mk(doc, 'p', 'd-hint', 'Skill orders from other players. We have not tested them. Each one is a plan you can pick.'));
      const cl = mk(doc, 'ul', 'pl-list');
      for (const p of orders) cl.append(planItem(doc, Object.assign({ group: 'community' }, p), opt));
      d.append(cl);
      box.append(d);
    }
    return box;
  }

  // The ONE Auto-spend switch. sw = road.autoSpend ({on, rev, label, text}); o.handoff = road.handoff label; o.onToggle(wantOn, button).
  function switchNode(doc, sw, o) {
    o = o || {};
    const box = mk(doc, 'div', 'pt-switch');
    if (!sw) return box;
    const btn = mk(doc, 'button', 'd-btn pt-switch-btn');
    btn.type = 'button';
    btn.id = 'autospend-btn';
    btn.setAttribute('role', 'switch');
    btn.setAttribute('aria-checked', String(!!sw.on));
    btn.setAttribute('data-variant', sw.on ? 'primary' : 'ghost');
    btn.append(mk(doc, 'span', '', 'Auto-spend: ' + (sw.on ? 'on' : 'off')));
    const hint = mk(doc, 'p', 'd-hint', [sw.text, o.handoff].filter(Boolean).join(' '));
    hint.id = 'autospend-hint';
    btn.setAttribute('aria-describedby', hint.id);
    btn.addEventListener('click', () => { if (!btn.disabled && o.onToggle) o.onToggle(!sw.on, btn); });
    box.append(btn, hint);
    return box;
  }

  // The plan confirm: the shared sheet (web/sheet.js) with the variant picker. Kept as openSheet for points.js and the test.
  // The choose confirm: one plain paragraph, then the buttons; the plans sit behind a collapsed Advanced button.
  function chooseSheet(doc, det, price, o) {
    const vs = det.variants || [];
    const gold = price === undefined || price === null || price === '?' ? 'gold (the price shows once the hero is in a game)' : price + ' gold';
    const lines = ['Your hero will spend every new skill and stat point following this plan. You can change it later for gold: a respec now costs ' + gold + ' and refunds every point.'];
    const def = vs.find((v) => v.default) || vs[0];
    if (def && def.tier === 'experimental') lines.push(NEWER);
    const adv = vs.length > 1 ? { summary: 'Advanced: pick a different plan', variants: vs.map((v) => ({ name: v.name, label: v.label, why: v.why, recommended: v.recommended, warn: v.tier === 'experimental' ? NEWER : '' })) } : null;
    return openSheet(doc, Object.assign({ title: 'Choose ' + det.name + '?', lines, advanced: adv, pick: def && def.name, confirmText: 'Choose and lock' }, o));
  }

  function openSheet(doc, o) {
    const S = typeof module !== 'undefined' && module.exports ? require('./sheet.cjs') : g.dSheet;
    return S.open(doc, Object.assign({ confirmText: 'Choose and lock' }, o));
  }

  const api = { roadNode, attrsNode, planListNode, planItem, switchNode, chooseSheet, openSheet, num, NEWER };
  if (typeof module !== 'undefined' && module.exports) module.exports = api;
  else g.dBuildCards = api;
})(typeof window !== 'undefined' ? window : globalThis);
