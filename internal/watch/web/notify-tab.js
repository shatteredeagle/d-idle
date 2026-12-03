// Browser notifications from the open dashboard tab (card notiftray; ux review I13/R5, user decision 2026-12-03). On by default once the
// browser has granted permission: "the hero died" and "the hero needs you" (a new question or task in /api/glance needs). Two switches in
// Settings (settings.js) keep the choice on this device: key '0' is off, anything else on. A permission can only be asked from a click, so
// after the first hour with the dashboard open one question is asked once ("Tell me when the hero needs you?"). The tab must be open: there is
// no background push. There is no vault-full or boss-ready event in the API, so this does not offer them. Text goes through textContent only.
// Classic script: starts itself in a browser; module.exports for the node test (internal/watch/testdata/notifytab_test.cjs).
(function (g) {
  'use strict';
  const K = { died: 'd2lod.notify.died', needs: 'd2lod.notify.needs', first: 'd2lod.notify.first', asked: 'd2lod.notify.asked' };
  const EVERY = 15000, GIVE_UP = 5, HOUR = 3600 * 1000;

  // env: { doc, fetch, store: {get,set}, notif (Notification or null), sheet (dSheet), now(), later(fn, ms), clear(h) }
  function start(env) {
    const on = (k) => env.store.get(k) !== '0';
    const granted = () => !!env.notif && env.notif.permission === 'granted';
    let dead = false, seen = null, fails = 0, stopped = false, timer = null;

    function show(title, body, tag) {
      if (!granted() || !env.doc.hidden) return; // a visible tab already shows it
      try { new env.notif(title, { body, tag }); } catch (e) { /* not allowed here */ }
    }
    function look(v) {
      const word = v && v.sentence && v.sentence.word;
      const isDead = word === 'Dead';
      if (isDead && !dead && on(K.died)) show('d.idle: your hero died', 'The hero is dead. The bot is recovering it.', 'd2lod-died');
      dead = isDead;
      const ids = new Set((v && v.needs || []).map((n) => n.id));
      if (seen && on(K.needs)) for (const n of (v.needs || [])) if (!seen.has(n.id)) show('d.idle: the hero needs you', n.text || '', n.id);
      seen = ids;
    }
    function ask() {
      if (!env.notif || env.notif.permission !== 'default' || !env.sheet || env.store.get(K.asked)) return;
      const t0 = Number(env.store.get(K.first));
      if (!t0) { env.store.set(K.first, String(env.now())); return; }
      if (env.now() - t0 < HOUR) return;
      env.store.set(K.asked, '1');
      env.sheet.ask(env.doc, { title: 'Tell me when the hero needs you?', lines: ['Your browser shows a notice when the hero dies or has a question for you, while this tab is open. You can change it later in Settings.'], confirmText: 'Yes, tell me', cancelText: 'No thanks' })
        .then((yes) => { if (yes) return env.notif.requestPermission(); }).catch(() => {});
    }
    function tick() {
      if (stopped) return Promise.resolve();
      ask();
      if (!granted() || !(on(K.died) || on(K.needs))) { dead = false; seen = null; return Promise.resolve(); }
      return env.fetch('/api/glance', { cache: 'no-store', credentials: 'same-origin' }).then((r) => { if (!r.ok) throw new Error(String(r.status)); return r.json(); })
        .then((v) => { fails = 0; look(v); }, () => { fails++; });
    }
    function loop() { tick().then(() => { if (!stopped && fails < GIVE_UP) timer = env.later(loop, EVERY); }); }
    loop();
    return { stop() { stopped = true; if (env.clear && timer !== null) env.clear(timer); }, tick };
  }

  const api = { start, KEYS: K };
  if (typeof module !== 'undefined' && module.exports) { module.exports = api; return; }
  const d = g.document;
  if (!d) return;
  start({ doc: d, fetch: g.fetch.bind(g), notif: g.Notification || null, sheet: g.dSheet, now: () => Date.now(), later: (fn, ms) => setTimeout(fn, ms), clear: (h) => clearTimeout(h),
    store: { get(k) { try { return g.localStorage.getItem(k); } catch (e) { return null; } }, set(k, v) { try { g.localStorage.setItem(k, v); } catch (e) { /* storage blocked */ } } } });
})(typeof window !== 'undefined' ? window : globalThis);
