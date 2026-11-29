// The vault's Horadric Cube (cards cubeui and vaultcubedrawer; docs/design/vault-tabs-2026-11-28.md sections 12 and 12.1, v1
// section 8; the approved wireframe is the card's wireframe key). It hangs on vault.js through 'd2:vault-tabs': its buttons go
// into the tab bar's controls box (detail.ctl, data-ctl cube and recipes), its panel into the page's cube slot (detail.cubeSlot:
// right of the vault grid on a wide window, under it on a phone, never over vault cells), and its drags go through the page's
// drag hub (detail.hub). Nothing shows before the hero holds the Horadric Cube: GET /api/vault/cube answers owned:false (or
// tabs_off with loot.vaultTabs 0). The cube lists nothing it could make: the player puts items in and the fork's own cube says
// what comes out (a recorded result, "Nothing happens", or "The cube cannot do this one yet").
//
// What lies in the cube is the server's (POST op put / take with the cube version cver): it stays across reloads and restarts.
// A record in the cube keeps its vault place, which the grid draws as taken ("in the cube").
//
// The book's extension point: the Recipes button (only while the cube is open) calls window.VaultRecipes.open(ctx) when the
// book's module (vault-recipes.js, its own card) is loaded, importing it on first use; with no module it does nothing.
// ctx = { cubeItems() -> the cube's rows, vaultItems() -> the rows the page loaded, onDiscovered(id) -> tells the page }.
// After a Combine that made something the cube sends 'd2:vault-cube-made' with the order, for the book to mark.

import { tabTitle, artKey, fitAt, cellAt } from '/watch/vault-logic.js';

const fmt = (s, o) => String(s || '').replace(/\{(\w+)\}/g, (m, k) => (o && o[k] !== undefined ? o[k] : ''));
export const CUBE_ROUTE = '/api/vault/cube';
export const BOOK_MODULE = '/watch/vault-recipes.js';
export const WIDE = 760; // vault.css: at this width and above the cube sits beside the grid, below it under the grid

// shown: the panel exists once the hero holds the cube and vault tabs are on. measured and noengine keep the panel (the
// reason is written in it); tabs_off and nocube hide it.
export function shown(v) { return !!(v && v.owned && v.code !== 'tabs_off' && v.code !== 'nocube'); }

// place is where the cube goes for a window width: beside the grid (the preview after it) or below it (the preview under it).
export function place(width) { return width >= WIDE ? 'beside' : 'below'; }

// cubeTab is the cube as a vault tab for fitAt: its grid and one place per slot.
export function cubeTab(v) {
  const slots = (v && v.slots) || [];
  return { grid: true, cols: (v && v.cols) || 3, rows: (v && v.rows) || 4, places: slots.map((s) => ({ at: { x: s.x, y: s.y, w: s.w, h: s.h }, code: s.code, ids: [s.id] })) };
}

// fitIn previews a drop into the cube: free, overlap or outside (the cube stacks nothing, so a "stack" is an overlap).
export function fitIn(v, at, ids, code) {
  const f = fitAt(cubeTab(v), at, ids, code);
  return f === 'stack' ? 'overlap' : f;
}

// order is the cube's contents in reading order (top row first): the inputs of a Combine.
export function order(v) {
  return ((v && v.slots) || []).slice().sort((a, b) => a.y - b.y || a.x - b.x).map((s) => s.id);
}

// putBody is the POST of a drop: the first unit at the cell, the other units of a stack at the first free cells.
export function putBody(cver, ids, x, y) {
  return { op: 'put', cver, put: ids.map((id, i) => (i === 0 && x !== undefined ? { id, x, y } : { id })) };
}

// replyText is the sentence for a Combine reply: the outputs and where they went, or the typed refusal in words.
export function replyText(rep, T, tabName) {
  const C = T.cube || {};
  if (!rep) return { level: 'bad', text: T.noAnswer };
  if (rep.ok && rep.order) {
    const o = rep.order;
    const made = (o.out || []).map((it, i) => fmt(C.madeOne, { name: it.name || it.code, where: tabName((o.where || [])[i] || 'shelf') }));
    return { level: 'good', text: fmt(C.made, { what: made.join(', ') }) };
  }
  const R = C.refusals || {};
  if (rep.code === 'norecipe') return { level: 'info', text: R.norecipe };
  if (rep.code === 'cannot_yet') return { level: 'info', text: R.cannot_yet };
  if (rep.code === 'input' || rep.code === 'pending') return { level: rep.code === 'pending' ? 'info' : 'bad', text: rep.error || R[rep.code] || T.noAnswer };
  return { level: 'bad', text: R[rep.code] || rep.error || T.noAnswer };
}

