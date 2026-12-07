// Rules of the counters panel (card uilive2): the Now line, the Why feed and the counter row, as plain words.
// Usage: node counters_panel.js path/to/web/panels
const assert = require('assert'), path = require('path'), { load } = require('./panel_harness.js');
const C = load(path.join(process.argv[2], 'counters', 'panel.js'));
assert.strictEqual(C.clock(0), '0 min'); assert.strictEqual(C.clock(59 * 60), '59 min'); assert.strictEqual(C.clock(125 * 60), '2 h 05 min');
assert.strictEqual(C.nowText({ place: 'Blood Moor', why: { now: 'Fighting Fallen' } }), 'Blood Moor: Fighting Fallen');
assert.strictEqual(C.nowText({ place: 'Rogue Encampment', reason: 'shopping', why: {} }), 'Rogue Encampment: shopping');
assert.strictEqual(C.nowText(null), '');
const f = C.feed({ reason: 'you ordered it', why: { change: 'a low belt', next: 'Next: Den of Evil' } });
assert.strictEqual(JSON.stringify(f), JSON.stringify([['Why', 'you ordered it'], ['Would change it', 'a low belt'], ['Next', 'Den of Evil']]));
assert.strictEqual(C.feed({ why: {} }).length, 0);
const c = C.counts({ now: 3660, deaths: 2 }, { trips: [{ open: false, closest: 30 }, { open: false }, { open: true, closest: 20 }] });
assert.strictEqual(JSON.stringify(c), JSON.stringify({ time: '1 h 01 min', trips: '2', close: '2', deaths: '2' }));
assert.strictEqual(JSON.stringify(C.counts(null, null)), JSON.stringify({ time: '-', trips: '-', close: '-', deaths: '-' }));
// no question text anywhere in the panel
const src = require('fs').readFileSync(path.join(process.argv[2], 'counters', 'panel.js'), 'utf8');
assert.ok(!/repair now\?|need you|not ready/i.test(src.replace(/\/\/.*$/gm, '')), 'no question or verdict words');
console.log('ok');
