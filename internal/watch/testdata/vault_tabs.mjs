// Vault tabs on the page (card tabui, TestVaultTabsUIJS): the pure helpers of vault-logic.js, then vault.js in a stub DOM against a fake
// /api/vault: no tabs block means no tab UI; with tabs the bar, the footprint grid, the stack badge, the keyboard move with its POST body,
// the typed refusal text, tab switches, All tabs and the Old vault. Prints {"fails":[...]}.
import { readFileSync } from 'fs';
import { createRequire } from 'module';
globalThis.dToast = createRequire(import.meta.url)('./toast.cjs');
import * as L from './vault-logic.mjs';
import { mountVault } from './vault.mjs';
const T = JSON.parse(readFileSync(new URL('./vault.json', import.meta.url), 'utf8'));
const fails = [];
const ok = (c, m) => { if (!c) fails.push(m); };
const eq = (a, b, m) => ok(JSON.stringify(a) === JSON.stringify(b), m + ': ' + JSON.stringify(a));

// ---- the helpers ----
const tab = (o) => Object.assign({ id: 'main', kind: 'main', grid: true, cols: 8, rows: 12, cells: 96, used: 0, places: [] }, o);
const armor = { at: { tab: 'main', x: 0, y: 0, w: 2, h: 3 }, code: 'qui', ids: ['a'] };
const gems = { at: { tab: 'main', x: 3, y: 0, w: 1, h: 1 }, code: 'gcb', ids: ['g1', 'g2', 'g3'] };
const t0 = tab({ places: [armor, gems] });
eq(L.cellAt({ left: 10, top: 20, width: 80, height: 120 }, 8, 12, 15, 25), { x: 0, y: 0 }, 'cellAt top left');
eq(L.cellAt({ left: 10, top: 20, width: 80, height: 120 }, 8, 12, 89, 139), { x: 7, y: 11 }, 'cellAt bottom right');
eq(L.cellAt({ left: 10, top: 20, width: 80, height: 120 }, 8, 12, 91, 30), null, 'cellAt outside');
eq(L.fitAt(t0, { x: 4, y: 4, w: 2, h: 2 }, ['x'], 'lgl'), 'free', 'free cells');
eq(L.fitAt(t0, { x: 1, y: 2, w: 2, h: 2 }, ['x'], 'lgl'), 'overlap', 'touching the armor');
eq(L.fitAt(t0, { x: 7, y: 0, w: 2, h: 2 }, ['x'], 'lgl'), 'outside', 'sticks out on the right');
eq(L.fitAt(t0, { x: -1, y: 0, w: 1, h: 1 }, ['x'], 'gcb'), 'outside', 'negative');
eq(L.fitAt(t0, { x: 3, y: 0, w: 1, h: 1 }, ['g9'], 'gcb'), 'stack', 'onto a stack of the same code');
eq(L.fitAt(t0, { x: 3, y: 0, w: 1, h: 1 }, ['g9', 'g8', 'g7'], 'gcb'), 'overlap', 'a stack over 5 is no stack');
eq(L.fitAt(t0, { x: 3, y: 0, w: 1, h: 1 }, ['r1'], 'rin'), 'overlap', 'another code on a stack');
eq(L.fitAt(t0, { x: 0, y: 1, w: 2, h: 3 }, ['a'], 'qui'), 'free', 'the item leaves its own place');
eq(L.fitAt(tab({ grid: false }), { x: 0, y: 0, w: 1, h: 1 }, [], 'gcb'), 'outside', 'no grid');
eq(L.moveBody(7, ['g1', 'g2'], 'main', 4, 5), { ver: 7, moves: [{ id: 'g1', at: { tab: 'main', x: 4, y: 5 } }, { id: 'g2', at: { tab: 'main', x: 4, y: 5 } }] }, 'a stack moves as one batch');
eq(L.moveBody(7, ['a'], 't2'), { ver: 7, moves: [{ id: 'a', at: { tab: 't2' } }] }, 'first fit has no x and y');
ok(L.moveWhy({ code: 'tab_full', error: 'raw' }, T, { w: 2, h: 3 }) === 'That tab has no room for a 2 by 3 item.', 'tab_full with the size');
ok(L.moveWhy({ code: 'nope', error: 'the raw sentence' }, T) === 'the raw sentence', 'an unknown code shows the server sentence');
ok(L.moveWhy(null, T) === T.noAnswer, 'no answer');
for (const c of ['stale', 'tabs_off', 'overlap', 'outside', 'unknown_tab', 'tab_full', 'slot', 'shelf', 'footprint', 'moves', 'at', 'ver', 'tab', 'order', 'name', 'missing', 'state', 'body']) ok(T.refusals[c], 'no text for the move refusal ' + c);
const ps = [{ at: { x: 0, y: 0, w: 2, h: 3 } }, { at: { x: 3, y: 0, w: 1, h: 1 } }, { at: { x: 2, y: 4, w: 1, h: 3 } }, { at: { x: 0, y: 5, w: 1, h: 1 } }];
eq([L.neighbour(ps, 0, 'right'), L.neighbour(ps, 1, 'left'), L.neighbour(ps, 0, 'down'), L.neighbour(ps, 3, 'up'), L.neighbour(ps, 1, 'up')], [1, 0, 3, 0, -1], 'neighbours');
eq(L.reorder(['main', 't1', 't2', 't3'], 't3', 'main'), ['t3', 'main', 't1', 't2'], 'to the front');
eq(L.reorder(['main', 't1', 't2', 't3'], 'main', ''), ['t1', 't2', 't3', 'main'], 'to the end');
eq(L.reorder(['main', 't1'], 'x', 'main'), ['main', 't1'], 'unknown tab: unchanged');
const tv = { tabs: [tab({ id: 't1', kind: 'plain' }), tab({ id: 'main' })], shelf: 0 };
eq([L.pickTab(tv, ''), L.pickTab(tv, 't1'), L.pickTab(tv, 'gone'), L.pickTab(tv, 'shelf'), L.pickTab(Object.assign({}, tv, { shelf: 2 }), 'shelf'), L.pickTab(tv, 'all'), L.pickTab(null, 't1')], ['main', 't1', 'main', 'main', 'shelf', 'all', ''], 'pickTab');
eq([L.tabTitle({ id: 'main', kind: 'main' }, 0, T.tabs), L.tabTitle({ id: 't3', kind: 'plain' }, 0, T.tabs), L.tabTitle({ id: 't3', kind: 'plain', name: 'Rares' }, 1, T.tabs), L.tabTitle({ id: 'x', kind: 'plain' }, 4, T.tabs), L.tabTitle({ id: 'gems', kind: 'gems', grid: false }, 2, T.tabs)], ['Main', 'Tab 3', 'Rares', 'Tab 5', 'Gems'], 'titles: stable numbers from the id');
eq(L.tabUsage(tab({ used: 14 }), T.tabs), { text: '14/96', full: false }, 'usage');
eq(L.tabUsage(tab({ used: 96 }), T.tabs), { text: '96/96 full', full: true }, 'full says so in text');
ok(new URLSearchParams(L.toQuery(L.defaultFilters(), { tab: 'shelf', limit: 5 })).get('tab') === 'shelf', 'the query carries the tab');
ok(L.toQuery(L.defaultFilters(), { tab: '' }) === '', 'no tab, no key');

