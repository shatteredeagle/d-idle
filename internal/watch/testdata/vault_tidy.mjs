// Per-tab Identify all and Sell all, and the Tidy sheet (card vaulttab, TestVaultTidyJS): vault.js in a stub DOM.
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

let clock = 0, timers = [], items = [], act = null, marked = null, tabsBlk = null;
const later = (f, ms) => { const t = { f, at: clock + ms }; timers.push(t); return t; };
const clear = (t) => { timers = timers.filter((x) => x !== t); };
const advance = async (ms) => { clock += ms; const due = timers.filter((t) => t.at <= clock); timers = timers.filter((t) => t.at > clock); for (const t of due) await t.f(); await tick(); };
const item = (id, identified, extra) => Object.assign({ id, code: 'cap', name: 'Cap ' + id, state: 'recorded', quality: 'magic', q: 4, ilvl: 5, identified, kind: 'armor', value: 10, pin: false }, extra);
const view = () => ({ schema: 'watch.vault/1', mode: 'on', hero: 'Sorc', total: items.length, offset: 0, limit: 60, items, kinds: [], types: [], act, marked, tabs: tabsBlk,
  capacity: { count: 4, capacity: 400, pins: 0, pinLimit: 0, percent: 1, level: 'ok' }, upgrade: { available: false, currency: 'Ether', reason: 'x', max: 2400 } });
const okA = { ok: true };
const get = async (p) => (p === '/api/ether' ? { schema: 'watch.ether/1', enabled: false } : p.startsWith('/api/vault/item/') ? { item: items.find((i) => i.id === decodeURIComponent(p.split('/').pop())), actions: undefined, ...{ item: Object.assign({}, items.find((i) => i.id === decodeURIComponent(p.split('/').pop())), { actions: { pin: okA, unpin: okA, discard: okA, keep: okA, sell: okA, reveal: okA } }) } } : view());
let reply = { ok: true, done: ['v1'] };
const replies = {};
const posts = [];
const post = async (p, b) => { posts.push([p, b]); return replies[p] || reply; };
const gold = (total, order, un, stash) => ({ enabled: true, charges: 0, free: false, balance: 0, queued: 0, working: 0, done: 0, methods: ['gold'],
  bar: { total, default: total ? 'gold' : '', line: '', options: total ? [{ id: 'gold', label: 'Gold', line: 'g', ok: true, count: total, ids: items.map((i) => i.id), cost: total * 80, skipped: [] }] : [] },
  gold: { on: true, order: order || null, stash: stash === undefined ? 5000 : stash, scrollGold: 80, confirmAt: 0, unrevealed: un === undefined ? total : un } });

const sell = { enabled: true, queued: 0, working: 0, sold: 0, gold: 0 };
const page = mountVault({ toastHost: root, doc, root, get, post, later, clear, texts: T, now: () => clock });
const ident = () => find('identify-all');
const sheet = () => cls('vt-sheet')[0];
const tab = (o) => Object.assign({ id: 'main', kind: 'main', name: '', order: 0, grid: true, cols: 8, rows: 12, used: 4, cells: 96, places: [] }, o);
tabsBlk = { version: 7, shelf: 0, tabs: [tab({}), tab({ id: 't1', kind: 'plain', name: 'Rares', order: 1 })] };
const sellView = { enabled: true, instant: true, confirmAt: 2000, queued: 0, working: 0, sold: 0, gold: 0, all: { n: 7, tabs: { main: 4, t1: 3 } } };
const goldTabs = Object.assign(gold(2, null, 3), {});
goldTabs.gold.unrevealedTabs = { main: 2, t1: 1 };
items = [item('v1', false), item('v2', false), item('v3', false)];
act = { reveal: goldTabs, sell: sellView };
await page.start(); await tick(); await tick();
const sellB = () => find('sell-all');

// ---- the open tab scopes both buttons; All tabs keeps the whole vault ----
ok(page.state.tab === 'main', 'opens Main: ' + page.state.tab);
ok(ident().textContent === 'Identify all in Main (2)', 'Identify all names the open tab and its count: ' + ident().textContent);
ok(sellB().textContent === 'Sell all in Main (4)', 'Sell all names the open tab and its count: ' + sellB().textContent);
await find('tab-all').click();
ok(ident().textContent === 'Identify all (3)' && sellB().textContent === 'Sell all (7)', 'All tabs: the whole-vault buttons: ' + ident().textContent + ' / ' + sellB().textContent);
await find('tab-t1').click();
ok(ident().textContent === 'Identify all in Rares (1)' && sellB().textContent === 'Sell all in Rares (3)', 'a named tab shows its name: ' + ident().textContent + ' / ' + sellB().textContent);

// ---- Identify all in the tab: scope tab, the tab id, no ids ----
await ident().click();
ok(!sheet().hidden && shownText(sheet()).includes('Identify 1 items in Rares'), 'the sheet names the tab: ' + shownText(sheet()));
posts.length = 0;
await find('sheet-go').click();
const pl = posts[0] && posts[0][1];
ok(posts[0] && posts[0][0] === '/api/vault/revealgold' && pl.scope === 'tab' && pl.tab === 't1' && pl.confirm === true && !('ids' in pl), 'the order is scope tab with the tab id: ' + JSON.stringify(posts));

