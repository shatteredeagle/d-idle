// Reveal animation (card revealanim, wireframe 2026-11-29): the layer that plays BEFORE the reveal card and after the choice.
// It is a fixed layer of the page above the video toolbar (pointer-events none: the toolbar and the whole page stay
// clickable), under the page's sheets and toasts. It never pauses the bot, never takes focus and never posts.
//
// Two parts. introState/outState are pure functions of the elapsed time (so a test steps them with a fake clock, no
// wall-clock sleeps), and createAnim() draws them with requestAnimationFrame (injectable) onto a few elements.
//
//   freeze   0 - 700 ms   the picture dims and desaturates (scrim + vignette over the frame)
//   lift   700 - 1700     the item rises from its ground spot on an arc to the hang spot
//   hang  1700 - 3200     bob, a short refusal shake at 2000, a red mark on the item
//   card  3200 - 3600     the card fades in (the card is live above 60 percent)
//   Show me (about 1.9 s) the item flies to the target control, which pulses, then the controls are outlined
//   Later   (about 1.5 s) the item shrinks into the [?] control
// prefers-reduced-motion: crossfade only (dim 250 ms, item 150-450, card 400-650); no flight, no pulse.

export const T = Object.freeze({ FREEZE: 700, LIFT: 1700, SHAKE: 2000, HANG: 3200, CARD: 3600 });
export const TR = Object.freeze({ DIM: 250, ITEM_A: 150, ITEM_B: 450, CARD_A: 400, CARD_B: 650 });
// after the choice: the flight starts at fly0 and lands at fly1 (ms after the click), the whole thing ends at end
export const OUT = Object.freeze({ show: { fly0: 300, fly1: 1200, end: 1900 }, later: { fly0: 250, fly1: 900, end: 1500 }, reducedEnd: 550 });
export const MAX_DT = 100; // a hidden tab or a long frame advances the animation by at most this much

const clamp01 = (x) => (x < 0 ? 0 : x > 1 ? 1 : x);
export const P = (t, a, b) => clamp01((t - a) / (b - a));
export const ease = (x) => (x < 0.5 ? 2 * x * x : 1 - Math.pow(-2 * x + 2, 2) / 2);
export const easeOutBack = (x) => { const c1 = 1.5, c3 = c1 + 1; return 1 + c3 * Math.pow(x - 1, 3) + c1 * Math.pow(x - 1, 2); };
const lerp = (a, b, x) => a + (b - a) * x;

export const cardTime = (reduced) => (reduced ? TR.CARD_B : T.CARD);

// project places a ground spot (map subtiles, the hero at the picture centre) on the frame. The classic isometric view
// draws one subtile as 16 by 8 pixels of the 800 by 600 picture (U: from the 160 by 80 floor tile, not measured here; a
// wrong guess only moves where the lift-off starts). Returns null when the payload has no position (an older bot).
export function project(miss, f) {
  if (!miss || !miss.hasPos || !f || !(f.width > 0) || !(f.height > 0)) return null;
  const sc = Math.min(f.width / 800, f.height / 600);
  const dx = (miss.x || 0) - (miss.heroX || 0), dy = (miss.y || 0) - (miss.heroY || 0);
  const px = f.left + f.width / 2 + (dx - dy) * 16 * sc, py = f.top + f.height * 0.5 + (dx + dy) * 8 * sc;
  return { x: Math.min(f.left + f.width * 0.95, Math.max(f.left + f.width * 0.05, px)), y: Math.min(f.top + f.height * 0.95, Math.max(f.top + f.height * 0.05, py)) };
}

