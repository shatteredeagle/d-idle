// Stub-DOM test of the reveal animation (card revealanim): reveal.js + reveal-anim.js under node with a FAKE CLOCK.
// Nothing sleeps: the harness owns requestAnimationFrame and advances it by hand (docs/process/timing-tests.md).
import { mountReveal } from './reveal.mjs';
import { introState, outState, project, T, TR, OUT, cardTime } from './reveal-anim.mjs';

const fails = [];
const check = (c, m) => { if (!c) fails.push(m); };
const near = (a, b, e = 0.5) => Math.abs(a - b) <= e;

class ClassList {
  constructor() { this.s = new Set(); }
  add(c) { this.s.add(c); } remove(c) { this.s.delete(c); } contains(c) { return this.s.has(c); }
}
class El {
  constructor(tag) { this.tag = tag; this.children = []; this.attrs = {}; this.dataset = {}; this.hidden = false; this.textContent = ''; this.on = {}; this.style = {}; this.classList = new ClassList(); }
  append(...c) { for (const x of c) { if (typeof x === 'string') { this.textContent += x; continue; } this.children.push(x); x.parent = this; } }
  removeChild(c) { this.children = this.children.filter((x) => x !== c); }
  get firstChild() { return this.children[0] || null; }
  get lastChild() { return this.children[this.children.length - 1] || null; }
  setAttribute(k, v) { this.attrs[k] = v; }
  addEventListener(k, f) { this.on[k] = f; }
  click() { this.on.click(); }
  text() { return this.textContent + this.children.map((c) => c.text()).join(' '); }
  all(pred, out = []) { if (pred(this)) out.push(this); for (const c of this.children) c.all(pred, out); return out; }
}

const FRAME = { left: 0, top: 40, width: 800, height: 600 };
const HELP = { left: 700, top: 8, width: 40, height: 24 };
const TARGET = { left: 300, top: 4, width: 60, height: 28 };

const memStore = () => { const m = new Map(); return { getItem: (k) => (m.has(k) ? m.get(k) : null), setItem: (k, v) => m.set(k, v), m }; };
// rig builds one mounted reveal with a fake clock; opts: reduced, hidden, controls (elements findAll returns), pending, seen
function rig(opts = {}) {
  const posts = [], seenPosts = [], went = [], keys = [];
  let rafQ = [], rafId = 0, now = 0;
  const raf = (cb) => { rafQ.push([++rafId, cb]); return rafId; };
  const caf = (id) => { rafQ = rafQ.filter(([i]) => i !== id); };
  const advance = (ms) => { // 16 ms frames; every queued callback of a frame runs once
    for (let left = ms; left > 0; left -= 16) {
      now += Math.min(16, left);
      const q = rafQ; rafQ = [];
      for (const [, cb] of q) cb(now);
    }
  };
  const target = new El('a'); target.rect = TARGET;
  const ctx = {
    el: (t, c, x) => { const e = new El(t); e.className = c; if (x) e.textContent = x; return e; },
    get: () => Promise.resolve({ schema: 'watch.reveals/1', pending: opts.pending || [], seen: opts.seen || [] }),
    post: (p, b) => { (b.kind === 'seen' ? seenPosts : posts).push(b.id); return Promise.resolve({ ok: true, kind: b.kind || 'ack' }); },
    later: () => {}, toast: () => {},
  };
  const frame = new El('div'), bar = new El('div'), host = new El('body');
  frame.rect = FRAME;
  const env = {
    host, raf, caf, rect: (e) => e.rect || (e === frame ? FRAME : e.tag === 'button' && e.dataset.key === 'reveals' ? HELP : { left: 0, top: 0, width: 0, height: 0 }),
    find: () => (opts.noTarget ? null : target),
    findAll: () => opts.controls || [],
    store: opts.store || memStore(), shared: opts.shared || { played: new Set(), live: '' },
    reduced: () => !!opts.reduced, hidden: () => !!opts.hidden, onKey: (f) => keys.push(f),
  };
  const r = mountReveal(ctx, frame, (b) => bar.append(b), (u) => went.push(u), env);
  const flush = async () => { for (let i = 0; i < 5; i++) await Promise.resolve(); };
  const esc = () => keys.forEach((f) => f({ key: 'Escape', target: { tagName: 'BODY' } }));
  const btn = (label) => r.layer.all((e) => e.tag === 'button' && e.textContent === label)[0];
  return { r, posts, seenPosts, went, advance, flush, esc, btn, host, frame, target, env, ctx };
}

