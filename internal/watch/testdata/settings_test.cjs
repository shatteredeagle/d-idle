// web/settings.js in the stub DOM (node test, card uisettings): the Settings sheet on the shared sheet component: focus in, Escape and focus
// back, the two sections with visible labels, a reason line for every off control (why.js), the Rules calls and the Alerts settings.
'use strict';
const path = require('path');
const { Ev, makeDoc } = require('./nav_dom.cjs');
const dir = process.argv[2];
const Sheet = require(path.join(dir, 'sheet.cjs')), Toast = require(path.join(dir, 'toast.cjs')), Why = require(path.join(dir, 'why.cjs')), Set = require(path.join(dir, 'settings.cjs'));
const fails = [];
const ok = (c, m) => { if (!c) fails.push(m); };
const key = (n, k) => n.dispatchEvent(Object.assign(new Ev('keydown', { cancelable: true }), { key: k }));
const tick = () => new Promise((r) => setTimeout(r, 0));
function newDoc() {
  const doc = makeDoc();
  doc.N.prototype.remove = function () { if (this.parent) { this.parent.children = this.parent.children.filter((x) => x !== this); this.parent = null; } };
  return doc;
}
const rule = (k, text, revoked) => ({ key: k, text, risk: 'low', revoked: !!revoked });
// a fake page: /api/rules answers the current list; the answer route records its posts
function rig(rules, over) {
  const doc = newDoc(), opener = doc.createElement('button'); opener.textContent = 'Settings'; doc.body.appendChild(opener); opener.focus();
  const st = { rules, posts: [], answer: { ok: true }, kv: {}, getFails: false };
  const fetch = (url, o) => {
    if (o && o.method === 'POST') { st.posts.push({ url, body: JSON.parse(o.body), creds: o.credentials }); return Promise.resolve({ status: 200, json: () => Promise.resolve(st.answer) }); }
    if (/\/api\/update\/status/.test(url) && st.update) return Promise.resolve({ ok: true, status: 200, json: () => Promise.resolve(st.update) });
    if (/\/api\/update\/settings/.test(url) && st.update) return Promise.resolve({ ok: true, status: 200, json: () => Promise.resolve(st.updSet) });
    if (/\/watch\/automation\.json/.test(url) && st.autoStrings) return Promise.resolve({ ok: true, status: 200, json: () => Promise.resolve(st.autoStrings) });
    if (/\/api\/automation$/.test(url) && st.auto) return Promise.resolve({ ok: true, status: 200, json: () => Promise.resolve({ automations: st.auto }) });
    if (st.getFails) return Promise.resolve({ ok: false, status: 500, json: () => Promise.resolve({}) });
    return Promise.resolve({ ok: true, status: 200, json: () => Promise.resolve({ rules: st.rules, live: st.rules.filter((r) => !r.revoked).length }) });
  };
  const env = Object.assign({ doc, sheet: Sheet, toast: Toast, fetch, base: () => Promise.resolve('http://answer.test'), store: { get: (k) => st.kv[k] || null, set: (k, v) => { st.kv[k] = v; } },
    notif: null, opener, section: 'rules', later: () => 0 }, over);
  return { doc, opener, st, env };
}
const nodes = (d) => d.body.all();
const text = (d) => nodes(d).map((n) => n.textContent).join('|');
const byKey = (d, k) => nodes(d).filter((n) => n.dataset && n.dataset.key === k);

