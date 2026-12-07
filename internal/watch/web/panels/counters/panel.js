// Now and why (card uilive2, audit findings 2 and 3; ADR 0034: no live questions). Three plain things, always on the page in
// both modes: the Now line (what the hero is doing right now), the counter row (session time, town trips, close calls,
// deaths) and the Why feed (why it does that, what would change it, what comes next). Facts only, no advice and no verdict.
// The reply of GET /api/glance gives the sentence; the counters come from GET /api/uptime (session time, deaths) and
// GET /api/return?hours=168 (town trips = finished expeditions; close calls = expeditions with a recorded close call, U: the
// bot has no count of its own). textContent only.

// clock is a duration in seconds as "42 min" or "2 h 05 min".
export function clock(sec) {
  const m = Math.max(0, Math.floor((sec || 0) / 60));
  return m < 60 ? m + ' min' : Math.floor(m / 60) + ' h ' + String(m % 60).padStart(2, '0') + ' min';
}

// nowText is the Now line: the place and what the hero does there, in plain words.
export function nowText(s) {
  const w = (s && s.why) || {};
  const place = (s && s.place) || '';
  const what = w.now || (s && s.reason) || '';
  return [place, what].filter(Boolean).join(': ');
}

// feed are the lines of the Why feed: [label, text]; an empty line is left out. A guide like "the level guide says so" is not
// shown: only what the bot is doing and why.
export function feed(s) {
  const w = (s && s.why) || {};
  return [['Why', (s && s.reason) || ''], ['Would change it', w.change], ['Next', (w.next || '').replace(/^Next:\s*/i, '')]].filter((r) => r[1]);
}

// counts reads the two replies; null for a number nobody knows yet.
export function counts(u, r) {
  const trips = r && Array.isArray(r.trips) ? r.trips : null;
  return {
    time: u && typeof u.now === 'number' ? clock(u.now) : '-',
    trips: trips ? String(trips.filter((t) => !t.open).length) : '-',
    close: trips ? String(trips.filter((t) => t.closest > 0).length) : '-',
    deaths: u && typeof u.deaths === 'number' ? String(u.deaths) : '-',
  };
}

export function mount(root, ctx) {
  const now = ctx.el('p', 'c-now');
  now.dataset.key = 'now';
  now.setAttribute('aria-live', 'polite');
  const nowLbl = ctx.el('b', 'c-lbl', 'Now');
  const nowTxt = ctx.el('span', 'c-txt');
  now.append(nowLbl, nowTxt);
  const row = ctx.el('div', 'c-row');
  row.dataset.key = 'counters';
  row.setAttribute('role', 'group');
  row.setAttribute('aria-label', 'This session');
  const cells = {};
  for (const [k, label] of [['time', 'Session time'], ['trips', 'Town trips'], ['close', 'Close calls'], ['deaths', 'Deaths']]) {
    const c = ctx.el('div', 'c-cell');
    c.dataset.k = k;
    cells[k] = ctx.el('b', 'c-n', '-');
    c.append(cells[k], ctx.el('span', 'c-l', label));
    row.append(c);
  }
  const why = ctx.el('dl', 'c-why');
  why.dataset.key = 'why';
  ctx.body.append(now, row, why);

  let u = null, r = null, at = -Infinity, sig = '';
  const read = () => {
    if (typeof ctx.get !== 'function' || Date.now() - at < 10000) return;
    at = Date.now();
    Promise.resolve(ctx.get('/api/uptime')).then((x) => { u = x; draw(); }).catch(() => {});
    Promise.resolve(ctx.get('/api/return?hours=168')).then((x) => { r = x; draw(); }).catch(() => {});
  };
  function draw() {
    const c = counts(u, r);
    for (const k of Object.keys(cells)) cells[k].textContent = c[k];
  }
  return {
    update(v) {
      const s = v && v.sentence;
      if (!s) { ctx.hide(true); return; }
      ctx.hide(false);
      read();
      const next = JSON.stringify([nowText(s), feed(s)]);
      if (next === sig) return;
      sig = next;
      nowTxt.textContent = ' ' + (nowText(s) || 'waiting for the bot');
      ctx.ui.clear(why);
      for (const [k, t] of feed(s)) why.append(ctx.el('dt', '', k), ctx.el('dd', '', t));
      ctx.state('ready');
    },
  };
}
