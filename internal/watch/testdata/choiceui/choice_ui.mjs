// The item choice UI (card choiceui): the Live card (quest strip tile), the Journey entry, the sheet, the confirm dialog, Decide later
// and the typed refusals, in a stub DOM fed by testdata/choiceui/choice-view.json. Usage: node choice_ui.mjs web/panels
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { pathToFileURL } from 'node:url';

const dir = path.resolve(process.argv[2]);
const view = () => JSON.parse(fs.readFileSync(path.join(dir, '..', '..', 'testdata', 'choiceui', 'choice-view.json'), 'utf8'));
const B = await import(pathToFileURL(path.join(dir, 'quest-board/panel.js')));
const S = await import(pathToFileURL(path.join(dir, 'quest-strip/panel.js')));
const C = await import(pathToFileURL(path.join(dir, 'quest-board/choice.js')));

let active = null;
function node(tag, cls, text) {
  const listeners = {}, attrs = {};
  const e = { tag, className: cls || '', dataset: {}, children: [], hidden: false, disabled: false, title: '', attrs, listeners, checked: false,
    setAttribute(k, v) { attrs[k] = String(v); }, getAttribute(k) { return attrs[k]; }, focus() { active = e; },
    addEventListener(t, f) { (listeners[t] = listeners[t] || []).push(f); },
    fire(t, ev) { (listeners[t] || []).forEach((f) => f(Object.assign({ target: e, key: '', shiftKey: false, preventDefault() { this.prevented = true; } }, ev))); },
    click() { if (!e.disabled) e.fire('click'); },
    append(...k) { for (const x of k) e.children.push(typeof x === 'string' ? { tag: '#text', textContent: x, children: [], dataset: {}, attrs: {} } : x); },
    appendChild(k) { e.children.push(k); return k; } };
  let own = text === undefined ? '' : String(text);
  Object.defineProperty(e, 'textContent', { get: () => own + e.children.map((c) => c.textContent).join(''), set: (v) => { own = String(v); e.children.length = 0; }, enumerable: true });
  return e;
}
const walk = (n, f) => { f(n); n.children.forEach((c) => walk(c, f)); };
const all = (n, pred) => { const o = []; walk(n, (x) => { if (pred(x)) o.push(x); }); return o; };
const byKey = (n, k) => all(n, (x) => x.dataset && x.dataset.key === k)[0];
const byText = (n, t) => all(n, (x) => x.tag === 'button' && x.textContent === t)[0];

function ctxFor(posts, reply) {
  const body = node('div', 'd-slotbody');
  const c = { body, toasts: [], refreshed: 0, hidden: null, st: '', el: node, ui: { clear(n) { n.children.length = 0; } },
    hide(on) { c.hidden = !!on; }, state(s) { c.st = s; }, toast(sev, t) { c.toasts.push([sev, t]); }, later() {}, refresh() { c.refreshed++; },
    openDrawer() { return true; }, tileSheet() { c.sheet = node('div', 'd-tilesheet'); return { el: c.sheet, place() {} }; },
    post(p, b) { posts.push([p, b]); return Promise.resolve(typeof reply === 'function' ? reply(p, b) : reply); } };
  return c;
}
const tick = () => new Promise((r) => setImmediate(r));
const overlay = (ctx) => ctx.sheet;

// ---- the words ----
assert.equal(C.titleOf({ service: 'imbue' }), 'Choose your imbue');
assert.equal(C.titleOf({ service: 'sockets' }), 'Choose your sockets');
assert.equal(C.titleOf({ service: 'personalize' }), 'Choose an item to personalize');
assert.equal(C.hintText({ gearScoreDelta: 12.4 }), 'Score hint +12.4 (guide only)');
assert.equal(C.hintText({ gearScoreDelta: -1.5 }), 'Score hint -1.5 (guide only)');
assert.equal(C.hintText(null), '');
assert.equal(C.lineOf(view().choice), 'Charsi will imbue one item. It happens once and cannot be undone. Nothing is picked for you.');
assert.equal(C.statusLine(view().choice), 'Waiting for you: choose the imbue');
assert.equal(C.statusLine(Object.assign(view().choice, { deferred: true })), '');
assert.match(C.refusalText({ code: 'not_in_range' }), /Your hero will walk to the NPC first/);
for (const k of ['list_changed', 'reward_unavailable', 'cursor_busy', 'reward_spent', 'choice_taken', 'already_applied']) assert.ok(C.REFUSAL[k], k);
assert.equal(C.refusalText({ code: 'nope', reason: 'the API words' }), 'the API words');
// sorting never changes the data, the hint order puts the hintless item last
assert.deepEqual(C.sortCands(view().choice.candidates, 'hint').map((x) => x.item), [11, 12, 13]);
assert.deepEqual(C.sortCands(view().choice.candidates, 'name').map((x) => x.item), [13, 11, 12]);
assert.deepEqual(C.sortCands(view().choice.candidates, 'slot').map((x) => x.item), [13, 11, 12], 'by slot: shield, torso, weapon');

