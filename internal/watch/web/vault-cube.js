// The vault's Horadric Cube (card cubeui; docs/design/vault-tabs-2026-11-28.md sections 12 and 12.1, v1 section 8). It hangs
// on the tab bar of vault.js through 'd2:vault-tabs' (as vault-shop.js does) and asks for a re-read with 'd2:vault-reload'.
// Nothing shows before the hero holds the Horadric Cube: GET /api/vault/cube answers owned:false (or tabs_off with
// loot.vaultTabs 0) and there is no button and no panel. The panel lists no recipe: the player puts items in and the fork's
// own cube says what comes out (a recorded result, "Nothing happens", or "The cube cannot do this one yet").

import { tabTitle } from '/watch/vault-logic.js';

const fmt = (s, o) => String(s || '').replace(/\{(\w+)\}/g, (m, k) => (o && o[k] !== undefined ? o[k] : ''));
export const CUBE_ROUTE = '/api/vault/cube';

// shown: the panel exists once the hero holds the cube and vault tabs are on. measured and noengine keep the panel (the
// reason is written in it); tabs_off and nocube hide it.
export function shown(v) { return !!(v && v.owned && v.code !== 'tabs_off' && v.code !== 'nocube'); }

// idle: a record the cube may take (the server checks again).
const idle = (it) => !it || (it.state === 'recorded' && !it.pin && !it.keep && !it.sell && !it.reveal);

// pickRows lists what the open tab offers the cube: one row per place (a loose item, a stack or a currency slot) with the
// units not yet in the cube. tab is the tabs view entry (null for the All list or the shelf: then every loaded item is a
// row), items the loaded records, chosen the ids already in the cube.
export function pickRows(tab, items, chosen) {
  const by = new Map(items.map((it) => [it.id, it]));
  const inCube = new Set(chosen);
  const places = tab ? tab.places || [] : items.map((it) => ({ code: it.code, ids: [it.id] }));
  const rows = [];
  for (const p of places) {
    const ids = (p.ids || []).filter((id) => !inCube.has(id) && idle(by.get(id)));
    if (!ids.length) continue;
    const first = by.get(p.ids[0]);
    rows.push({ key: p.ids[0], code: p.code, name: (first && first.name) || p.code, ids });
  }
  return rows;
}