// ---- the page in a stub DOM ----
const mk = (tag) => { const n = { tag, children: [], hidden: false, className: '', textContent: '', dataset: {}, attrs: {}, listeners: {}, disabled: false, value: '', id: '', style: { setProperty(k, v) { n.style[k] = v; } },
  classList: { add(c) { n.className += ' ' + c; }, remove() {}, contains(c) { return (' ' + n.className + ' ').includes(' ' + c + ' '); }, toggle() {} },
  append(...c) { c.forEach((x) => { x.parent = n; }); n.children.push(...c); }, appendChild(c) { c.parent = n; n.children.push(c); return c; }, replaceChildren(...c) { n.children = c; c.forEach((x) => { x.parent = n; }); },
  remove() { if (n.parent) n.parent.children = n.parent.children.filter((c) => c !== n); }, setAttribute(k, v) { n.attrs[k] = v; }, getAttribute(k) { return n.attrs[k]; }, removeAttribute(k) { delete n.attrs[k]; },
  closest(sel) { const c = sel.replace(/^\./, ''); for (let x = n; x; x = x.parent) if ((' ' + x.className + ' ').includes(' ' + c + ' ')) return x; return null; },
  addEventListener(e, f) { (n.listeners[e] = n.listeners[e] || []).push(f); }, focus() { doc.activeElement = n; }, contains() { return false; }, querySelectorAll() { return []; }, click() { return fire(n, 'click'); } };
  return n; };
