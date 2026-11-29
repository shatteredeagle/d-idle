// The recipe book sheet (web/vault-recipes.js, card vaultrecipes) in a stub DOM: hidden ingredients, the locked Can make now
// toggle, the unlocked filter, search, the discovered callback, a failed read. Prints {"fails":[...]}.
import { open, rows, usesText, newlyDiscovered } from './vault-recipes.mjs';
const fails = [];
const ok = (c, m) => { if (!c) fails.push(m); };
const mk = (tag) => { const n = { tag, children: [], hidden: false, className: '', textContent: '', dataset: {}, attrs: {}, listeners: {}, disabled: false, value: '', id: '', innerHTML: '', parentNode: null,
  append(...c) { c.forEach((x) => n.appendChild(x)); }, appendChild(c) { c.parentNode = n; n.children.push(c); return c; }, removeChild(c) { n.children = n.children.filter((x) => x !== c); c.parentNode = null; },
  replaceChildren(...c) { n.children = c; c.forEach((x) => { x.parentNode = n; }); }, setAttribute(k, v) { n.attrs[k] = v; }, getAttribute(k) { return n.attrs[k]; },
  addEventListener(e, f) { (n.listeners[e] = n.listeners[e] || []).push(f); }, focus() { doc.activeElement = n; },
  querySelector(sel) { return all(n).find((x) => (sel.startsWith('[data-key=') ? x.dataset.key === sel.slice(10, -1) : sel === 'input[type=search]' ? x.tag === 'input' && x.type === 'search' : false)) || null; } };
  return n; };
const doc = { activeElement: null, body: mk('body'), head: mk('head'), createElement: mk, getElementById: (id) => all(doc.head).find((n) => n.id === id) || null, listeners: {},
  addEventListener(e, f) { (doc.listeners[e] = doc.listeners[e] || []).push(f); }, removeEventListener(e, f) { doc.listeners[e] = (doc.listeners[e] || []).filter((x) => x !== f); } };
const all = (e, o = []) => { o.push(e); (e.children || []).forEach((c) => all(c, o)); return o; };
const tick = () => new Promise((r) => setTimeout(r, 5));
const fire = async (n, e, arg) => { for (const f of n.listeners[e] || []) await f(arg || { preventDefault() {} }); await tick(); };
const text = (n) => [n.textContent || '', n.innerHTML || '', ...(n.children || []).map(text)].join(' ');
const find = (k) => all(doc.body).find((n) => n.dataset && n.dataset.key === k);
const rowOf = (id) => all(doc.body).find((n) => n.dataset && n.dataset.id === id);

const view = (open_, extra = {}) => ({ ok: true, hide_name: false, mark: '???', count: 1, total: 3,
  unlock: { id: 'cuberecipesnow', open: open_, caption: 'earned unlock', how: 'It unlocks once your hero has worked out five different cube recipes.' },
  groups: [
    { name: 'Gems', recipes: [
      { id: 'g1', name: 'Flawed amethyst', ingredients: '3 chipped amethysts', discovered: true, can_make: open_, uses: open_ ? ['v1', 'v2', 'v3'] : undefined },
      { id: 'g2', name: 'Standard amethyst', discovered: false, can_make: open_, note: open_ ? 'You hold everything it needs' : undefined }] },
    { name: 'Runes', recipes: [{ id: 'r1', name: 'Rune 02', discovered: false }] }],
  ...extra });

// pure helpers
ok(rows(view(false), 'amethyst', false).length === 1, 'search keeps the Gems group only');
ok(rows(view(false), 'chipped', false).length === 1 && rows(view(false), 'chipped', false)[0].recipes.length === 1, 'search reads the ingredients of a discovered recipe only');
ok(rows(view(true), '', true).length === 1 && rows(view(true), '', true)[0].recipes.length === 2, 'can-only keeps what can be made');
ok(newlyDiscovered(null, view(false)).length === 0 && newlyDiscovered(new Set(), view(false)).join() === 'g1', 'first read announces nothing, later reads the new ones');
ok(usesText({ discovered: false, uses: ['v1'] }, new Map(), new Set()) === '', 'a hidden recipe never names items');

