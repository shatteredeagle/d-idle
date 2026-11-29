// The main-tab filter panel of the vault (card vaultfilterbase; docs/design/vault-tabs-2026-11-28.md section 8, docs/lootrules.md
// "Scope vault"). It was part of vault-shop.js; vault-shop.js loads this module when the panel opens. The panel is: the ON/OFF
// switch, the item type by rarity grid, the gem type by grade grid and the BASE ITEM LIST (slot, weapon family, type, tier,
// base; each base Default, Keep or Skip, with bulk buttons and a Mixed word on every group, collapse and a search box). An item
// is kept only when its base row AND its rarity box both say keep; Default counts as keep. The panel shows no number computed
// from the vault's contents and no usability hint. A bot that sends no "bases" (an older bot) gets the panel without the list.

export const FILTER_ROUTE = '/api/lootfilter';
export const FILTER_VERSION = 2;
export const STATES = ['default', 'keep', 'skip'];

const fmt = (s, o) => String(s || '').replace(/\{(\w+)\}/g, (m, k) => (o && o[k] !== undefined ? o[k] : ''));

// filterBody is the PUT body of the panel's state: the grid and the gem sub-grid spelled out, the bases that are Keep or Skip
// (Default is the absence of the code).
export function filterBody(seq, f) {
  const bases = {};
  for (const [code, s] of Object.entries(f.bases || {})) if (s === 'keep' || s === 'skip') bases[code] = s;
  return { seq, filter: { v: FILTER_VERSION, on: !!f.on, grid: f.grid || {}, gems: f.gems || {}, bases } };
}

// baseTree turns the bot's list (slots, families, types, tiers, bases) into nodes. A family without a label (the plain armor
// slots) adds no level. A node is {id, label, kids} or, at the tier level, {id, label, leaves: [{code, name}]}.
export function baseTree(cat) {
  const slots = (cat && cat.slots) || [];
  return slots.map((s) => {
    const node = { id: s.id, label: s.label, kids: [] };
    for (const f of s.families || []) {
      const host = f.label ? { id: s.id + '/' + f.id, label: f.label, kids: [] } : node;
      for (const t of f.types || []) {
        const tn = { id: host.id + '/' + t.id, label: t.label || t.id, kids: [] };
        for (const ti of t.tiers || []) tn.kids.push({ id: tn.id + '/' + ti.id, label: ti.label, leaves: (ti.bases || []).map((b) => ({ code: b.code, name: b.name })) });
        host.kids.push(tn);
      }
      if (host !== node) node.kids.push(host);
    }
    return node;
  });
}

export function leavesOf(n) { return n.leaves ? n.leaves : n.kids.flatMap(leavesOf); }
export const stateOf = (bases, code) => (bases && bases[code] === 'keep' ? 'keep' : bases && bases[code] === 'skip' ? 'skip' : 'default');
export const nextState = (s) => ({ default: 'keep', keep: 'skip', skip: 'default' }[s] || 'keep');

// groupState is the one state of every base under a group, or 'mixed'.
export function groupState(n, bases) {
  const ls = leavesOf(n);
  if (!ls.length) return 'default';
  const first = stateOf(bases, ls[0].code);
  return ls.every((l) => stateOf(bases, l.code) === first) ? first : 'mixed';
}

// setGroup sets every base under a group (bulk Keep all, Skip all, Default); the search does not narrow it.
export function setGroup(bases, n, v) {
  for (const l of leavesOf(n)) { if (v === 'default') delete bases[l.code]; else bases[l.code] = v; }
}

const norm = (s) => String(s || '').toLowerCase();
export const leafMatches = (l, q) => !q || norm(l.name).includes(q) || norm(l.code) === q;
export const nodeMatches = (n, q) => !q || leavesOf(n).some((l) => leafMatches(l, q));

export function initialState(lf) {
  const f = (lf && lf.filter) || {};
  return {
    on: !!f.on, grid: JSON.parse(JSON.stringify(f.grid || {})), gems: JSON.parse(JSON.stringify(f.gems || {})),
    bases: Object.assign({}, f.bases || {}), open: {}, q: '', migrated: f.migrated || null,
  };
}

