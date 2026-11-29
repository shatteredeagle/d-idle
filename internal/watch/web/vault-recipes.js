// The Horadric Cube's recipe book (card vaultrecipes; docs/design/vault-tabs-2026-11-28.md section 12.1). A sheet of the
// recipes the game's cube knows, from GET /api/vault/recipes: a recipe the hero has not worked out shows its name and
// output and "???" for its ingredients (the server sends none); a worked-out one shows its ingredients and a small
// "discovered" mark. The Can make now filter is an earned unlock: locked (lock icon and "earned unlock") until the server
// says it is open. Nothing is sent to the server: discovery happens there when a Combine finishes.
//
//   window.VaultRecipes.open({ cubeItems(), vaultItems(), onDiscovered(id), doc?, get? })  -> { refresh(), close() } | null
//
// cubeItems() are the records in the cube panel and vaultItems() the loaded vault records ({id, name}); they only name
// the items a discovered recipe would use. onDiscovered(id) is called when a refresh finds a recipe newly worked out.
// With no document, or no answer from the server, open() does nothing or says so in words: it never throws.

export const ROUTE = '/api/vault/recipes';

export const TEXT = {
  title: 'Recipe book', close: 'Close', search: 'Search recipes', searchHint: 'Search by name',
  count: '{n} of {total} worked out', ready: 'Can make now', discovered: 'discovered', locked: 'Locked',
  lockedFor: 'Can make now, locked', hiddenIng: '???', hiddenLabel: 'Ingredients unknown until you work this recipe out in the cube',
  none: 'No recipe matches.', noneNow: 'Nothing you hold makes a recipe right now.', uses: 'Uses: {names}', inCube: 'in the cube',
  failed: 'The recipe book is not available now.', loading: 'Reading the recipes...',
};

const fmt = (s, o) => String(s || '').replace(/\{(\w+)\}/g, (m, k) => (o && o[k] !== undefined ? o[k] : ''));

// rows turns the server's view into drawable groups: the search text matches the name (and the ingredients of a
// discovered recipe, never the hidden ones), canOnly keeps only what can be made now.
export function rows(view, query, canOnly) {
  const q = String(query || '').trim().toLowerCase();
  const out = [];
  for (const g of (view && view.groups) || []) {
    const rs = (g.recipes || []).filter((r) => {
      if (canOnly && !r.can_make) return false;
      if (!q) return true;
      return String(r.name || '').toLowerCase().includes(q) || (r.discovered && String(r.ingredients || '').toLowerCase().includes(q));
    });
    if (rs.length) out.push({ name: g.name, recipes: rs });
  }
  return out;
}

// usesText names the items a discovered, makeable recipe would take; cube ones say so.
export function usesText(r, names, inCube) {
  if (!r.discovered || !r.uses || !r.uses.length) return '';
  const seen = new Map();
  for (const id of r.uses) {
    const n = (names.get(id) || 'item') + (inCube.has(id) ? ' (' + TEXT.inCube + ')' : '');
    seen.set(n, (seen.get(n) || 0) + 1);
  }
  return fmt(TEXT.uses, { names: [...seen].map(([n, c]) => (c > 1 ? c + ' x ' : '') + n).join(', ') });
}

export function newlyDiscovered(prev, view) {
  const now = [];
  for (const g of (view && view.groups) || []) for (const r of g.recipes || []) if (r.discovered) now.push(r.id);
  return prev ? now.filter((id) => !prev.has(id)) : [];
}