// g: {start|null, hang, hs (hang scale), H (frame height)}; o: {reduced, kind: 'item'|'emblem'}.
// Returns {phase, f (freeze 0..1), tile {x,y,s,rot,op}, nox (the red mark 0..1), card (0..1)}.
function introRaw(t, g, o) {
  const R = !!o.reduced, item = o.kind === 'item';
  const tile = { x: g.hang.x, y: g.hang.y, s: g.hs, rot: 0, op: 0 };
  if (R) {
    const f = P(t, 0, TR.DIM);
    tile.op = P(t, TR.ITEM_A, TR.ITEM_B);
    return { phase: t < TR.ITEM_A ? 'dim' : t < TR.CARD_A ? 'item' : 'card', f, tile, nox: item ? tile.op : 0, card: P(t, TR.CARD_A, TR.CARD_B) };
  }
  const f = ease(P(t, 0, T.FREEZE));
  const phase = t < T.FREEZE ? 'freeze' : t < T.LIFT ? 'lift' : t < T.HANG ? 'hang' : 'card';
  if (t >= T.FREEZE) tile.op = 1;
  if (!item) {
    tile.s = g.hs * easeOutBack(P(t, T.FREEZE, T.LIFT - 200));
  } else if (g.start) {
    const l = P(t, T.FREEZE, T.LIFT), e = easeOutBack(l), le = ease(l);
    tile.x = lerp(g.start.x, g.hang.x, le);
    tile.y = lerp(g.start.y, g.hang.y, e) - Math.sin(Math.PI * l) * g.H * 0.07;
    tile.s = lerp(1, g.hs, e);
    tile.rot = lerp(-10, 0, le);
  } else { // an older payload has no ground position: the item fades in at the hang spot instead of lifting
    tile.op = P(t, T.FREEZE, T.FREEZE + 300);
  }
  if (t > T.LIFT) {
    tile.y += Math.sin(t / 320) * 3;
    const sh = P(t, T.SHAKE, T.SHAKE + 600);
    if (sh > 0 && sh < 1) tile.x += Math.sin((t - T.SHAKE) / 45) * 7 * (1 - sh);
  }
  return { phase, f, tile, nox: item ? P(t, T.LIFT, T.LIFT + 200) : 0, card: P(t, T.HANG, T.CARD) };
}

// On a small picture (g.small, a phone) the card covers the hanging item, so the item gives way as the card fades in and
// comes back when the viewer chooses (opBase is the item's own opacity).
export function introState(t, g, o) {
  const s = introRaw(t, g, o);
  s.tile.opBase = s.tile.op;
  s.small = !!g.small;
  if (g.small) s.tile.op *= 1 - s.card;
  return s;
}

// outState: u ms after the choice; from = the intro state when the card was chosen (the tile where it hangs, the freeze);
// tg = where the item goes (the target control for Show me, the [?] for Later). Returns the same shape plus ring (the
// pulse around the target, or null), outline (the controls get outlined) and done.
export function outState(u, choice, from, tg, o) {
  const R = !!o.reduced, show = choice === 'show';
  const end = R ? OUT.reducedEnd : OUT[show ? 'show' : 'later'].end;
  const done = u >= end;
  const tile = Object.assign({}, from.tile);
  const base = from.tile.opBase === undefined ? from.tile.op : from.tile.opBase;
  tile.op = from.small ? base * P(u, 0, 250) : base;
  if (R) {
    return { phase: u < 250 ? 'out' : done ? 'done' : 'highlight', f: from.f * (1 - P(u, 0, 300)), tile: Object.assign(tile, { op: from.small ? 0 : base * (1 - P(u, 0, 250)) }), nox: 0, card: 1 - P(u, 0, 250), ring: null, outline: show && u >= 250, done };
  }
  const { fly0, fly1 } = OUT[show ? 'show' : 'later'];
  const w = ease(P(u, fly0, fly1));
  const cx = lerp(from.tile.x, tg.x, 0.6), cy = from.tile.y;
  if (w > 0) {
    tile.x = (1 - w) * (1 - w) * from.tile.x + 2 * (1 - w) * w * cx + w * w * tg.x;
    tile.y = (1 - w) * (1 - w) * from.tile.y + 2 * (1 - w) * w * cy + w * w * tg.y;
    tile.s = lerp(from.tile.s, 0.32, w);
    tile.rot = -26 * w;
  }
  if (w > 0.88) tile.op = Math.min(tile.op, 1 - P(w, 0.88, 1));
  let ring = null;
  const pu = u - fly1;
  if (pu > 0 && pu < 1400) { const q = (pu % 700) / 700; ring = { x: tg.x, y: tg.y, s: 1 + q * 1.3, o: (1 - q) * 0.9 }; }
  return { phase: u < fly0 ? 'out' : u < fly1 ? 'fly' : u < fly1 + 700 ? 'pulse' : done ? 'done' : 'highlight', f: from.f * (1 - ease(P(u, fly0, fly0 + 600))), tile, nox: 0, card: 1 - P(u, 0, 280), ring, outline: show && u >= fly1, done };
}

