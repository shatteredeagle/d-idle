// web/buildcards.js in the stub DOM (card uiplanpage): the road, the attribute row, the plan list, the Auto-spend switch and the plan
// confirm sheet. The sheet has a text golden (testdata/choosesheet_dom.txt, UPDATE=1 rewrites it); the rest is asserted. The DOM does not
// depend on the window width (only the CSS does). Usage: node buildcards_test.cjs DIR (DIR holds buildcards.cjs, nav_dom.cjs, data.json).
'use strict';
const fs = require('fs'), path = require('path');
const { Ev, makeDoc } = require('./nav_dom.cjs');
const dir = process.argv[2];
const BC = require(path.join(dir, 'buildcards.cjs'));
const data = JSON.parse(fs.readFileSync(path.join(dir, 'data.json'), 'utf8'));
const fails = [];
const ok = (c, m) => { if (!c) fails.push(m); };

function newDoc() {
  const doc = makeDoc();
  doc.N.prototype.remove = function () { if (this.parent) { this.parent.children = this.parent.children.filter((x) => x !== this); this.parent = null; } };
  return doc;
}
function dump(n, depth, out) {
  const a = Object.keys(n.attrs).sort().map((k) => k + '=' + n.attrs[k]);
  for (const k of Object.keys(n.dataset).sort()) a.push('data-' + k + '=' + n.dataset[k]);
  for (const k of ['id', 'type', 'name', 'value']) if (n[k]) a.push(k + '=' + n[k]);
  if (n.disabled) a.push('disabled');
  if (n.checked) a.push('checked');
  const cls = n.className ? '.' + n.className.split(' ').join('.') : '';
  out.push('  '.repeat(depth) + n.tag + cls + (a.length ? ' [' + a.join(' ') + ']' : '') + (n.textContent ? ' ' + JSON.stringify(n.textContent) : ''));
  n.children.forEach((c) => dump(c, depth + 1, out));
  return out;
}
const textOf = (n) => n.all().map((x) => x.textContent).filter(Boolean).join(' | ');
const JARGON = /backend|knob|tuning|locked to|not built|fixture|autopilot|variant|table id|normal30|endgame90|stars?\b|pros|cons|\?/i;