(async () => {
  // 1. the sheet: a titled modal dialog, focus inside, Escape closes and the focus goes back
  {
    const r = rig([rule('a', 'When asked X, I do Y.'), rule('b', 'When asked P, I do Q.', true)]);
    const h = Set.open(r.env); await h.ready;
    ok(h.sheet.attrs.role === 'dialog' && h.sheet.attrs['aria-modal'] === 'true', 'Settings is a modal dialog');
    ok(r.doc.getElementById(h.sheet.attrs['aria-labelledby']).textContent === 'Settings', 'titled Settings');
    ok(h.sheet.contains(r.doc.activeElement), 'focus is inside the sheet');
    ok(nodes(r.doc).filter((n) => n.tag === 'h3').map((n) => n.textContent).join() === 'Rules,Alerts,Updates,Automation', 'four sections: Rules, Alerts, Updates, Automation (the last two hidden without an updater or a gate)');
    ok(h.confirm.textContent === 'Close' && !h.cancel.parent, 'one Close button');
    key(h.node, 'Escape');
    ok(!r.doc.body.children.includes(h.node) && r.doc.activeElement === r.opener, 'Escape closes it and the focus goes back to the opener');
  }
  // 2. Rules: the list, one Revoke per live rule, a labelled button, the call and the reload
  {
    const r = rig([rule('a', 'When asked X, I do Y.'), rule('b', 'When asked P, I do Q.', true)]);
    const h = Set.open(r.env); await h.ready;
    ok(text(r.doc).includes('When asked X, I do Y.') && text(r.doc).includes('revoked'), 'the rules and the revoked mark are listed');
    const rev = byKey(r.doc, 'revoke');
    ok(rev.length === 1 && rev[0].textContent === 'Revoke' && /When asked X/.test(rev[0].attrs['aria-label']), 'one visible Revoke for the live rule, named for its rule');
    rev[0].click(); await tick(); await tick();
    ok(r.st.posts.length === 1 && r.st.posts[0].url === 'http://answer.test/api/revoke' && r.st.posts[0].body.key === 'a' && r.st.posts[0].creds === 'include', 'revoke posts the key to the answer route with the cookie');
    ok(/Rule revoked/.test(text(r.doc)), 'a good toast says so');
    r.st.answer = { ok: false, error: 'not allowed' };
    r.st.rules = [rule('c', 'Another rule.')]; await h.reload();
    byKey(r.doc, 'revoke')[0].click(); await tick(); await tick();
    ok(/not allowed/.test(text(r.doc)), 'a refused call shows the error');
    ok(nodes(r.doc).some((n) => n.dataset && n.dataset.sev === 'bad'), 'as a bad toast');
  }
  // 3. Revoke all: disabled with a reason when nothing is active; confirm sheet; the call
  {
    const r = rig([rule('b', 'When asked P, I do Q.', true)]);
    const h = Set.open(r.env); await h.ready;
    const all = byKey(r.doc, 'revoke-all')[0];
    ok(all.disabled && all.textContent === 'Revoke all', 'Revoke all is off with no live rule');
    ok(Why.unexplained(nodes(r.doc)).length === 0, 'and says why: ' + Why.unexplained(nodes(r.doc)).join('; '));
    r.st.rules = [rule('a', 'x'), rule('c', 'y')]; await h.reload();
    ok(!all.disabled && Why.unexplained(nodes(r.doc)).length === 0, 'on with live rules');
    all.click(); await tick();
    const back = r.doc.body.children.filter((n) => n.className === 'd-sheet-back');
    ok(back.length === 2, 'a confirm sheet opens over Settings');
    const ask = back[1].children[0];
    ok(ask.attrs.role === 'alertdialog', 'the confirm is the danger dialog');
    ask.all().find((n) => n.className.includes('d-sheet-ok')).click(); await tick(); await tick(); await tick();
    ok(r.st.posts.length === 1 && r.st.posts[0].url.endsWith('/api/revoke-all') && r.st.posts[0].body.confirm === true, 'confirming posts revoke-all');
  }
  // 4. the rules cannot be loaded
  {
    const r = rig([rule('a', 'x')]); r.st.getFails = true;
    const h = Set.open(r.env); await h.ready;
    ok(text(r.doc).includes('The rules could not be loaded.'), 'a load failure is said');
    ok(byKey(r.doc, 'revoke-all')[0].disabled && Why.unexplained(nodes(r.doc)).length === 0, 'Revoke all is off with a reason');
  }
  // 5. Alerts: the sound checkbox keeps the device setting, the notification button follows the permission
  {
    const states = [[null, /no desktop notifications/, true], [{ permission: 'granted' }, /are on while this tab is open/, true], [{ permission: 'denied' }, /blocked in the browser settings/, true], [{ permission: 'default', requestPermission() { this.permission = 'granted'; this.asked = 1; return Promise.resolve('granted'); } }, /asks only when you press/, false]];
    for (const [N, re, off] of states) {
      const r = rig([]);
      r.env.notif = N;
      const h = Set.open(r.env); await h.ready;
      const b = byKey(r.doc, 'alert-notify')[0];
      ok(b.disabled === off, 'notification button ' + (off ? 'off' : 'on') + ' for ' + JSON.stringify(N && N.permission));
      ok(re.test(text(r.doc)), 'the line under it says: ' + re);
      ok(Why.unexplained(nodes(r.doc)).length === 0, 'every off control has a reason (' + (N && N.permission) + '): ' + Why.unexplained(nodes(r.doc)).join('; '));
      if (N && N.permission === 'default') { b.click(); await tick(); await tick(); ok(N.asked === 1 && b.disabled && /are on/.test(text(r.doc)), 'pressing it asks, then shows it is on'); }
    }
    const r = rig([]); r.env.store.set('d2lod.alerts.sound', '1');
    const h = Set.open(r.env); await h.ready;
    const sound = byKey(r.doc, 'alert-sound')[0];
    ok(sound.checked === true, 'the sound checkbox shows the saved setting');
    const lab = nodes(r.doc).find((n) => n.tag === 'label' && n.attrs.for === sound.id);
    ok(lab && /Play a sound on a new alert/.test(lab.children.map((c) => c.textContent).join('')) && lab.contains(sound), 'the checkbox has a visible label');
    sound.checked = false; sound.dispatchEvent(new Ev('change')); ok(r.st.kv['d2lod.alerts.sound'] === '0', 'unchecking stores 0 under the key the old page reads');
  }
  // 5b. the Loot rules entry stays reachable from Settings (the old Inventory entry): a labelled link to the live screen's sheet
  {
    const r = rig([]); const h = Set.open(r.env); await h.ready;
    const a = byKey(r.doc, 'lootrules-link')[0];
    ok(a && a.tag === 'a' && a.textContent === 'Loot rules...' && a.href === '/watch?live=1&lootrules=1', 'Settings has a Loot rules link to the live screen sheet');
    ok(a && r.doc.getElementById(a.attrs['aria-describedby']) && /picks up, stashes and sells/.test(r.doc.getElementById(a.attrs['aria-describedby']).textContent), 'with a visible line saying what it is');
  }
  // 6. every button and checkbox carries a visible label
  {
    const r = rig([rule('a', 'x')]); const h = Set.open(r.env); await h.ready;
    for (const n of nodes(r.doc).filter((n) => n.tag === 'button')) ok(String(n.textContent).trim() !== '', 'a button without a visible label: ' + (n.dataset.key || n.className));
  }
  // 7. Updates: hidden without an updater; with one, the version, Check now (a click posts the check) and the opt-in row (off by default)
  {
    const r = rig([]); const h = Set.open(r.env); await h.ready;
    const sec = nodes(r.doc).find((n) => n.dataset && n.dataset.section === 'updates');
    ok(sec && sec.hidden === true, 'no updater: the Updates section stays hidden');
  }
  {
    const r = rig([]);
    r.st.update = { state: 'idle', running: '0.1.6', last_check: '0001-01-01T00:00:00Z', check_enabled: true };
    r.st.updSet = { available: true, check_on_start: false };
    const h = Set.open(r.env); await h.ready;
    const sec = nodes(r.doc).find((n) => n.dataset && n.dataset.section === 'updates');
    ok(sec && sec.hidden === false && /d\.idle 0\.1\.6/.test(text(r.doc)), 'the version is shown');
    const auto = byKey(r.doc, 'update-auto')[0];
    ok(auto && auto.checked === false, 'check on start is off by default');
    const lab = nodes(r.doc).find((n) => n.tag === 'label' && n.attrs.for === auto.id);
    ok(lab && /Check for updates when d\.idle starts/.test(lab.children.map((c) => c.textContent).join('')), 'with a visible label');
    ok(/at most once a day/i.test(text(r.doc)) && /Nothing is downloaded without your click/.test(text(r.doc)), 'the line says once a day and no download');
    byKey(r.doc, 'update-check')[0].click(); await tick(); await tick(); await tick();
    ok(r.st.posts.length === 1 && r.st.posts[0].url === 'http://answer.test/api/update/check', 'Check now posts the check to the answer route');
    r.st.update.available = { version: '0.1.7' }; byKey(r.doc, 'update-check')[0].click(); await tick(); await tick(); await tick();
    ok(/Update 0\.1\.7 is available/.test(text(r.doc)), 'a found update is named');
    auto.checked = true; auto.dispatchEvent(new Ev('change')); await tick(); await tick();
    const last = r.st.posts[r.st.posts.length - 1];
    ok(last.url === 'http://answer.test/api/update/setting' && last.body.check_on_start === true, 'ticking the row posts the setting');
    r.st.answer = { ok: false, error: 'cannot save' };
    auto.checked = false; auto.dispatchEvent(new Ev('change')); await tick(); await tick();
    ok(auto.checked === true && /cannot save/.test(text(r.doc)), 'a refused save puts the box back and says why');
    ok(Why.unexplained(nodes(r.doc)).length === 0, 'every off control has a reason: ' + Why.unexplained(nodes(r.doc)).join('; '));
  }
  // 8. Automation (ADR 0036): hidden without a gate; locked rows say what to do and how far the account is; unlocked rows have a per-hero
  // switch (default On) that posts; a refused switch goes back; strings come from automation.json
  {
    const r = rig([]); const h = Set.open(r.env); await h.ready;
    const sec = nodes(r.doc).find((n) => n.dataset && n.dataset.section === 'automation');
    ok(sec && sec.hidden === true, 'no gate: the Automation section stays hidden');
  }
  for (const [label, scope] of [['hero', 'hero'], ['account', 'account']]) {
    const r = rig([]);
    r.st.autoStrings = JSON.parse(require('fs').readFileSync(path.join(dir, 'automation.json'), 'utf8'));
    r.st.auto = [
      { id: 'auto_equip', title: 'Auto-equip', text: 'The hero wears the better item.', unlockText: 'Kill Baal on Nightmare to unlock auto-equip', unlocked: false, on: true, have: 2, need: 3, active: false },
      { id: 'auto_quests', title: 'Quest auto-start', text: 'The board starts quests.', unlockText: 'Kill Baal on Normal to unlock quest auto-start', unlocked: true, scope, on: true, have: 1, need: 3, active: true },
    ];
    const h = Set.open(r.env); await h.ready;
    const sec = nodes(r.doc).find((n) => n.dataset && n.dataset.section === 'automation');
    ok(sec && sec.hidden === false, label + ': the Automation section shows');
    const t = text(r.doc);
    ok(/Auto-equip \(Locked\)/.test(t) && /Kill Baal on Nightmare to unlock auto-equip\./.test(t) && /2 of 3 \(hardcore counts double\)/.test(t), label + ': a locked row names the feat and the progress');
    ok(/Quest auto-start \(Unlocked\)/.test(t) && (scope === 'hero' ? /Unlocked for this hero/ : /every hero of the account/).test(t), label + ': an unlocked row says its scope');
    ok(byKey(r.doc, 'automation-switch').length === 1, label + ': only the unlocked row has a switch');
    const sw = byKey(r.doc, 'automation-switch')[0];
    ok(sw.checked === true, label + ': the switch is On by default');
    const lab = nodes(r.doc).find((n) => n.tag === 'label' && n.attrs.for === sw.id);
    ok(lab && /Quest auto-start for this hero/.test(lab.children.map((c) => c.textContent).join('')), label + ': the switch has a visible label');
    sw.checked = false; sw.dispatchEvent(new Ev('change')); await tick(); await tick();
    const last = r.st.posts[r.st.posts.length - 1];
    ok(last.url === 'http://answer.test/api/automation/switch' && last.body.id === 'auto_quests' && last.body.on === false, label + ': switching off posts the id');
    ok(/choice is yours again/.test(text(r.doc)), label + ': the toast says so');
    r.st.answer = { ok: false };
    sw.checked = true; sw.dispatchEvent(new Ev('change')); await tick(); await tick();
    ok(sw.checked === false && /could not be changed/.test(text(r.doc)), label + ': a refused switch goes back and says so');
    ok(Why.unexplained(nodes(r.doc)).length === 0, label + ': every off control has a reason: ' + Why.unexplained(nodes(r.doc)).join('; '));
  }
  console.log(JSON.stringify({ fails }));
  process.exit(0);
})();
