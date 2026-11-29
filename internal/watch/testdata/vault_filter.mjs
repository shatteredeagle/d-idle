// The vault filter panel (card vaultfilterbase, TestVaultFilterUIJS): the base item list model and a stub-DOM run of the panel:
// collapse, bulk Keep all / Skip all / Default, the Mixed word, the search box, the PUT body, an older bot without bases, the
// one-time migration note. Prints {"fails":[...]}.
import { readFileSync } from 'fs';
import { filterBody, baseTree, leavesOf, groupState, setGroup, stateOf, nextState, drawFilterSheet, initialState } from './vault-filter.mjs';
const T = JSON.parse(readFileSync(new URL('./vault.json', import.meta.url), 'utf8'));
const ST = T.shop;
const fails = [];
const ok = (c, m) => { if (!c) fails.push(m); };
const eq = (a, b, m) => ok(JSON.stringify(a) === JSON.stringify(b), m + ': ' + JSON.stringify(a));

// ---- a stub DOM, just enough ----
class El {
  constructor(tag) { this.tag = tag; this.children = []; this.dataset = {}; this.attrs = {}; this.handlers = {}; this.className = ''; this._text = ''; this.style = { setProperty() {} }; this.value = ''; }
  get textContent() { return this._text + this.children.map((c) => c.textContent).join(''); }
  set textContent(v) { this._text = String(v); this.children = []; }
  append(...c) { for (const x of c) this.children.push(typeof x === 'string' ? Object.assign(new El('#t'), { _text: x }) : x); }
  appendChild(c) { this.children.push(c); return c; }
  replaceChildren(...c) { this.children = []; this.append(...c); }
  setAttribute(k, v) { this.attrs[k] = String(v); }
  getAttribute(k) { return this.attrs[k]; }
  addEventListener(t, f) { (this.handlers[t] = this.handlers[t] || []).push(f); }
  fire(t) { for (const f of this.handlers[t] || []) f({ target: this }); }
  focus() {}
  all(pred, out = []) { for (const c of this.children) { if (pred(c)) out.push(c); c.all(pred, out); } return out; }
  querySelector(sel) {
    const m = /^\[data-key="(.+)"\]$/.exec(sel);
    if (m) return this.all((e) => e.dataset.key === m[1])[0] || null;
    if (sel.startsWith('.')) return this.all((e) => (' ' + e.className + ' ').includes(' ' + sel.slice(1) + ' '))[0] || null;
    return null;
  }
}
const doc = { createElement: (t) => new El(t), head: new El('head') };
const el = (tag, cls, text) => { const e = new El(tag); if (cls) e.className = cls; if (text !== undefined) e.textContent = text; return e; };
const btn = (label, key, variant) => { const b = el('button', 'd-btn', label); if (key) b.dataset.key = key; if (variant) b.dataset.variant = variant; return b; };
const key = (root, k) => root.querySelector('[data-key="' + k + '"]');
const click = (root, k) => { const e = key(root, k); ok(!!e, 'no element ' + k); if (e) e.fire('click'); };

// two classes: class items differ per class
const cat = { slots: [
  { id: 'weapons', label: 'Weapons', families: [
    { id: '1h', label: '1-hand weapons', types: [{ id: 'swor', label: 'Sword', tiers: [
      { id: 'normal', label: 'Normal', bases: [{ code: 'ssd', name: 'Short Sword' }, { code: 'scm', name: 'Scimitar' }] },
      { id: 'exceptional', label: 'Exceptional', bases: [{ code: '9sc', name: 'Phase Blade' }] }] }] },
    { id: 'class-Amazon', label: 'Amazon items', types: [{ id: 'ajav', label: 'Amazon Javelin', tiers: [{ id: 'normal', label: 'Normal', bases: [{ code: 'ajv', name: 'Maiden Javelin' }] }] }] },
    { id: 'class-Sorceress', label: 'Sorceress items', types: [{ id: 'orb', label: 'Orb', tiers: [{ id: 'normal', label: 'Normal', bases: [{ code: 'orb', name: 'Eagle Orb' }] }] }] }] },
  { id: 'helms', label: 'Helms', families: [{ id: 'all', label: '', types: [{ id: 'helm', label: 'Helm', tiers: [{ id: 'normal', label: 'Normal', bases: [{ code: 'cap', name: 'Cap' }] }] }] }] },
] };
const lf = (extra) => Object.assign({ seq: 3, rows: [{ id: 'weapons', label: 'Weapons', rarities: ['plain', 'magic', 'rare', 'set', 'unique'] }], gems: [{ id: 'ruby', label: 'Ruby' }],
  gemGrades: ['chipped', 'flawed'], filter: { on: true, grid: {}, gems: {}, bases: { ssd: 'skip' } }, bases: cat }, extra);

