// Your orders strip and the parked / away banner (card vaultorders, TestVaultOrdersJS): every order kind in one list with state, reason, age and Cancel only while it can cancel.
// Cases: hidden when empty, queued, parked, away, running, done, failed (cause and fix), cancelled, the gold chip inside the strip.
import { readFileSync } from 'fs';
import { createRequire } from 'module';
globalThis.dToast = createRequire(import.meta.url)('./toast.cjs');
const dWhy = createRequire(import.meta.url)('./why.cjs');
import { mountVault } from './vault.mjs';
const T = JSON.parse(readFileSync(new URL('./vault.json', import.meta.url), 'utf8'));
const fails = [];
const ok = (c, m) => { if (!c) fails.push(m); };
const mk = (tag) => { const n = { tag, children: [], hidden: false, className: '', textContent: '', dataset: {}, attrs: {}, listeners: {}, disabled: false, value: '', id: '', style: { setProperty() {} },
  classList: { add(c) { n.className += ' ' + c; }, remove() {}, contains() { return false; }, toggle() {} },
  append(...c) { n.children.push(...c); }, appendChild(c) { c.parent = n; n.children.push(c); return c; }, replaceChildren(...c) { n.children = c; c.forEach((x) => { x.parent = n; }); }, setAttribute(k, v) { n.attrs[k] = v; }, getAttribute(k) { return n.attrs[k]; }, removeAttribute(k) { delete n.attrs[k]; },
  addEventListener(e, f) { (n.listeners[e] = n.listeners[e] || []).push(f); }, focus() { doc.activeElement = n; }, contains() { return false; }, querySelectorAll() { return []; }, click() { return fire(n, 'click'); } };
  return n; };
const doc = { activeElement: null, body: mk('body'), createElement: mk, addEventListener() {} };
const tick = () => new Promise((r) => setTimeout(r, 5));
const fire = async (n, e, arg) => { for (const f of n.listeners[e] || []) await f(arg || { key: '', preventDefault() {}, target: n }); await tick(); };
const all = (e, o = []) => { o.push(e); (e.children || []).forEach((c) => { c.parent = e; all(c, o); }); return o; };
const root = mk('div'); doc.body.append(root);
const find = (k) => all(root).find((n) => n.dataset && n.dataset.key === k);
const cls = (c) => all(root).filter((n) => (n.className || '').split(/\s+/).includes(c));
const shownText = (n) => (n.hidden ? '' : (n.children && n.children.length ? n.children.map(shownText).join(' ') : n.textContent || ''));

let clock = 0, timers = [], items = [], act = null, marked = null, cap = null;
const later = (f, ms) => { const t = { f, at: clock + ms }; timers.push(t); return t; };
const clear = (t) => { timers = timers.filter((x) => x !== t); };
const advance = async (ms) => { clock += ms; const due = timers.filter((t) => t.at <= clock); timers = timers.filter((t) => t.at > clock); for (const t of due) await t.f(); await tick(); };
const item = (id, identified, extra) => Object.assign({ id, code: 'cap', name: 'Cap ' + id, state: 'recorded', quality: 'magic', q: 4, ilvl: 5, identified, kind: 'armor', value: 10, pin: false }, extra);
const view = () => ({ schema: 'watch.vault/1', mode: 'on', hero: 'Sorc', total: items.length, offset: 0, limit: 60, items, kinds: [], types: [], act, marked,
  capacity: { count: 4, capacity: 400, pins: 0, pinLimit: 0, percent: 1, level: 'ok' }, upgrade: { available: false, currency: 'Ether', reason: 'x', max: 2400 } });

