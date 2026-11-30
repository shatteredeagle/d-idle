// Reveal overlay (card revealoverlay, docs/unlock-reveal.md): an unread unlock card drawn as a layer of the game picture.
// It is NOT in the game and the bot is never paused: the only call this file makes besides GET /api/reveals is
// POST /api/reveals/ack. It never takes focus and never closes a sheet the viewer has open (it is a layer of this panel,
// below the page's transient overlays), it is announced politely and it stays until acknowledged. After that the [?]
// control in the video toolbar shows every acknowledged card again, so the explanation stays findable.
// The animation (card revealanim, reveal-anim.js) plays before the card of an overlay that carries `anim`: a layer above the
// toolbar, never blocking input beyond the card; Esc skips it, Esc on the card is Later; an overlay never plays twice on a
// page and an acknowledged one never again; a replay from the [?] list saves nothing.
// The intro plays AT MOST ONCE per reveal (card revealonce): the moment it starts it is recorded in this browser
// (localStorage) and on the bot (POST /api/reveals/ack kind "seen", shown back as intro_seen), so leaving the Live screen
// and coming back, a reload, another device or a restart show the still pending card without the animation.

import { createAnim } from './reveal-anim.js';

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

// introKey is the localStorage key of one reveal's "intro already played" mark.
const introKey = (ctx, id) => 'd2.reveal.intro:' + ((ctx && ctx.hero) || '') + ':' + id;

// pageShared outlives one mount of the panel (the single page app mounts it again on every visit to the Live screen):
// the reveals whose intro started on this page, and the one intro on screen (one overlay at a time).
const pageShared = { played: new Set(), live: '' };

function browserStore() {
  try { return typeof localStorage !== 'undefined' ? localStorage : null; } catch (e) { return null; }
}

// browserEnv is the page's side of the animation: the layer goes to document.body, the target is found by selector.
function browserEnv() {
  const d = typeof document !== 'undefined' ? document : null;
  return {
    host: d && d.body,
    find: (sel) => { try { return d && d.querySelector(sel); } catch (e) { return null; } },
    findAll: (sel) => { try { return d ? Array.from(d.querySelectorAll(sel)) : []; } catch (e) { return []; } },
    reduced: () => typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches,
    hidden: () => !!(d && d.hidden),
    onKey: (f) => { if (d) d.addEventListener('keydown', f); },
    css: (href) => { if (d && d.head && !d.querySelector('link[href="' + href + '"]')) { const l = d.createElement('link'); l.rel = 'stylesheet'; l.href = href; d.head.append(l); } },
  };
}

