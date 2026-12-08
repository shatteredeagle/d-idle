// web/planband.js in the stub DOM (card uiplanpage): the band for every state, the quiet band, the link and the mount loop.
// Usage: node planband_test.cjs DIR (DIR holds planband.cjs, nav_dom.cjs, data.json with the road of a locked and a paused hero).
'use strict';
const fs = require('fs'), path = require('path');
const { makeDoc } = require('./nav_dom.cjs');
const dir = process.argv[2];
const PB = require(path.join(dir, 'planband.cjs'));
const data = JSON.parse(fs.readFileSync(path.join(dir, 'planband.json'), 'utf8'));
const fails = [];
const ok = (c, m) => { if (!c) fails.push(m); };
const textOf = (n) => n.all().map((x) => x.textContent).filter(Boolean).join(' | ');

const doc = makeDoc();
const on = PB.node(doc, data.locked, {});
ok(on.tag === 'section' && on.dataset.state === 'on_plan', 'a locked hero: the band is on_plan');
ok(on.all().some((n) => n.tag === 'h2' && n.textContent === data.locked.plan), 'the plan name is the heading');
const chip = on.all().find((n) => /pb-state/.test(n.className));
ok(chip && chip.dataset.level === 'ok' && textOf(chip) === '✓ | On plan', 'the state is a glyph and a word, not a colour alone: ' + (chip && textOf(chip)));
const meter = on.all().find((n) => /d-meter/.test(n.className));
ok(meter && meter.attrs.role === 'img' && /rows done/.test(meter.attrs['aria-label']), 'the level meter has a text equivalent');
const fill = meter.all().find((n) => n.className === 'fill');
ok(/^\d+%$/.test(fill.style.props['--fill']), 'the fill width goes through the CSS custom property, never an inline style attribute');
ok(on.all().some((n) => /pb-next/.test(n.className) && /^Next point at level \d+: /.test(n.textContent)), 'the next point is named with its level');
ok(!on.all().some((n) => /pb-reason/.test(n.className)), 'on plan: no reason line');
ok(!on.all().some((n) => n.tag === 'a'), 'no link unless asked');
const paused = PB.node(doc, data.paused, { href: '/watch/points' });
ok(paused.dataset.state === 'paused' && textOf(paused).includes('Paused') && paused.all().some((n) => /pb-reason/.test(n.className)), 'paused: the word and the reason');
const link = paused.all().find((n) => n.tag === 'a');
ok(link && link.href === '/watch/points' && link.textContent === 'Open plan', 'o.href adds the Open plan link');
const nothing = PB.node(doc, null, {});
ok(nothing.dataset.state === 'none' && /not available yet/.test(textOf(nothing)), 'no road: one quiet line');
for (const code of Object.keys(PB.states)) {
  const r = JSON.parse(JSON.stringify(data.locked)); r.status = { code, label: 'Word ' + code, reason: 'why' };
  const n = PB.node(doc, r, {});
  ok(n.dataset.state === code && n.all().some((x) => /pb-glyph/.test(x.className) && x.textContent), code + ': a glyph');
}
ok(Object.keys(PB.states).length === 5, 'five states');
const held = JSON.parse(JSON.stringify(data.locked)); held.next.held = true;
ok(/^Held until the plan can take it/.test(PB.nextLine(held.next)), 'a held point reads as held');
ok(!/\?|autopilot|backend|undefined|null/i.test(textOf(on) + textOf(paused)), 'no developer words or question marks');

// mount: draws from GET /api/hero/build, redraws only when the road changed, stop() ends the loop
(async () => {
  const host = doc.createElement('div'); doc.body.appendChild(host);
  let calls = 0, body = { road: data.locked };
  const f = () => { calls++; return Promise.resolve({ json: () => Promise.resolve(body) }); };
  const m = PB.mount(host, { doc, fetch: f, every: 0 });
  await m.refresh();
  ok(host.children.length === 1 && host.children[0].dataset.state === 'on_plan', 'mount draws the band');
  const first = host.children[0];
  await m.refresh();
  ok(host.children[0] === first, 'an unchanged road keeps the DOM');
  body = { road: data.paused }; await m.refresh();
  ok(host.children[0].dataset.state === 'paused' && calls >= 3, 'a changed road redraws');
  body = {}; await m.refresh();
  ok(host.children[0].dataset.state === 'none', 'an old bot without a road: the quiet band');
  m.stop();
  console.log(JSON.stringify({ fails }));
})();