// drawBaseList fills host with the base item list for st (st.bases, st.open, st.q). onChange runs after every edit.
export function drawBaseList(env, st, host, tree) {
  const { doc, el, ST } = env;
  const q = norm(st.q).trim();
  const words = { default: ST.baseDefault, keep: ST.baseKeep, skip: ST.baseSkip, mixed: ST.baseMixed };
  host.replaceChildren();
  host.dataset.off = st.on ? '' : '1';
  const redraw = () => drawBaseList(env, st, host, tree);
  const header = (n, depth) => {
    const open = q ? true : !!st.open[n.id], gs = groupState(n, st.bases);
    const h = el('div', 'vf-h'); h.dataset.depth = String(depth); h.style.setProperty('--d', String(depth)); h.dataset.node = n.id;
    const chev = doc.createElement('button'); chev.type = 'button'; chev.className = 'vf-chev'; chev.textContent = n.label; chev.dataset.key = 'fb-open-' + n.id;
    chev.setAttribute('aria-expanded', String(open));
    chev.addEventListener('click', () => { st.open[n.id] = !open; redraw(); });
    const word = el('span', 'vf-st', words[gs]); word.dataset.s = gs;
    const bulk = el('span', 'vf-bulk'); bulk.setAttribute('role', 'group'); bulk.setAttribute('aria-label', fmt(ST.baseBulkLabel, { name: n.label }));
    for (const v of ['keep', 'skip', 'default']) {
      const b = doc.createElement('button'); b.type = 'button'; b.dataset.key = 'fb-all-' + n.id + '|' + v;
      b.textContent = v === 'default' ? ST.baseDefault : fmt(ST.baseAll, { state: words[v] });
      b.addEventListener('click', () => { setGroup(st.bases, n, v); redraw(); });
      bulk.appendChild(b);
    }
    h.append(chev, word, bulk);
    return { h, open };
  };
  const walk = (n, depth) => {
    if (!nodeMatches(n, q)) return;
    const { h, open } = header(n, depth);
    host.appendChild(h);
    if (!open) return;
    if (n.kids) { for (const k of n.kids) walk(k, depth + 1); return; }
    const wrap = el('div', 'vf-leaves'); wrap.style.setProperty('--d', String(depth + 1));
    for (const l of n.leaves.filter((x) => leafMatches(x, q))) {
      const s = stateOf(st.bases, l.code);
      const b = doc.createElement('button'); b.type = 'button'; b.className = 'vf-base'; b.dataset.s = s; b.dataset.key = 'fb-' + l.code;
      b.setAttribute('aria-label', fmt(ST.baseLeafLabel, { name: l.name, state: words[s] }));
      b.append(el('span', '', l.name), el('b', '', words[s]));
      b.addEventListener('click', () => { const nx = nextState(s); if (nx === 'default') delete st.bases[l.code]; else st.bases[l.code] = nx; redraw(); });
      wrap.appendChild(b);
    }
    host.appendChild(wrap);
  };
  for (const n of tree) walk(n, 0);
  if (!host.children.length) host.appendChild(el('p', 'vf-none', ST.baseNone));
  else if (!q || 'gem'.includes(q)) { const g = el('div', 'vf-h'); g.dataset.depth = '0'; g.appendChild(el('span', 'vf-chev vf-plain', ST.baseGem)); g.appendChild(el('span', 'vf-st', ST.baseGemNote)); host.appendChild(g); }
}

function linkStyle(doc) {
  if (!doc.head || !doc.head.querySelector || doc.head.querySelector('link[data-vf]')) return;
  const l = doc.createElement('link'); l.rel = 'stylesheet'; l.href = '/watch/vault-filter.css'; l.dataset.vf = '1';
  doc.head.appendChild(l);
}