const miss = { v: 1, name: 'Plate Mail', quality: 'rare', w: 2, h: 3, hasPos: true, x: 130, y: 110, heroX: 120, heroY: 100 };
const mk = (id, over = {}) => Object.assign({ id, title: id, lead: 'No room. Your hero found something.', how: 'It unlocks when your vault has no room.', show: '/watch/vault?shop=1', via: 'seen', anim: true, target: 'a.vault', acked: false, entries: [{ id: 'vaultshop', title: 'Vault shop', text: 'Buy tabs.' }], miss }, over);
const tileOf = (x) => x.r.anim.tile;
const op = (x) => parseFloat(x.r.layer.style.opacity);

// 1. pure stages: freeze, lift, hang, card (item with a ground position)
{
  const g = { start: { x: 100, y: 500 }, hang: { x: 400, y: 200 }, hs: 2, H: 600 };
  const s0 = introState(0, g, { kind: 'item' }), s1 = introState(T.FREEZE, g, { kind: 'item' }), s2 = introState(T.LIFT, g, { kind: 'item' });
  check(s0.phase === 'freeze' && s0.f === 0 && s0.tile.op === 0, 'freeze starts clear');
  check(near(introState(T.FREEZE - 1, g, { kind: 'item' }).f, 1, 0.01) && s1.phase === 'lift', 'freeze full at 700 ms, then lift');
  check(near(s1.tile.x, 100) && near(s1.tile.y, 500) && s1.tile.op === 1, 'the item starts on its ground position');
  check(near(s2.tile.x, 400, 1) && s2.phase === 'hang', 'the item hangs at the hang spot after 1.7 s');
  const mid = introState(1200, g, { kind: 'item' });
  check(mid.tile.x > 100 && mid.tile.x < 400 && mid.tile.y < 500, 'in flight between start and hang');
  check(introState(T.SHAKE + 100, g, { kind: 'item' }).tile.x !== introState(T.SHAKE + 700, g, { kind: 'item' }).tile.x, 'a refusal shake at 2 s');
  check(introState(T.LIFT + 200, g, { kind: 'item' }).nox === 1 && introState(T.LIFT - 1, g, { kind: 'item' }).nox === 0, 'the red mark comes with the hang');
  check(introState(T.HANG - 1, g, { kind: 'item' }).card === 0 && introState(T.CARD, g, { kind: 'item' }).card === 1 && introState(T.HANG, g, { kind: 'item' }).phase === 'card', 'the card fades in 3.2 to 3.6 s');
  check(T.CARD >= 3200 && T.CARD <= 3600, 'card at about 3.2-3.6 s');
  // an older payload (no ground position): the item fades in at the hang spot, it does not lift
  const old = introState(T.FREEZE + 150, { start: null, hang: g.hang, hs: 2, H: 600 }, { kind: 'item' });
  check(old.tile.x === 400 && old.tile.y !== 500 && old.tile.op > 0 && old.tile.op < 1, 'older payload: fades in at the hang spot');
  // reduced motion: crossfade only
  for (const t of [0, 100, 300, 500, 650]) { const s = introState(t, g, { kind: 'item', reduced: true }); check(s.tile.x === 400 && s.tile.y === 200 && s.tile.rot === 0, 'reduced: the item never moves at ' + t); }
  check(introState(TR.CARD_B, g, { kind: 'item', reduced: true }).card === 1 && cardTime(true) === TR.CARD_B && TR.CARD_B <= 650, 'reduced: card done at about 0.55-0.65 s');
  check(introState(TR.DIM, g, { kind: 'item', reduced: true }).f === 1, 'reduced: dim by crossfade');
  // out: Show me flies to the target, Later to the [?]; ends at 1.9 s / 1.5 s
  const from = introState(T.CARD, g, { kind: 'item' }), tg = { x: 330, y: 18 };
  const o0 = outState(OUT.show.fly0, 'show', from, tg, {}), o1 = outState(OUT.show.fly1, 'show', from, tg, {});
  check(near(o0.tile.x, from.tile.x, 1) && near(o1.tile.x, tg.x, 1) && o1.ring === null, 'the flight lands on the target');
  check(outState(OUT.show.fly1 + 100, 'show', from, tg, {}).ring !== null && outState(OUT.show.fly1 + 100, 'show', from, tg, {}).outline, 'the target pulses and the controls are outlined');
  check(!outState(OUT.show.end - 1, 'show', from, tg, {}).done && outState(OUT.show.end, 'show', from, tg, {}).done && outState(OUT.later.end, 'later', from, tg, {}).done, 'Show me ends at 1.9 s, Later at 1.5 s');
  check(outState(400, 'later', from, tg, {}).outline === false, 'Later outlines nothing');
  check(outState(OUT.reducedEnd, 'show', from, tg, { reduced: true }).done && outState(300, 'show', from, tg, { reduced: true }).tile.x === from.tile.x, 'reduced Show me: no flight');
  const pr = project({ ...miss, x: 140, y: 100 }, FRAME);
  check(pr && pr.x > 400 && pr.y > 340 && project({ hasPos: false }, FRAME) === null && project(null, FRAME) === null, 'ground projection: right and below the hero; none without a position');
}