const CSS = `
.vr-sheet{position:fixed;inset:0;z-index:60;display:flex;align-items:flex-end;justify-content:center;background:rgba(0,0,0,.45)}
.vr-sheet[hidden]{display:none}
.vr-card{background:var(--d-bg,#14110d);color:var(--d-fg,#e8e0d0);width:100%;max-height:92vh;overflow:auto;border-radius:12px 12px 0 0;padding:16px;box-sizing:border-box}
.vr-head{display:flex;gap:8px;align-items:center;justify-content:space-between}
.vr-head h2{margin:0;font-size:1.1rem}
.vr-sub{margin:4px 0 8px;opacity:.8;font-size:.9rem}
.vr-tools{display:flex;flex-wrap:wrap;gap:8px;align-items:center;margin:8px 0}
.vr-tools input[type=search]{flex:1 1 12rem;min-height:44px;box-sizing:border-box;padding:0 10px;font:inherit}
.vr-toggle{min-height:44px;padding:0 12px;font:inherit}
.vr-toggle[aria-pressed=true]{outline:2px solid currentColor}
.vr-toggle[aria-disabled=true]{opacity:.7}
.vr-cap{font-size:.8rem;opacity:.75}
.vr-group{margin:12px 0 0;font-size:.85rem;text-transform:uppercase;letter-spacing:.06em;opacity:.8}
.vr-list{list-style:none;margin:4px 0 0;padding:0}
.vr-row{padding:8px 4px;border-bottom:1px solid rgba(128,128,128,.25)}
.vr-row[data-can="1"]{background:rgba(120,180,90,.12)}
.vr-name{font-weight:600}
.vr-ing{font-size:.9rem;opacity:.9}
.vr-ing[data-hidden="1"]{opacity:.55;display:flex;gap:6px;align-items:center}
.vr-mark{font-size:.75rem;opacity:.8;margin-left:8px;font-weight:400}
.vr-note{font-size:.85rem}
.vr-msg{opacity:.8}
.vr-lock{width:.9em;height:.9em;flex:none}
@media (min-width:900px){.vr-sheet{align-items:stretch;justify-content:flex-end;background:rgba(0,0,0,.2)}.vr-card{width:26rem;max-height:none;border-radius:0}}
`;

const NS = 'http://www.w3.org/2000/svg';