// mountReveal adds the layer to frame and the [?] control through place(button). nav(url) opens a page ("Show me").
// envIn (tests, optional) replaces the page's side of the animation: {host, find, findAll, reduced, hidden, onKey, raf, caf, rect}.
export function mountReveal(ctx, frame, place, nav, envIn) {
  const go = nav || ((u) => { if (typeof location !== 'undefined') location.assign(u); });
  const env = Object.assign(browserEnv(), { store: browserStore(), shared: pageShared }, envIn || {});
  const shared = env.shared;
  const marked = (id) => { try { return !!(env.store && env.store.getItem(introKey(ctx, id))); } catch (e) { return false; } };
  const mark = (id) => { try { if (env.store) env.store.setItem(introKey(ctx, id), '1'); } catch (e) { /* storage blocked: the bot's mark still holds */ } };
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
  const anim = env.host ? createAnim({ ctx, host: env.host, css: env.css, frame, help, find: env.find, rect: env.rect, raf: env.raf, caf: env.caf }) : null;

  let state = { pending: [], seen: [] }, mode = '', busy = false;
  let playing = '';         // the overlay whose animation is on screen ('' none)
  let outGate = null;       // resolves when the flight after a choice has ended
  let replay = null;        // the acknowledged overlay being replayed from the [?] list (saves nothing)
  const played = shared.played; // overlays whose intro started on this page (any mount): it never runs twice
  let itemShown = false;    // only the first card of a page plays the lift-off of the item; the next ones show the emblem
  let outlined = [];

  const setLayer = (o) => { if (layer.style) Object.assign(layer.style, o); };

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

  // outline marks the controls of the overlay's entries (data-reveal-target holds the entry ids) and reports whether any
  // exist on this page. They stay until pressed or for 20 s; nothing else is touched.
  function outline(ov) {
    for (const e of outlined) if (e.classList) e.classList.remove('reveal-hl');
    outlined = [];
    for (const en of ov.entries || []) {
      for (const e of env.findAll('[data-reveal-target~="' + en.id + '"]')) {
        if (e.classList) e.classList.add('reveal-hl');
        if (env.reduced() && e.setAttribute) e.setAttribute('data-still', '');
        if (e.addEventListener) e.addEventListener('pointerdown', () => { if (e.classList) e.classList.remove('reveal-hl'); }, { once: true });
        outlined.push(e);
      }
    }
    const mine = outlined.slice();
    if (mine.length) ctx.later(() => { for (const e of mine) if (e.classList) e.classList.remove('reveal-hl'); }, 20000);
    return mine.length > 0;
  }

  // intro plays the animation of ov before its card; false when there is none to play (no flag, played, hidden tab).
  function intro(ov, isReplay) {
    if (!anim || !ov.anim || playing || (shared.live && shared.live !== ov.id)) return false;
    if (!isReplay && (played.has(ov.id) || ov.intro_seen || marked(ov.id))) return false; // seen before: the card only
    played.add(ov.id);
    if (env.hidden()) return false; // a hidden tab skips the intro: the card is simply there when the tab returns
    if (!isReplay) { // recorded as soon as it starts, never when it ends: a reload mid-intro must not play it again
      mark(ov.id);
      if (typeof ctx.post === 'function') ctx.post('/api/reveals/ack', { id: ov.id, kind: 'seen' }).then(() => {}, () => {});
    }
    const item = ov.via === 'seen' && (isReplay || !itemShown);
    if (item && !isReplay) itemShown = true;
    playing = shared.live = ov.id;
    setLayer({ opacity: '0', pointerEvents: 'none' });
    anim.start({
      kind: item ? 'item' : 'emblem', miss: ov.miss || null, reduced: env.reduced(), targetSel: ov.target || '',
      onFrame: (s) => setLayer({ opacity: String(s.card), pointerEvents: s.card > 0.6 && !anim.chosen() ? '' : 'none' }),
      done: () => { playing = shared.live = ''; setLayer({ opacity: '', pointerEvents: '' }); const g = outGate; outGate = null; if (g) g(); },
    });
    return true;
  }

  function render() {
    clear();
    help.hidden = !state.seen.length && !state.pending.length;
    help.setAttribute('aria-pressed', String(mode === 'help'));
    if (mode === 'replay' && replay) {
      const c = card(replay);
      const row = ctx.el('div', 'reveal-btns');
      row.append(button('Close', () => choose(replay, 'later')));
      if (replay.show) row.append(button('Show me', () => choose(replay, 'show')));
      c.append(row);
      layer.append(c);
      layer.hidden = false;
      return;
    }
    if (mode === 'new' && state.pending.length) {
      const ov = state.pending[0];
      const c = card(ov);
      const row = ctx.el('div', 'reveal-btns');
      if (ov.show) row.append(button('Show me', () => choose(ov, 'show')));
      row.append(button('Later', () => choose(ov, 'later')));
      c.append(row);
      layer.append(c);
      layer.hidden = false;
      if (playing !== ov.id) intro(ov, false);
      return;
    }
    if (mode === 'help') {
      const list = state.seen.concat(state.pending);
      for (const ov of list) {
        const c = card(ov);
        if (ov.anim && anim) {
          const r = ctx.el('div', 'reveal-btns');
          r.append(button('Replay', () => { replay = ov; mode = 'replay'; render(); intro(ov, true); }));
          c.append(r);
        }
        layer.append(c);
      }
      const row = ctx.el('div', 'reveal-btns');
      row.append(button('Close', () => { mode = state.pending.length ? 'new' : ''; render(); }));
      (layer.lastChild || layer).append(row);
      layer.hidden = !list.length;
      return;
    }
    layer.hidden = true;
  }

  // choose is a click on Later or Show me. While the animation runs the choice plays its flight first; the answer is
  // saved at once (a reload mid-flight loses nothing) and the card is swapped when the flight ends.
  function choose(ov, which) {
    if (busy) return;
    const flying = !!(anim && playing === ov.id && anim.choose(which));
    if (flying) setLayer({ pointerEvents: 'none' });
    const gate = flying ? new Promise((res) => { outGate = res; }) : Promise.resolve();
    if (replay && replay.id === ov.id) { // a replay saves nothing and opens nothing
      gate.then(() => { replay = null; mode = 'help'; render(); if (which === 'show') outline(ov); });
      return;
    }
    const after = () => {
      if (which !== 'show') return;
      if (flying && outline(ov)) return; // the controls are on this page: they are outlined, nothing opens
      if (ov.show) go(ov.show);
    };
    ack(ov, after, gate);
  }

  function ack(ov, then, gate) {
    if (busy || typeof ctx.post !== 'function') return;
    busy = true;
    const wait = gate || Promise.resolve();
    ctx.post('/api/reveals/ack', { id: ov.id }).then((j) => {
      busy = false;
      if (!j || j.ok !== true) {
        if (ctx.toast) ctx.toast('warn', 'Could not save that you read it; it stays until it is saved');
        wait.then(() => render()); // the card comes back
        return;
      }
      wait.then(() => {
        state = { pending: state.pending.filter((o) => o.id !== ov.id), seen: state.seen.concat([Object.assign({}, ov, { acked: true })]) };
        mode = state.pending.length ? 'new' : '';
        render();
        if (then) then();
      });
    }, () => { busy = false; wait.then(() => render()); });
  }

  const dropIntro = () => { if (anim && anim.active() && !anim.chosen()) { anim.stop(); playing = shared.live = ''; setLayer({ opacity: '', pointerEvents: '' }); } };
  help.addEventListener('click', () => {
    if (replay) return;
    dropIntro();
    mode = mode === 'help' ? (state.pending.length ? 'new' : '') : 'help';
    render();
  });

  // Esc: during the animation it skips to the finished card; on the card it is Later (Close on a replay). Typing in a
  // field and a key some other control already took (a sheet closing) are left alone.
  if (env.onKey) env.onKey((e) => {
    if (!e || e.key !== 'Escape' || e.defaultPrevented) return;
    const tag = e.target && e.target.tagName;
    if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return;
    if (anim && anim.active()) {
      if (anim.chosen() || !anim.introDone()) anim.skip(); // the intro jumps to the finished card, a flight to its end
      else if (mode === 'replay' && replay) choose(replay, 'later');
      else if (mode === 'new' && state.pending.length && !busy) choose(state.pending[0], 'later');
      return;
    }
    if (mode === 'new' && state.pending.length && !busy) choose(state.pending[0], 'later');
    else if (mode === 'replay' && replay) choose(replay, 'later');
  });

  let last = '';
  function apply(j) {
    const s = JSON.stringify(j);
    if (s === last) return; // the poll re-renders only on a change (no flicker under the pointer)
    last = s;
    state = splitReveals(j);
    if (mode === 'replay') return;
    if (mode !== 'help') mode = state.pending.length ? 'new' : '';
    if (playing && mode === 'new' && state.pending.length && state.pending[0].id === playing) return; // keep the running animation
    if (!outGate) dropIntro(); // the overlay it played for is gone (acknowledged elsewhere)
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
  return { apply, layer, help, anim, choose, played };
}