// 1b. a small picture (phone): the card covers the hanging item, so the item gives way and comes back for the flight
{
  const g = { start: { x: 100, y: 200 }, hang: { x: 150, y: 60 }, hs: 1, H: 292, small: true };
  const up = introState(T.CARD, g, { kind: 'item' }), hang = introState(T.LIFT + 100, g, { kind: 'item' });
  check(hang.tile.op === 1 && up.tile.op === 0 && up.tile.opBase === 1, 'small picture: the item steps aside once the card is up');
  const o = outState(OUT.later.fly0 + 100, 'later', up, { x: 340, y: 20 }, {});
  check(outState(0, 'later', up, { x: 340, y: 20 }, {}).tile.op === 0 && o.tile.op > 0, 'small picture: the item reappears at the start of the choice');
  const big = introState(T.CARD, { start: { x: 100, y: 500 }, hang: { x: 400, y: 200 }, hs: 2, H: 600 }, { kind: 'item' });
  check(big.tile.op === 1, 'a large picture keeps the item next to the card');
}

// 2. the DOM run on a fake clock: intro, the layer never takes input before the card is up, Esc skips, ack once
{
  const x = rig({ pending: [mk('vaultshop')] });
  await x.flush();
  check(!x.r.layer.hidden && x.r.anim.active() && x.r.layer.style.pointerEvents === 'none' && op(x) === 0, 'intro running: the card is invisible and takes no input');
  x.advance(800);
  check(x.r.anim.phase() === 'lift' && /grayscale/.test(x.r.anim.scrim.style.backdropFilter) && tileOf(x).style.display === 'flex', 'frozen picture, the item lifts');
  check(x.r.anim.skipBtn.hidden === false && x.r.anim.layer.attrs['aria-hidden'] === 'true', 'a Skip button, the layer is decorative');
  x.advance(1000); // t about 1800
  check(x.r.anim.phase() === 'hang' && x.r.anim.layer.dataset.phase === 'hang', 'hangs');
  x.advance(1450); // about 3250
  check(op(x) > 0 && op(x) < 0.6 && x.r.layer.style.pointerEvents === 'none', 'the card fades in but is not yet live');
  x.advance(400);
  check(op(x) === 1 && x.r.layer.style.pointerEvents === '' && x.r.anim.introDone(), 'the card is live after 3.6 s');
  check(x.posts.length === 0, 'nothing is posted while it plays');
  // Esc on the finished card is Later
  x.esc();
  check(x.r.anim.chosen() && x.posts.length === 1 && x.posts[0] === 'vaultshop', 'Esc on the card is Later: one ack');
  x.advance(OUT.later.end + 200);
  await x.flush();
  check(!x.r.anim.active() && x.r.layer.hidden && x.r.help.hidden === false, 'Later: the item went into the [?], the card is gone, the [?] stays');
  // never repeats once acknowledged
  const again = rig({ seen: [mk('vaultshop', { acked: true })] });
  await again.flush();
  check(!again.r.anim.active() && again.r.layer.hidden, 'an acknowledged overlay never plays again');
}