// ---- Sell all in the tab: the quote and the order carry the same scope; moving to another tab takes the arm back ----
replies['/api/vault/sellquote'] = { count: 3, total: 9, stash: 10, stashAfter: 19, asked: 3, reasons: [] };
posts.length = 0;
await sellB().click();
ok(posts[0] && posts[0][0] === '/api/vault/sellquote' && posts[0][1].scope === 'tab' && posts[0][1].tab === 't1', 'the quote asks for the tab: ' + JSON.stringify(posts[0]));
ok(sellB().dataset.state === 'confirm', 'armed');
await find('tab-main').click();
ok(sellB().dataset.state !== 'confirm' && sellB().textContent === 'Sell all in Main (4)', 'a tab change disarms: ' + sellB().dataset.state + ' ' + sellB().textContent);
await find('tab-t1').click();
await sellB().click();
posts.length = 0;
replies['/api/vault/sell'] = { ok: true, done: [], sale: { id: 'sa-1', state: 'done', done: 3, items: 3, gold: 9, all: true } };
await sellB().click();
const sp = posts[0] && posts[0][1];
ok(posts[0] && posts[0][0] === '/api/vault/sell' && sp.scope === 'tab' && sp.tab === 't1' && sp.confirm === true && sp.orderId && !('ids' in sp), 'the sale is scope tab with the tab id and an order id: ' + JSON.stringify(posts));

// ---- Tidy: a preview first (nothing written), then the confirm with the preview's version ----
ok(find('tidy') && !find('tidy').hidden && find('tidy').textContent === 'Tidy', 'the Tidy button shows with tabs');
replies['/api/vault/tidy'] = { ok: true, applied: false, ver: 7, n: 3, same: 2, tabs: [{ tab: 'main', name: 'Main', n: 1 }, { tab: 't1', name: 'Rares', n: 2 }], moves: [], left: [{ id: 'x', name: 'Odd Stone', why: 'no room to move it: it stays where it is' }] };
posts.length = 0;
await find('tidy').click();
ok(posts.length === 1 && posts[0][0] === '/api/vault/tidy' && JSON.stringify(posts[0][1]) === '{}', 'the first press is a preview with no confirm: ' + JSON.stringify(posts));
const st = shownText(sheet());
ok(st.includes('Moves 3 items to the tab they belong in') && st.includes('2 stay where they are') && st.includes('Nothing is sold or discarded'), 'the sheet says what happens and what does not: ' + st);
ok(st.includes('Main: 1 items') && st.includes('Rares: 2 items'), 'the sheet lists the destination tabs: ' + st);
ok(st.includes('1 stay where they are:') && st.includes('Odd Stone: no room to move it'), 'the sheet names what stays: ' + st);
ok(find('sheet-go').textContent === 'Tidy 3 items', 'the confirm names the count: ' + find('sheet-go').textContent);
posts.length = 0;
replies['/api/vault/tidy'] = { ok: true, applied: true, ver: 9, n: 3, same: 2, left: [] };
await find('sheet-go').click();
ok(posts[0] && posts[0][0] === '/api/vault/tidy' && posts[0][1].ver === 7 && posts[0][1].confirm === true, 'the confirm sends the previewed version: ' + JSON.stringify(posts[0]));
ok(/Tidied: 3 items moved/.test(shownText(cls('d-toast')[0])), 'the toast: ' + shownText(cls('d-toast')[0]));

// a stale answer says so; an empty plan has no Go button
replies['/api/vault/tidy'] = { ok: true, applied: false, ver: 9, n: 1, same: 4, tabs: [{ tab: 'main', n: 1 }], left: [] };
await find('tidy').click();
replies['/api/vault/tidy'] = { ok: false, code: 'stale', error: 'raw', ver: 10 };
await find('sheet-go').click();
ok(/changed while you looked/.test(shownText(cls('d-toast')[0])), 'stale: ' + shownText(cls('d-toast')[0]));
replies['/api/vault/tidy'] = { ok: true, applied: false, ver: 10, n: 0, same: 5, tabs: [], left: [] };
await find('tidy').click();
ok(shownText(sheet()).includes('Everything is already in place.') && !find('sheet-go'), 'nothing to do: no Go button: ' + shownText(sheet()));
await find('sheet-cancel').click();

// no tabs block (knob off): no Tidy button, whole-vault buttons
tabsBlk = null; page.state.tab = '';
await page.reload(false);
ok(find('tidy').hidden, 'no Tidy without tabs');
ok(ident().textContent === 'Identify all (3)' && sellB().textContent === 'Sell all (7)', 'without tabs the buttons are the whole vault: ' + ident().textContent);

for (const w of dWhy.unexplained(all(root))) fails.push('why: ' + w);
console.log(JSON.stringify({ fails }));
