// The vault tab shop, the affinity editor, the currency tab view and the main-tab filter (cards shopui and filterui;
// docs/design/vault-tabs-2026-11-28.md sections 8, 9 and 12). It hangs on the tab bar of vault.js through the event
// 'd2:vault-tabs' and asks vault.js to read the vault again with 'd2:vault-reload'. Nothing shows before the reveal: the
// shop answers {locked:true} and the filter {locked:true} until the ladder rows open, and then there is no button, no
// funnel and no price. Prices and refusals come from GET/POST /api/vault/shop; the page never sends a price to pay, only
// the one it showed. The filter panel shows no number computed from the vault's contents (design 8).

import { tabTitle } from '/watch/vault-logic.js';

const grp = (n) => String(Math.max(Math.round(n) || 0, 0)).replace(/\B(?=(\d{3})+(?!\d))/g, ',');
const fmt = (s, o) => String(s || '').replace(/\{(\w+)\}/g, (m, k) => (o && o[k] !== undefined ? o[k] : ''));
export const SHOP_ROUTE = '/api/vault/shop';
export const FILTER_ROUTE = '/api/lootfilter';
const ARM_MS = 6000; // an armed purchase goes back after this long

// needTier is the placer's NeedTier (internal/vaultplace match.go): 0 none, 1 whole rarity columns, 2 whole type rows (or
// one set of columns with a one-tick row), 3 any cells. The server checks again; this only says which tier a shape needs.
export function needTier(aff, grid) {
  const cells = (aff && aff.cells) || {};
  if (!Object.values(cells).some((v) => v && v.length)) return 0;
  const all = grid.rarities.length;
  let one = false, first = true, cols = '', same = true, whole = true;
  for (const r of grid.rows) {
    const v = cells[r.id] || [];
    if (r.noRarity) { one = one || v.length > 0; continue; }
    const set = grid.rarities.filter((x) => v.includes(x)).join(',');
    if (first) { cols = set; first = false; } else if (set !== cols) same = false;
    if (v.length !== 0 && v.length !== all) whole = false;
  }
  one = one || (cells[grid.other] || []).length > 0;
  if (same && !one) return 1;
  if (whole || same) return 2;
  return 3;
}

// offerTitle names a shop line in words.
export function offerTitle(o, tabName, T) {
  const S = T.shop || {};
  switch (o.buy) {
    case 'tab': return S.offerTab;
    case 'affinity': return fmt(S.offerAffinity, { tab: tabName(o.tab), n: o.tier, tier: (S.tiers || [])[o.tier] || o.tier });
    case 'currency': return fmt(S.offerCurrency, { tab: (S.currency || {})[o.currency] || o.currency });
    case 'cap': return fmt(S.offerCap, { tab: tabName(o.tab), tier: o.tier });
  }
  return o.buy;
}

// refusal is the plain sentence for a typed refusal: the page's own text for the code, else the server's sentence.
export function refusal(code, text, T) {
  const R = (T.shop && T.shop.refusals) || {};
  if (code === 'broke' || code === 'reserve' || code === 'price' || code === 'max_tier') return text || R[code] || T.noAnswer;
  return R[code] || text || T.noAnswer;
}

// slotRows groups a currency tab's slots by the key its cap counts (gem type, or the rune itself): one row per key with the
// total and the cap, and the slots of that key with their names and counts. names maps a record id to its item name.
export function slotRows(tab, names) {
  const by = new Map();
  for (const p of tab.places || []) {
    const k = p.key || p.code;
    if (!by.has(k)) by.set(k, { key: k, n: 0, slots: [] });
    const g = by.get(k);
    g.n += p.ids.length;
    g.slots.push({ code: p.code, n: p.ids.length, name: names(p.ids[0]) || p.code });
  }
  return [...by.values()].map((g) => Object.assign(g, { cap: tab.cap || 0, full: !!tab.cap && g.n >= tab.cap }));
}

// filterBody is the PUT body of the panel's state (the grid and the gem sub-grid spelled out; names one per line).
export function filterBody(seq, f) {
  const names = (s) => String(s || '').split('\n').map((x) => x.trim()).filter(Boolean);
  return { seq, filter: { v: 1, on: !!f.on, grid: f.grid || {}, gems: f.gems || {}, always: names(f.always), never: names(f.never) } };
}