// 3. Esc during the animation skips to the card; a second Esc is Later
{
  const x = rig({ pending: [mk('vaultshop')] });
  await x.flush();
  x.advance(1000);
  x.esc();
  x.advance(16);
  check(x.r.anim.introDone() && op(x) === 1 && x.posts.length === 0, 'Esc during the animation skips to the finished card (and does not answer it)');
  check(x.r.layer.text().includes('Show me') && x.r.layer.text().includes('Later'), 'the card text and buttons are all there');
}

// 4. Show me: flight to the target, controls outlined, no navigation when they exist; navigation when they do not
{
  const ctl = new El('button');
  const x = rig({ pending: [mk('vaultshop')], controls: [ctl] });
  await x.flush(); x.advance(T.CARD + 100);
  x.btn('Show me').click();
  x.advance(OUT.show.fly1 + 100);
  const tl = tileOf(x);
  const tx = parseFloat(/translate\(([-0-9.]+)px/.exec(tl.style.transform)[1]) + 17; // the tile is 2 cells wide
  check(near(tx, TARGET.left + TARGET.width / 2, 3), 'the item landed on the target control, got ' + tx);
  check(x.r.anim.ring.style.opacity !== '0' && x.r.anim.layer.dataset.phase === 'pulse', 'the target pulses');
  x.advance(OUT.show.end);
  await x.flush();
  check(x.posts.length === 1 && ctl.classList.contains('reveal-hl') && x.went.length === 0, 'Show me: acked once, the control is outlined, no page opens');
  const y = rig({ pending: [mk('vaultshop')] });
  await y.flush(); y.advance(T.CARD + 100);
  y.btn('Show me').click(); y.advance(OUT.show.end + 100); await y.flush();
  check(y.went[0] === '/watch/vault?shop=1', 'no control on this page: Show me opens the vault page after the flight');
  const z = rig({ pending: [mk('vaultshop')], noTarget: true });
  await z.flush(); z.advance(T.CARD + 100);
  z.btn('Show me').click(); z.advance(OUT.show.end + 100); await z.flush();
  check(z.posts.length === 1 && z.went.length === 1, 'a missing target still ends: ack and the page');
}

// 5. reduced motion: crossfade only, 0.65 s, no flight
{
  const x = rig({ pending: [mk('vaultshop')], reduced: true });
  await x.flush();
  x.advance(300);
  check(x.r.anim.scrim.style.backdropFilter === 'none' && tileOf(x).style.display === 'flex', 'reduced: no desaturation, the item fades in');
  const t0 = tileOf(x).style.transform;
  x.advance(400);
  check(op(x) === 1 && tileOf(x).style.transform === t0, 'reduced: card live at 0.65 s, the item never moved');
  x.btn('Later').click();
  x.advance(OUT.reducedEnd + 50); await x.flush();
  check(x.posts.length === 1 && !x.r.anim.active(), 'reduced: Later ends in 0.55 s');
}

// 6. a hidden tab skips the intro
{
  const x = rig({ pending: [mk('vaultshop')], hidden: true });
  await x.flush();
  check(!x.r.anim.active() && !x.r.layer.hidden && x.r.layer.style.opacity !== '0' && x.r.layer.text().includes('Later'), 'hidden tab: no intro, the card is simply there');
}

// 7. an overlay without the flag has no animation (the other rows keep the plain card)
{
  const x = rig({ pending: [mk('word.tough', { anim: false })] });
  await x.flush();
  check(!x.r.anim.active() && !x.r.layer.hidden, 'no anim flag: plain card');
}

// 8. several pending reveals one after another: the first lifts the item, the next shows the emblem
{
  const x = rig({ pending: [mk('vaultshop'), mk('vaultaffinity', { entries: [{ id: 'vaultaffinity', title: 'Tab affinity', text: 'x' }] })] });
  await x.flush(); x.advance(T.CARD + 50);
  check(tileOf(x).dataset.kind === 'item' && x.r.layer.all((e) => e.dataset && e.dataset.overlay === 'vaultshop').length === 1, 'first card, the item');
  x.btn('Later').click(); x.advance(OUT.later.end + 100); await x.flush();
  check(x.r.anim.active() && tileOf(x).dataset.kind === 'emblem' && x.r.layer.all((e) => e.dataset && e.dataset.overlay === 'vaultaffinity').length === 1, 'then the second card, with the emblem');
  x.advance(T.CARD + 50);
  x.btn('Later').click(); x.advance(OUT.later.end + 100); await x.flush();
  check(x.posts.join() === 'vaultshop,vaultaffinity' && x.r.layer.hidden, 'each acked once, then nothing');
}

// 9. older bot: no miss in the overlay: it still plays, the item fades in at the hang spot
{
  const x = rig({ pending: [mk('vaultshop', { miss: undefined })] });
  await x.flush(); x.advance(T.FREEZE + 150);
  const t = tileOf(x);
  check(parseFloat(t.style.opacity) > 0 && parseFloat(t.style.opacity) < 1, 'no miss payload: the item fades in at the hang spot');
}

// 10. grouped overlay (group_reveals true): one card for the three rows; the three controls are outlined
{
  const ents = [{ id: 'vaultshop', title: 'Vault shop', text: 'a' }, { id: 'vaultaffinity', title: 'Tab affinity', text: 'b' }, { id: 'lootfilter', title: 'Main tab filter', text: 'c' }];
  const ctls = [new El('i'), new El('i'), new El('i')];
  const x = rig({ pending: [mk('vault', { entries: ents })], controls: ctls });
  await x.flush(); x.advance(T.CARD + 50);
  check(x.r.layer.text().includes('Main tab filter') && x.r.layer.text().includes('Vault shop'), 'grouped: one card lists all three');
  x.btn('Show me').click(); x.advance(OUT.show.end + 100); await x.flush();
  check(x.posts.length === 1 && x.posts[0] === 'vault' && ctls.every((c) => c.classList.contains('reveal-hl')), 'grouped: one ack, three outlines');
}

// 11. replay from the [?] list saves nothing
{
  const x = rig({ seen: [mk('vaultshop', { acked: true })] });
  await x.flush();
  x.r.help.click();
  const rep = x.btn('Replay');
  check(!!rep, 'the [?] list offers Replay for an animated card');
  rep.click();
  check(x.r.anim.active(), 'replay plays');
  x.advance(T.CARD + 50);
  check(x.r.layer.text().includes('Close'), 'replay card has Close');
  x.btn('Close').click(); x.advance(OUT.later.end + 100); await x.flush();
  check(x.posts.length === 0 && !x.r.anim.active() && x.r.layer.text().includes('Replay'), 'replay saved nothing and returned to the list');
  // Esc during a replay skips to its card, Esc again closes
  x.btn('Replay').click(); x.advance(500); x.esc(); x.advance(16); x.esc(); x.advance(OUT.later.end + 100); await x.flush();
  check(x.posts.length === 0, 'Esc on a replay never posts');
}

// 12. the page's poll re-sending the same pending overlay does not restart or cut the running animation
{
  const x = rig({ pending: [mk('vaultshop')] });
  await x.flush(); x.advance(1000);
  const ph = x.r.anim.phase();
  x.r.apply({ schema: 'watch.reveals/1', pending: [mk('vaultshop'), mk('lootfilter')], seen: [] });
  check(x.r.anim.active() && x.r.anim.phase() === ph, 'a poll with a changed list keeps the running animation');
}

// 13. the intro plays at most once per reveal (card revealonce)
{
  const store = memStore(), shared = { played: new Set(), live: '' };
  const a = rig({ pending: [mk('vaultshop')], store, shared });
  await a.flush(); a.advance(1000);
  check(a.r.anim.active() && a.seenPosts.join() === 'vaultshop' && a.posts.length === 0, 'the intro starts once and tells the bot (seen, not an ack)');
  check(store.m.size === 1, 'the browser mark is written as the intro starts');
  a.advance(T.CARD + 100);
  // leave the Live screen and come back: a new mount, same page
  const b = rig({ pending: [mk('vaultshop')], store, shared });
  await b.flush(); b.advance(500);
  check(!b.r.anim.active() && !b.r.layer.hidden && b.r.layer.text().includes('Show me') && b.seenPosts.length === 0, 'remount: no intro, the card only, nothing posted');
  check(!b.r.help.hidden, 'remount: the [?] is there');
  // page reload: fresh module state, the browser mark still there
  const c = rig({ pending: [mk('vaultshop')], store });
  await c.flush(); c.advance(500);
  check(!c.r.anim.active() && !c.r.layer.hidden && c.seenPosts.length === 0, 'reload with the browser mark: no intro');
  // another device: storage empty, the bot says intro_seen
  const d = rig({ pending: [mk('vaultshop', { intro_seen: true })] });
  await d.flush(); d.advance(500);
  check(!d.r.anim.active() && !d.r.layer.hidden && d.seenPosts.length === 0 && d.r.layer.text().includes('Later'), 'the bot mark alone: no intro, card shown');
  // the poll returning the same reveal again, with and without the mark, does not restart anything
  const e = rig({ pending: [mk('vaultshop', { intro_seen: true })] });
  await e.flush();
  e.r.apply({ schema: 'watch.reveals/1', pending: [mk('vaultshop', { intro_seen: true, how: 'x' })], seen: [] });
  e.r.apply({ schema: 'watch.reveals/1', pending: [mk('vaultshop', { intro_seen: true }), mk('lootfilter')], seen: [] });
  e.advance(500);
  check(!e.r.anim.active(), 'the same reveal polled again never replays');
  // Show me / Later on the card still acknowledge and remove it
  d.btn('Later').click(); d.advance(100); await d.flush();
  check(d.posts.join() === 'vaultshop' && d.r.layer.hidden && !d.r.help.hidden, 'Later acknowledges and the [?] keeps it');
  // replay from the [?] list is explicit and writes nothing
  d.r.help.click();
  const rp = d.btn('Replay');
  check(!!rp, 'Replay is offered after the intro was seen');
  rp.click(); d.advance(500);
  check(d.r.anim.active() && d.seenPosts.length === 0, 'an explicit replay plays and records nothing');
  // one overlay at a time across mounts: a second mount does not start while another intro is on screen
  const sh = { played: new Set(), live: '' }, st = memStore();
  const f = rig({ pending: [mk('vaultshop')], store: st, shared: sh });
  await f.flush(); f.advance(300);
  const g = rig({ pending: [mk('lootfilter')], store: st, shared: sh });
  await g.flush(); g.advance(300);
  check(f.r.anim.active() && !g.r.anim.active(), 'one overlay at a time');
  // storage that throws is survived; the bot mark still holds
  const bad = { getItem: () => { throw new Error('blocked'); }, setItem: () => { throw new Error('blocked'); } };
  const h = rig({ pending: [mk('vaultshop')], store: bad });
  await h.flush(); h.advance(300);
  check(h.r.anim.active() && h.seenPosts.length === 1, 'blocked storage: still plays once and tells the bot');
}

// 14. the three ladder rows in sequence: one after another, once each, intro_seen of a played row skips only that row
{
  const store = memStore(), shared = { played: new Set(), live: '' };
  const ids = ['vaultshop', 'vaultaffinity', 'lootfilter'];
  const x = rig({ pending: ids.map((i) => mk(i)), store, shared });
  await x.flush(); x.advance(T.CARD + 100);
  x.btn('Later').click(); x.advance(OUT.later.end + 100); await x.flush();
  x.advance(300);
  check(x.r.anim.active() && x.seenPosts.join() === 'vaultshop,vaultaffinity', 'the second row plays after the first was answered');
  x.advance(T.CARD + 100);
  x.btn('Later').click(); x.advance(OUT.later.end + 100); await x.flush();
  x.advance(300);
  check(x.r.anim.active() && x.seenPosts.join() === 'vaultshop,vaultaffinity,lootfilter', 'the third row plays');
  x.advance(T.CARD + 100);
  x.btn('Later').click(); x.advance(OUT.later.end + 100); await x.flush();
  check(x.posts.join() === ids.join() && x.seenPosts.length === 3 && x.r.layer.hidden, 'each row: one intro, one ack');
}

if (fails.length) { console.error(JSON.stringify({ fails })); process.exit(1); }
console.log('{"fails":[]}');