// ---- the model ----
const tree = baseTree(cat);
eq(tree.map((n) => n.id), ['weapons', 'helms'], 'slots');
eq(tree[0].kids.map((n) => n.id), ['weapons/1h', 'weapons/class-Amazon', 'weapons/class-Sorceress'], 'families');
eq(tree[1].kids.map((n) => n.id), ['helms/helm'], 'a family without a label adds no level');
eq(leavesOf(tree[0]).map((l) => l.code), ['ssd', 'scm', '9sc', 'ajv', 'orb'], 'leaves in order');
const b0 = { ssd: 'skip' };
eq([groupState(tree[0], b0), groupState(tree[1], b0), groupState(tree[0].kids[0], { ssd: 'skip', scm: 'skip', '9sc': 'skip' })], ['mixed', 'default', 'skip'], 'group states');
const b1 = {}; setGroup(b1, tree[0].kids[0], 'keep'); eq(Object.keys(b1), ['ssd', 'scm', '9sc'], 'bulk keep'); setGroup(b1, tree[0].kids[0], 'default'); eq(b1, {}, 'bulk default removes');
eq([nextState('default'), nextState('keep'), nextState('skip'), stateOf({ a: 'bogus' }, 'a')], ['keep', 'skip', 'default', 'default'], 'cycle');
eq(filterBody(4, { on: true, grid: { weapons: ['magic'] }, gems: {}, bases: { a: 'skip', b: 'keep', c: 'default', d: 'x' } }),
  { seq: 4, filter: { v: 2, on: true, grid: { weapons: ['magic'] }, gems: {}, bases: { a: 'skip', b: 'keep' } } }, 'filter body');
const fb = JSON.stringify(filterBody(1, { on: false }));
for (const f of ['affix', 'usab', 'level', 'count', 'hint', 'always', 'never']) ok(!fb.includes(f), 'no ' + f + ' field in the filter body');
eq(baseTree(undefined), [], 'no list');