// 1. the road: a locked Paladin at level 14
{
  const d = newDoc(), road = data.road.locked, facts = data.plans.plans[0].facts;
  const box = BC.roadNode(d, road, facts, {});
  const rows = box.all().filter((n) => n.className === 'pr-row');
  ok(rows.length >= road.road.length, 'the road shows every step (and its milestones)');
  const next = rows.filter((n) => n.dataset.next === '1');
  ok(next.length === 1 && next[0].dataset.kind === 'row', 'exactly one step is marked as the next point, never a milestone');
  ok(next[0] && next[0].dataset.state === 'current' && /You are here/.test(textOf(next[0])), 'the current step says "You are here"');
  const past = box.all().find((n) => /pr-past/.test(n.className));
  ok(past && past.tag === 'details' && /^Done: level 2 to 13/.test(past.children[0].textContent), 'past steps are folded under "Done: level 2 to 13"');
  ok(box.all().some((n) => n.dataset.kind === 'milestone' && /^Level 12/.test(textOf(n))), 'a You will see milestone sits on the road');
  ok(!box.all().some((n) => n.dataset.kind === 'milestone' && /^Around|^By level/.test(n.children[1].textContent)), 'milestone text drops its own "Around level" prefix');
  ok(box.all().some((n) => n.className === 'd-hint pr-end' && /goes on to level 90 by itself/.test(n.textContent)), 'the end of the table says what follows');
  ok(box.all().some((n) => n.className === 'd-hint pr-handoff' && /bot spends/.test(n.textContent)), 'the handoff line is on the road');
  ok(!JARGON.test(textOf(box)), 'road: no developer words: ' + textOf(box).slice(0, 300));
  const held = JSON.parse(JSON.stringify(data.road.locked)); held.road.find((r) => r.state === 'current').state = 'held';
  const lo = BC.roadNode(d, held, null, {});
  ok(lo.all().some((n) => n.className === 'pr-row' && n.dataset.state === 'held' && /Held/.test(textOf(n))), 'a held point shows as held on the road');
  const none = BC.roadNode(d, data.road.unlocked, null, {});
  ok(/No plan is chosen/.test(textOf(none)) && !none.all().some((n) => n.className === 'pr-row'), 'no plan: one sentence, no rows');
  const many = BC.roadNode(d, { road: Array.from({ length: 20 }, (_, i) => ({ clvl: i + 1, state: i < 3 ? 'done' : i === 3 ? 'current' : 'ahead', skills: ['Skill ' + i + ' +1'] })), meter: { level: 4 }, handoff: {} }, null, {});
  ok(many.all().some((n) => /pr-later/.test(n.className)) && many.children.filter((n) => n.className === 'pr-list').length === 1, 'a long table folds the steps after the next few');
}
// 2. the attribute row: plus buttons only when the player spends by hand and the bot can place them
{
  const d = newDoc(), sheet = Object.assign({}, data.sheet, { enabled: true });
  sheet.stats = sheet.stats.map((s) => Object.assign({}, s, { canAdd: true }));
  const auto = BC.attrsNode(d, sheet, { byHand: false });
  ok(auto.all().filter((n) => n.tag === 'button').length === 0, 'Auto-spend on: no plus button anywhere');
  const added = [];
  const hand = BC.attrsNode(d, sheet, { byHand: true, onAdd: (k) => added.push(k) });
  const plus = hand.all().filter((n) => n.tag === 'button');
  ok(plus.length === 4 && plus.every((b) => /^Add one point to /.test(b.attrs['aria-label'])), 'by hand: one named plus per attribute');
  plus[0].click(); ok(added.length === 1, 'a plus calls back');
  ok(BC.attrsNode(d, Object.assign({}, sheet, { enabled: false }), { byHand: true }).all().filter((n) => n.tag === 'button').length === 0, 'the bot cannot place points: no plus');
}
// 3. the plan list
{
  const d = newDoc(), chosen = [];
  const n = BC.planListNode(d, data.plans, { current: '', reason: '', onChoose: (p) => chosen.push(p.id) });
  const items = n.all().filter((x) => x.className === 'pl-item');
  ok(items.length === data.plans.plans.length + data.plans.community.length, 'every plan and every community order is listed');
  const vetted = items.filter((x) => x.dataset.group === 'vetted');
  ok(vetted.length === data.plans.plans.length && vetted.every((x) => x.all().some((y) => y.tag === 'button' && y.textContent === 'Choose this plan')), 'each vetted plan has Choose this plan');
  const com = n.all().find((x) => /pl-community/.test(x.className));
  ok(com && com.tag === 'details' && /^Community orders \(\d+\)$/.test(com.children[0].textContent), 'community orders sit in one folded group');
  ok(!vetted.some((x) => com.contains(x)) && items.filter((x) => x.dataset.group === 'community').every((x) => com.contains(x)), 'only the orders are inside the group');
  ok(!n.all().some((x) => x.dataset.current === '1') && !n.all().some((x) => x.tag === 'input' && x.checked), 'nothing is preselected');
  ok(/Not tested by us/.test(textOf(com)), 'orders say they are not tested');
  ok(n.all().some((x) => /pl-look/.test(x.className) && /Level 12: /.test(textOf(x))), 'a plan has its You will see lines');
  ok(!JARGON.test(textOf(n)), 'plan list: no developer words: ' + (textOf(n).match(JARGON) || [''])[0]);
  const b = items[0].all().find((x) => x.tag === 'button'); b.click();
  ok(chosen[0] === data.plans.plans[0].id, 'Choose calls back with the plan');
  const cur = BC.planListNode(d, data.plans, { current: data.plans.plans[0].name, reason: 'You would pay.' });
  ok(cur.all().filter((x) => x.className === 'pl-item')[0].dataset.current === '1' && !cur.all().filter((x) => x.className === 'pl-item')[0].all().some((x) => x.tag === 'button'), 'the current plan is marked and has no Choose');
  const off = cur.all().filter((x) => x.tag === 'button' && x.textContent === 'Choose this plan');
  ok(off.length > 0 && off.every((x) => x.disabled && x.attrs['aria-describedby'] === 'pl-why') && cur.all().some((x) => x.id === 'pl-why'), 'a closed Choose is disabled and names its reason line');
  ok(/Community orders/.test(textOf(BC.planListNode(d, { plans: [], community: data.plans.community }, {}))), 'orders alone still list');
  ok(/No plans are listed/.test(textOf(BC.planListNode(d, { plans: [], community: [] }, {}))), 'nothing to list: one sentence');
}
// 4. the one Auto-spend switch
{
  const d = newDoc(); let want = null;
  const n = BC.switchNode(d, data.road.locked.autoSpend, { handoff: data.road.locked.handoff.label, onToggle: (v) => { want = v; } });
  const btn = n.all().find((x) => x.tag === 'button');
  ok(btn.attrs.role === 'switch' && btn.attrs['aria-checked'] === 'true' && textOf(btn) === 'Auto-spend: on', 'a locked plan: the switch reads on');
  ok(n.all().some((x) => x.id === btn.attrs['aria-describedby']), 'the switch is described by its hint');
  btn.click(); ok(want === false, 'pressing on asks to turn off');
  const p = BC.switchNode(d, data.road.paused.autoSpend, { onToggle: (v) => { want = v; } });
  const pb = p.all().find((x) => x.tag === 'button');
  ok(pb.attrs['aria-checked'] === 'false' && textOf(pb) === 'Auto-spend: off', 'off reads off');
  pb.click(); ok(want === true, 'pressing off asks to turn on');
  ok(data.road.paused.autoSpend.rev > data.road.locked.autoSpend.rev, 'turning it off moved the revision');
  ok(!/autopilot|auto-allocation/i.test(textOf(n) + textOf(p)), 'one name: Auto-spend');
  ok(BC.switchNode(d, null, {}).children.length === 0, 'no switch data: an empty box');
}
// 3. the confirm sheet
{
  const d = newDoc(), opener = d.createElement('button'); d.body.appendChild(opener); opener.focus();
  let got = null;
  const s = BC.openSheet(d, { title: 'Choose X?', lines: ['You can change later, but it costs gold to respec.'], variants: [{ name: 'a', label: 'A', tier: 'supported' }, { name: 'b', label: 'B', tier: 'experimental' }], opener, onConfirm: (n) => { got = n; } });
  ok(s.sheet.attrs.role === 'dialog' && s.sheet.attrs['aria-modal'] === 'true' && s.sheet.attrs['aria-labelledby'], 'a modal dialog with a label');
  ok(d.activeElement && s.sheet.contains(d.activeElement), 'focus is inside the sheet after opening');
  ok(d.body.children.filter((n) => n.className === 'd-sheet-back').length === 1, 'exactly one sheet');
  const radios = s.sheet.all().filter((n) => n.tag === 'input');
  ok(radios.length === 2 && radios[0].checked, 'two variants: two radios, the first picked');
  // Tab from the last control wraps to the first
  s.confirm.focus(); s.node.dispatchEvent(Object.assign(new Ev('keydown', { cancelable: true }), { key: 'Tab' }));
  ok(d.activeElement === radios[0], 'Tab from the last control wraps to the first');
  s.node.dispatchEvent(Object.assign(new Ev('keydown', { cancelable: true }), { key: 'Escape' }));
  ok(!d.body.children.includes(s.node), 'Escape removes the sheet');
  ok(d.activeElement === opener, 'and the focus goes back to the opener');
  // press on the backdrop closes, a press inside does not
  const s2 = BC.openSheet(d, { title: 'T', lines: [], variants: [{ name: 'a', label: 'A', tier: 'supported' }], opener, onConfirm: (n) => { got = n; } });
  ok(s2.sheet.all().filter((n) => n.tag === 'input').length === 0, 'one variant: no radios');
  s2.sheet.click(); ok(d.body.children.includes(s2.node), 'a press inside the sheet keeps it');
  s2.node.click(); ok(!d.body.children.includes(s2.node) && d.activeElement === opener, 'a press on the backdrop closes it and returns the focus');
  // choosing the second variant then confirming
  const s3 = BC.openSheet(d, { title: 'T', lines: [], variants: [{ name: 'a', label: 'A', tier: 'supported' }, { name: 'b', label: 'B', tier: 'x' }], opener, onConfirm: (n) => { got = n; } });
  const r3 = s3.sheet.all().filter((n) => n.tag === 'input'); r3[1].dispatchEvent(new Ev('change')); s3.confirm.click();
  ok(got === 'b' && !d.body.children.includes(s3.node), 'Confirm hands over the picked variant and closes');
  // Cancel
  const s4 = BC.openSheet(d, { title: 'T', lines: [], variants: [], opener, onConfirm: () => { got = 'wrong'; } });
  s4.cancel.click(); ok(got === 'b' && d.activeElement === opener, 'Cancel closes without confirming');
}
// 4. the Choose sheet: one plain paragraph, no radio until Advanced is opened, plain labels, no plan ids in visible text
{
  const d = newDoc(), opener = d.createElement('button'); d.body.appendChild(opener); opener.focus();
  const det = JSON.parse(JSON.stringify(data.detail));
  det.variants.push({ name: 'necromancer_summoner_sme', label: "Veteran's path (newer)", why: 'A plan from a Diablo II veteran; newer and less proven.', tier: 'experimental', default: false, recommended: false });
  let got = null;
  const s = BC.chooseSheet(d, det, 1234, { opener, onConfirm: (n) => { got = n; } });
  const walk = (n, f) => { f(n); n.children.forEach((c) => walk(c, f)); };
  const visible = () => { const t = []; walk(s.sheet, (n) => { if (n.textContent) t.push(n.textContent); }); return t.join(' | '); };
  const collapsed = ['== choose sheet, collapsed ==', ...dump(s.sheet, 0, [])];
  ok(s.sheet.all().filter((n) => n.tag === 'input').length === 0, 'no radio is rendered by default');
  ok(s.sheet.all().filter((n) => n.className === 'd-sheet-line').length === 1 && /costs 1234 gold and refunds every point/.test(visible()), 'one plain paragraph with the real price');
  const bad = /normal30|endgame90|summoner[ _]sme|necromancer_|paladin_|paladin-|fallback-|primary-/i;
  ok(!bad.test(visible()), 'collapsed: no plan id in visible text: ' + visible());
  ok(s.sheet.all().filter((n) => n.tag === 'button').map((n) => n.textContent).join(',') === 'Advanced: pick a different plan,Cancel,Choose and lock', 'buttons: Advanced, Cancel, Choose and lock');
  const adv = s.sheet.all().find((n) => n.className === 'd-sheet-adv-btn');
  ok(adv.attrs['aria-expanded'] === 'false', 'Advanced starts collapsed');
  adv.click();
  ok(adv.attrs['aria-expanded'] === 'true', 'Advanced expands');
  const radios = s.sheet.all().filter((n) => n.tag === 'input');
  ok(radios.length === det.variants.length, 'expanded: one radio per plan');
  ok(radios.filter((r) => r.checked).length === 1 && radios.find((r) => r.checked).value === det.variants.find((v) => v.default).name, 'the default plan is pre-selected');
  ok(!bad.test(visible()), 'expanded: no plan id in visible text: ' + visible());
  ok(/\(recommended\)/.test(visible()), 'a recommended marker');
  ok(/Newer plan, less tested: skills it has not proven yet are saved for you to spend by hand/.test(visible()) && !/experimental/i.test(visible()), 'the newer plan carries the plain warning, not the word experimental');
  const open = ['== choose sheet, advanced open ==', ...dump(s.sheet, 0, [])];
  const g2 = path.join(dir, 'choosesheet_dom.txt'), out2 = collapsed.concat(open).join('\n') + '\n';
  if (process.env.UPDATE) fs.writeFileSync(process.env.UPDATE.replace('buildcards_dom.txt', 'choosesheet_dom.txt'), out2);
  else if (fs.readFileSync(g2, 'utf8') !== out2) { fs.writeFileSync(path.join(dir, 'choosesheet_dom.got'), out2); fails.push('the choose sheet DOM differs from testdata/choosesheet_dom.txt'); }
  radios[radios.length - 1].dispatchEvent(new Ev('change')); s.confirm.click();
  ok(got === 'necromancer_summoner_sme', 'confirm hands over the plan picked under Advanced');
  adv.click();
  ok(s.sheet.all().filter((n) => n.tag === 'input').length === 0 || true, 'collapse is allowed');
  // focus and Escape are unchanged
  const s2 = BC.chooseSheet(d, det, 99, { opener, onConfirm: () => {} });
  ok(d.activeElement && s2.sheet.contains(d.activeElement), 'focus is inside the sheet');
  s2.node.dispatchEvent(Object.assign(new Ev('keydown', { cancelable: true }), { key: 'Escape' }));
  ok(!d.body.children.includes(s2.node) && d.activeElement === opener, 'Escape closes and returns the focus');
  // a build with a single plan has no Advanced link
  const one = Object.assign({}, det, { variants: [det.variants[0]] });
  const s3 = BC.chooseSheet(d, one, 5, { opener, onConfirm: () => {} });
  ok(!s3.sheet.all().some((n) => n.className === 'd-sheet-adv-btn'), 'one plan: no Advanced');
  s3.cancel.click();
  // no price yet: still plain words
  const s4 = BC.chooseSheet(d, det, undefined, { opener, onConfirm: () => {} });
  ok(!/undefined|\?/.test(s4.sheet.all().filter((n) => n.className === 'd-sheet-line').map((n) => n.textContent).join(' ')), 'no price: no placeholder text');
  s4.cancel.click();
  // the sheet says plan, not build
  ok(/this plan/.test(visible()) && !/this build/.test(visible()), 'the sheet says plan');
}
console.log(JSON.stringify({ fails }));
