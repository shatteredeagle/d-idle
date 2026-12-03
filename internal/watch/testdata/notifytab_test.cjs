// web/notify-tab.js in node (card notiftray): on by default with permission; a death and a NEW need notify once with the tab hidden; the
// Settings keys switch each off; the one-time ask comes after an hour and only once.
'use strict';
const path = require('path');
const F = require(path.join(process.argv[2], 'notifytab.cjs'));
const fails = [], ok = (c, m) => { if (!c) fails.push(m); };
const tick = () => new Promise((r) => setTimeout(r, 0));
function rig(o) {
  const st = { notes: [], kv: Object.assign({}, o.kv), glance: { sentence: { word: 'Fighting' }, needs: [] }, reqs: 0, asks: 0, perms: 0, timers: [], t: 1000 };
  class N { constructor(t, opt) { st.notes.push([t, opt.body, opt.tag]); } static requestPermission() { st.perms++; N.permission = 'granted'; return Promise.resolve('granted'); } }
  N.permission = o.perm || 'default';
  const env = { doc: { hidden: o.hidden !== false }, store: { get: (k) => (k in st.kv ? st.kv[k] : null), set: (k, v) => { st.kv[k] = v; } }, notif: N,
    sheet: { ask: () => { st.asks++; return Promise.resolve(o.yes !== false); } }, now: () => st.t, later: (fn) => { st.timers.push(fn); return 1; }, clear() {},
    fetch: () => { st.reqs++; return Promise.resolve({ ok: true, json: () => Promise.resolve(st.glance) }); } };
  return { st, env };
}
const step = async (r) => { const f = r.st.timers.shift(); if (f) f(); await tick(); await tick(); };
(async () => {
  { // granted, nothing stored: both on; death once, new need once; tab visible: nothing
    const r = rig({ perm: 'granted' }); F.start(r.env); await tick(); await tick();
    r.st.glance = { sentence: { word: 'Dead' }, needs: [{ id: 'q1', text: 'Keep the amulet?' }] }; await step(r);
    ok(r.st.notes.length === 2 && r.st.notes.some((n) => /died/.test(n[0])) && r.st.notes.some((n) => n[1] === 'Keep the amulet?'), 'a death and a new question each notify once by default');
    await step(r); ok(r.st.notes.length === 2, 'the same state notifies nothing again');
    r.st.glance = { sentence: { word: 'Fighting' }, needs: [{ id: 'q1', text: 'Keep the amulet?' }] }; await step(r);
    r.st.glance = { sentence: { word: 'Dead' }, needs: [] }; await step(r);
    ok(r.st.notes.length === 3, 'a second death after a revival notifies again');
    const v = rig({ perm: 'granted', hidden: false }); F.start(v.env); await tick(); await tick(); v.st.glance = { sentence: { word: 'Dead' }, needs: [] }; await step(v);
    ok(v.st.notes.length === 0, 'tab visible: no desktop notice');
  }
  { // switches
    const r = rig({ perm: 'granted', kv: { 'd2lod.notify.died': '0' } }); F.start(r.env); await tick(); await tick();
    r.st.glance = { sentence: { word: 'Dead' }, needs: [{ id: 'a', text: 'x' }] }; await step(r);
    ok(r.st.notes.length === 1 && r.st.notes[0][2] === 'a', 'died off: only the question notifies');
    const o = rig({ perm: 'granted', kv: { 'd2lod.notify.died': '0', 'd2lod.notify.needs': '0' } }); F.start(o.env); await tick(); await tick();
    ok(o.st.reqs === 0, 'both off: no request');
  }
  { // no permission: no request; the ask waits an hour, comes once, and a yes requests the permission
    const r = rig({ perm: 'default' }); F.start(r.env); await tick(); await tick();
    ok(r.st.reqs === 0 && r.st.asks === 0 && r.st.kv['d2lod.notify.first'] === '1000', 'first visit only stamps the time');
    r.st.t += 1800 * 1000; await step(r); ok(r.st.asks === 0, 'no ask before an hour');
    r.st.t += 1900 * 1000; await step(r); await tick(); ok(r.st.asks === 1 && r.st.perms === 1, 'ask after an hour, a yes requests the permission');
    r.st.perms = 0; r.st.t += 9999999; await step(r); ok(r.st.asks === 1, 'asked once');
    const n = rig({ perm: 'default', yes: false, kv: { 'd2lod.notify.first': '0' } }); n.st.kv['d2lod.notify.first'] = '1'; n.st.t = 4000000; F.start(n.env); await tick(); await tick();
    ok(n.st.asks === 1 && n.st.perms === 0 && n.st.kv['d2lod.notify.asked'] === '1', 'a no asks nothing of the browser and is not asked again');
  }
  console.log(JSON.stringify({ fails })); process.exit(0);
})();