// ---- the panel ----
async function run() {
  const sent = []; let reply = { status: 200, body: { ok: true, seq: 4 } }; let said = [];
  const mk = (lfv) => {
    const card = el('div', 'vs-card');
    const env = {
      doc, el, btn, ST, T, card, lf: lfv, status: () => el('p', 'vs-msg'), say: (l, t) => said.push(l + ':' + t),
      head: (title) => card.appendChild(el('h2', '', title)), gridTable: () => el('table', 'vs-grid'), close: () => said.push('closed'),
      d: { send: async (m, p, b) => { sent.push({ m, p, b }); return reply; } }, reload: async () => {}, saved: () => said.push('saved'),
    };
    return { card, env };
  };

  let { card, env } = mk(lf());
  const st = initialState(env.lf);
  drawFilterSheet(env, st);
  const host = key(card, 'fb-tree');
  ok(!!host && !!key(card, 'fb-search'), 'the list and the search box are drawn');
  { const top = card.children.findIndex((c) => c.className.includes('vf-acts')), sw = card.children.findIndex((c) => c.dataset && c.dataset.key === 'f-switch');
    ok(top >= 0 && top < sw && !!key(card.children[top], 'f-save'), 'Save sits at the top of the panel, above the switch'); }
  ok(host.all((e) => e.className === 'vf-base').length === 0, 'collapsed: no base rows');
  eq(host.all((e) => e.className === 'vf-h').length, 3, 'two slot headers and the Gem row');
  ok(host.textContent.includes('Mixed'), 'weapons holds a Skip and defaults: Mixed');

  click(card, 'fb-open-weapons'); click(card, 'fb-open-weapons/1h'); click(card, 'fb-open-weapons/1h/swor'); click(card, 'fb-open-weapons/1h/swor/normal');
  const leaves = () => host.all((e) => e.className === 'vf-base');
  eq(leaves().map((e) => e.dataset.key + '=' + e.dataset.s), ['fb-ssd=skip', 'fb-scm=default'], 'a tier opens to its bases');
  click(card, 'fb-scm'); eq(st.bases.scm, 'keep', 'default to keep'); click(card, 'fb-scm'); eq(st.bases.scm, 'skip', 'keep to skip'); click(card, 'fb-scm'); ok(!('scm' in st.bases), 'skip to default');
  click(card, 'fb-open-weapons/1h/swor/normal'); eq(leaves().length, 0, 'collapse again');

  click(card, 'fb-all-weapons/1h|keep'); eq([st.bases.ssd, st.bases.scm, st.bases['9sc'], st.bases.orb], ['keep', 'keep', 'keep', undefined], 'Keep all under the family only');
  click(card, 'fb-all-weapons|skip'); eq(Object.keys(st.bases).sort(), ['9sc', 'ajv', 'orb', 'scm', 'ssd'], 'Skip all under the slot');
  ok(!host.textContent.includes('Mixed') || host.textContent.includes('Skip'), 'a group of skips says Skip');
  const wh = host.all((e) => e.dataset.node === 'weapons')[0];
  ok(wh.textContent.includes('Skip') && !wh.textContent.includes('Mixed'), 'the weapons group states Skip');
  click(card, 'fb-all-weapons/class-Amazon|default'); ok(!('ajv' in st.bases), 'Default under one class');
  ok(host.all((e) => e.dataset.node === 'weapons')[0].textContent.includes('Mixed'), 'the slot is Mixed again');

  // search: forces groups open, shows only matches, keeps the collapse state of the rest after it is cleared
  const q = key(card, 'fb-search'); q.value = 'orb'; q.fire('input');
  eq(leaves().map((e) => e.dataset.key), ['fb-orb'], 'search shows the match only');
  q.value = 'zzzz'; q.fire('input'); ok(host.textContent.includes(ST.baseNone), 'no match says so');
  q.value = ''; q.fire('input'); eq(leaves().length, 0, 'cleared: collapsed as before');
  q.value = 'Maiden'; q.fire('input'); eq(leaves().map((e) => e.dataset.key), ['fb-ajv'], 'search by display name');

  // the switch redraws the sheet; the list state survives
  click(card, 'f-switch'); ok(!st.on, 'switch off'); ok(key(card, 'fb-tree').dataset.off === '1', 'the list is dimmed while the filter is off');

  // save sends only keep and skip, then says so
  st.bases = { ssd: 'skip', cap: 'keep' };
  click(card, 'f-save'); await Promise.resolve(); await Promise.resolve();
  eq(sent[0].b.filter.bases, { ssd: 'skip', cap: 'keep' }, 'PUT bases'); eq([sent[0].m, sent[0].p, sent[0].b.seq, sent[0].b.filter.v], ['PUT', '/api/lootfilter', 3, 2], 'PUT shape');
  ok(said.includes('good:' + ST.filterSaved) && said.includes('saved'), 'saved says so: ' + said.join('|'));

  // a refusal shows the server's words
  reply = { status: 400, body: { ok: false, code: 'invalid', error: 'the filter names a base item that does not exist', errors: [{ path: 'filter.bases.zzz', msg: 'unknown base item' }] } };
  said = []; click(card, 'f-save'); await Promise.resolve(); await Promise.resolve(); await Promise.resolve();
  ok(said.some((s) => s.startsWith('bad:') && s.includes('unknown base item')), 'the refusal is shown: ' + said.join('|'));
  reply = { status: 409, body: { ok: false, code: 'conflict' } }; said = []; click(card, 'f-save'); await Promise.resolve(); await Promise.resolve(); await Promise.resolve();
  ok(said.includes('bad:' + ST.filterStale), 'a stale version is told');

  // an older bot sends no list: the panel still draws and saves, with no list and no search box
  ({ card, env } = mk(lf({ bases: undefined })));
  const old = initialState(env.lf); drawFilterSheet(env, old);
  ok(!key(card, 'fb-tree') && !key(card, 'fb-search') && !!key(card, 'f-save'), 'no list from an older bot');
  eq(filterBody(3, old).filter.bases, { ssd: 'skip' }, 'an older bot still keeps what the filter holds');

  // the one-time migration note
  ({ card, env } = mk(lf({ filter: { on: false, migrated: { from: 1, droppedAlways: ['Crystal'], droppedNever: ['Monarch'] } } })));
  drawFilterSheet(env, initialState(env.lf));
  const note = key(card, 'f-migrated');
  ok(!!note && note.textContent.includes('Crystal') && note.textContent.includes('Monarch'), 'the migration note names the dropped names');
  ({ card, env } = mk(lf())); drawFilterSheet(env, initialState(env.lf)); ok(!key(card, 'f-migrated'), 'no note without a migration');
}
await run();
console.log(JSON.stringify({ fails }));