const get = async (p) => (p === '/api/playcap' ? cap : p === '/api/ether' ? { schema: 'watch.ether/1', enabled: false } : p.startsWith('/api/vault/item/') ? null : view());
let reply = { ok: true };
const posts = [];
const post = async (p, b) => { posts.push([p, b]); return reply; };
const sell = { enabled: true, queued: 0, working: 0, sold: 0, gold: 0 };
const rev = { enabled: true, charges: 0, free: false, balance: 0, queued: 0, working: 0, done: 0, methods: ['gold'], bar: { total: 0, default: '', line: '', options: [] }, gold: { on: true, order: null, stash: 5000, scrollGold: 80, confirmAt: 0, unrevealed: 0 } };
const row = (o) => Object.assign({ id: 'o1', kind: 'keep', state: 'queued', wait: 'safe', items: 2, done: 0, ageSec: 90, cancel: true, ids: ['v1', 'v2'] }, o);
const set = (orders, hero, c) => { act = { reveal: rev, sell, orders, hero: hero || '' }; cap = c === undefined ? null : c; };
const capOn = (parked) => ({ schema: 'watch.playcap/1', enabled: true, minutes: 30, remainingSec: parked ? 0 : 900, parked });
const page = mountVault({ toastHost: root, doc, root, get, post, later, clear, texts: T, now: () => clock });
const strip = () => find('orders');
const text = (k) => { const n = find(k); return n ? shownText(n) : ''; };
const reload = async () => { await page.start(); await tick(); };
const out = {};

items = [item('v1', true), item('v2', true)];
// 1. nothing queued, hero home, cap off: no strip at all
set([], '', null); await reload();
ok(strip().hidden, 'no orders and no banner: the strip is hidden');

// 2. a queued Keep, hero home and ready, not parked: says it waits for the next safe moment; age; Cancel
set([row()], '', capOn(false)); await reload();
out.queued = text('orders');
ok(!strip().hidden && /Take out of the vault \(2\)/.test(out.queued) && /Queued/.test(out.queued) && /given 1 min ago/.test(out.queued), 'queued row: ' + out.queued);
ok(/next safe moment in town/.test(text('order-why-o1')), 'reason when home: ' + text('order-why-o1'));
ok(text('orders-banner') === '', 'no banner when home and not parked');
ok(/resets the play-time clock/.test(text('orders-clock')) && /Sell quote/.test(text('orders-clock')), 'the clock sentence is shown: ' + text('orders-clock'));

// 3. parked: banner says so, the reason becomes parked, what happens to the queue, tap to unpark
set([row()], '', capOn(true)); await reload();
out.parked = text('orders');
ok(/hero is parked/.test(text('orders-banner')) && /1 order waits/.test(text('orders-banner')) && /tap anything to unpark/.test(text('orders-banner')), 'parked banner: ' + text('orders-banner'));
ok(/the hero is parked/i.test(text('order-why-o1')), 'parked reason on the row: ' + text('order-why-o1'));
ok(find('orders-banner').dataset.kind === 'parked', 'banner kind parked');
// parked with an empty queue
set([], '', capOn(true)); await reload();
ok(/Nothing is waiting/.test(text('orders-banner')) && !strip().hidden, 'parked, nothing queued: ' + text('orders-banner'));
// the cap off in the reply: a parked flag without the cap enabled shows nothing
set([], '', { schema: 'watch.playcap/1', enabled: false, parked: true }); await reload();
ok(strip().hidden, 'cap off: no parked banner');

// 4. away from town: banner by cause, queued orders wait for home, instant orders do not
set([row({ wait: 'town' })], 'town', capOn(false)); await reload();
out.away = text('orders');
ok(/away from town/.test(text('orders-banner')) && /1 queued order waits for the hero to be home/.test(text('orders-banner')), 'away banner: ' + text('orders-banner'));
ok(/reach town/.test(text('order-why-o1')), 'away reason: ' + text('order-why-o1'));
set([], 'dead', capOn(false)); await reload();
ok(/hero is dead/.test(text('orders-banner')) && /Identify for gold, Sell and Wear still run/.test(text('orders-banner')), 'dead, nothing queued: ' + text('orders-banner'));

