// The plan band (card uiplanpage, build pages redesign 2026-12-07): ONE strip that says where the hero stands on its plan: the
// plan's name, one of five states in words (glyph and word, never colour alone), the level meter and the next point. The Plan page
// draws it first; the Tree, Fighting and Policy pages (cards 5 to 7) load this file and call mount().
//
// Interface (classic script: window.dPlanBand, or module.exports for node). Text goes through textContent only; nothing is inline.
//   dPlanBand.node(doc, road, o)   the band as a <section class="pb">. road is GET /api/hero/build "road" (internal/points/road.go);
//                                  null or an unreadable road gives a quiet one-line band. o.href adds an "Open plan" link (Policy),
//                                  o.heading is the heading level tag, default 'h2'.
//                                  o.compact drops the name, the next point and the reason: the state chip and the level meter only (Policy page).
//   dPlanBand.mount(host, o)       draws into the element host and keeps it fresh: o.fetch (default window.fetch), o.every ms (default 5000,
//                                  0 = once), o.href. Returns { refresh(): Promise, stop() }. It reads GET /api/hero/build itself.
//   dPlanBand.states               the five state codes with their glyph and level: on_plan, held, paused, blocked, off_plan.
(function (g) {
  'use strict';

  // glyph + level per status code (road.status.code); the word comes from the road itself (Road.Status.Label)
  const states = {
    on_plan: { glyph: '✓', level: 'ok' },
    held: { glyph: '●', level: 'warn' },
    paused: { glyph: '‖', level: 'info' },
    blocked: { glyph: '!', level: 'bad' },
    off_plan: { glyph: '○', level: 'warn' },
  };

  function mk(doc, tag, cls, text) {
    const e = doc.createElement(tag);
    if (cls) e.className = cls;
    if (text !== undefined) e.textContent = text;
    return e;
  }

  // "Next point at level 15: Blessed Aim +1, Vitality +5" / "Held: ...", from the road's next object
  function nextLine(next) {
    if (!next) return '';
    const what = (next.skills || []).concat(next.stats || []).join(', ');
    if (next.held) return 'Held until the plan can take it: ' + what + ' (level ' + next.clvl + ').';
    return 'Next point at level ' + next.clvl + ': ' + what + '.';
  }

  function node(doc, road, o) {
    o = o || {};
    const root = mk(doc, 'section', o.compact ? 'pb pb-compact' : 'pb');
    root.setAttribute('aria-label', 'Your plan');
    if (!road || !road.status) {
      root.dataset.state = 'none';
      root.append(mk(doc, 'p', 'pb-quiet', 'The plan is not available yet. It appears here once the hero is in a game.'));
      return root;
    }
    const st = states[road.status.code] || states.off_plan;
    root.dataset.state = road.status.code;
    const head = o.compact ? null : mk(doc, o.heading || 'h2', 'pb-plan', road.plan || 'No plan');
    const chip = mk(doc, 'span', 'd-chip pb-state');
    chip.dataset.level = st.level;
    chip.append(mk(doc, 'span', 'pb-glyph', st.glyph), mk(doc, 'span', 'pb-word', road.status.label));
    const top = mk(doc, 'div', 'pb-top');
    if (head) top.append(head);
    top.append(chip);
    root.append(top);
    const m = road.meter || {};
    if (m.total > 0) {
      const meter = mk(doc, 'div', 'd-meter pb-meter');
      meter.setAttribute('role', 'img');
      meter.setAttribute('aria-label', m.text || '');
      const track = mk(doc, 'span', 'track'), fill = mk(doc, 'span', 'fill');
      fill.style.setProperty('--fill', Math.round(100 * m.done / m.total) + '%');
      track.append(fill);
      meter.append(mk(doc, 'span', 'lbl', 'Level ' + m.level), track, mk(doc, 'span', 'num', m.done + ' of ' + m.total));
      root.append(meter);
    } else {
      root.append(mk(doc, 'p', 'pb-lvl', 'Level ' + (m.level || '')));
    }
    const nx = o.compact ? '' : nextLine(road.next);
    if (nx) root.append(mk(doc, 'p', 'pb-next', nx));
    if (!o.compact && road.status.code !== 'on_plan' && road.status.reason) root.append(mk(doc, 'p', 'pb-reason d-hint', road.status.reason));
    if (o.href) {
      const a = mk(doc, 'a', 'd-btn pb-open', 'Open plan');
      a.href = o.href;
      root.append(a);
    }
    return root;
  }

  function mount(host, o) {
    o = o || {};
    const doc = o.doc || host.ownerDocument || g.document;
    const f = o.fetch || (g.fetch && g.fetch.bind(g));
    let key = '', timer = null;
    const refresh = () => f('/api/hero/build', { cache: 'no-store' }).then((r) => r.json()).catch(() => null).then((j) => {
      const road = j && j.road ? j.road : null;
      const k = JSON.stringify(road);
      if (k === key) return road; // nothing changed: keep the DOM and the focus
      key = k;
      host.replaceChildren(node(doc, road, o));
      return road;
    });
    refresh();
    const every = o.every === undefined ? 5000 : o.every;
    if (every > 0 && g.setInterval) timer = g.setInterval(() => { if (!g.document || !g.document.hidden) refresh(); }, every);
    return { refresh, stop() { if (timer && g.clearInterval) g.clearInterval(timer); timer = null; } };
  }

  const api = { node, mount, nextLine, states };
  if (typeof module !== 'undefined' && module.exports) module.exports = api;
  else g.dPlanBand = api;
})(typeof window !== 'undefined' ? window : globalThis);