export function open(ctx) {
  ctx = ctx || {};
  const doc = ctx.doc || (typeof document !== 'undefined' ? document : null);
  if (!doc || !doc.createElement || !doc.body) return null;
  const get = ctx.get || ((u) => fetch(u, { cache: 'no-store' }).then((r) => r.json()));
  const el = (tag, cls, text) => { const e = doc.createElement(tag); if (cls) e.className = cls; if (text !== undefined) e.textContent = text; return e; };
  if (!doc.getElementById('vr-style')) { const st = el('style'); st.id = 'vr-style'; st.textContent = CSS; (doc.head || doc.body).appendChild(st); }
  const opener = doc.activeElement || null;
  const S = { view: null, q: '', can: false, known: null, err: '' };

  const wrap = el('div', 'vr-sheet'); wrap.dataset.key = 'vr-sheet';
  const card = el('div', 'vr-card'); card.setAttribute('role', 'dialog'); card.setAttribute('aria-modal', 'true'); card.setAttribute('aria-label', TEXT.title);
  wrap.appendChild(card);
  doc.body.appendChild(wrap);

  const names = () => {
    const m = new Map();
    for (const it of [].concat(call(ctx.vaultItems), call(ctx.cubeItems))) if (it && it.id) m.set(it.id, it.name || it.code || 'item');
    return m;
  };
  function lock() {
    if (!doc.createElementNS) return el('span', 'vr-lock');
    const svg = doc.createElementNS(NS, 'svg'), path = doc.createElementNS(NS, 'path');
    svg.setAttribute('class', 'vr-lock'); svg.setAttribute('viewBox', '0 0 16 16'); svg.setAttribute('aria-hidden', 'true');
    path.setAttribute('fill', 'currentColor'); path.setAttribute('d', 'M4 7V5a4 4 0 118 0v2h1v8H3V7h1zm2 0h4V5a2 2 0 10-4 0v2z');
    svg.appendChild(path);
    return svg;
  }
  function call(f) { try { const v = typeof f === 'function' ? f() : null; return Array.isArray(v) ? v : []; } catch (e) { return []; } }

  function close() {
    if (wrap.parentNode) wrap.parentNode.removeChild(wrap);
    doc.removeEventListener && doc.removeEventListener('keydown', onKey);
    if (opener && opener.focus) opener.focus();
  }
  function onKey(e) { if (e.key === 'Escape') close(); }
  doc.addEventListener && doc.addEventListener('keydown', onKey);

  async function refresh() {
    let v = null;
    try { v = await get(ROUTE); } catch (e) { v = null; }
    if (!v || !v.ok) { S.view = null; S.err = (v && v.error) || TEXT.failed; draw(); return; }
    S.err = '';
    for (const id of newlyDiscovered(S.known, v)) { try { if (typeof ctx.onDiscovered === 'function') ctx.onDiscovered(id); } catch (e) { /* the page's callback must not break the book */ } }
    S.known = new Set();
    for (const g of v.groups || []) for (const r of g.recipes || []) if (r.discovered) S.known.add(r.id);
    S.view = v;
    if (!v.unlock || !v.unlock.open) S.can = false;
    draw();
  }

  function draw() {
    const keep = card.querySelector && card.querySelector('input[type=search]');
    const hadFocus = keep && doc.activeElement === keep;
    card.replaceChildren();
    const head = el('div', 'vr-head');
    head.appendChild(el('h2', '', TEXT.title));
    const x = el('button', 'd-btn', TEXT.close); x.type = 'button'; x.dataset.key = 'vr-close'; x.dataset.size = 'md'; x.dataset.variant = 'ghost';
    x.addEventListener('click', close);
    head.appendChild(x);
    card.appendChild(head);
    const v = S.view;
    if (!v) {
      const m = el('p', 'vr-msg', S.err || TEXT.loading); m.setAttribute('role', 'status'); m.dataset.key = 'vr-msg';
      card.appendChild(m);
      return;
    }
    card.appendChild(el('p', 'vr-sub', fmt(TEXT.count, { n: v.count, total: v.total })));
    const tools = el('div', 'vr-tools');
    const inp = el('input'); inp.type = 'search'; inp.value = S.q; inp.placeholder = TEXT.searchHint; inp.setAttribute('aria-label', TEXT.search); inp.dataset.key = 'vr-search';
    inp.addEventListener('input', () => { S.q = inp.value; draw(); });
    tools.appendChild(inp);
    const u = v.unlock || {};
    const t = el('button', 'd-btn vr-toggle'); t.type = 'button'; t.dataset.key = 'vr-can'; t.dataset.size = 'md';
    if (u.open) {
      t.textContent = TEXT.ready; t.setAttribute('aria-pressed', String(S.can));
      t.addEventListener('click', () => { S.can = !S.can; draw(); });
    } else {
      t.append(lock(), el('span', '', ' ' + TEXT.ready)); t.setAttribute('aria-disabled', 'true'); t.setAttribute('aria-label', TEXT.lockedFor);
      t.title = u.how || '';
      t.addEventListener('click', (e) => e.preventDefault());
    }
    tools.appendChild(t);
    if (!u.open) { const c = el('span', 'vr-cap', u.caption || ''); c.dataset.key = 'vr-cap'; tools.appendChild(c); }
    card.appendChild(tools);
    const nm = names(), inCube = new Set(call(ctx.cubeItems).map((i) => i && i.id));
    const groups = rows(v, S.q, S.can);
    if (!groups.length) { const m = el('p', 'vr-msg', S.can && !S.q ? TEXT.noneNow : TEXT.none); m.dataset.key = 'vr-none'; card.appendChild(m); }
    for (const g of groups) {
      const h = el('h3', 'vr-group', g.name); card.appendChild(h);
      const ul = el('ul', 'vr-list'); ul.setAttribute('aria-label', g.name);
      for (const r of g.recipes) {
        const li = el('li', 'vr-row'); li.dataset.id = r.id; li.dataset.can = r.can_make ? '1' : '0';
        const name = el('div', 'vr-name', r.name);
        if (r.discovered) name.appendChild(el('span', 'vr-mark', TEXT.discovered));
        li.appendChild(name);
        if (r.discovered) {
          if (r.ingredients) li.appendChild(el('div', 'vr-ing', r.ingredients));
          const use = usesText(r, nm, inCube);
          if (use) li.appendChild(el('div', 'vr-note', use));
        } else {
          const ing = el('div', 'vr-ing'); ing.dataset.hidden = '1'; ing.setAttribute('aria-label', TEXT.hiddenLabel);
          ing.append(lock(), el('span', '', TEXT.hiddenIng));
          li.appendChild(ing);
          if (r.note) li.appendChild(el('div', 'vr-note', r.note));
        }
        ul.appendChild(li);
      }
      card.appendChild(ul);
    }
    if (hadFocus) { const n = card.querySelector('input[type=search]'); if (n && n.focus) { n.focus(); if (n.setSelectionRange) n.setSelectionRange(n.value.length, n.value.length); } }
  }

  draw();
  refresh();
  const first = card.querySelector && card.querySelector('[data-key=vr-close]');
  if (first && first.focus) first.focus();
  return { refresh, close };
}

if (typeof window !== 'undefined') window.VaultRecipes = { open };
