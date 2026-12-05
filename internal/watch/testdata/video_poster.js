// The video panel keeps its last picture across page switches (web/panels/video/poster.js): saved when the page is left, painted
// at once on the next mount (dimmed, not counted as a live picture) and replaced by the first live part; the stream request is
// made at mount time, not after any delay. Usage: node video_poster.js path/to/panel.js
const assert = require('assert'), path = require('path');
const { load, shellCtx } = require('./panel_harness.js');
const dir = path.dirname(process.argv[2]);
const PO = load(path.join(dir, 'poster.js'), { btoa: (s) => Buffer.from(s, 'binary').toString('base64') });
const rest = Object.assign({}, load(path.join(dir, 'brightness.js')), load(path.join(dir, '../../streamstats.js')), PO);
rest.drawStats = rest.draw;
const tick = (ms) => new Promise((r) => setTimeout(r, ms || 5));
const mem = () => { const m = {}; return { m, getItem: (k) => (k in m ? m[k] : null), setItem: (k, v) => { m[k] = String(v); } }; };

// a multipart body of one JPEG-ish part that stays open afterwards
function body(payload) {
  const head = Buffer.from('--f\r\nContent-Type: image/jpeg\r\nContent-Length: ' + payload.length + '\r\n\r\n');
  const chunk = new Uint8Array(Buffer.concat([head, Buffer.from(payload), Buffer.from('\r\n')]));
  let sent = false;
  return { getReader: () => ({ read: () => (sent ? new Promise(() => {}) : (sent = true, Promise.resolve({ done: false, value: chunk }))) }) };
}
function mountPanel(storage, now, local) {
  const reqs = [], wl = {};
  const web = { fetch: (u) => { reqs.push({ u, at: Date.now() }); return Promise.resolve({ ok: true, body: body('PIXELS') }); }, ReadableStream: function () {}, AbortController,
    URL: Object.assign(function () {}, { createObjectURL() { return 'blob:live'; }, revokeObjectURL() {} }), Blob: function (p) { this.p = p; } };
  const M = Object.assign({}, load(path.join(dir, '../../mjpeg.js'), web), rest);
  const P = load(process.argv[2], Object.assign({}, M, web, { sessionStorage: storage, localStorage: local || null, addEventListener: (t, f) => { (wl[t] = wl[t] || []).push(f); }, console: { info() {} } }));
  const timers = [], s = shellCtx({ frameUrl: '/stream.mjpg' }, {}, timers);
  const t0 = Date.now();
  P.mount(s.root, s.c);
  return { s, reqs, wl, t0, timers, frame: s.c.body.children[0], shot: s.c.body.children[0].children[0] };
}

(async () => {
  // unit: round trip, age limit, junk
  { const st = mem();
    assert.strictEqual(PO.savePoster(st, 'data:image/jpeg;base64,AAAA', 1000), true);
    assert.strictEqual(PO.readPoster(st, 2000), 'data:image/jpeg;base64,AAAA');
    assert.strictEqual(PO.readPoster(st, 1000 + PO.POSTER_MAX_AGE + 1), '', 'an old picture is not shown');
    st.m[PO.POSTER_KEY] = JSON.stringify({ at: 1000, url: 'javascript:alert(1)' }); assert.strictEqual(PO.readPoster(st, 1500), '', 'only an image data URL');
    st.m[PO.POSTER_KEY] = '{junk'; assert.strictEqual(PO.readPoster(st, 1500), '');
    assert.strictEqual(PO.readPoster(null, 1), ''); assert.strictEqual(PO.savePoster(null, 'x', 1), false);
    assert.strictEqual(PO.savePoster({ setItem() { throw new Error('quota'); } }, 'data:image/jpeg;base64,AA', 1), false);
  }
  // first visit: no poster, the stream is requested synchronously at mount
  const st = mem();
  const a = mountPanel(st);
  assert.strictEqual(a.reqs.length, 1, 'the stream request is made at mount, no delay'); assert.ok(/^\/stream\.mjpg\?t=tok/.test(a.reqs[0].u));
  assert.ok(!a.frame.dataset.stale && a.shot.hidden === true, 'no poster on a first visit');
  await tick(30);
  assert.strictEqual(a.shot.src, 'blob:live', 'the live part is on the picture');
  // leaving the page saves the newest part
  (a.wl.pagehide || []).forEach((f) => f());
  const saved = PO.readPoster(st, Date.now());
  assert.strictEqual(saved, 'data:image/jpeg;base64,' + Buffer.from('PIXELS').toString('base64'), 'the last picture is kept');
  // coming back: the poster is painted before any request is answered, dimmed, and not taken for a live picture
  const b = mountPanel(st);
  assert.strictEqual(b.shot.src, saved, 'the last picture is shown at mount'); assert.strictEqual(b.shot.hidden, false); assert.strictEqual(b.frame.dataset.stale, '1');
  assert.strictEqual(b.reqs.length, 1, 'and the stream request is still immediate');
  b.shot.fire('load'); assert.notStrictEqual(b.s.c.st, 'ready', 'the poster is not a live picture');
  await tick(30);
  assert.strictEqual(b.shot.src, 'blob:live'); assert.ok(!b.frame.dataset.stale, 'the first live part replaces the poster');
  // an unreadable poster falls back to the empty state
  const c = mountPanel(st); c.shot.fire('error'); assert.strictEqual(c.shot.hidden, true); assert.ok(!c.frame.dataset.stale);
  // storage that throws is no poster
  const d = mountPanel({ getItem() { throw new Error('denied'); }, setItem() { throw new Error('denied'); } });
  assert.strictEqual(d.shot.hidden, true); (d.wl.pagehide || []).forEach((f) => f());
  // 2026-12-05 (livefeed2): the picture survives a LONG stay on another page (an hour, not 5 minutes), a NEW tab (localStorage, the
  // sessionStorage of a new tab is empty), and a page left without pagehide (a periodic save while live).
  { const ps = PO.posterStore({ sessionStorage: mem(), localStorage: mem() });
    assert.strictEqual(PO.savePoster(ps, 'data:image/jpeg;base64,AAAA', 1000), true);
    assert.strictEqual(PO.readPoster(ps, 1000 + 3600e3), 'data:image/jpeg;base64,AAAA', 'an hour old picture is still better than an empty box');
    assert.strictEqual(PO.readPoster(ps, 1000 + PO.POSTER_MAX_AGE + 1), '');
    const only = PO.posterStore({ sessionStorage: mem(), localStorage: null }); assert.strictEqual(PO.savePoster(only, 'data:image/jpeg;base64,BB', 5), true);
  }
  const loc = mem(), ses1 = mem();
  const e = mountPanel(ses1, 0, loc);
  await tick(30);
  const sweep = e.timers.filter((t) => t.ms >= 1000 && t.ms <= 5000);
  assert.ok(sweep.length > 0, 'a periodic save is scheduled while the picture is live'); sweep.forEach((t) => t.fn());
  assert.ok(Object.keys(loc.m).length > 0, 'the periodic save wrote to localStorage without any pagehide');
  const f = mountPanel(mem(), 0, loc); // a new tab: empty sessionStorage
  assert.strictEqual(f.frame.dataset.stale, '1', 'the picture shows in a new tab'); assert.strictEqual(f.shot.hidden, false);
  console.log('video_poster ok');
})().catch((e) => { console.error(e); process.exit(1); });
