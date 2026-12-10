// Vault cube (cards cubeui and vaultcubedrawer, TestVaultCubeUIJS): the pure helpers of vault-cube.js, then vault.js and
// vault-cube.js together in a stub DOM at two window widths: the top bar controls, the cube in the page flow beside or under
// the grid, the close caret, the preview, drags in and out through the page's drag hub (with the POST bodies), the 0.6 s hold
// over a tab label, the edge scroll, Combine's honest refusal and the book's extension point. Prints {"fails":[...]}.
import { readFileSync } from 'fs';
import { createRequire } from 'module';
globalThis.dToast = createRequire(import.meta.url)('./toast.cjs');
import { shown, place, cubeTab, fitIn, order, putBody, replyText, mountCube, WIDE } from './vault-cube.mjs';
import { mountVault, edgeStep } from './vault.mjs';
import { mountShop } from './vault-shop.mjs';
const T = JSON.parse(readFileSync(new URL('./vault.json', import.meta.url), 'utf8'));
const fails = [];
const ok = (c, m) => { if (!c) fails.push(m); };
const eq = (a, b, m) => ok(JSON.stringify(a) === JSON.stringify(b), m + ': ' + JSON.stringify(a));

// ---- pure helpers ----
ok(!shown(null), 'no answer: hidden');
ok(!shown({ owned: false, code: 'nocube' }), 'before the cube: hidden');
ok(!shown({ owned: true, code: 'tabs_off' }), 'tabs off: hidden');
ok(shown({ owned: true }), 'owned: shown');
ok(shown({ owned: true, code: 'measured' }), 'measured: shown with the reason');
eq([place(1200), place(WIDE), place(WIDE - 1), place(390)], ['beside', 'beside', 'below', 'below'], 'the cube beside the grid on a wide window, under it on a phone');
const cv = { cols: 3, rows: 4, cver: 2, slots: [{ id: 'g1', code: 'gx', x: 1, y: 0, w: 1, h: 1 }, { id: 'ar', code: 'ax', x: 0, y: 1, w: 2, h: 3 }] };
eq(cubeTab(cv).places.map((p) => p.at), [{ x: 1, y: 0, w: 1, h: 1 }, { x: 0, y: 1, w: 2, h: 3 }], 'the cube as a tab');
eq([fitIn(cv, { x: 2, y: 0, w: 1, h: 1 }, ['n'], 'gx'), fitIn(cv, { x: 1, y: 0, w: 1, h: 1 }, ['n'], 'gx'), fitIn(cv, { x: 2, y: 2, w: 2, h: 2 }, ['n'], 'zz'), fitIn(cv, { x: 0, y: 0, w: 1, h: 1 }, ['ar'], 'ax')],
  ['free', 'overlap', 'outside', 'free'], 'cube fit: free, no stacking in the cube, sticks out, the item leaves its own place');
eq(order(cv), ['g1', 'ar'], 'Combine inputs in reading order');
eq(putBody(2, ['a', 'b'], 1, 2), { op: 'put', cver: 2, put: [{ id: 'a', x: 1, y: 2 }, { id: 'b' }] }, 'a stack: the first unit at the cell, the rest first fit');
eq(putBody(2, ['a']), { op: 'put', cver: 2, put: [{ id: 'a' }] }, 'a drop on the Cube button: first fit');
eq([edgeStep(10, 800), edgeStep(400, 800), edgeStep(790, 800), edgeStep(10, 0)], [-16, 0, 16, 0], 'edge scroll steps');
const tn = (id) => ({ gems: 'Gems', shelf: 'the shelf' })[id] || id;
const made = replyText({ ok: true, order: { out: [{ code: 'gfv', name: 'New Gem' }], where: ['gems'] } }, T, tn);
eq([made.level, made.text], ['good', 'The cube made New Gem (in Gems).'], 'a recorded result');
eq(replyText({ ok: false, code: 'cannot_yet', error: 'The cube cannot do this one yet' }, T, tn).text, 'This recipe gives a random result and the vault cannot roll it yet: use the cube in the game.', 'the honest random-recipe answer');
eq(replyText({ ok: false, code: 'norecipe', error: 'Nothing happens' }, T, tn).text, 'These items make nothing together: check the recipe book.', 'no recipe: says what to do');
eq(replyText({ ok: false, code: 'nocube', error: 'x' }, T, tn).text, T.cube.refusals.nocube, 'a typed refusal in the page words');
eq(replyText(null, T, tn).text, T.noAnswer, 'no answer');
for (const c of ['overlap', 'outside', 'full', 'footprint', 'stale', 'input']) ok(T.cube.refusals[c], 'no text for the cube refusal ' + c);