// replyText is the sentence for a POST reply: the outputs and where they went, or the typed refusal in words.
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
  const doc = d.doc, T = d.texts, C = T.cube || {};
  const el = (tag, cls, text) => { const e = doc.createElement(tag); if (cls) e.className = cls; if (text !== undefined) e.textContent = text; return e; };
  const btn = (label, key, variant) => { const b = el('button', 'd-btn', label); b.type = 'button'; b.dataset.size = 'md'; if (key) b.dataset.key = key; if (variant) b.dataset.variant = variant; return b; };
  const S = { v: null, tv: null, tab: '', items: [], chosen: [], open: !!d.openCube, ver: -1, key: '', keyIds: '', busy: false, msg: '', level: '', help: '' };

  const panel = el('section', 'vc-panel'); panel.hidden = true; panel.dataset.key = 'vc-panel'; panel.setAttribute('aria-label', C.title);
  panel.id = 'vc-panel';
  const tabName = (id) => {
    if (id === 'shelf') return C.shelf;
    const t = S.tv && S.tv.tabs.find((x) => x.id === id);
    return t ? tabTitle(t, S.tv.tabs.indexOf(t), T.tabs || {}) : id;
  };

  async function load() { S.v = await d.get(CUBE_ROUTE); }
  async function loadHelp() {
    const r = await d.get('/api/reveals');
    if (!r) return;
    for (const o of [].concat(r.seen || [], r.pending || [])) for (const e of o.entries || []) if (e.id === 'uicube' && e.text) S.help = e.text;
  }

  function onTabs(det) {
    S.tv = det.view; S.tab = det.tab; S.items = det.items || [];
    const bar = det.bar;
    if (!S.tv) { panel.hidden = true; return; } // knob off: no tabs block, no request
    if (bar && bar.parentNode && panel.parentNode !== bar.parentNode) bar.parentNode.insertBefore(panel, bar.nextSibling);
    if (S.tv.version !== S.ver) {
      S.ver = S.tv.version;
      load().then(() => { if (!S.help && shown(S.v)) return loadHelp(); }).then(() => { decorate(bar); draw(); });
    }
    decorate(bar); draw();
  }
  function decorate(bar) {
    if (!bar || !bar.querySelectorAll) return;
    bar.querySelectorAll('.vc-cubebtn').forEach((n) => n.remove());
    if (!shown(S.v)) return;
    const b = btn(C.button, 'vc-cube', 'ghost'); b.classList.add('vt-tab', 'vc-cubebtn');
    b.setAttribute('aria-expanded', String(S.open)); b.setAttribute('aria-controls', panel.id); b.setAttribute('aria-label', C.buttonLabel);
    b.addEventListener('click', () => { S.open = !S.open; b.setAttribute('aria-expanded', String(S.open)); draw(); });
    bar.appendChild(b);
  }
  function say(level, text) { S.msg = text; S.level = level; const m = panel.querySelector && panel.querySelector('.vc-msg'); if (m) { m.textContent = text; m.dataset.level = level; } }

  function draw() {
    panel.replaceChildren();
    if (!shown(S.v) || !S.open) { panel.hidden = true; return; }
    panel.hidden = false;
    const head = el('div', 'vs-head');
    head.appendChild(el('h2', '', C.title));
    const q = btn('[?]', 'vc-help', 'ghost'); q.setAttribute('aria-expanded', 'false'); q.setAttribute('aria-label', C.helpLabel);
    const help = el('p', 'vs-helptext', S.help || C.help); help.hidden = true; help.dataset.key = 'vc-helptext';
    q.addEventListener('click', () => { help.hidden = !help.hidden; q.setAttribute('aria-expanded', String(!help.hidden)); });
    const x = btn(C.close, 'vc-close', 'ghost'); x.addEventListener('click', () => { S.open = false; draw(); const cb = doc.querySelector && doc.querySelector('.vc-cubebtn'); if (cb) { cb.setAttribute('aria-expanded', 'false'); if (cb.focus) cb.focus(); } });
    head.append(q, x);
    panel.append(head, help);
    const max = S.v.maxInputs || 12;
    if (S.v.code) panel.appendChild(el('p', 'vs-why', (C.refusals || {})[S.v.code] || S.v.why)).dataset.key = 'vc-why';
    if (S.v.order && (S.v.order.state === 'queued' || S.v.order.state === 'made')) panel.appendChild(el('p', 'vs-why', C.orderOpen)).dataset.key = 'vc-open';

    // the cube's contents: one chip per unit, a tap takes it out again
    const box = el('div', 'vc-box'); box.dataset.key = 'vc-box';
    box.appendChild(el('h3', '', fmt(C.inside, { n: S.chosen.length, max })));
    const ul = el('ul', 'vc-slots'); ul.setAttribute('aria-label', C.insideLabel);
    if (!S.chosen.length) ul.appendChild(el('li', 'vs-note', C.empty));
    S.chosen.forEach((c, i) => {
      const li = el('li', 'vc-slot');
      const b = btn(c.name, 'vc-out-' + i, 'ghost'); b.setAttribute('aria-label', fmt(C.takeOut, { name: c.name }));
      b.appendChild(el('span', 'vc-x', ' ×'));
      b.addEventListener('click', () => { S.chosen.splice(i, 1); say('', ''); draw(); });
      li.appendChild(b); ul.appendChild(li);
    });
    box.appendChild(ul);
    const row = el('div', 'vt-row');
    const go = btn(S.busy ? C.combining : C.combine, 'vc-combine'); go.disabled = S.busy || !S.chosen.length || !!S.v.code;
    const clear = btn(C.clear, 'vc-clear', 'ghost'); clear.disabled = S.busy || !S.chosen.length;
    go.addEventListener('click', combine);
    clear.addEventListener('click', () => { S.chosen = []; say('', ''); draw(); });
    row.append(clear, go); box.appendChild(row);
    const m = el('p', 'vs-msg vc-msg', S.msg); m.setAttribute('role', 'status'); m.dataset.level = S.level; m.dataset.key = 'vc-msg';
    box.appendChild(m);

    // what the open tab offers: one unit per tap, x3 when a place holds three or more
    const pick = el('div', 'vc-pick'); pick.dataset.key = 'vc-pick';
    const tab = S.tv.tabs.find((t) => t.id === S.tab) || null;
    pick.appendChild(el('h3', '', fmt(C.from, { tab: tab ? tabName(tab.id) : C.thisList })));
    const rows = pickRows(tab, S.items, S.chosen.map((c) => c.id));
    if (!rows.length) pick.appendChild(el('p', 'vs-note', C.nothing));
    const pl = el('ul', 'vc-picks');
    const room = max - S.chosen.length;
    for (const r of rows) {
      const li = el('li', 'vc-pickrow');
      const one = btn(r.ids.length > 1 ? fmt(C.stack, { name: r.name, n: r.ids.length }) : r.name, 'vc-in-' + r.key, 'ghost');
      one.setAttribute('aria-label', fmt(C.putIn, { name: r.name })); one.disabled = room < 1 || S.busy;
      one.addEventListener('click', () => put(r, 1));
      li.appendChild(one);
      if (r.ids.length >= 3) {
        const three = btn('×3', 'vc-in3-' + r.key, 'ghost'); three.setAttribute('aria-label', fmt(C.putIn3, { name: r.name })); three.disabled = room < 3 || S.busy;
        three.addEventListener('click', () => put(r, 3));
        li.appendChild(three);
      }
      pl.appendChild(li);
    }
    pick.appendChild(pl);
    panel.append(box, pick);
  }
  function put(r, n) {
    for (const id of r.ids.slice(0, n)) S.chosen.push({ id, name: r.name });
    say('', '');
    draw();
  }
  async function combine() {
    const ids = S.chosen.map((c) => c.id);
    if (!ids.length || S.busy) return;
    if (S.keyIds !== ids.join(',')) { S.key = 'c' + Date.now().toString(36) + Math.floor(Math.random() * 1e6).toString(36); S.keyIds = ids.join(','); }
    S.busy = true; say('info', C.combining); draw();
    const r = await d.send('POST', CUBE_ROUTE, { ids, key: S.key, ver: S.tv ? S.tv.version : 0 });
    S.busy = false;
    const rep = r && r.body;
    const t = replyText(rep, T, tabName);
    if (!rep || rep.code !== 'pending') S.key = S.keyIds = ''; // a pending order is settled by the same key
    if (rep && rep.ok) S.chosen = [];
    if (rep && rep.code !== 'pending') doc.dispatchEvent(new CustomEvent('d2:vault-reload')); // a refused order held and released its inputs: the version moved
    say(t.level, t.text);
    draw();
  }

  if (doc.addEventListener) doc.addEventListener('d2:vault-tabs', (e) => onTabs(e.detail || {}));
  if (doc.d2vaultTabs) onTabs(doc.d2vaultTabs);
  return { state: S, onTabs, panel, combine };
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
  mountCube({ doc, texts, get, send, openCube: qs.get('cube') === '1' });
}
if (typeof document !== 'undefined' && document.body && document.body.dataset && document.body.dataset.vault !== undefined) boot();