export function mountShop(d) {
  const doc = d.doc, T = d.texts, ST = T.shop || {}, TT = T.tabs || {};
  const later = d.later || ((fn, ms) => setTimeout(fn, ms));
  const el = (tag, cls, text) => { const e = doc.createElement(tag); if (cls) e.className = cls; if (text !== undefined) e.textContent = text; return e; };
  const btn = (label, key, variant) => { const b = el('button', 'd-btn', label); b.type = 'button'; b.dataset.size = 'md'; if (key) b.dataset.key = key; if (variant) b.dataset.variant = variant; return b; };
  const S = { tv: null, tab: '', items: [], shop: null, lf: null, help: {}, keys: {}, armed: '', ver: -1, opened: false, sheet: '', msg: '', msgLevel: '' };
  const wantShop = !!d.openShop;

  const wrap = el('div', 'vt-sheet vs-sheet'); wrap.hidden = true;
  const card = el('div', 'vt-sheet-card vs-card'); card.setAttribute('role', 'dialog'); card.setAttribute('aria-modal', 'true');
  wrap.appendChild(card);
  wrap.addEventListener('click', (e) => { if (e.target === wrap) close(); });
  doc.body.appendChild(wrap); // not inside vt-root: vault.js replaces its children when it mounts
  if (d.overlays) d.overlays.register('vault-shop-sheet', wrap, () => close());
  const ext = el('div', 'vs-ext'); ext.hidden = true; ext.dataset.key = 'vs-ext';

  const unlocked = () => !!(S.shop && !S.shop.locked);
  const filterOpen = () => !!(S.lf && !S.lf.locked);
  const tabById = (id) => (S.tv ? S.tv.tabs.find((t) => t.id === id) : null);
  const tabName = (id) => {
    const t = tabById(id), i = S.tv ? S.tv.tabs.indexOf(t) : -1;
    return t ? tabTitle(t, i, TT) : (ST.currency || {})[id] || id;
  };
  const itemName = (id) => { const it = S.items.find((x) => x.id === id); return it ? it.name : ''; };

  async function loadShop() { S.shop = await d.get(SHOP_ROUTE); }
  async function loadFilter() { S.lf = await d.get(FILTER_ROUTE); }
  async function loadHelp() {
    const r = await d.get('/api/reveals');
    if (!r) return;
    for (const o of [].concat(r.seen || [], r.pending || [])) for (const e of o.entries || []) if (e.text) S.help[e.id] = e.text;
  }

  // ---- the bar and the strip under it ----
  function onTabs(det) {
    S.tv = det.view; S.tab = det.tab; S.items = det.items || [];
    const bar = det.bar;
    if (ext.parentNode !== bar.parentNode && bar.parentNode) bar.parentNode.insertBefore(ext, bar.nextSibling);
    if (!S.tv) { ext.hidden = true; return; }
    if (S.tv.version !== S.ver) { S.ver = S.tv.version; Promise.all([loadShop(), loadFilter()]).then(() => { decorate(bar); drawExt(); if (S.sheet === 'shop') drawShop(); }); }
    decorate(bar); drawExt();
  }
  function decorate(bar) {
    if (!bar || !S.tv || !bar.querySelectorAll) return;
    bar.querySelectorAll('.vs-mark, .vs-shopbtn').forEach((n) => n.remove());
    for (const b of bar.querySelectorAll('.vt-tab[data-tab]')) {
      const t = tabById(b.dataset.tab);
      if (!t) continue;
      if (t.kind === 'main' && filterOpen()) {
        const m = el('small', 'vs-mark vs-funnel', S.lf.filter && S.lf.filter.on ? ST.funnelOn : ST.funnelOff); m.dataset.on = S.lf.filter && S.lf.filter.on ? '1' : '';
        b.appendChild(m);
      } else if (t.kind === 'plain' && t.aff && unlocked() && needTier(t.aff, S.tv.affinity || { rows: [], rarities: [] }) > 0) {
        b.appendChild(el('small', 'vs-mark vs-aff', ST.affMark));
      }
    }
    if (unlocked()) {
      const sb = btn(ST.shopButton, 'vs-shop', 'ghost'); sb.classList.add('vt-tab', 'vs-shopbtn'); sb.setAttribute('aria-label', ST.shopLabel);
      sb.addEventListener('click', () => openShop(sb));
      bar.appendChild(sb);
    }
    if (wantShop && !S.opened && unlocked()) { S.opened = true; openShop(null); } // ?shop=1: the reveal overlay's Show me
  }
  function drawExt() {
    const t = tabById(S.tab);
    ext.replaceChildren();
    if (!t) { ext.hidden = true; return; }
    if (t.kind === 'main' && filterOpen()) {
      const on = S.lf.filter && S.lf.filter.on;
      ext.append(el('span', 'vs-extline', on ? ST.filterIsOn : ST.filterIsOff));
      const b = btn(ST.filterEdit, 'vs-filter'); b.addEventListener('click', () => openFilter(b)); ext.appendChild(b);
    } else if (t.kind === 'plain' && unlocked()) {
      const tier = t.afftier || 0, n = needTier(t.aff, S.tv.affinity || { rows: [], rarities: [] });
      ext.append(el('span', 'vs-extline', n ? fmt(ST.affIs, { tier: (ST.tiers || [])[tier] }) : ST.affNone));
      const b = btn(ST.affEdit, 'vs-aff'); b.addEventListener('click', () => openAffinity(t.id, b)); ext.appendChild(b);
    } else if (!t.grid) {
      ext.appendChild(currencyView(t));
    } else { ext.hidden = true; return; }
    ext.hidden = false;
  }

  // ---- the currency tab: named slots, counts and the per-type cap ----
  function currencyView(t) {
    const box = el('section', 'vs-cur'); box.setAttribute('aria-label', fmt(ST.curLabel, { tab: tabName(t.id) }));
    box.appendChild(el('h2', 'vs-curhead', fmt(ST.curHead, { tab: tabName(t.id), cap: t.cap, tier: Math.max(t.captier || 1, 1) })));
    const rows = slotRows(t, itemName);
    if (!rows.length) box.appendChild(el('p', 'vs-note', ST.curEmpty));
    const ul = el('ul', 'vs-slots');
    for (const g of rows) {
      const li = el('li', 'vs-slotrow'); li.dataset.key = 'slot-' + g.key; li.dataset.full = g.full ? '1' : '';
      li.appendChild(el('span', 'vs-slotcap', fmt(ST.curOf, { name: (ST.capKeys || {})[g.key] || (g.slots.length === 1 ? g.slots[0].name : g.key), n: g.n, cap: g.cap }) + (g.full ? ' ' + ST.curFull : '')));
      const sl = el('ul', 'vs-slotlist');
      for (const s of g.slots) sl.appendChild(el('li', 'vs-slot', fmt(ST.curSlot, { name: s.name, n: s.n })));
      if (g.slots.length > 1) li.appendChild(sl);
      ul.appendChild(li);
    }
    box.appendChild(ul);
    const up = S.shop && S.shop.offers && S.shop.offers.find((o) => o.buy === 'cap' && o.tab === t.id);
    if (up) { const b = btn(fmt(ST.curRaise, { gold: grp(up.price) }), 'vs-raise'); b.addEventListener('click', () => openShop(b)); box.appendChild(b); }
    return box;
  }

  // ---- the sheet ----
  let opener = null;
  function open(kind, by, label) {
    S.sheet = kind; opener = by || null; S.msg = '';
    card.setAttribute('aria-label', label);
    wrap.hidden = false;
  }
  function close() {
    if (!S.sheet) return;
    S.sheet = ''; S.armed = ''; wrap.hidden = true; card.replaceChildren();
    if (opener && opener.focus && opener.isConnected !== false) opener.focus({ preventScroll: true });
  }
  function head(title, helpId) {
    const h = el('div', 'vs-head');
    h.appendChild(el('h2', '', title));
    const q = btn('[?]', 'vs-help', 'ghost'); q.setAttribute('aria-expanded', 'false'); q.setAttribute('aria-label', fmt(ST.helpLabel, { what: title }));
    const p = el('p', 'vs-helptext', S.help[helpId] || (ST.help || {})[helpId] || ''); p.hidden = true; p.dataset.key = 'vs-helptext';
    q.addEventListener('click', () => { p.hidden = !p.hidden; q.setAttribute('aria-expanded', String(!p.hidden)); });
    const x = btn(ST.close, 'vs-close', 'ghost'); x.addEventListener('click', close);
    h.append(q, x);
    card.append(h, p);
  }
  function status() {
    const m = el('p', 'vs-msg', S.msg); m.setAttribute('role', 'status'); m.dataset.level = S.msgLevel; m.dataset.key = 'vs-msg';
    return m;
  }
  function say(level, text) { S.msg = text; S.msgLevel = level; const m = card.querySelector && card.querySelector('.vs-msg'); if (m) { m.textContent = text; m.dataset.level = level; } }

  // the shop sheet: one line per offer, the price and the stash after on its button, a refusal in words under it
  async function openShop(by) {
    open('shop', by, ST.title);
    await Promise.all([loadShop(), S.help.vaultshop ? null : loadHelp()]);
    if (S.sheet === 'shop') drawShop();
  }
  function drawShop() {
    card.replaceChildren();
    head(ST.title, 'vaultshop');
    const v = S.shop;
    if (!v || v.locked) { card.appendChild(el('p', '', v ? ST.locked : T.noAnswer)); return; }
    if (v.code) { card.appendChild(el('p', 'vs-why', refusal(v.code, v.why, T))); return; }
    card.appendChild(el('p', 'vs-stash', fmt(ST.stash, { gold: grp(v.stash) }))).dataset.key = 'vs-stash';
    if (v.order && (v.order.state === 'queued' || v.order.state === 'paid')) card.appendChild(el('p', 'vs-why', fmt(ST.orderOpen, { id: v.order.payId }))).dataset.key = 'vs-open';
    const groups = [['tab', ST.groupTabs], ['affinity', ST.groupAffinity], ['currency', ST.groupCurrency], ['cap', ST.groupCap]];
    for (const [buy, title] of groups) {
      const offers = (v.offers || []).filter((o) => o.buy === buy);
      if (!offers.length) continue;
      const sec = el('section', 'vs-group'); sec.appendChild(el('h3', '', title));
      const ul = el('ul', 'vs-offers');
      for (const o of offers) ul.appendChild(offerLine(o, v));
      sec.appendChild(ul); card.appendChild(sec);
    }
    card.appendChild(status());
  }
  const offerId = (o) => o.buy + '-' + (o.tab || o.currency || 'new'); // a key without ':' (it ends up in an id selector)
  function offerLine(o, v) {
    const id = offerId(o), li = el('li', 'vs-offer'); li.dataset.key = 'offer-' + id; li.dataset.ok = o.ok ? '1' : '';
    li.appendChild(el('span', 'vs-otitle', offerTitle(o, tabName, T)));
    const armed = S.armed === id;
    const label = !o.price ? ST.unavailable : armed ? fmt(ST.confirmGo, { gold: grp(o.price) }) : fmt(ST.buy, { gold: grp(o.price) });
    const b = btn(label, 'buy-' + id, armed ? '' : 'ghost'); b.dataset.state = armed ? 'confirm' : '';
    if (o.ok) b.appendChild(el('span', 'vt-sub', fmt(ST.after, { gold: grp(o.stashAfter) })));
    b.disabled = !o.ok;
    li.appendChild(b);
    if (!o.ok) { const w = el('p', 'd-why vs-why', refusal(o.code, o.why, T)); w.id = 'vs-why-' + id.replace(/[^a-z0-9]/gi, '-'); b.setAttribute('aria-describedby', w.id); li.appendChild(w); }
    b.addEventListener('click', () => press(o, v));
    return li;
  }
  async function press(o, v) {
    const id = offerId(o);
    if (v.confirm > 0 && o.price >= v.confirm && S.armed !== id) { // the second tap pays
      S.armed = id; drawShop(); later(() => { if (S.armed === id) { S.armed = ''; if (S.sheet === 'shop') drawShop(); } }, ARM_MS);
      const again = card.querySelector && card.querySelector('[data-key="buy-' + id + '"]'); if (again && again.focus) again.focus();
      return;
    }
    S.armed = '';
    if (!S.keys[id]) S.keys[id] = 'p' + Date.now().toString(36) + Math.floor(Math.random() * 1e6).toString(36);
    const body = { buy: o.buy, key: S.keys[id], confirm: true, price: o.price };
    if (o.tab) body.tab = o.tab;
    if (o.currency) body.currency = o.currency;
    say('info', ST.paying);
    const r = await d.send('POST', SHOP_ROUTE, body);
    const rep = r && r.body;
    if (rep && rep.code === 'pending') { say('info', refusal('pending', rep.error, T)); return; } // the same key settles it
    delete S.keys[id];
    await loadShop();
    if (S.sheet === 'shop') drawShop();
    if (rep && rep.ok) {
      say('good', fmt(ST.bought, { what: offerTitle(o, tabName, T), gold: grp(rep.order && rep.order.stashAfter ? rep.order.stashAfter : S.shop.stash) }));
      doc.dispatchEvent(new CustomEvent('d2:vault-reload'));
    } else say('bad', rep ? refusal(rep.code, rep.error, T) : T.noAnswer);
  }

  // the affinity editor: the grid widget with the cells the owned tier allows, the next tier's price when a shape needs it
  async function openAffinity(tabId, by) {
    const t = tabById(tabId);
    if (!t || !S.tv.affinity) return;
    open('affinity', by, fmt(ST.affTitle, { tab: tabName(tabId) }));
    if (!S.help.vaultaffinity) await loadHelp();
    const cells = {};
    const was = (t.aff && t.aff.cells) || {};
    for (const k of Object.keys(was)) cells[k] = was[k].slice();
    drawAffinity(t, cells);
  }
  function drawAffinity(t, cells) {
    const g = S.tv.affinity, own = t.afftier || 0;
    card.replaceChildren();
    head(fmt(ST.affTitle, { tab: tabName(t.id) }), 'vaultaffinity');
    card.appendChild(el('p', 'vs-note', own ? fmt(ST.affOwns, { tier: (ST.tiers || [])[own] }) : ST.affNoTier)).dataset.key = 'aff-owns';
    const redraw = () => drawAffinity(t, cells);
    const toggle = (row, r) => { const v = cells[row] || (cells[row] = []); const i = v.indexOf(r); if (i < 0) v.push(r); else v.splice(i, 1); redraw(); };
    card.appendChild(gridTable(g.rows.map((r) => ({ id: r.id, label: (ST.rows || {})[r.id] || r.id, one: r.noRarity, oneId: g.rarities[0] })).concat([{ id: g.other, label: (ST.rows || {})[g.other] || g.other, one: true, oneId: g.rarities[0] }]),
      g.rarities, (ST.rarities || {}), (row) => cells[row] || [], toggle, 'aff', ST.affGridLabel));
    const need = needTier({ cells }, g);
    const save = btn(ST.save, 'aff-save'), clear = btn(ST.affClear, 'aff-clear', 'ghost');
    const line = el('p', 'vs-why'); line.dataset.key = 'aff-need';
    if (need > own) {
      save.disabled = true;
      const next = S.shop && S.shop.offers && S.shop.offers.find((o) => o.buy === 'affinity' && o.tab === t.id);
      line.textContent = fmt(ST.affNeeds, { tier: (ST.tiers || [])[need] }) + (next && next.price ? ' ' + fmt(ST.affNext, { tier: (ST.tiers || [])[next.tier], gold: grp(next.price) }) : '');
      line.id = 'vs-aff-why'; save.setAttribute('aria-describedby', line.id);
      card.appendChild(line);
      if (next && next.price) { const b = btn(fmt(ST.buy, { gold: grp(next.price) }), 'aff-buy', 'ghost'); b.addEventListener('click', () => openShop(b)); card.appendChild(b); }
    } else if (need) { line.textContent = fmt(ST.affFits, { tier: (ST.tiers || [])[need] }); card.appendChild(line); }
    const row = el('div', 'vt-row'); row.append(clear, save); card.append(row, status());
    const send = async (aff) => {
      const r = await d.send('POST', '/api/vault/tabs', { ver: S.tv.version, affinity: { id: t.id, aff } });
      const rep = r && r.body;
      if (rep && rep.ok) { close(); doc.dispatchEvent(new CustomEvent('d2:vault-reload')); return; }
      say('bad', rep ? ((ST.refusals || {})[rep.code] || (T.refusals || {})[rep.code] || rep.error) : T.noAnswer);
      if (rep && rep.code === 'stale') doc.dispatchEvent(new CustomEvent('d2:vault-reload'));
    };
    save.addEventListener('click', () => send({ v: 1, cells }));
    clear.addEventListener('click', () => send(null));
  }

  // a grid of checkboxes: rows by columns; a one-tick row has one box under the first column; a column title toggles the
  // whole column (the gem grid's "No chipped anything")
  function gridTable(rows, cols, colText, ticked, toggle, key, label) {
    const tb = el('table', 'vs-grid'); tb.dataset.key = key + '-grid'; tb.setAttribute('aria-label', label);
    const hr = el('tr'); hr.appendChild(el('th', '', ''));
    for (const c of cols) {
      const th = el('th'); th.scope = 'col';
      const b = btn(colText[c] || c, key + '-col-' + c, 'ghost'); b.dataset.size = 'sm';
      b.setAttribute('aria-label', fmt(ST.colToggle, { col: colText[c] || c }));
      b.addEventListener('click', () => { const has = (r) => !r.one && (r.cols || cols).includes(c), on = rows.some((r) => has(r) && !ticked(r.id).includes(c)); for (const r of rows) if (has(r) && ticked(r.id).includes(c) !== on) toggle(r.id, c); });
      th.appendChild(b); hr.appendChild(th);
    }
    const thead = el('thead'); thead.appendChild(hr); tb.appendChild(thead);
    const body = el('tbody');
    for (const r of rows) {
      const tr = el('tr'); const th = el('th', '', r.label); th.scope = 'row'; tr.appendChild(th);
      const mk = (c, span) => {
        const td = el('td'); if (span) td.colSpan = cols.length;
        const lab = el('label', 'vs-cell');
        const cb = el('input'); cb.type = 'checkbox'; cb.dataset.key = key + '-' + r.id + '-' + c;
        cb.checked = ticked(r.id).includes(c);
        cb.setAttribute('aria-label', span ? r.label : (colText[c] || c) + ' ' + r.label);
        cb.addEventListener('change', () => toggle(r.id, c));
        lab.appendChild(cb); if (span) lab.appendChild(el('span', '', ST.anyKind));
        td.appendChild(lab); return td;
      };
      if (r.one) tr.appendChild(mk(r.oneId || 'any', true));
      else for (const c of cols) tr.appendChild((r.cols || cols).includes(c) ? mk(c) : el('td', 'vs-na'));
      body.appendChild(tr);
    }
    tb.appendChild(body);
    return tb;
  }

  // the filter panel of the main tab: ON/OFF first, the type by rarity grid, the gem sub-grid, the Always and Never names
  async function openFilter(by) {
    open('filter', by, ST.filterTitle);
    await Promise.all([loadFilter(), S.help.lootfilter ? null : loadHelp()]);
    if (S.sheet !== 'filter') return;
    if (!filterOpen()) { card.replaceChildren(); head(ST.filterTitle, 'lootfilter'); card.appendChild(el('p', '', S.lf ? ST.filterLocked : T.noAnswer)); return; }
    const f = S.lf.filter || {};
    const st = { on: !!f.on, grid: JSON.parse(JSON.stringify(f.grid || {})), gems: JSON.parse(JSON.stringify(f.gems || {})), always: (f.always || []).join('\n'), never: (f.never || []).join('\n') };
    drawFilter(st);
  }
  function drawFilter(st) {
    const lf = S.lf;
    card.replaceChildren();
    head(ST.filterTitle, 'lootfilter');
    const sw = btn(st.on ? ST.filterOn : ST.filterOff, 'f-switch'); sw.setAttribute('role', 'switch'); sw.setAttribute('aria-checked', String(st.on)); sw.dataset.on = st.on ? '1' : '';
    sw.addEventListener('click', () => { st.on = !st.on; drawFilter(st); const again = card.querySelector('[data-key="f-switch"]'); if (again) again.focus(); });
    card.appendChild(sw);
    card.appendChild(el('p', 'vs-note', st.on ? ST.filterOnNote : ST.filterOffNote)).dataset.key = 'f-note';
    const tog = (store) => (row, c) => { const v = store[row] || (store[row] = []); const i = v.indexOf(c); if (i < 0) v.push(c); else v.splice(i, 1); drawFilter(st); };
    const rar = ['plain', 'magic', 'rare', 'set', 'unique'];
    const rows = (lf.rows || []).map((r) => (r.rarities.length === 1 && r.rarities[0] === 'any' ? { id: r.id, label: r.label, one: true, oneId: 'any' } : { id: r.id, label: r.label, cols: r.rarities }));
    card.appendChild(el('h3', '', ST.filterGrid));
    card.appendChild(gridTable(rows, rar, ST.rarities || {}, (id) => st.grid[id] || [], tog(st.grid), 'f', ST.filterGrid));
    card.appendChild(el('h3', '', ST.filterGems));
    const grades = lf.gemGrades || [];
    card.appendChild(gridTable((lf.gems || []).map((g) => ({ id: g.id, label: g.label })), grades, ST.grades || {}, (id) => st.gems[id] || [], tog(st.gems), 'fg', ST.filterGems));
    const names = (k, label, hint) => {
      const lab = el('label', 'vs-names'); lab.appendChild(el('span', '', label));
      const ta = el('textarea', 'vt-input'); ta.rows = 3; ta.dataset.key = 'f-' + k; ta.value = st[k]; ta.setAttribute('aria-describedby', 'vs-' + k + '-hint');
      ta.addEventListener('input', () => { st[k] = ta.value; });
      const h = el('small', 'vs-note', hint); h.id = 'vs-' + k + '-hint';
      lab.append(ta, h); return lab;
    };
    card.append(names('always', ST.filterAlways, ST.filterAlwaysHint), names('never', ST.filterNever, ST.filterNeverHint));
    const save = btn(ST.save, 'f-save'), cancel = btn(ST.close, 'f-cancel', 'ghost');
    const row = el('div', 'vt-row'); row.append(cancel, save); card.append(row, status());
    cancel.addEventListener('click', close);
    save.addEventListener('click', async () => {
      save.disabled = true;
      const r = await d.send('PUT', FILTER_ROUTE, filterBody(lf.seq || 0, st));
      save.disabled = false;
      const rep = r && r.body;
      if (rep && rep.ok) { await loadFilter(); say('good', ST.filterSaved); if (S.tv) { const bar = doc.querySelector && doc.querySelector('.vt-tabs'); decorate(bar); drawExt(); } return; }
      if (r && r.status === 409) { await loadFilter(); say('bad', ST.filterStale); return; }
      const errs = rep && rep.errors ? rep.errors.map((e) => e.error || e.message || String(e)).join(' ') : '';
      say('bad', (rep && ((ST.refusals || {})[rep.code] || rep.error)) || errs || T.noAnswer);
    });
  }

  if (doc.addEventListener) doc.addEventListener('d2:vault-tabs', (e) => onTabs(e.detail || {}));
  if (doc.d2vaultTabs) onTabs(doc.d2vaultTabs); // vault.js drew its bar before this module started
  return { state: S, onTabs, openShop, openAffinity, openFilter, close, ext, card, wrap };
}

// ---- the page in a browser ----
async function boot() {
  const doc = document, qs = new URLSearchParams(location.search);
  const json = (r) => r.json().catch(() => null);
  const get = (p) => fetch(p, { cache: 'no-store' }).then((r) => (r.ok ? json(r) : null)).catch(() => null);
  const [cfg0, texts, ov] = await Promise.all([get('/api/config'), get('/watch/vault.json'), import('/watch/overlay.js').then((m) => m.overlays, () => null)]);
  if (!texts) return;
  const cfg = cfg0 || {};
  const base = cfg.answerBase || (cfg.answerPort ? location.protocol + '//' + location.hostname + ':' + cfg.answerPort : '');
  const send = (method, p, b) => fetch(base + p, { method, credentials: 'include', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(b || {}) })
    .then(async (r) => ({ status: r.status, body: await json(r) })).catch(() => null);
  mountShop({ doc, root: doc.getElementById('vt-root'), texts, get, send, overlays: ov, openShop: qs.get('shop') === '1' });
}
if (typeof document !== 'undefined' && document.body && document.body.dataset && document.body.dataset.vault !== undefined) boot();