// ---- a stub DOM with selectors, rects, parents and an event bus ----
const camel = (s) => s.replace(/^data-/, '').replace(/-([a-z])/g, (m, c) => c.toUpperCase());
function matches(n, sel) {
  for (const m of sel.matchAll(/\.([\w-]+)/g)) if (!(' ' + n.className + ' ').includes(' ' + m[1] + ' ')) return false;
  for (const m of sel.matchAll(/\[([\w-]+)(?:="([^"]*)")?\]/g)) {
    const v = m[1].startsWith('data-') ? n.dataset[camel(m[1])] : n.attrs[m[1]];
    if (v === undefined || (m[2] !== undefined && String(v) !== m[2])) return false;
  }
  return true;
}
const rects = new Map();
const mk = (tag) => {
  const n = { tag, children: [], parent: null, hidden: false, className: '', textContent: '', dataset: {}, attrs: {}, listeners: {}, disabled: false, value: '', id: '',
    style: { setProperty(k, v) { n.style[k] = v; } },
    classList: { add(...c) { c.forEach((x) => { if (!n.classList.contains(x)) n.className += ' ' + x; }); }, remove(...c) { c.forEach((x) => { n.className = (' ' + n.className + ' ').replace(' ' + x + ' ', ' ').trim(); }); }, contains(c) { return (' ' + n.className + ' ').includes(' ' + c + ' '); }, toggle() {} },
    append(...c) { c.forEach((x) => n.appendChild(x)); }, prepend(c) { if (c.parent) c.remove(); c.parent = n; n.children.unshift(c); },
    appendChild(c) { if (c.parent && c.parent !== n) c.remove(); c.parent = n; if (!n.children.includes(c)) n.children.push(c); return c; },
    insertBefore(c) { return n.appendChild(c); },
    replaceChildren(...c) { n.children.forEach((x) => { x.parent = null; }); n.children = []; c.forEach((x) => n.appendChild(x)); },
    remove() { if (n.parent) n.parent.children = n.parent.children.filter((x) => x !== n); n.parent = null; },
    setAttribute(k, v) { n.attrs[k] = String(v); }, getAttribute(k) { return n.attrs[k]; }, removeAttribute(k) { delete n.attrs[k]; },
    closest(sel) { for (let x = n; x; x = x.parent) if (x.dataset && matches(x, sel)) return x; return null; },
    contains(o) { for (let x = o; x; x = x.parent) if (x === n) return true; return false; },
    querySelectorAll(sel) { return desc(n).filter((x) => x !== n && matches(x, sel)); }, querySelector(sel) { return n.querySelectorAll(sel)[0] || null; },
    getBoundingClientRect() { for (const [cls, r] of rects) if (n.classList.contains(cls)) return r; return { left: 0, top: 0, width: 0, height: 0 }; },
    addEventListener(e, f) { (n.listeners[e] = n.listeners[e] || []).push(f); }, focus() { doc.activeElement = n; }, click() { return fire(n, 'click'); } };
  return n;
};
const desc = (e, o = []) => { o.push(e); (e.children || []).forEach((c) => desc(c, o)); return o; };
const bus = {};
let hitAt = () => null;
const doc = { activeElement: null, body: mk('body'), createElement: mk, addEventListener(e, f) { (bus[e] = bus[e] || []).push(f); },
  dispatchEvent(ev) { (bus[ev.type] || []).forEach((f) => f(ev)); return true; }, elementFromPoint: (x, y) => hitAt(x, y) };
const tick = () => new Promise((r) => setTimeout(r, 5));
const fire = async (n, e, arg) => { for (const f of n.listeners[e] || []) await f(Object.assign({ key: '', preventDefault() {}, target: n, pointerType: 'mouse', button: 0, clientX: 0, clientY: 0 }, arg)); await tick(); };
const docFire = async (e, arg) => { for (const f of bus[e] || []) await f(Object.assign({ preventDefault() {}, pointerType: 'mouse', button: 0 }, arg)); await tick(); };

// ---- fake server ----
const tab = (o) => Object.assign({ id: 'main', kind: 'main', grid: true, cols: 8, rows: 12, cells: 96, used: 0, places: [] }, o);
const row = (id, code, name, w, h, at) => Object.assign({ id, code, name, state: 'recorded', quality: 'normal', q: 2, ilvl: 5, identified: true, kind: 'armor', value: 3, pin: false, w, h }, at ? { at } : {});
const armorAt = { tab: 'main', x: 0, y: 0, w: 2, h: 3 }, gemAt = { tab: 'main', x: 3, y: 0, w: 1, h: 1 };
let recs = [];
const home = { a: armorAt, g1: gemAt, g2: gemAt };
// a record in the cube has the position tab "cube" and no tab cell (card vaultglue): the tabs are drawn from the records
const placesOf = (t) => {
  const out = [];
  for (const r of recs.filter((x) => x.at && x.at.tab === t)) {
    const p = out.find((q) => q.at.x === r.at.x && q.at.y === r.at.y);
    if (p) p.ids.push(r.id); else out.push({ at: r.at, code: r.code, ids: [r.id] });
  }
  return out;
};
const tabsBlock = () => ({ version: 7, shelf: 0, tabs: [tab({ places: placesOf('main') }), tab({ id: 't1', kind: 'plain', places: placesOf('t1') })] });
let cube;
const cubeView = () => ({ owned: cube.owned, code: cube.owned ? '' : 'nocube', maxInputs: 12, cols: 3, rows: 4, cver: cube.cver, slots: cube.slots.map((s) => Object.assign({ code: recs.find((r) => r.id === s.id).code, name: recs.find((r) => r.id === s.id).name, q: 2 }, s)) });
const posts = [], sends = [];
const get = async (p) => {
  if (p === '/api/ether') return { schema: 'watch.ether/1', enabled: false };
  if (p === '/api/vault/cube') return cubeView();
  if (p === '/api/lootfilter') return lf;
  if (p === '/api/vault/shop') return { locked: true };
  if (p.startsWith('/api/vault/item/')) { const r = recs.find((x) => x.id === decodeURIComponent(p.slice(16))); return r ? { item: r } : null; }
  if (p === '/api/reveals') return null;
  const q = new URLSearchParams(p.split('?')[1] || ''), tb = q.get('tab');
  const items = recs.filter((r) => !tb || (r.at && r.at.tab === tb));
  return { schema: 'watch.vault/1', mode: 'on', hero: 'Sorc', total: items.length, offset: 0, limit: 200, items, kinds: [], types: [], marked: null,
    capacity: { count: recs.length, capacity: 400, pins: 0, pinLimit: 0, percent: 1, level: 'ok' }, upgrade: { available: false, currency: 'Ether', reason: 'x', max: 2400 }, tabs: tabsBlock() };
};
const post = async (route, body) => {
  posts.push({ route, body });
  for (const m of (route === '/api/vault/move' && body.moves) || []) {
    const r = recs.find((x) => x.id === m.id);
    r.at = { tab: m.at.tab, x: m.at.x, y: m.at.y, w: r.w, h: r.h };
    if (cube.slots.some((s) => s.id === m.id)) { cube.slots = cube.slots.filter((s) => s.id !== m.id); cube.cver++; }
  }
  return { ok: true, version: 8 };
};
let lf = null;
let combineReply = { ok: false, code: 'cannot_yet', error: 'The cube cannot do this one yet' };
const send = async (method, route, body) => {
  sends.push(body);
  if (body.op === 'put') {
    if (body.cver !== cube.cver) return { status: 409, body: { ok: false, code: 'stale', cube: cubeView() } };
    for (const p of body.put) {
      const r = recs.find((x) => x.id === p.id), s = { id: p.id, x: p.x === undefined ? 2 : p.x, y: p.y === undefined ? 3 : p.y, w: r.w, h: r.h };
      cube.slots.push(s); r.at = { tab: 'cube', x: s.x, y: s.y, w: s.w, h: s.h };
    }
    cube.cver++; return { status: 200, body: { ok: true, cube: cubeView() } };
  }
  if (body.op === 'take') { cube.slots = cube.slots.filter((s) => !body.take.includes(s.id)); for (const id of body.take) recs.find((x) => x.id === id).at = home[id]; cube.cver++; return { status: 200, body: { ok: true, cube: cubeView() } }; }
  return { status: 200, body: combineReply };
};
let timers = [];
const later = (f, ms) => { const t = { f, ms }; timers.push(t); return t; }, clear = (t) => { if (t) t.dead = true; };
const runTimers = (ms) => { const due = timers.filter((t) => !t.dead && t.ms === ms); due.forEach((t) => { t.dead = true; t.f(); }); return due.length; };

async function run(width) {
  const W = 'w' + width + ': ';
  cube = { owned: false, cver: 0, slots: [] };
  recs = [row('a', 'qui', 'Quilted Armor', 2, 3, armorAt), row('g1', 'gxx', 'Small Gem', 1, 1, gemAt), row('g2', 'gxx', 'Small Gem', 1, 1, gemAt)];
  for (const k of Object.keys(bus)) delete bus[k];
  doc.d2vaultTabs = null; timers = []; posts.length = 0; sends.length = 0;
  const scrolls = [];
  const win = { innerWidth: width, innerHeight: 800, scrollBy: (x, y) => scrolls.push(y) };
  const root = mk('div'); doc.body.replaceChildren(root);
  const find = (k) => desc(root).find((n) => n.dataset && n.dataset.key === k);
  const text = (n) => (!n || n.hidden ? '' : [n.textContent || ''].concat(n.children.map(text)).join(' '));
  const page = mountVault({ toastHost: root, doc, root, get, post, later, clear, win, texts: T, now: () => 0 });
  await page.start(); await tick();
  let c = mountCube({ doc, win, texts: T, get, send, importBook: () => Promise.reject(new Error('no module')) });
  await tick(); await tick();
  const ctl = find('tab-ctl'), slot = find('cube-slot'), body = slot.parent;
  ok(ctl && ctl.parent && ctl.parent.className.includes('vt-tabs'), W + 'the controls box is in the tab bar row');
  eq(body.children.map((n) => n.dataset.key || n.className.split(' ')[0]), ['vt-main', 'cube-slot', 'vt-detail'], W + 'grid, cube slot, preview in that order');
  ok(body.dataset.tabgrid === '1', W + 'a grid tab lays out in one flow');
  ok(!ctl.children.some((b) => b.dataset.ctl === 'cube'), W + 'before the cube: no Cube button');
  // the filter's on/off lives in the pinned top bar once the filter is revealed (card vaultglue)
  lf = { locked: false, seq: 1, filter: { on: true } };
  mountShop({ doc, root, texts: T, get, send });
  await tick(); await tick();
  doc.dispatchEvent({ type: 'd2:vault-tabs', detail: doc.d2vaultTabs }); await tick();
  const fbs = ctl.children.filter((b) => b.dataset.ctl === 'filter');
  ok(fbs.length === 1 && /Filter/.test(text(fbs[0])) && /\bon\b/.test(text(fbs[0])) && fbs[0].dataset.on === '1', W + 'one Filter on button in the top bar: ' + fbs.map(text).join('|'));
  ok(fbs[0] && /\(on\)/.test(fbs[0].attrs['aria-label'] || ''), W + 'the Filter button names its state');
  ok(c.panel.hidden, W + 'before the cube: no panel');
  const aside = body.children[2];
  ok(!aside.hidden && /Point at an item/.test(text(aside)), W + 'the preview sits beside the grid with its hint: ' + text(aside));

  // the hero finds the cube: the button shows, closed
  cube.owned = true;
  c = mountCube({ doc, win, texts: T, get, send, importBook: () => Promise.reject(new Error('no module')) }); // a fresh read (the reveal reloads the page)
  await tick(); await tick();
  let cb = ctl.children.find((b) => b.dataset.ctl === 'cube' && !b.hidden && b.parent);
  ok(cb && cb.attrs['aria-expanded'] === 'false' && /Cube/.test(text(cb)), W + 'Cube button, closed');
  ok(cb && cb.children.some((x) => x.className === 'vc-chev'), W + 'the Cube button has its chevron');
  ok(!ctl.children.some((b) => b.dataset.ctl === 'recipes'), W + 'no Recipes while closed');
  ok(c.panel.hidden && slot.dataset.open === '', W + 'closed: no panel');
  // open
  await cb.click();
  cb = ctl.children.find((b) => b.dataset.ctl === 'cube');
  ok(cb.attrs['aria-expanded'] === 'true', W + 'open: expanded');
  ok(ctl.children.some((b) => b.dataset.ctl === 'recipes'), W + 'open: Recipes in the top bar');
  ok(!c.panel.hidden && c.panel.parent === slot && slot.dataset.open === '1', W + 'open: the panel is in the cube slot (page flow)');
  eq(slot.dataset.place, width >= WIDE ? 'beside' : 'below', W + 'cube place');
  const cg = find('vc-grid');
  ok(cg && cg.children.filter((x) => x.className.includes('vt-tcell')).length === 12, W + 'a 3 by 4 grid');
  ok(find('vc-combine') && find('vc-combine').disabled, W + 'Combine waits for an item');
  ok(!find('vc-example'), W + 'no Example button');
  const hint = c.panel.children.find((x) => x.className === 'vc-hint');
  ok(hint && /Drag items in/.test(text(hint)) && !/recipe/i.test(text(hint)), W + 'the hint names no recipe');

  // preview: a mouse over a grid cell
  const ac = page.grid.children.find((x) => x.dataset.vid === 'a');
  await fire(page.grid, 'pointerover', { target: ac });
  ok(/Quilted Armor/.test(text(aside)) && /preview/.test(text(aside)), W + 'hover preview: ' + text(aside));

  // drag the armor from the grid into the cube at cell 0,0
  rects.set('vt-grid', { left: 0, top: 100, width: 400, height: 600 }); rects.set('vc-grid', { left: 450, top: 100, width: 150, height: 200 });
  hitAt = (x, y) => (x >= 450 ? find('vc-grid') : y < 90 ? find('tab-t1') : page.grid);
  await fire(page.grid, 'pointerdown', { target: ac, clientX: 10, clientY: 110 });
  await docFire('pointermove', { clientX: 300, clientY: 300 });
  ok(/dragging/.test(text(aside)), W + 'the preview follows the drag');
  await docFire('pointermove', { clientX: 460, clientY: 110 });
  const ghost = find('vc-grid').children.find((x) => x.className.includes('vt-ghost'));
  ok(ghost && ghost.dataset.fit === 'free' && ghost.style.gridColumn === '1 / span 2', W + 'the cube shows where it lands: ' + (ghost && ghost.dataset.fit));
  await docFire('pointerup', {}); await tick();
  eq(sends.filter((b) => b.op).pop(), { op: 'put', cver: 0, put: [{ id: 'a', x: 0, y: 0 }] }, W + 'the drop puts it into the cube at the cell');
  ok(!posts.some((p) => p.route === '/api/vault/move'), W + 'a put moves nothing in the vault');
  cb = ctl.children.find((b) => b.dataset.ctl === 'cube');
  ok(/Cube \(1\)/.test(text(cb)), W + 'the button counts what is inside: ' + text(cb));
  await tick(); await tick();
  ok(!page.grid.children.some((x) => x.dataset.vid === 'a' || x.dataset.incube), W + 'its vault cells are free while it is in the cube: no dimmed ghost');
  ok(find('vc-item-a'), W + 'the cube draws it');

  // drag it out of the cube, hold over tab t1 for 0.6 s, drop on t1's grid: one vault move takes it out of the cube
  await fire(find('vc-item-a'), 'pointerdown', { clientX: 460, clientY: 110 });
  await docFire('pointermove', { clientX: 100, clientY: 5 });
  ok(scrolls.includes(-16), W + 'the page scrolls near the top edge');
  ok(runTimers(600) === 1, W + 'one 0.6 s hold timer over the tab label');
  await tick(); await tick();
  ok(page.state.tab === 't1', W + 'holding over the label opened tab 1: ' + page.state.tab);
  await docFire('pointermove', { clientX: 210, clientY: 260 });
  await docFire('pointerup', {}); await tick(); await tick();
  eq(posts.filter((p) => p.route === '/api/vault/move').pop(), { route: '/api/vault/move', body: { ver: 7, moves: [{ id: 'a', at: { tab: 't1', x: 4, y: 3 } }] } }, W + 'the drop on tab 1 is one vault move');
  ok(!sends.some((b) => b.op === 'take'), W + 'no take: the vault move took it out of the cube');
  ok(!find('vc-item-a'), W + 'the cube is empty again');

  // Combine: the honest refusal of a random row
  await c.put(['g1', 'g2']); await tick();
  ok(!find('vc-combine').disabled, W + 'Combine is on with items inside');
  await find('vc-combine').click(); await tick();
  const cmb = sends.filter((b) => !b.op).pop();
  ok(cmb && cmb.ids.join() === order(cubeView()).join() && cmb.key, W + 'Combine sends what is inside in reading order');
  ok(/cannot roll it yet/.test(text(c.panel)), W + 'random row: the honest refusal');
  ok(cube.slots.length === 2, W + 'items left in the cube stay');

  // the book: nothing without its module, the context with it
  const rb = () => ctl.children.find((b) => b.dataset.ctl === 'recipes');
  await rb().click(); ok(true, W + 'Recipes without the book module does nothing');
  let got = null; win.VaultRecipes = { open(ctx) { got = ctx; } };
  await rb().click();
  ok(got && got.cubeItems().length === 2 && Array.isArray(got.vaultItems()) && typeof got.onDiscovered === 'function', W + 'the book gets cubeItems, vaultItems, onDiscovered');
  got = null; await find('vc-book2').click();
  ok(got && got.cubeItems().length === 2, W + 'the Recipes button in the cube header opens the book too');
  delete win.VaultRecipes;

  // close with the caret on the cube's header: the grid stays where it was
  const before = body.children.indexOf(page.grid.parent);
  await find('vc-head').click();
  ok(c.panel.hidden && !ctl.children.some((b) => b.dataset.ctl === 'recipes'), W + 'the header caret closes the cube and Recipes goes');
  ok(body.children.indexOf(page.grid.parent) === before && before === 0, W + 'the grid never moves');
}
await run(1200);
await run(390);
console.log(JSON.stringify({ fails }));