// ---- the Live tile (quest strip) ----
{
  const m = B.stripModel(view(), fresh());
  assert.equal(m.kind, 'choosing');
  assert.equal(m.head, 'Choose your imbue');
  assert.deepEqual([m.primary.label, m.primary.verb, m.secondary.label, m.secondary.verb], ['Choose an item', 'choose', 'Decide later', 'skip']);
  const d = view(); d.choice.deferred = true;
  assert.notEqual(B.stripModel(d, fresh()).kind, 'choosing', 'a deferred choice leaves the Live tile');
}
function fresh() { B.resetShared(); return B.shared; }

// ---- the sheet, the confirm dialog and the posts ----
async function open(host) {
  const posts = [], ctx = ctxFor(posts, host && host.reply ? host.reply : { ok: true, code: 'pending' });
  const p = S.mount(null, ctx);
  p.update(view());
  const choose = byKey(ctx.body, 'primary');
  assert.ok(choose, 'the tile offers Choose an item');
  choose.click();
  return { posts, ctx, p, back: overlay(ctx) };
}
{
  const { posts, ctx, p, back } = await open();
  assert.equal(back.hidden, false);
  const dlg = all(back, (x) => x.attrs.role === 'dialog')[0];
  assert.equal(dlg.attrs['aria-modal'], 'true');
  assert.ok(dlg.attrs['aria-labelledby']);
  const group = all(back, (x) => x.attrs.role === 'radiogroup')[0];
  assert.ok(group.attrs['aria-label']);
  const radios = all(group, (x) => x.tag === 'input' && x.type === 'radio');
  assert.equal(radios.length, 3);
  assert.ok(radios.every((r) => !r.checked), 'nothing is preselected');
  assert.ok(byKey(back, 'choose').disabled, 'Choose this item needs a selection');
  const txt = back.textContent;
  assert.match(txt, /Score hint \+12\.4 \(guide only\)/);
  assert.match(txt, /The order is not a recommendation/);
  assert.match(txt, /Becomes rare with 4 to 6 random properties/);
  assert.match(txt, /Warning: It is worn/);
  assert.match(txt, /What it can roll/);
  assert.ok(!/Recommended/.test(txt));
  assert.ok(byText(back, 'Decide later'), 'Decide later is on the sheet');
  // selecting does not post
  radios[0].fire('change');
  assert.equal(posts.length, 0);
  assert.equal(byKey(overlay(ctx), 'choose').disabled, false);
  // Choose this item opens the confirm dialog; still nothing posted
  byKey(overlay(ctx), 'choose').click();
  const b2 = overlay(ctx);
  const alert = all(b2, (x) => x.attrs.role === 'alertdialog')[0];
  assert.ok(alert, 'the confirm is an alertdialog');
  assert.match(alert.textContent, /Imbue this item\? This cannot be undone\./);
  assert.match(alert.textContent, /Quilted Armor/);
  assert.match(alert.textContent, /This is permanent\. Charsi can imbue only one item/);
  assert.equal(posts.length, 0, 'no request before the confirm');
  assert.equal(active, byKey(b2, 'back'), 'default focus is Back');
  // Back closes the dialog without a post
  byKey(b2, 'back').click();
  assert.equal(all(overlay(ctx), (x) => x.attrs.role === 'alertdialog').length, 0);
  assert.equal(posts.length, 0);
  // Escape in the dialog closes only the dialog
  byKey(overlay(ctx), 'choose').click();
  overlay(ctx).fire('keydown', { key: 'Escape', target: active });
  assert.equal(all(overlay(ctx), (x) => x.attrs.role === 'alertdialog').length, 0);
  assert.equal(overlay(ctx).hidden, false, 'the sheet stays');
  // focus trap: Tab on the last control of the dialog wraps to the first
  byKey(overlay(ctx), 'choose').click();
  const ok = byKey(overlay(ctx), 'confirm'), first = byKey(overlay(ctx), 'back');
  overlay(ctx).fire('keydown', { key: 'Tab', target: ok });
  assert.equal(active, first, 'Tab wraps inside the dialog');
  overlay(ctx).fire('keydown', { key: 'Tab', shiftKey: true, target: first });
  assert.equal(active, ok, 'Shift+Tab wraps backwards');
  // the confirm posts choose with the nonce and confirm:true, once
  byKey(overlay(ctx), 'confirm').click();
  await tick();
  assert.equal(posts.length, 1);
  assert.equal(posts[0][0], '/api/quests/tools_of_the_trade/choose');
  assert.deepEqual(posts[0][1], { chunk: 'malus', item: 11, nonce: 'n1', confirm: true });
  assert.match(overlay(ctx).textContent, /Choice recorded/);
  assert.match(ctx.body.textContent, /Choice recorded/, 'the live region announces it');
}

// Decide later posts choose/skip and nothing else
{
  const { posts, ctx } = await open();
  byText(overlay(ctx), 'Decide later').click();
  await tick();
  assert.deepEqual(posts, [['/api/quests/tools_of_the_trade/choose/skip', { chunk: 'malus' }]]);
  assert.equal(overlay(ctx).hidden, true, 'the sheet closes after Decide later');
}
// the Decide later button of the tile itself
{
  const posts = [], ctx = ctxFor(posts, { ok: true });
  S.mount(null, ctx).update(view());
  byKey(ctx.body, 'secondary').click();
  await tick();
  assert.deepEqual(posts, [['/api/quests/tools_of_the_trade/choose/skip', { chunk: 'malus' }]]);
}