// 5. running (keep in flight, sale credited): no Cancel, no wait reason
set([row({ state: 'running', cancel: false, ids: [] }), row({ id: 's1', kind: 'sale', state: 'running', cancel: false, ids: [], ageSec: 5, items: 3 })], '', capOn(false)); await reload();
out.running = text('orders');
ok(/Running/.test(out.running) && /Sell \(3\)/.test(out.running) && !find('order-cancel-o1') && !find('order-cancel-s1') && !find('order-why-o1'), 'running rows: ' + out.running);

// 6. done: shows, then goes after a minute, and stays gone on the next read
set([row({ id: 's2', kind: 'sale', state: 'done', cancel: false, ids: [], items: 2, done: 2, gold: 340, ageSec: 20 })], '', null); await reload();
out.done = text('orders');
ok(/Sell \(2\)/.test(out.done) && /Done/.test(out.done) && /ended just now/.test(out.done) && !find('order-cancel-s2'), 'done row: ' + out.done);
clock += 61000; page.draw();
ok(strip().hidden, 'an ended order leaves the strip after a minute');

// 7. failed: cause and fix in plain words, stays until dismissed; dismissing removes it
set([row({ id: 's3', kind: 'sale', state: 'failed', cancel: false, ids: [], whyCode: 'room', why: 'the stash has no room', ageSec: 3700 })], '', null); await reload();
out.failed = text('orders');
ok(/Failed/.test(out.failed) && /no room for that much gold/.test(out.failed) && /Spend some stash gold first/.test(out.failed) && /ended 1 h ago/.test(out.failed), 'failed row: ' + out.failed);
clock += 600000; page.draw();
ok(!strip().hidden, 'a failed order stays until dismissed');
await find('order-dismiss-s3').click();
ok(strip().hidden, 'dismissed');
set([row({ id: 'e9', kind: 'equip', state: 'failed', cancel: false, ids: [], why: 'no room in the backpack', ageSec: 30 })], '', null); await reload();
ok(/no room in the backpack/.test(text('orders')) || /press it again/.test(text('orders')), 'an unknown cause still says what to do: ' + text('orders'));

// 8. cancelled shows as such; Cancel on a queued row posts the right route per kind and reads the list back
set([row({ id: 'e1', kind: 'equip', state: 'cancelled', cancel: false, ids: [] })], '', null); await reload();
out.cancelled = text('orders');
ok(/Cancelled/.test(out.cancelled) && /Wear \(2\)/.test(out.cancelled), 'cancelled row: ' + out.cancelled);
set([row({ id: 'e2', kind: 'equip', cancel: true, ids: ['v1'] }), row({ id: 'k2' })], '', capOn(false)); await reload();
await find('order-cancel-e2').click();
ok(posts.some(([p, b]) => p === '/api/vault/equipcancel' && b.ids.join() === 'v1'), 'equip cancel route: ' + JSON.stringify(posts));
await find('order-cancel-k2').click();
ok(posts.some(([p, b]) => p === '/api/vault/cancel' && b.ids.join() === 'v1,v2'), 'keep cancel route');

// 9. the gold order is the step chip inside the strip, with its wait reason and age
set([row({ id: 'g1', kind: 'revealgold', state: 'queued', wait: 'payment', ageSec: 4, items: 2, ids: [] })], '', capOn(false));
act.reveal = Object.assign({}, rev, { gold: Object.assign({}, rev.gold, { order: { id: 'g1', state: 'queued', total: 2, want: 2, done: 0, paid: 0, line: 'x' } }) });
await reload();
ok(!strip().hidden && strip().children.includes(find('reveal-bar-cancel').parent), 'the gold chip sits inside the strip');
ok(/stash to confirm the gold/.test(text('orders')) && /given just now/.test(text('orders')), 'gold row reason and age: ' + text('orders'));

console.log(JSON.stringify({ fails, out }));