// drawFilterSheet draws the panel into env.card. env: doc, el, btn, ST, T, card, head(title, helpId), status(), say(level, text),
// gridTable(...) of vault-shop.js, lf (the GET answer), d (get/send), close(), saved() after a good save, reload() to read GET again.
export function drawFilterSheet(env, st) {
  const { doc, el, btn, ST, card, lf } = env;
  linkStyle(doc);
  card.replaceChildren();
  env.head(ST.filterTitle, 'lootfilter');
  const redrawAll = () => { env.card.replaceChildren(); drawFilterSheet(env, st); const again = card.querySelector && card.querySelector('[data-key="f-switch"]'); if (again && again.focus) again.focus(); };
  // Save sits at the top of the panel (card vaultglue, the approved wireframe): the list below is long
  const save = btn(ST.save, 'f-save'), cancel = btn(ST.close, 'f-cancel', 'ghost');
  const row = el('div', 'vt-row vf-acts'); row.append(cancel, save); card.append(row, env.status());
  const sw = btn(st.on ? ST.filterOn : ST.filterOff, 'f-switch'); sw.setAttribute('role', 'switch'); sw.setAttribute('aria-checked', String(st.on)); sw.dataset.on = st.on ? '1' : '';
  sw.addEventListener('click', () => { st.on = !st.on; redrawAll(); });
  card.appendChild(sw);
  card.appendChild(el('p', 'vs-note', st.on ? ST.filterOnNote : ST.filterOffNote)).dataset.key = 'f-note';
  if (st.migrated) {
    const names = [].concat(st.migrated.droppedAlways || [], st.migrated.droppedNever || []);
    const note = el('p', 'vs-note vf-migrated', fmt(ST.filterMigrated, { names: names.join(', ') || '-' })); note.dataset.key = 'f-migrated';
    card.appendChild(note);
  }
  const tog = (store) => (row, c) => { const v = store[row] || (store[row] = []); const i = v.indexOf(c); if (i < 0) v.push(c); else v.splice(i, 1); redrawAll(); };
  const rar = ['plain', 'magic', 'rare', 'set', 'unique'];
  const rows = (lf.rows || []).map((r) => (r.rarities.length === 1 && r.rarities[0] === 'any' ? { id: r.id, label: r.label, one: true, oneId: 'any' } : { id: r.id, label: r.label, cols: r.rarities }));
  card.appendChild(el('h3', '', ST.filterGrid));
  card.appendChild(env.gridTable(rows, rar, ST.rarities || {}, (id) => st.grid[id] || [], tog(st.grid), 'f', ST.filterGrid));
  card.appendChild(el('h3', '', ST.filterGems));
  const grades = lf.gemGrades || [];
  card.appendChild(env.gridTable((lf.gems || []).map((g) => ({ id: g.id, label: g.label })), grades, ST.grades || {}, (id) => st.gems[id] || [], tog(st.gems), 'fg', ST.filterGems));
  const tree = baseTree(lf.bases);
  if (tree.length) {
    card.appendChild(el('h3', '', ST.filterBases));
    card.appendChild(el('p', 'vs-note', ST.filterBasesNote)).dataset.key = 'f-bases-note';
    const q = doc.createElement('input'); q.type = 'search'; q.className = 'vt-input'; q.dataset.key = 'fb-search'; q.placeholder = ST.baseSearch; q.value = st.q || '';
    q.setAttribute('aria-label', ST.baseSearch);
    const host = el('div', 'vf-tree'); host.dataset.key = 'fb-tree';
    q.addEventListener('input', () => { st.q = q.value; drawBaseList(env, st, host, tree); });
    card.append(q, host);
    drawBaseList(env, st, host, tree);
  }
  cancel.addEventListener('click', env.close);
  save.addEventListener('click', async () => {
    save.disabled = true;
    const r = await env.d.send('PUT', FILTER_ROUTE, filterBody(lf.seq || 0, st));
    save.disabled = false;
    const rep = r && r.body;
    if (rep && rep.ok) { await env.reload(); env.say('good', ST.filterSaved); env.saved(); return; }
    if (r && r.status === 409) { await env.reload(); env.say('bad', ST.filterStale); return; }
    const errs = rep && rep.errors ? rep.errors.map((e) => e.msg || e.error || e.message || String(e)).join(' ') : '';
    env.say('bad', [rep && ((ST.refusals || {})[rep.code] || rep.error), errs].filter(Boolean).join(' ') || env.T.noAnswer);
  });
}