// stale nonce: the API says list_changed, the page says so, clears the selection and asks for a fresh view
{
  const { posts, ctx } = await open({ reply: { ok: false, code: 'list_changed', reason: 'x' } });
  all(overlay(ctx), (x) => x.type === 'radio')[1].fire('change');
  byKey(overlay(ctx), 'choose').click();
  byKey(overlay(ctx), 'confirm').click();
  await tick();
  assert.equal(posts.length, 1);
  assert.match(overlay(ctx).textContent, /The list changed \(an item moved or was sold\)\. It is refreshed: check it and choose again\./);
  assert.ok(byKey(overlay(ctx), 'choose').disabled, 'selection cleared');
  assert.ok(ctx.refreshed >= 1);
  assert.equal(all(overlay(ctx), (x) => x.attrs.role === 'alertdialog').length, 0);
}
// a view with a new nonce while the dialog is open: the dialog closes, nothing is posted
{
  const { posts, ctx, p } = await open();
  all(overlay(ctx), (x) => x.type === 'radio')[0].fire('change');
  byKey(overlay(ctx), 'choose').click();
  const v = view(); v.choice.nonce = 'n2'; v.choices[0] = v.choice;
  p.update(v);
  assert.equal(all(overlay(ctx), (x) => x.attrs.role === 'alertdialog').length, 0);
  assert.match(overlay(ctx).textContent, /The list changed/);
  assert.equal(posts.length, 0);
}
// the item is gone from the list: selection dropped with the same words
{
  const { ctx, p } = await open();
  all(overlay(ctx), (x) => x.type === 'radio')[0].fire('change');
  const v = view(); v.choice.candidates = v.choice.candidates.filter((c) => c.item !== 11); v.choices[0] = v.choice;
  p.update(v);
  assert.equal(all(overlay(ctx), (x) => x.type === 'radio').length, 2);
  assert.ok(byKey(overlay(ctx), 'choose').disabled);
  assert.match(overlay(ctx).textContent, /The list changed/);
}
// every typed refusal has its words
for (const code of ['not_in_range', 'reward_unavailable', 'cursor_busy', 'reward_spent', 'choice_taken', 'not_a_candidate']) {
  const { ctx } = await open({ reply: { ok: false, code, reason: 'api' } });
  all(overlay(ctx), (x) => x.type === 'radio')[0].fire('change');
  byKey(overlay(ctx), 'choose').click();
  byKey(overlay(ctx), 'confirm').click();
  await tick();
  assert.ok(overlay(ctx).textContent.includes(C.REFUSAL[code]), code);
  assert.equal(ctx.toasts.length, 1);
}
// a pick in flight: queued says the hero walks first, with a cancel; no second pick
{
  const { ctx, p } = await open();
  const v = view(); v.choice.chosen = { item: 11, phase: 'queued' }; v.choices[0] = v.choice;
  p.update(v);
  const t = overlay(ctx).textContent;
  assert.match(t, /Charsi is on it: Quilted Armor\. Your hero will walk to Charsi first\./);
  assert.ok(byKey(overlay(ctx), 'cancel'));
  assert.ok(byKey(overlay(ctx), 'choose').disabled);
  v.choice.chosen.phase = 'sent'; p.update(v);
  assert.equal(byKey(overlay(ctx), 'cancel'), undefined, 'a sent pick cannot be cancelled');
}
// empty list: words and no choose button state change
{
  const { ctx, p } = await open();
  const v = view(); v.choice.candidates = []; v.choices[0] = v.choice;
  p.update(v);
  assert.match(overlay(ctx).textContent, /Nothing in your pack can take this reward/);
  assert.ok(byKey(overlay(ctx), 'choose').disabled);
}

// ---- the Journey entry (quest board) ----
{
  const ctx = ctxFor([], { ok: true });
  const p = B.mount(null, ctx);
  p.update(view());
  const entry = byKey(ctx.body, 'choice-tools_of_the_trade');
  assert.ok(entry, 'the Journey row has a button');
  assert.equal(entry.textContent, 'Use your imbue');
  assert.match(ctx.body.textContent, /waiting for your choice/i);
  assert.ok(byKey(ctx.body, 'choice-open-tools_of_the_trade'), 'the drawer carries the Live card');
  const d = view(); d.choice.deferred = true; d.choices[0] = d.choice;
  const c2 = ctxFor([], { ok: true });
  const p2 = B.mount(null, c2);
  p2.update(d);
  assert.match(c2.body.textContent, /Reward unused, you can use it any time/);
  assert.ok(byKey(c2.body, 'choice-tools_of_the_trade'), 'a deferred reward keeps its Journey button');
  assert.equal(byKey(c2.body, 'choice-open-tools_of_the_trade'), undefined, 'a deferred choice leaves the Live card');
  entry.click();
  assert.equal(overlay(ctx).hidden, false);
}
console.log('choice ui ok');
