// The Loadout tab's panels (cards loadoutpreview, loadoutadvisor, loadoutsurvival; wireframe v2, user 2026-11-29):
// Preview (which row each lane would pick in a sample situation, for the list as edited, beside the saved one),
// Advisor notes (read-only hints, the setting off by default; Apply is an earned unlock and edits the draft only) and
// Survival (a dial and three word sliders; Save writes through the answer route). It reads the edited list from
// window.dLoadout (loadout.js). Every route is optional: an older bot answers 503 and the panel stays hidden. Text through
// textContent only; nothing inline (CSP).
(function () {
  'use strict';
  var $ = function (id) { return document.getElementById(id); };
  var T = {
    plain: 'the plain attack',
    swing: 'Nothing above the plain attack had something to do, so the hero swings it.',
    same: 'Same choice as the saved list.',
    changes: 'Your edit changes this. The saved list would use ',
    noRows: 'No rows in this lane.',
    custom: 'Custom',
    advOff: 'Advisor notes are off. Turn the switch on to see them.',
    noNotes: 'No notes right now.',
    locked: 'Not yet earned',
    applied: 'Applied: ',
    undoHint: '. Undo change takes it back.',
    notEditable: 'Make it mine first: Apply edits your own list.',
    saved: 'Saved.',
    conflict: 'Survival changed elsewhere, so the panel reloaded it.',
    states: { picked: 'picked', skipped: 'skipped', later: 'later', kept: 'kept up' }
  };
  var lo = window.dLoadout;
  var sit = null, pick = { preset: '', tweaks: {} }, last = null, adv = null, surv = null, cur = null, timer = null, seq = 0, base = null;

  function el(t, c, x) { var e = document.createElement(t); if (c) e.className = c; if (x !== undefined) e.textContent = x; return e; }
  function clear(n) { while (n.firstChild) n.removeChild(n.firstChild); }
  function btn(label, fn, variant) { var b = el('button', 'd-btn', label); b.type = 'button'; b.setAttribute('data-size', 'sm'); if (variant) b.setAttribute('data-variant', variant); b.addEventListener('click', fn); return b; }
  function say(t) { var m = $('msg'); if (m) { m.textContent = t || ''; m.hidden = !t; } }
  function getJSON(path) {
    return fetch(path, { cache: 'no-store' }).then(function (r) { return r.json().then(function (j) { j.status = r.status; return j; }); });
  }
  function answerBase() {
    if (base) return Promise.resolve(base);
    return fetch('/api/config', { cache: 'no-store' }).then(function (r) { return r.json(); }).then(function (c) {
      base = c.answerBase ? c.answerBase : c.answerPort ? location.protocol + '//' + location.hostname + ':' + c.answerPort : location.origin;
      return base;
    }).catch(function () { base = location.origin; return base; });
  }
  function put(path, body) {
    return answerBase().then(function (u) {
      return fetch(u + path, { method: 'PUT', credentials: 'include', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
    }).then(function (r) { return r.json().then(function (j) { j.status = r.status; return j; }); });
  }

  // ---- preview ----
  function useLine(cast, aura, approach) {
    var c = cast ? cast + (approach ? ' (after walking up)' : '') : T.plain;
    return c + (aura ? ', with ' + aura + ' on' : '');
  }
  function laneName(id) {
    var l = (lo && lo.view() && lo.view().lanes) || [];
    for (var i = 0; i < l.length; i++) if (l[i].id === id) return l[i].label;
    return id;
  }
  function renderSit() {
    var p = $('lopvpresets'); clear(p);
    sit.presets.forEach(function (x) {
      var b = btn(x.label, function () { pick = { preset: x.id, tweaks: copy(x.tweaks) }; renderSit(); refresh(); });
      b.setAttribute('aria-pressed', String(pick.preset === x.id)); b.setAttribute('data-preset', x.id); p.appendChild(b);
    });
    if (pick.preset === '') { var c = el('span', 'lo-tag', T.custom); c.id = 'lopvcustom'; p.appendChild(c); }
    var t = $('lopvtweaks'); clear(t);
    sit.tweaks.forEach(function (tw) {
      var s = el('select', 'lo-pick'); s.id = 'lopv-' + tw.id; s.setAttribute('aria-label', tw.label);
      tw.options.forEach(function (o) { var op = el('option', '', o.label); op.value = o.id; s.appendChild(op); });
      s.value = pick.tweaks[tw.id];
      s.addEventListener('change', function () { pick.tweaks[tw.id] = s.value; pick.preset = ''; renderSit(); refresh(); });
      var l = el('label', 'lo-tweak'); l.appendChild(el('span', '', tw.label)); l.appendChild(s); t.appendChild(l);
    });
  }
  function copy(o) { var r = {}; for (var k in o) r[k] = o[k]; return r; }
  function refresh() {
    if (!sit || !lo || !lo.view()) return;
    clearTimeout(timer);
    timer = setTimeout(send, 120);
  }
  function send() {
    var f = lo.file(); if (!f) return;
    var n = ++seq;
    fetch('/api/loadout/preview', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ loadout: f, preset: pick.preset, tweaks: pick.tweaks }) })
      .then(function (r) { return r.json(); }).then(function (j) {
        if (n !== seq) return;
        if (j.schema !== 'watch.loadoutpreview/1') { last = null; $('lopvout').textContent = j.error || ''; renderNotes(); return; }
        last = j; renderPreview(); renderNotes();
      }).catch(function () {});
  }
  function renderPreview() {
    var o = $('lopvout'); clear(o);
    var head = el('p', 'lo-pvhead', 'It would use ' + useLine(last.cast, last.aura, last.approach) + '.'); head.id = 'lopvhead'; o.appendChild(head);
    if (!last.cast) o.appendChild(el('p', 'd-hint', T.swing));
    var d = el('p', 'lo-pvdiff', last.same ? T.same : T.changes + useLine(last.savedCast, last.savedAura) + '.'); d.id = 'lopvdiff';
    d.setAttribute('data-same', String(!!last.same)); o.appendChild(d);
    (last.lanes || []).forEach(function (l) {
      o.appendChild(el('h3', 'lo-pvlane', laneName(l.lane)));
      if (!l.rows || !l.rows.length) { o.appendChild(el('p', 'd-hint', T.noRows)); return; }
      var ul = el('ul', 'lo-pvrows'); ul.setAttribute('data-lane', l.lane);
      l.rows.forEach(function (r) {
        var li = el('li', 'lo-pvrow'); li.setAttribute('data-state', r.state); li.setAttribute('data-skill', r.skill);
        li.appendChild(el('span', 'lo-tag', T.states[r.state] || r.state));
        li.appendChild(el('b', '', r.skill));
        li.appendChild(el('span', 'd-hint', r.why));
        ul.appendChild(li);
      });
      o.appendChild(ul);
    });
  }

  // ---- advisor ----
  function renderNotes() {
    if (!adv) return;
    if (lo && lo.setAmounts) lo.setAmounts(adv.amounts, adv.amountsTeaser);
    var on = $('loadvon'); on.checked = !!adv.show;
    var tag = $('loadvapply'); tag.textContent = adv.apply ? 'Apply: yours' : 'Apply: ' + T.locked.toLowerCase();
    tag.setAttribute('data-sev', adv.apply ? 'good' : 'info');
    var u = $('loadvnotes'); clear(u);
    if (!adv.show) { u.appendChild(el('li', 'd-hint', T.advOff)); return; }
    var dis = adv.dismissed || [], notes = ((last && last.notes) || []).filter(function (n) { return dis.indexOf(n.id) < 0; });
    if (!notes.length) u.appendChild(el('li', 'd-hint', T.noNotes));
    notes.forEach(function (n) {
      var li = el('li', 'lo-note-adv'); li.setAttribute('data-note', n.id);
      li.appendChild(el('p', '', n.text));
      var acts = el('div', 'lo-acts');
      if (n.apply) {
        var can = adv.apply && lo.editable();
        var a = btn('Apply: ' + n.apply.label, function () {
          if (lo.apply(n.apply)) say(T.applied + n.apply.label + T.undoHint);
        }, can ? '' : 'ghost');
        a.disabled = !can; a.setAttribute('data-apply', n.id); acts.appendChild(a);
        if (!adv.apply) { var c = el('span', 'lo-tag', T.locked); c.setAttribute('data-lockcap', '1'); c.title = adv.teaser || ''; acts.appendChild(c); if (adv.teaser) acts.appendChild(el('span', 'd-hint', adv.teaser)); }
        else if (!lo.editable()) acts.appendChild(el('span', 'd-hint', T.notEditable));
      }
      var x = btn('Dismiss', function () { advPut({ dismiss: n.id }); }, 'ghost'); x.setAttribute('data-dismiss', n.id); acts.appendChild(x);
      li.appendChild(acts); u.appendChild(li);
    });
    if (dis.length) { var r = btn('Show ' + dis.length + ' dismissed', function () { advPut({ restore: true }); }, 'ghost'); r.id = 'loadvrestore'; var li2 = el('li'); li2.appendChild(r); u.appendChild(li2); }
  }
  function advPut(body) {
    put('/api/loadout/advisor', body).then(function (j) { if (j.ok && j.view) { adv = j.view; renderNotes(); } else say(j.error || ('error ' + j.status)); })
      .catch(function () { say('d.idle did not answer. Reload the page and try again.'); });
  }

  // ---- survival ----
  function dialOf(stops) {
    var ds = surv.table.dials;
    for (var i = 0; i < ds.length; i++) if (stops.every(function (s) { return s === ds[i].stop; })) return ds[i].id;
    return 'custom';
  }
  function renderSurv() {
    var t = surv.table, d = $('lodial'); clear(d);
    t.dials.forEach(function (x) {
      var b = btn(x.label, function () {
        cur = { dial: x.id, base: x.id, stops: t.sliders.map(function () { return x.stop; }) }; renderSurv();
      });
      b.setAttribute('data-dial', x.id); b.setAttribute('aria-pressed', String(cur.dial === x.id)); d.appendChild(b);
    });
    var c = el('span', 'lo-tag', t.custom); c.id = 'lodialcustom'; c.hidden = cur.dial !== 'custom'; d.appendChild(c);
    var s = $('losliders'); clear(s);
    t.sliders.forEach(function (x, i) {
      var box = el('div', 'lo-slider');
      box.appendChild(el('h3', '', x.title));
      var w = el('div', 'lo-slword', x.stops[cur.stops[i]]); w.id = 'losw-' + x.id; box.appendChild(w);
      var inp = el('input', 'lo-range'); inp.type = 'range'; inp.min = '0'; inp.max = String(x.stops.length - 1); inp.step = '1';
      inp.value = String(cur.stops[i]); inp.id = 'losl-' + x.id; inp.setAttribute('aria-label', x.title); inp.setAttribute('aria-valuetext', x.stops[cur.stops[i]]);
      inp.addEventListener('input', function () {
        cur.stops[i] = Number(inp.value);
        var dl = dialOf(cur.stops);
        if (dl !== 'custom') cur.base = dl;
        cur.dial = dl; renderSurv();
      });
      box.appendChild(inp);
      var ends = el('div', 'lo-ends'); ends.appendChild(el('span', '', t.ends[0])); ends.appendChild(el('span', '', t.ends[1])); box.appendChild(ends);
      s.appendChild(box);
    });
    var cmp = $('locompare'); clear(cmp);
    var now = el('div', 'lo-col'), nw = el('div', 'lo-col'), bits = [], delta = 0, sv = surv.choice;
    now.appendChild(el('h3', '', t.read.now)); nw.appendChild(el('h3', '', t.read.new));
    t.sliders.forEach(function (x, i) {
      var a = sv.stops[i], b = cur.stops[i];
      now.appendChild(el('p', '', x.title + ': ' + x.stops[a]));
      var p = el('p', a !== b ? 'lo-chg' : '', x.title + ': ' + x.stops[b]); nw.appendChild(p);
      if (a !== b) { delta += b - a; bits.push(b > a ? x.later : x.sooner); }
    });
    var read = !bits.length ? t.read.same : (delta < 0 ? t.read.careful : delta > 0 ? t.read.bolder : t.read.mixed) + ' ' + bits.join(', and ') + '.';
    var rd = el('p', 'lo-read', read); rd.id = 'losvread'; nw.appendChild(rd);
    cmp.appendChild(now); cmp.appendChild(nw);
    var same = cur.dial === sv.dial && cur.stops.join() === sv.stops.join();
    $('losvsave').disabled = same; $('losvrevert').disabled = same;
  }
  function survSave() {
    put('/api/loadout/survival', { rev: surv.rev, dial: cur.dial, base: cur.base, stops: cur.stops }).then(function (j) {
      if (j.ok && j.view) { surv = j.view; cur = copyChoice(surv.choice); renderSurv(); say(T.saved); return; }
      if (j.code === 'conflict') { say(T.conflict); loadSurv(); return; }
      say(j.error || ('error ' + j.status));
    }).catch(function () { say('d.idle did not answer. Reload the page and try again.'); });
  }
  function copyChoice(c) { return { dial: c.dial, base: c.base || c.dial, stops: (c.stops || []).slice() }; }
  function loadSurv() {
    return getJSON('/api/loadout/survival').then(function (j) {
      if (j.schema !== 'watch.loadoutsurvival/1') return;
      surv = j; cur = copyChoice(j.choice);
      $('losurv').hidden = true; $('losurvp').hidden = false;
      $('losvintro').textContent = j.table.intro; $('losvalways').textContent = j.table.always;
      renderSurv();
    }).catch(function () {});
  }

  function init() {
    if (!$('lopreviewc')) return;
    $('losvsave').addEventListener('click', survSave);
    $('losvrevert').addEventListener('click', function () { cur = copyChoice(surv.choice); renderSurv(); });
    $('loadvon').addEventListener('change', function () { advPut({ show: $('loadvon').checked }); });
    getJSON('/api/loadout/preview').then(function (j) {
      if (j.schema !== 'watch.loadoutpreview/1') return;
      sit = j; var p = j.presets[0]; pick = { preset: p.id, tweaks: copy(p.tweaks) };
      $('lopvintro').textContent = j.intro; $('lopreviewc').hidden = false;
      renderSit(); refresh();
      return getJSON('/api/loadout/advisor').then(function (a) {
        if (a.schema !== 'watch.loadoutadvisor/1') return;
        adv = a; $('loadvc').hidden = false; renderNotes();
      });
    }).catch(function () {});
    loadSurv();
    if (lo) lo.on(function () { refresh(); renderNotes(); });
  }
  init();
})();