function put(e, o) { if (e && e.style) for (const k of Object.keys(o)) e.style[k] = o[k]; }
const px = (n) => n.toFixed(1) + 'px';

// createAnim draws the two states. env: ctx (ctx.el), host (the element the layer goes into, normally document.body),
// css(href) (adds the layer's stylesheet), frame (the picture box), help (the [?] control), find(selector) (the target control or null), rect(el) (default
// getBoundingClientRect), raf/caf (default requestAnimationFrame), reduced() and hidden() (the page's media query and
// visibility). The caller gets the card's opacity through onCard(opacity, live) and the end of the choice through done.
export function createAnim(env) {
  const el = env.ctx.el;
  const rect = env.rect || ((e) => (e.getBoundingClientRect ? e.getBoundingClientRect() : { left: 0, top: 0, width: 0, height: 0 }));
  const raf = env.raf || ((f) => requestAnimationFrame(f)), caf = env.caf || ((h) => cancelAnimationFrame(h));
  if (env.css) env.css('/watch/reveal-fx.css'); // the layer is the page's, not a panel's: its own stylesheet
  const layer = el('div', 'reveal-fx');
  layer.setAttribute('aria-hidden', 'true');
  const tile = el('div', 'reveal-fx-tile'), mark = el('span', 'reveal-fx-nox'), ring = el('div', 'reveal-fx-ring');
  tile.append(mark);
  const skipBtn = el('button', 'd-btn reveal-fx-skip', 'Skip (Esc)');
  skipBtn.type = 'button'; skipBtn.dataset.size = 'sm'; skipBtn.hidden = true;
  layer.append(tile, ring, skipBtn);
  const scrim = el('div', 'reveal-fx-scrim'), vig = el('div', 'reveal-fx-vig');
  layer.hidden = true;
  env.host.append(layer);
  env.frame.append(scrim, vig); // under the card layer (which is appended to the frame after this), over the picture
  skipBtn.addEventListener('click', () => api.skip());

  let run = null, handle = 0;
  const rectOf = (e) => (e ? rect(e) : null);

  function geometry(spec) {
    const f = rect(env.frame), pad = 0;
    const g = { H: f.height, hang: { x: f.left + f.width / 2, y: f.top + f.height * (f.width < 700 ? 0.2 : 0.27) } };
    const cell = 17, w = Math.max(1, (spec.miss && spec.miss.w) || 2), h = Math.max(1, (spec.miss && spec.miss.h) || 2);
    g.tw = spec.kind === 'emblem' ? 46 : cell * w + pad;
    g.th = spec.kind === 'emblem' ? 46 : cell * h + pad;
    g.small = f.height < 420;
    g.hs = Math.max(g.small ? 1 : 1.5, Math.min(2.6, (f.height * 0.22) / g.th));
    g.start = spec.kind === 'item' ? project(spec.miss, f) : null;
    const ctr = (r) => (r ? { x: r.left + r.width / 2, y: r.top + r.height / 2 } : null);
    g.target = ctr(rectOf(spec.targetSel ? env.find(spec.targetSel) : null));
    g.help = ctr(rectOf(env.help));
    const lr = rect(layer); // the Skip button sits in the picture's top right corner
    put(skipBtn, { top: px(f.top + 8), right: px(Math.max(0, (lr.width || f.left + f.width) - (f.left + f.width) + 8)) });
    return g;
  }

  function draw(s, g, spec) {
    put(scrim, { opacity: (spec.reduced ? s.f * 0.5 : s.f * 0.12).toFixed(3), backdropFilter: spec.reduced || s.f <= 0 ? 'none' : 'grayscale(' + (s.f * 0.85).toFixed(3) + ') brightness(' + (1 - 0.45 * s.f).toFixed(3) + ')' });
    put(vig, { opacity: (spec.reduced ? 0 : s.f).toFixed(3) });
    put(tile, {
      display: s.tile.op > 0.005 ? 'flex' : 'none', opacity: s.tile.op.toFixed(3), width: px(g.tw), height: px(g.th),
      transform: 'translate(' + px(s.tile.x - g.tw / 2) + ',' + px(s.tile.y - g.th / 2) + ') scale(' + Math.max(s.tile.s, 0).toFixed(3) + ') rotate(' + s.tile.rot.toFixed(1) + 'deg)',
    });
    put(mark, { opacity: s.nox.toFixed(2) });
    if (s.ring) put(ring, { opacity: s.ring.o.toFixed(2), transform: 'translate(' + px(s.ring.x - 22) + ',' + px(s.ring.y - 22) + ') scale(' + s.ring.s.toFixed(2) + ')' });
    else put(ring, { opacity: '0' });
    layer.dataset.phase = s.phase;
    if (spec.onFrame) spec.onFrame(s);
  }

  function frame(ts) {
    handle = 0;
    if (!run) return;
    const dt = run.last == null ? 0 : Math.min(Math.max(ts - run.last, 0), MAX_DT);
    run.last = ts;
    run.v += dt;
    paint();
    if (run && !run.finished) handle = raf(frame);
  }

  function paint() {
    const r = run, spec = r.spec;
    if (!r.out) {
      const t = r.v - r.t0, s = introState(t, r.g, spec);
      r.cur = s;
      draw(s, r.g, spec);
      skipBtn.hidden = !(t < cardTime(spec.reduced) - 1);
      if (!r.carded && t >= cardTime(spec.reduced)) { r.carded = true; if (spec.onCard) spec.onCard(); }
      return;
    }
    const u = r.v - r.vc, s = outState(u, r.out, r.from, r.out === 'show' ? r.g.target || r.g.hang : r.g.help || r.g.hang, spec);
    draw(s, r.g, spec);
    if (s.done) finish();
  }

  function finish() {
    const r = run;
    if (!r || r.finished) return;
    r.finished = true;
    if (handle) { caf(handle); handle = 0; }
    layer.hidden = true;
    put(scrim, { opacity: '0', backdropFilter: 'none' }); put(vig, { opacity: '0' });
    skipBtn.hidden = true;
    run = null;
    if (r.spec.done) r.spec.done(r.out);
  }

  const api = {
    layer, tile, ring, skipBtn, scrim, vig,
    active: () => !!run,
    // spec: {kind:'item'|'emblem', miss, reduced, targetSel, onFrame(state), onCard(), done(choice)}
    start(spec) {
      api.stop();
      spec.reduced = !!spec.reduced;
      layer.hidden = false; // shown first: the Skip button is placed against the layer's own box
      const g = geometry(spec);
      tile.dataset.kind = spec.kind;
      tile.dataset.q = (spec.miss && spec.miss.quality) || '';
      tile.textContent = '';
      tile.append(mark);
      tile.append(spec.kind === 'emblem' ? '◆' : (((spec.miss && spec.miss.name) || '').split(' ')[0] || ''));
      layer.hidden = false;
      run = { spec, g, v: 0, t0: 0, vc: 0, last: null, out: '', from: null, carded: false, finished: false, cur: null };
      paint();
      handle = raf(frame);
    },
    // skip: during the intro, jump to the finished card; after a choice, jump to the end
    skip() {
      const r = run; if (!r) return false;
      if (r.out) { r.vc = r.v - (r.spec.reduced ? OUT.reducedEnd : OUT[r.out].end); paint(); return true; }
      r.v = r.t0 + cardTime(r.spec.reduced); paint(); return true;
    },
    // the viewer chose: Show me flies to the target control, Later into the [?]
    choose(choice) {
      const r = run; if (!r || r.out) return false;
      r.from = r.cur; r.out = choice === 'show' ? 'show' : 'later'; r.vc = r.v; skipBtn.hidden = true;
      paint();
      return true;
    },
    // Finish without animating (a hidden tab, a replay closed early)
    stop() { if (run) { run.spec.done = null; finish(); } },
    phase: () => (run ? layer.dataset.phase : ''),
    chosen: () => !!(run && run.out),
    introDone: () => !!(run && run.carded),
  };
  return api;
}