export function mountCube(d) {
  const doc = d.doc, T = d.texts, C = T.cube || {}, win = d.win || null;
  const el = (tag, cls, text) => { const e = doc.createElement(tag); if (cls) e.className = cls; if (text !== undefined) e.textContent = text; return e; };
  const btn = (label, key, variant) => { const b = el('button', 'd-btn', label); b.type = 'button'; b.dataset.size = 'md'; if (key) b.dataset.key = key; if (variant) b.dataset.variant = variant; return b; };
  const store = (v) => { try { if (!win || !win.localStorage) return null; if (v === undefined) return win.localStorage.getItem('vc-open'); win.localStorage.setItem('vc-open', v ? '1' : ''); } catch (e) { /* storage blocked */ } return null; };
  const S = { v: null, tv: null, tab: '', items: [], open: !!d.openCube || store() === '1', ver: -1, key: '', keyIds: '', busy: false, msg: '', level: '', help: '',
    rows: new Map(), hub: null, ctl: null, slot: null, unzone: [], btns: [] };

  const panel = el('section', 'vc-panel'); panel.hidden = true; panel.dataset.key = 'vc-panel'; panel.setAttribute('aria-label', C.title);
  panel.id = 'vc-panel';
  const tabName = (id) => {
    if (id === 'shelf') return C.shelf;
    if (id === 'cube') return C.cubeWhere;
    const t = S.tv && S.tv.tabs.find((x) => x.id === id);
    return t ? tabTitle(t, S.tv.tabs.indexOf(t), T.tabs || {}) : id;
  };
  const slots = () => (S.v && S.v.slots) || [];
  // a cube row for the preview and the cells: the full vault row when it was read, else what the cube view carries
  function row(id) {
    const s = slots().find((x) => x.id === id);
    if (!s) return null;
    const full = S.rows.get(id);
    return Object.assign({ id, code: s.code, name: s.name, q: s.q, w: s.w, h: s.h }, full || {}, { inCube: true });
  }

  async function load() {
    S.v = await d.get(CUBE_ROUTE);
    await readRows();
  }
  async function readRows() {
    const want = slots().map((s) => s.id).filter((id) => !S.rows.has(id));
    await Promise.all(want.map((id) => d.get('/api/vault/item/' + encodeURIComponent(id)).then((j) => { if (j && j.item) S.rows.set(id, j.item); })));
  }
  async function loadHelp() {
    const r = await d.get('/api/reveals');
    if (!r) return;
    for (const o of [].concat(r.seen || [], r.pending || [])) for (const e of o.entries || []) if (e.id === 'uicube' && e.text) S.help = e.text;
  }

  function onTabs(det) {
    S.tv = det.view; S.tab = det.tab; S.items = det.items || [];
    if (det.hub && det.hub !== S.hub) { S.hub = det.hub; S.hub.lookup = row; }
    S.ctl = det.ctl || det.bar || null; S.slot = det.cubeSlot || null;
    if (!S.tv) { panel.hidden = true; clearCtl(); return; } // knob off: no tabs block, no request
    if (S.slot && panel.parent !== S.slot && panel.parentNode !== S.slot) S.slot.appendChild(panel);
    if (S.tv.version !== S.ver) {
      S.ver = S.tv.version;
      load().then(() => { if (!S.help && shown(S.v)) return loadHelp(); }).then(() => { decorate(); draw(); markGrid(); });
    }
    decorate(); draw(); markGrid();
  }
  function markGrid() { if (S.hub && S.hub.redraw) S.hub.redraw(); }
  function clearCtl() {
    for (const n of S.unzone.splice(0)) n();
    for (const b of S.btns.splice(0)) if (b.remove) b.remove();
  }
  function toggle(open) {
    S.open = open; store(open);
    decorate(); draw();
    if (open && S.slot && S.slot.scrollIntoView && place(win && win.innerWidth || 0) === 'below') S.slot.scrollIntoView({ block: 'nearest' }); // a phone: the cube is under the grid
  }
  // the top bar: Cube (n) with its chevron, and Recipes while the cube is open
  function decorate() {
    clearCtl();
    if (!S.ctl || !shown(S.v)) return;
    const n = slots().length;
    const b = btn(n ? fmt(C.buttonN, { n }) : C.button, 'vc-cube', 'ghost'); b.classList.add('vc-ctl', 'vc-cubebtn'); b.dataset.ctl = 'cube';
    b.prepend ? b.prepend(el('span', 'vc-chev')) : b.appendChild(el('span', 'vc-chev'));
    b.setAttribute('aria-expanded', String(S.open)); b.setAttribute('aria-controls', panel.id); b.setAttribute('aria-label', S.open ? C.closeLabel : C.openLabel);
    b.addEventListener('click', () => { if (S.hub && S.hub.swallowed()) return; toggle(!S.open); });
    S.ctl.appendChild(b); S.btns.push(b);
    if (S.hub) S.unzone.push(S.hub.zone({ el: b, over: () => { b.dataset.drop = '1'; return 'free'; }, clear: () => { b.dataset.drop = ''; }, drop: (dr) => put(dr.ids) })); // a drop on the button: first free cells
    if (S.open) {
      const r = btn(C.book, 'vc-book', 'ghost'); r.classList.add('vc-ctl'); r.dataset.ctl = 'recipes'; r.setAttribute('aria-label', C.bookLabel);
      r.addEventListener('click', openBook);
      S.ctl.appendChild(r); S.btns.push(r);
    }
  }
  function say(level, text) { S.msg = text; S.level = level; const m = panel.querySelector && panel.querySelector('.vc-msg'); if (m) { m.textContent = text; m.dataset.level = level; } }

  function draw() {
    panel.replaceChildren();
    if (S.slot) S.slot.dataset.place = place(win && win.innerWidth || 0);
    if (!shown(S.v) || !S.open) { panel.hidden = true; if (S.slot) S.slot.dataset.open = ''; return; }
    panel.hidden = false; if (S.slot) S.slot.dataset.open = '1';
    const n = slots().length;
    const head = el('div', 'vc-headrow');
    const hb = btn(n ? fmt(C.headN, { n }) : C.head, 'vc-head', 'ghost'); hb.classList.add('vc-head');
    hb.prepend ? hb.prepend(el('span', 'vc-chev')) : hb.appendChild(el('span', 'vc-chev'));
    hb.setAttribute('aria-expanded', 'true'); hb.setAttribute('aria-controls', panel.id); hb.setAttribute('aria-label', C.headLabel);
    hb.addEventListener('click', () => { toggle(false); const cb = S.ctl && S.ctl.querySelector && S.ctl.querySelector('.vc-cubebtn'); if (cb && cb.focus) cb.focus(); });
    const q = btn('[?]', 'vc-help', 'ghost'); q.setAttribute('aria-expanded', 'false'); q.setAttribute('aria-label', C.helpLabel);
    const help = el('p', 'vs-helptext', S.help || C.help); help.hidden = true; help.dataset.key = 'vc-helptext';
    q.addEventListener('click', () => { help.hidden = !help.hidden; q.setAttribute('aria-expanded', String(!help.hidden)); });
    const bk = btn(C.book, 'vc-book2', 'ghost'); bk.setAttribute('aria-label', C.bookLabel); bk.addEventListener('click', openBook); // the book, also from the cube's header
    head.append(hb, bk, q);
    panel.append(head, help);
    if (S.v.code) panel.appendChild(el('p', 'vs-why', (C.refusals || {})[S.v.code] || S.v.why)).dataset.key = 'vc-why';
    if (S.v.order && (S.v.order.state === 'queued' || S.v.order.state === 'made')) panel.appendChild(el('p', 'vs-why', C.orderOpen)).dataset.key = 'vc-open';

    const cols = S.v.cols || 3, rows = S.v.rows || 4;
    const wrap = el('div', 'vc-row');
    const g = el('div', 'vc-grid'); g.dataset.key = 'vc-grid'; g.setAttribute('role', 'group'); g.setAttribute('aria-label', fmt(C.gridLabel, { cols, rows }));
    g.style.setProperty('--vc-cols', String(cols)); g.style.setProperty('--vc-rows', String(rows));
    const cells = [];
    for (let y = 0; y < rows; y++) for (let x = 0; x < cols; x++) { const c = el('span', 'vt-tcell'); c.setAttribute('aria-hidden', 'true'); c.style.gridColumn = String(x + 1); c.style.gridRow = String(y + 1); cells.push(c); }
    for (const s of slots()) cells.push(cell(s, g));
    g.replaceChildren(...cells);
    const acts = el('div', 'vc-acts');
    const go = btn(S.busy ? C.combining : C.combine, 'vc-combine'); go.dataset.variant = 'primary'; go.disabled = S.busy || !n || !!S.v.code;
    go.addEventListener('click', combine);
    acts.appendChild(go);
    wrap.append(g, acts);
    const m = el('p', 'vs-msg vc-msg', S.msg); m.setAttribute('role', 'status'); m.dataset.level = S.level; m.dataset.key = 'vc-msg';
    panel.append(wrap, m, el('p', 'vc-hint', C.hint));
    zoneFor(g, cols, rows);
  }
  function cell(s, g) {
    const r = row(s.id);
    const q = r.quality || 'normal';
    const b = el('button', 'item vt-cell vc-item'); b.type = 'button';
    b.classList.add('q-' + (q === 'superior' ? 'normal' : q));
    b.dataset.vid = s.id; b.dataset.key = 'vc-item-' + s.id;
    b.style.gridColumn = (s.x + 1) + ' / span ' + s.w; b.style.gridRow = (s.y + 1) + ' / span ' + s.h;
    b.setAttribute('aria-label', r.name + ', ' + C.inCube + '. ' + fmt(C.takeOut, { name: r.name }));
    const ak = artKey(r);
    if (ak) { const im = el('img', 'ico'); im.setAttribute('alt', ''); im.setAttribute('src', '/watch/art/' + ak + '.png'); im.addEventListener('error', () => { im.remove(); b.classList.remove('has-art'); }); b.appendChild(im); b.classList.add('has-art'); }
    b.appendChild(el('span', 'vt-name', r.name));
    b.addEventListener('pointerdown', (e) => {
      if (!S.hub) return;
      const cl = cellAt(g.getBoundingClientRect ? g.getBoundingClientRect() : null, S.v.cols || 3, S.v.rows || 4, e.clientX, e.clientY);
      S.hub.start({ ids: [s.id], code: s.code, w: s.w, h: s.h, gx: cl ? cl.x - s.x : 0, gy: cl ? cl.y - s.y : 0, from: 'cube', item: r, onMoved: refresh }, e); // a vault move takes it out of the cube by itself
    });
    b.addEventListener('pointerover', (e) => { if (e.pointerType === 'mouse' && S.hub && !S.hub.dragging()) S.hub.peek(r); });
    b.addEventListener('click', () => { if (S.hub && S.hub.swallowed()) return; if (S.hub) S.hub.peek(r); });
    b.addEventListener('keydown', (e) => { if (e.key === 'Delete' || e.key === 'Backspace') { e.preventDefault(); take([s.id]); } }); // the keyboard's way out: back to its vault place
    return b;
  }
  // the cube's grid as a drop target of the page's drag: a preview of where the item lands, then put (or a move inside the cube)
  function zoneFor(g, cols, rows) {
    if (!S.hub) return;
    let ghost = null, at = null, fit = '';
    const clear = () => { if (ghost) ghost.remove(); ghost = null; at = null; fit = ''; };
    S.unzone.push(S.hub.zone({
      el: g,
      over(px, py, dr) {
        const cl = cellAt(g.getBoundingClientRect ? g.getBoundingClientRect() : null, cols, rows, px, py);
        if (!cl) { clear(); return ''; }
        at = { x: cl.x - dr.gx, y: cl.y - dr.gy, w: dr.w, h: dr.h };
        fit = fitIn(S.v, at, dr.ids, dr.code);
        if (!ghost) { ghost = el('div', 'vt-ghost'); ghost.setAttribute('aria-hidden', 'true'); g.appendChild(ghost); }
        const w = Math.min(dr.w, cols), h = Math.min(dr.h, rows);
        ghost.style.gridColumn = (Math.max(0, Math.min(cols - w, at.x)) + 1) + ' / span ' + w; ghost.style.gridRow = (Math.max(0, Math.min(rows - h, at.y)) + 1) + ' / span ' + h;
        ghost.dataset.fit = fit;
        return fit;
      },
      clear,
      drop(dr) {
        const a = at, f = fit;
        clear();
        if (!a) return null;
        if (f !== 'free') { say('bad', (C.refusals || {})[f] || ''); return null; }
        return put(dr.ids, a.x, a.y);
      },
    }));
  }
  async function slotPost(body, okText) {
    const r = await d.send('POST', CUBE_ROUTE, body);
    const rep = r && r.body;
    if (rep && rep.cube) S.v = rep.cube;
    if (rep && rep.ok) { say('good', okText); reloadVault(); } // the vault frees or takes a cell: it reads again
    else say('bad', rep ? (C.refusals || {})[rep.code] || rep.error || T.noAnswer : T.noAnswer);
    await readRows();
    decorate(); draw(); markGrid();
    return !!(rep && rep.ok);
  }
  function reloadVault() { if (doc.dispatchEvent && typeof CustomEvent !== 'undefined') doc.dispatchEvent(new CustomEvent('d2:vault-reload')); }
  async function refresh() { await load(); decorate(); draw(); markGrid(); return true; }
  function nameOf(id) { const r = row(id) || (S.items || []).find((x) => x.id === id); return r ? r.name : id; }
  function put(ids, x, y) {
    if (!S.v || !ids || !ids.length) return null;
    const name = (S.items || []).find((it) => it.id === ids[0]);
    return slotPost(putBody(S.v.cver || 0, ids, x, y), fmt(C.putDone, { name: name ? name.name : nameOf(ids[0]) }));
  }
  function take(ids) {
    if (!S.v) return null;
    const name = nameOf(ids[0]);
    return slotPost({ op: 'take', cver: S.v.cver || 0, take: ids }, fmt(C.tookOut, { name }));
  }
  async function combine() {
    const ids = order(S.v);
    if (!ids.length || S.busy) return;
    if (S.keyIds !== ids.join(',')) { S.key = 'c' + Date.now().toString(36) + Math.floor(Math.random() * 1e6).toString(36); S.keyIds = ids.join(','); }
    S.busy = true; say('info', C.combining); draw();
    const r = await d.send('POST', CUBE_ROUTE, { ids, key: S.key, ver: S.tv ? S.tv.version : 0 });
    S.busy = false;
    const rep = r && r.body;
    const t = replyText(rep, T, tabName);
    if (!rep || rep.code !== 'pending') S.key = S.keyIds = ''; // a pending order is settled by the same key
    if (rep && rep.ok && typeof CustomEvent !== 'undefined' && doc.dispatchEvent) doc.dispatchEvent(new CustomEvent('d2:vault-cube-made', { detail: rep.order }));
    await load(); // the cube after the order: what it used left, what it made came in
    if (rep && rep.code !== 'pending' && doc.dispatchEvent && typeof CustomEvent !== 'undefined') doc.dispatchEvent(new CustomEvent('d2:vault-reload')); // a refused order held and released its inputs: the version moved
    say(t.level, t.text);
    decorate(); draw(); markGrid();
  }
  // the book: another module's (vault-recipes.js); nothing happens when it is not there
  function bookCtx() {
    return {
      cubeItems: () => slots().map((s) => row(s.id)),
      vaultItems: () => (S.items || []).slice(),
      onDiscovered: (id) => { if (doc.dispatchEvent && typeof CustomEvent !== 'undefined') doc.dispatchEvent(new CustomEvent('d2:vault-recipe-discovered', { detail: { id } })); },
    };
  }
  async function openBook() {
    const book = () => (win && win.VaultRecipes && typeof win.VaultRecipes.open === 'function' ? win.VaultRecipes : null);
    if (!book() && d.importBook) { try { await d.importBook(BOOK_MODULE); } catch (e) { /* no book module: nothing to open */ } }
    const b = book();
    return b ? b.open(bookCtx()) : null;
  }

  if (doc.addEventListener) doc.addEventListener('d2:vault-tabs', (e) => onTabs(e.detail || {}));
  if (doc.d2vaultTabs) onTabs(doc.d2vaultTabs);
  return { state: S, onTabs, panel, combine, put, take, openBook, toggle, row };
}

// ---- the page in a browser ----
async function boot() {
  const doc = document, qs = new URLSearchParams(location.search);
  const json = (r) => r.json().catch(() => null);
  const get = (p) => fetch(p, { cache: 'no-store' }).then((r) => (r.ok ? json(r) : null)).catch(() => null);
  const [cfg0, texts] = await Promise.all([get('/api/config'), get('/watch/vault.json')]);
  if (!texts) return;
  const cfg = cfg0 || {};
  const base = cfg.answerBase || (cfg.answerPort ? location.protocol + '//' + location.hostname + ':' + cfg.answerPort : '');
  const send = (method, p, b) => fetch(base + p, { method, credentials: 'include', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(b || {}) })
    .then(async (r) => ({ status: r.status, body: await json(r) })).catch(() => null);
  mountCube({ doc, win: window, texts, get, send, openCube: qs.get('cube') === '1', importBook: (u) => import(u) });
}
if (typeof document !== 'undefined' && document.body && document.body.dataset && document.body.dataset.vault !== undefined) boot();