const doc = { activeElement: null, body: mk('body'), createElement: mk, addEventListener() {} };
const tick = () => new Promise((r) => setTimeout(r, 5));
const fire = async (n, e, arg) => { for (const f of n.listeners[e] || []) await f(Object.assign({ key: '', preventDefault() {}, target: n }, arg)); await tick(); };
const all = (e, o = []) => { o.push(e); (e.children || []).forEach((c) => { c.parent = e; all(c, o); }); return o; };
const root = mk('div'); doc.body.append(root);
const find = (k) => all(root).find((n) => n.dataset && n.dataset.key === k);
const shownText = (n) => (n.hidden ? '' : (n.children && n.children.length ? n.children.map(shownText).join(' ') : n.textContent || ''));

const row = (id, code, name, w, h, at) => Object.assign({ id, code, name, state: 'recorded', quality: 'normal', q: 2, ilvl: 5, identified: true, kind: 'armor', value: 3, pin: false, w, h }, at ? { at } : {});
const recs = [row('a', 'qui', 'Quilted Armor', 2, 3, armor.at), row('g1', 'gcb', 'Chipped Sapphire', 1, 1, gems.at), row('g2', 'gcb', 'Chipped Sapphire', 1, 1, gems.at), row('g3', 'gcb', 'Chipped Sapphire', 1, 1, gems.at),
  row('o1', 'buc', 'Buckler', 2, 2, null)];
let tabsOn = false;
const tabsBlock = () => ({ version: 7, shelf: 1, tabs: [tab({ used: 7, places: [armor, gems] }), tab({ id: 't1', kind: 'plain', places: [] }), tab({ id: 't2', kind: 'plain', used: 96, places: [] })] });
const gets = [], posts = [];
const get = async (p) => {
  gets.push(p);
  if (p === '/api/ether') return { schema: 'watch.ether/1', enabled: false };
  const q = new URLSearchParams(p.split('?')[1] || ''), tb = q.get('tab'), s = q.get('q');
  let items = recs.slice();
  if (tabsOn && tb === 'shelf') items = items.filter((r) => !r.at); else if (tabsOn && tb) items = items.filter((r) => r.at && r.at.tab === tb);
  if (s) items = items.filter((r) => r.name.toLowerCase().includes(s));
  const v = { schema: 'watch.vault/1', mode: 'on', hero: 'Sorc', total: items.length, offset: 0, limit: 200, items, kinds: [], types: [], marked: null,
    capacity: { count: recs.length, capacity: 400, pins: 0, pinLimit: 0, percent: 1, level: 'ok' }, upgrade: { available: false, currency: 'Ether', reason: 'x', max: 2400 } };
  if (tabsOn) v.tabs = tabsBlock();
  return v;
};
let moveReply = { ok: true, version: 8 };
const post = async (route, body) => { posts.push({ route, body }); return route === '/api/vault/move' ? moveReply : { ok: true, version: 8 }; };
const later = (f) => ({ f }), clear = () => {};