let answer = view(false);
const get = async () => answer;
const names = [{ id: 'v1', name: 'Chipped Amethyst' }, { id: 'v2', name: 'Chipped Amethyst' }, { id: 'v3', name: 'Chipped Amethyst' }];
const found = [];
const h = open({ doc, get, vaultItems: () => names, cubeItems: () => [{ id: 'v1', name: 'Chipped Amethyst' }], onDiscovered: (id) => found.push(id) });
ok(h && typeof h.refresh === 'function', 'open returns a handle');
await tick();

// locked: hidden ingredients, locked toggle
const sheet = find('vr-sheet');
ok(sheet && sheet.children[0].attrs.role === 'dialog', 'a modal dialog');
ok(text(rowOf('g1')).includes('3 chipped amethysts') && text(rowOf('g1')).includes('discovered'), 'a discovered recipe shows its ingredients and the mark');
const hidden = text(rowOf('g2'));
ok(hidden.includes('Standard amethyst') && hidden.includes('???') && !hidden.toLowerCase().includes('chipped') && !hidden.includes('discovered'), 'an undiscovered recipe shows its name and ???: ' + hidden);
const tog = find('vr-can');
ok(tog.attrs['aria-disabled'] === 'true' && all(tog).some((n) => n.className === 'vr-lock'), 'the toggle is locked with a lock icon');
ok(text(find('vr-cap')).includes('earned unlock'), 'the caption says earned unlock');
await fire(tog, 'click');
ok(rowOf('r1') && rowOf('g2'), 'clicking the locked toggle filters nothing');
ok(!text(sheet).includes('You hold everything'), 'nothing about holding while locked');

// unlocked
answer = view(true); await h.refresh(); await tick();
const t2 = find('vr-can');
ok(t2.attrs['aria-pressed'] === 'false' && !t2.attrs['aria-disabled'], 'unlocked: a pressable toggle');
ok(text(rowOf('g1')).includes('Uses: 3 x Chipped Amethyst') || text(rowOf('g1')).includes('x Chipped Amethyst'), 'a discovered recipe names the items it uses: ' + text(rowOf('g1')));
ok(text(rowOf('g1')).includes('in the cube'), 'the item in the cube says so');
ok(text(rowOf('g2')).includes('You hold everything it needs') && !text(rowOf('g2')).toLowerCase().includes('chipped'), 'a hidden recipe says only that you hold everything: ' + text(rowOf('g2')));
await fire(t2, 'click');
ok(rowOf('g1') && rowOf('g2') && !rowOf('r1'), 'Can make now keeps the makeable rows');

// a new discovery calls the page back
answer = view(true, { groups: [{ name: 'Gems', recipes: [{ id: 'g1', name: 'Flawed amethyst', ingredients: '3 chipped amethysts', discovered: true }, { id: 'g2', name: 'Standard amethyst', ingredients: '3 flawed amethysts', discovered: true }] }] });
await h.refresh(); await tick();
ok(found.join() === 'g2', 'onDiscovered named the new recipe: ' + found.join());

// a failed read says so in words and never throws
answer = { ok: false, code: 'tabs_off', error: 'The recipe book is part of the vault tabs, which are off.' };
await h.refresh(); await tick();
ok(text(find('vr-msg')).includes('vault tabs'), 'the typed error shows in words');
const h2 = open({ doc, get: async () => { throw new Error('down'); } });
await tick();
ok(text(doc.body).includes('not available'), 'a failed fetch says the book is not available');
ok(open({ doc: null }) === null || typeof document === 'undefined', 'no document: no-op');

// Escape closes
for (const f of doc.listeners.keydown || []) f({ key: 'Escape' });
ok(!find('vr-sheet'), 'Escape closes the sheet');
console.log(JSON.stringify({ fails }));
