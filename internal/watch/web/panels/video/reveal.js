// Reveal overlay (card revealoverlay, docs/unlock-reveal.md): an unread unlock card drawn as a layer of the game picture.
// It is NOT in the game and the bot is never paused: the only call this file makes besides GET /api/reveals is
// POST /api/reveals/ack. It never takes focus and never closes a sheet the viewer has open (it is a layer of this panel,
// below the page's transient overlays), it is announced politely and it stays until acknowledged. After that the [?]
// control in the video toolbar shows every acknowledged card again, so the explanation stays findable.
// The animation of the item bouncing off the hero comes later: `.reveal-anim` is its slot, empty for now.

export const POLL_MS = 15000;
const RETRY_MS = 60000;

// splitReveals reads GET /api/reveals; anything else (no ladder: 404, a network error) is "nothing to show".
export function splitReveals(j) {
  const ok = j && j.schema === 'watch.reveals/1';
  return { pending: ok && Array.isArray(j.pending) ? j.pending : [], seen: ok && Array.isArray(j.seen) ? j.seen : [] };
}

// cardParts is the text of one overlay: title, lead, one line per unlocked entry, the word-of-mouth sentence.
export function cardParts(ov) {
  return {
    title: ov.title || 'Unlocked',
    lead: ov.lead || '',
    items: (ov.entries || []).map((e) => ({ title: e.title || e.id, text: e.text || '' })),
    how: ov.how || '',
  };
}

// mountReveal adds the layer to frame and the [?] control through place(button). nav(url) opens a page ("Show me").
export function mountReveal(ctx, frame, place, nav) {
  const go = nav || ((u) => { if (typeof location !== 'undefined') location.assign(u); });
  const layer = ctx.el('div', 'reveal');
  layer.hidden = true;
  layer.setAttribute('role', 'region');
  layer.setAttribute('aria-live', 'polite');
  layer.setAttribute('aria-label', 'Unlocked');
  frame.append(layer);
  const help = ctx.el('button', 'd-btn', '[?]');
  help.type = 'button'; help.dataset.size = 'sm'; help.dataset.key = 'reveals';
  help.title = 'What was unlocked, and how';
  help.setAttribute('aria-label', 'What was unlocked, and how');
  help.setAttribute('aria-pressed', 'false');
  help.hidden = true;
  place(help);

  let state = { pending: [], seen: [] }, mode = '', busy = false;

  function card(ov) {
    const p = cardParts(ov);
    const c = ctx.el('div', 'reveal-card');
    c.dataset.overlay = ov.id;
    const t = ctx.el('div', 'reveal-text'); // scrolls on a small picture; the buttons are appended to c, below it
    c.append(t);
    t.append(ctx.el('div', 'reveal-anim'));
    t.append(ctx.el('h3', 'reveal-title', p.title));
    if (p.lead) t.append(ctx.el('p', 'reveal-lead', p.lead));
    const ul = ctx.el('ul', 'reveal-items');
    for (const it of p.items) {
      const li = ctx.el('li', '');
      li.append(ctx.el('strong', '', it.title + '. '), ctx.el('span', '', it.text));
      ul.append(li);
    }
    t.append(ul);
    if (p.how) t.append(ctx.el('p', 'reveal-how', p.how));
    return c;
  }
  function button(label, fn) {
    const b = ctx.el('button', 'd-btn', label);
    b.type = 'button'; b.dataset.size = 'sm';
    b.addEventListener('click', fn);
    return b;
  }
  function clear() { while (layer.firstChild) layer.removeChild(layer.firstChild); }

  function render() {
    clear();
    help.hidden = !state.seen.length && !state.pending.length;
    help.setAttribute('aria-pressed', String(mode === 'help'));
    if (mode === 'new' && state.pending.length) {
      const ov = state.pending[0];
      const c = card(ov);
      const row = ctx.el('div', 'reveal-btns');
      if (ov.show) row.append(button('Show me', () => ack(ov, () => go(ov.show))));
      row.append(button('Later', () => ack(ov, null)));
      c.append(row);
      layer.append(c);
      layer.hidden = false;
      return;
    }
    if (mode === 'help') {
      const list = state.seen.concat(state.pending);
      for (const ov of list) layer.append(card(ov));
      const row = ctx.el('div', 'reveal-btns');
      row.append(button('Close', () => { mode = state.pending.length ? 'new' : ''; render(); }));
      (layer.lastChild || layer).append(row);
      layer.hidden = !list.length;
      return;
    }
    layer.hidden = true;
  }

  function ack(ov, then) {
    if (busy || typeof ctx.post !== 'function') return;
    busy = true;
    ctx.post('/api/reveals/ack', { id: ov.id }).then((j) => {
      busy = false;
      if (!j || j.ok !== true) { if (ctx.toast) ctx.toast('warn', 'Could not save that you read it; it stays until it is saved'); return; }
      state = { pending: state.pending.filter((o) => o.id !== ov.id), seen: state.seen.concat([Object.assign({}, ov, { acked: true })]) };
      mode = state.pending.length ? 'new' : '';
      render();
      if (then) then();
    }, () => { busy = false; });
  }

  help.addEventListener('click', () => { mode = mode === 'help' ? (state.pending.length ? 'new' : '') : 'help'; render(); });

  let last = '';
  function apply(j) {
    const s = JSON.stringify(j);
    if (s === last) return; // the poll re-renders only on a change (no flicker under the pointer)
    last = s;
    state = splitReveals(j);
    if (mode !== 'help') mode = state.pending.length ? 'new' : '';
    render();
  }
  function loop() {
    if (typeof ctx.get !== 'function') return;
    ctx.get('/api/reveals').then((j) => {
      if (j) apply(j);
      ctx.later(loop, j ? POLL_MS : RETRY_MS);
    }, () => ctx.later(loop, RETRY_MS));
  }
  loop();
  return { apply, layer, help };
}