// knob off: today's page, no tab bar, no tab query
let page = mountVault({ toastHost: root, doc, root, get, post, later, clear, texts: T, now: () => 0 });
await page.start(); await tick();
const bar = () => all(root).find((n) => n.tag === 'nav' && (n.className || '').includes('vt-tabs'));
ok(bar() && bar().hidden, 'knob off: the tab bar is hidden');
ok(page.state.tab === '' && page.grid.dataset.mode === 'grid', 'knob off: no tab, the slot grid: ' + page.grid.dataset.mode);
ok(!gets.some((g) => g.includes('tab=')), 'knob off: no tab in any query');
ok(!find('tab-main'), 'knob off: no tab buttons');

// knob on
tabsOn = true; root.replaceChildren(); gets.length = 0;
page = mountVault({ toastHost: root, doc, root, get, post, later, clear, texts: T, now: () => 0 });
await page.start(); await tick(); await tick();
ok(page.state.tab === 'main', 'tabs: opens Main: ' + page.state.tab);
ok(gets.some((g) => g.includes('tab=main')), 'reads the main tab');
ok(!bar().hidden, 'the tab bar shows');
ok(shownText(find('tab-main')).includes('Main') && shownText(find('tab-main')).includes('7/96'), 'Main label with used cells: ' + shownText(find('tab-main')));
ok(shownText(find('tab-t2')).includes('96/96 full'), 'a full tab says full');
ok(shownText(find('tab-shelf')).includes('Old vault (1)'), 'Old vault chip');
ok(find('tab-all'), 'All tabs');
ok(page.grid.dataset.mode === 'tab', 'the footprint grid: ' + page.grid.dataset.mode);
const cells = page.grid.children.filter((c) => c.dataset.place !== undefined);
ok(cells.length === 2, 'one element per place (the stack once): ' + cells.length);
const ac = cells.find((c) => c.dataset.vid === 'a'), gc = cells.find((c) => c.dataset.vid === 'g1');
ok(ac && ac.style.gridColumn === '1 / span 2' && ac.style.gridRow === '1 / span 3', 'the armor spans 2 by 3: ' + (ac && ac.style.gridColumn + ' ' + ac.style.gridRow));
ok(gc && gc.children.some((x) => x.dataset.tag === 'stack' && x.textContent === '3'), 'stack badge 3');
ok(gc && /3 in this stack/.test(gc.attrs['aria-label']), 'the stack count is in the name');
ok(page.grid.children.filter((c) => (c.className || '').includes('vt-tcell')).length === 96, '96 background cells');
ok(!/usable|would be skipped|would not be recorded/i.test(shownText(root)), 'no hint from the vault contents');
// keyboard: pick up the armor, three down, put down
const gridKey = (key, target, extra) => fire(page.grid, 'keydown', Object.assign({ key, target }, extra));
await gridKey('m', ac); await gridKey('ArrowDown', ac); await gridKey('ArrowDown', ac); await gridKey('ArrowDown', ac); await gridKey('Enter', ac); await tick();
const mv = posts.filter((p) => p.route === '/api/vault/move');
eq(mv[0] && mv[0].body, { ver: 7, moves: [{ id: 'a', at: { tab: 'main', x: 0, y: 3 } }] }, 'the keyboard move posts one batch with the version');
ok(/Moved\./.test(shownText(root)), 'Moved toast');
// a refused move: the typed text, with the size
moveReply = { ok: false, version: 7, code: 'overlap', error: 'position overlaps another item' };
await gridKey('m', ac); await gridKey('ArrowRight', ac); await gridKey('Enter', ac); await tick();
ok(/That place is taken: drop the 2 by 3 item/.test(shownText(root)), 'overlap refusal in plain words');
moveReply = { ok: false, version: 9, code: 'stale', error: 'x' };
await gridKey('M', gc, { shiftKey: true }); await gridKey('ArrowRight', gc); await gridKey('Enter', gc); await tick();
const last = posts.filter((p) => p.route === '/api/vault/move').pop();
eq(last.body.moves.map((m) => m.id), ['g3'], 'Shift+M takes one unit off the stack');
ok(/The vault changed while you moved it/.test(shownText(root)), 'stale refusal');
// Escape puts it back without a POST
const n0 = posts.length;
await gridKey('m', ac); await gridKey('ArrowDown', ac); await gridKey('Escape', ac); await tick();
ok(posts.length === n0, 'Escape sends nothing');
// tab switches, All tabs, Old vault
gets.length = 0; await find('tab-t1').click(); await tick();
ok(page.state.tab === 't1' && gets.some((g) => g.includes('tab=t1')), 'tab 1 read: ' + gets.join(' '));
ok(page.grid.dataset.mode === 'tab' && page.grid.children.filter((c) => c.dataset.place !== undefined).length === 0, 'an empty tab is still a grid');
gets.length = 0; await find('tab-all').click(); await tick();
ok(page.state.tab === 'all' && page.state.mode === 'list' && page.grid.dataset.mode === 'list', 'All tabs is the list');
ok(gets.some((g) => g.startsWith('/api/vault') && !g.includes('tab=') && g !== '/api/ether'), 'All tabs reads every record');
ok(page.state.items.length === recs.length, 'every record in the list');
gets.length = 0; await find('tab-shelf').click(); await tick();
ok(gets.some((g) => g.includes('tab=shelf')), 'Old vault read');
ok(!find('shelf-note').hidden && /Old vault: 1 items/.test(find('shelf-note').textContent), 'shelf note');
// the card's Move to tab on a shelf item
const oc = all(page.grid).find((c) => c.dataset && c.dataset.vid === 'o1');
moveReply = { ok: true, version: 8 }; await fire(page.grid, 'click', { target: oc }); await tick();
const sel = find('d-moveto-tab');
ok(sel && sel.children.length === 3, 'Move to tab lists the tabs');
sel.value = 't1'; await find('d-moveto-go').click(); await tick();
eq(posts.filter((p) => p.route === '/api/vault/move').pop().body, { ver: 7, moves: [{ id: 'o1', at: { tab: 't1' } }] }, 'shelf to a tab: first fit');
// reorder by keyboard on a tab label
await fire(find('tab-t1'), 'keydown', { key: 'ArrowLeft', altKey: true }); await tick();
eq(posts.filter((p) => p.route === '/api/vault/tabs').pop().body, { ver: 7, order: ['t1', 'main', 't2'] }, 'Alt+Left moves the tab in the order');
// bug fix (vaultart): an item the filter left out is a dimmed place; it draws the place's icon and name, never the 3-letter code
{
  const pl = (id, code, name, art, tint, x, y, w, h) => Object.assign({ at: { tab: 'main', x, y, w, h }, code, ids: [id] }, name ? { name } : {}, art ? { art } : {}, tint ? { tint } : {});
  const places = [pl('p1', 'skc', 'Skull Cap', 'invskc', '', 0, 0, 2, 2), pl('p2', 'opl', 'Ornate Plate', 'invopl', 't1c2', 2, 0, 2, 3), pl('p3', 'hbw', '', '', '', 4, 0, 2, 3), pl('p4', 'sbw', 'Short Bow', '', '', 6, 0, 2, 3)];
  const g2 = async (p) => (p === '/api/ether' ? { schema: 'watch.ether/1', enabled: false }
    : { schema: 'watch.vault/1', mode: 'on', hero: 'Pala', total: 0, offset: 0, limit: 200, items: [], kinds: [], types: [], marked: null, tabs: { version: 1, shelf: 0, tabs: [tab({ used: 9, places })] },
      capacity: { count: 4, capacity: 400, pins: 0, pinLimit: 0, percent: 1, level: 'ok' }, upgrade: { available: false, currency: 'Ether', reason: 'x', max: 2400 } });
  root.replaceChildren();
  const pg = mountVault({ toastHost: root, doc, root, get: g2, post, later, clear, texts: T, now: () => 0 });
  await pg.start(); await tick(); await tick();
  const dims = pg.grid.children.filter((c) => (c.className || '').includes('vt-dimcell'));
  ok(dims.length === 4, 'four dimmed places: ' + dims.length);
  const imgOf = (d) => d.children.find((x) => x.tag === 'img');
  ok(imgOf(dims[0]) && imgOf(dims[0]).attrs.src === '/watch/art/item-invskc.png', 'dim cell icon: ' + (imgOf(dims[0]) && imgOf(dims[0]).attrs.src));
  ok(imgOf(dims[1]) && imgOf(dims[1]).attrs.src === '/watch/art/item-invopl~t1c2.png', 'dim cell icon carries the tint');
  ok(!imgOf(dims[2]) && !imgOf(dims[3]), 'no art in the place: no img');
  ok(/Skull Cap/.test(shownText(dims[0])) && /Item/.test(shownText(dims[2])) && /Short Bow/.test(shownText(dims[3])), 'dim cells show the name, or the generic word');
  ok(!/\b(skc|opl|hbw|sbw)\b/.test(shownText(pg.grid) + dims.map((d) => d.attrs['aria-label']).join(' ')), 'no 3-letter code anywhere in the grid');
  imgOf(dims[0]).listeners.error[0]();
  ok(!imgOf(dims[0]) && /Skull Cap/.test(shownText(dims[0])), 'a failed icon load keeps the name');
  // a listed row without a stored name never shows its code either
  const nameless = { schema: 'watch.vault/1', mode: 'on', hero: 'Pala', total: 1, offset: 0, limit: 200, kinds: [], types: [], marked: null, tabs: { version: 1, shelf: 0, tabs: [tab({ used: 4, places: [pl('n1', 'xyz', '', '', '', 0, 0, 2, 2)] })] },
    items: [row('n1', 'xyz', '', 2, 2, { tab: 'main', x: 0, y: 0, w: 2, h: 2 })], capacity: { count: 1, capacity: 400, pins: 0, pinLimit: 0, percent: 1, level: 'ok' }, upgrade: { available: false, currency: 'Ether', reason: 'x', max: 2400 } };
  root.replaceChildren();
  const pg2 = mountVault({ toastHost: root, doc, root, get: async (p) => (p === '/api/ether' ? { schema: 'watch.ether/1', enabled: false } : nameless), post, later, clear, texts: T, now: () => 0 });
  await pg2.start(); await tick(); await tick();
  const nc = pg2.grid.children.find((c) => c.dataset && c.dataset.vid === 'n1');
  ok(nc && !/xyz/.test(shownText(nc) + nc.attrs['aria-label']) && /Item/.test(shownText(nc)), 'an unnamed row shows the generic word, not its code');
}
// bug fix (vaultdim): a place the active filter leaves out is dimmed, and dim is only how it looks: it stays a tappable cell
{
  const pl = (id, x) => ({ at: { tab: 'main', x, y: 0, w: 2, h: 3 }, code: 'hbw', ids: [id], name: 'Bow ' + id });
  const places = [pl('d1', 0), pl('d2', 2), pl('d3', 4)];
  const rows = ['d1', 'd2', 'd3'].map((id, i) => row(id, 'hbw', 'Bow ' + id, 2, 3, places[i].at));
  const fetched = [];
  const run = async (kept, filters) => {
    const g = async (p) => {
      if (p === '/api/ether') return { schema: 'watch.ether/1', enabled: false };
      if (p.startsWith('/api/vault/item/')) { fetched.push(p); const id = decodeURIComponent(p.split('/').pop()); return { schema: 'watch.vaultitem/1', item: rows.find((r) => r.id === id), lines: [], actions: {} }; }
      const items = rows.filter((r) => kept.includes(r.id));
      return { schema: 'watch.vault/1', mode: 'on', hero: 'Pala', total: items.length, offset: 0, limit: 200, items, kinds: [], types: [], marked: null, tabs: { version: 1, shelf: 0, tabs: [tab({ used: 9, places })] },
        capacity: { count: 3, capacity: 400, pins: 0, pinLimit: 0, percent: 1, level: 'ok' }, upgrade: { available: false, currency: 'Ether', reason: 'x', max: 2400 } };
    };
    root.replaceChildren();
    const pg = mountVault(Object.assign({ toastHost: root, doc, root, get: g, post, later, clear, texts: T, now: () => 0 }, filters ? { filters } : {}));
    await pg.start(); await tick(); await tick();
    const dim = (c) => (c.className || '').includes('vt-dimcell');
    return { pg, dims: pg.grid.children.filter((c) => c.dataset.place !== undefined && dim(c)), live: pg.grid.children.filter((c) => c.dataset.place !== undefined && !dim(c)) };
  };
  let r = await run(['d1', 'd2', 'd3']);
  ok(r.dims.length === 0 && r.live.length === 3, 'filter off: nothing is dimmed: ' + r.dims.length);
  r = await run(['d2'], Object.assign(L.defaultFilters(), { type: 'weap' }));
  ok(r.dims.length === 2 && r.live.length === 1 && r.live[0].dataset.vid === 'd2', 'filter on, a mix: only the two left out are dim: ' + r.dims.length);
  ok(r.dims.every((c) => c.tag === 'button' && c.type === 'button' && c.dataset.vid), 'a dim cell is a real button with its item id');
  await fire(r.pg.grid, 'click', { target: r.dims[0] });
  ok(r.pg.state.detailId === 'd1' && fetched.includes('/api/vault/item/d1') && r.pg.state.dimRow && r.pg.state.dimRow.id === 'd1', 'a tap on a dimmed item opens its card: ' + r.pg.state.detailId);
  ok(r.pg.state.sel.size === 0, 'a dimmed item is never put in the selection');
  await fire(r.pg.grid, 'click', { target: r.live[0] });
  ok(r.pg.state.detailId === 'd2', 'a tap on a lit item still opens it');
  r = await run([], Object.assign(L.defaultFilters(), { type: 'gone' }));
  ok(r.dims.length === 3 && r.live.length === 0, 'a filter that matches nothing dims all three');
  await fire(r.pg.grid, 'click', { target: r.dims[2] });
  ok(r.pg.state.detailId === 'd3', 'even then every dimmed item can be tapped: ' + r.pg.state.detailId);
}
// the filter bar and no remembered slot (user decision 2026-11-30): a stored vt-slot is not restored; any filter shows the bar; a tap clears it
{
  const store = { 'vt-slot': 'weap' }; const got = [];
  globalThis.localStorage = { getItem: (k) => (k in store ? store[k] : null), setItem: (k, v) => { store[k] = String(v); } };
  const g = async (p) => { got.push(p); return get(p); };
  root.replaceChildren(); tabsOn = false;
  const pg = mountVault({ toastHost: root, doc, root, get: g, post, later, clear, texts: T, now: () => 0 });
  await pg.start(); await tick(); await tick();
  const fb = () => find('filter-bar');
  ok(pg.state.f.type === '', 'a stored vt-slot is not restored at boot: ' + pg.state.f.type);
  ok(!got.some((u) => u.includes('type=weap')), 'no list read carries the stored slot: ' + got.join(' '));
  ok(fb() && fb().hidden, 'a fresh boot shows no filter bar');
  const chip = all(root).find((n) => n.dataset && n.dataset.slot === 'weap');
  if (chip) { await fire(chip, 'click'); } else { pg.state.f.type = 'weap'; await fire(find('filters-toggle'), 'click'); }
  pg.state.f.type = 'weap'; pg.state.f.q = 'bow'; await tick();
  await fire(find('chip-kept'), 'click'); await tick();
  ok(!fb().hidden && /^Filter active: .*Weapons.*\. Tap to clear$/.test(fb().textContent), 'a filter shows the bar: ' + fb().textContent);
  ok(store['vt-slot'] === 'weap', 'the page writes nothing to vt-slot itself');
  await fire(fb(), 'click'); await tick();
  ok(fb().hidden && pg.state.f.type === '' && pg.state.f.state === '' && pg.state.f.q === '', 'a tap on the bar clears every filter: ' + JSON.stringify(pg.state.f));
  delete globalThis.localStorage;
}
console.log(JSON.stringify({ fails }));
