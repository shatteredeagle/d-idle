// Fighting tab (cards loadouteditor and uifighting; the file keeps its name; design docs/design/combat-loadout-2026-11-28.md section 5): the hero's skill bar from
// GET /api/loadout. Following a preset the bar is read-only and the editable parts are greyed with a dotted underline;
// "Make it mine" copies it into a draft the player orders (the lane layout of loadoutlanes.js: grip, Alt+arrow keys, the arrow buttons), Save sends
// PUT /api/loadout with the revision it was loaded at, Undo steps the draft back or, with no draft, restores the save
// before (POST /api/loadout/undo). No game-knowledge hint is shown: only "not learned", "not supported yet", "passive"
// and the notes of the compiled list. Text through textContent only; the only style write is the tooltip transform (CSSOM).
(function () {
  'use strict';
  var $ = function (id) { return document.getElementById(id); };
  var base = null, view = null, draft = null, past = [], busy = false, problems = {}, amts = { open: undefined, teaser: '' }, copied = false, words = null, toWords = /[?&]words=1/.test(location.search);
  var T = {
    off: 'The loadout is not available on this bot.',
    notReady: 'Your hero is not in a game yet. This page fills in once it is.',
    lockedSkill: 'Press Make it mine to choose this slot yourself.',
    lockedWhen: 'Conditions can be unlocked later. For now this slot uses the default of its kind: ',
    sealed: 'Words can be learned. This one is not yours yet.',
    copied: 'The example’s conditions stay with the example for now; your list uses the default of each kind.',
    conflict: 'The loadout changed elsewhere, so the page reloaded it.',
    unsaved: 'Not saved',
    saved: 'Saved',
    notActive: 'not active yet',
    inactive: 'Not active yet: your hero leaves this slot out until the word is.',
    yours: 'yours',
    free: 'yours: your first word was free',
    bought: 'Learned: ',
    notEarned: 'Not yet earned'
  };

  function el(t, c, x) { var e = document.createElement(t); if (c) e.className = c; if (x !== undefined) e.textContent = x; return e; }
  function clear(n) { while (n.firstChild) n.removeChild(n.firstChild); }
  function say(t) { var m = $('msg'); m.textContent = t || ''; m.hidden = !t; }
  function btn(label, fn, variant) { var b = el('button', 'd-btn', label); b.type = 'button'; b.dataset.size = 'sm'; if (variant) b.dataset.variant = variant; b.addEventListener('click', fn); return b; }

  function answerBase() {
    if (base) return Promise.resolve(base);
    return fetch('/api/config', { cache: 'no-store' }).then(function (r) { return r.json(); }).then(function (c) {
      base = c.answerBase ? c.answerBase : c.answerPort ? location.protocol + '//' + location.hostname + ':' + c.answerPort : location.origin;
      return base;
    });
  }

  function send(method, path, body) {
    return answerBase().then(function (u) {
      return fetch(u + path, { method: method, credentials: 'include', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
    }).then(function (r) { return r.json().then(function (j) { j.status = r.status; return j; }); });
  }

  // ---- tooltip: one element, refilled on hover, focus or tap ----
  var tipFor = null;
  function showTip(anchor, text) {
    var t = $('lo-tip'); t.textContent = text; t.hidden = false; tipFor = anchor;
    anchor.setAttribute('aria-describedby', 'lo-tip');
    var r = anchor.getBoundingClientRect(), w = t.offsetWidth, h = t.offsetHeight, vw = document.documentElement.clientWidth, m = 8;
    var x = Math.max(m, Math.min(vw - w - m, r.left)), y = r.bottom + m;
    if (y + h > window.innerHeight - m) y = Math.max(m, r.top - m - h);
    t.style.transform = 'translate(' + Math.round(x) + 'px,' + Math.round(y) + 'px)';
  }
  function hideTip() { $('lo-tip').hidden = true; if (tipFor) tipFor.removeAttribute('aria-describedby'); tipFor = null; }
  function tipped(node, text) {
    node.tabIndex = 0;
    node.addEventListener('mouseenter', function () { showTip(node, text); });
    node.addEventListener('mouseleave', hideTip);
    node.addEventListener('focus', function () { showTip(node, text); });
    node.addEventListener('blur', hideTip);
    node.addEventListener('click', function (e) { e.stopPropagation(); if (tipFor === node) hideTip(); else showTip(node, text); });
    return node;
  }

  // ---- data ----
  function trayOf(name) { var t = view.tray || []; for (var i = 0; i < t.length; i++) if (t[i].skill === name) return t[i]; return null; }
  function slottable() { return (view.tray || []).filter(function (s) { return s.state === 'usable'; }); }
  function rowFor(name) {
    var s = trayOf(name);
    return { skill: name, lane: s ? s.lane : '', label: s ? s.label : '', when: s ? s.when : '', state: s ? 'usable' : 'not-learned', words: [], amounts: {} };
  }
  function wordOf(id) { var l = (words && words.words) || []; for (var i = 0; i < l.length; i++) if (l[i].id === id) return l[i]; return null; }
  function gold(n) { return Number(n || 0).toLocaleString('en-US') + ' gold'; }
  function laneLabel(id) { var l = view.lanes || []; for (var i = 0; i < l.length; i++) if (l[i].id === id) return l[i].label; return ''; }
  function following() { return view.follow !== ''; }
  function dirty() { return draft !== null; }
  function slots() { return draft || view.slots || []; }
  // editing: an own list is edited in place (the first change starts the draft); a followed list only after Make it mine
  function editing() { return view.editable && (dirty() || view.follow === ''); }

  function edit(fn) {
    past.push(JSON.stringify(draft)); if (past.length > 50) past.shift();
    if (!draft) draft = (view.slots || []).map(function (r) { return { skill: r.skill, lane: r.lane, label: r.label, when: r.when, state: r.state, words: (r.words || []).slice(), amounts: Object.assign({}, r.amounts) }; });
    fn(); problems = {}; render();
  }
  // moveTo puts row i at a position within its own lane (the order across lanes means nothing)
  function moveTo(i, pos) {
    if (!window.dLoadoutLanes.moveInLane(slots(), i, pos)) return;
    edit(function () { draft.splice.apply(draft, [0, draft.length].concat(window.dLoadoutLanes.moveInLane(draft, i, pos).rows)); });
    $('lonotes').setAttribute('data-moved', String(pos + 1));
  }

  // ---- render ----
  function render() {
    hideTip();
    var v = view;
    $('lometa').textContent = [v.hero, v.class, v.level ? 'level ' + v.level : ''].filter(Boolean).join(' - ');
    var cur = (v.presets || []).filter(function (p) { return p.follow === v.follow; })[0];
    var sum = $('losummary'); clear(sum);
    (v.summary || []).forEach(function (l) { sum.appendChild(el('p', 'lo-line', l)); });
    $('lofollow').textContent = dirty() ? 'Your own list (draft)' : v.follow === '' ? 'Your own list' : 'Following: ' + (cur ? cur.label : v.follow);
    $('loceiling').hidden = !v.ceiling; $('loceiling').textContent = v.ceiling || '';
    $('loproblem').hidden = !v.problem; $('loproblem').textContent = v.problem || '';
    tools(); bar(); notes(); tray(); saveLine(); wordsCard();
    listeners.forEach(function (f) { try { f(); } catch (e) {} });
  }

  // ---- the panels' view of the list (loadoutpanels.js): the list as edited, the saved one, and Apply on the draft ----
  var listeners = [];
  function fileOf(rows) {
    return { schema: 'didle.loadout/1', class: view.class, follow: '', slots: rows.map(function (r) {
      var s = { skill: r.skill };
      if (r.words && r.words.length) s.when = r.words.map(function (w) { var n = r.amounts && r.amounts[w]; return n ? { word: w, n: n } : { word: w }; });
      return s;
    }) };
  }
  function currentFile() {
    if (!view) return null;
    if (dirty() || view.follow === '') return fileOf(slots());
    return { schema: 'didle.loadout/1', class: view.class, follow: view.follow };
  }
  // applyEdit makes an advisor note's edit on the draft (never a save): move a row up to a slot, or remove one
  function applyEdit(op) {
    if (!view || !editing() || !op) return false;
    var n = slots().length;
    if (op.slot < 0 || op.slot >= n || (op.op === 'move' && (op.to < 0 || op.to >= n))) return false;
    if (op.op !== 'move' && op.op !== 'remove') return false;
    edit(function () {
      var x = draft.splice(op.slot, 1)[0];
      if (op.op === 'move') draft.splice(op.to, 0, x);
    });
    return true;
  }
  window.dLoadout = {
    view: function () { return view; }, file: currentFile, editable: function () { return !!view && editing(); },
    apply: applyEdit, on: function (f) { listeners.push(f); },
    // the amounts unlock (the advisor view of loadoutpanels.js): true earned, false locked, undefined an older bot
    setAmounts: function (open, teaser) { if (amts.open === open && amts.teaser === (teaser || '')) return; amts = { open: open, teaser: teaser || '' }; if (view) render(); }
  };

  function tools() {
    var t = $('lotools'); clear(t);
    var editable = view.editable;
    var sel = el('select', 'lo-pick'); sel.id = 'lopreset'; sel.setAttribute('aria-label', 'Follow a shipped list');
    if (view.follow === '' || dirty()) sel.appendChild(el('option', '', 'Your own list')).value = '';
    (view.presets || []).forEach(function (p) { var o = sel.appendChild(el('option', '', p.label)); o.value = p.follow; });
    sel.value = dirty() ? '' : view.follow;
    sel.disabled = busy || !editable;
    sel.addEventListener('change', function () { if (sel.value !== '') follow(sel.value); });
    t.appendChild(sel);
    if (editable && view.presets && view.presets.some(function (p) { return p.follow === 'auto'; })) {
      var a = btn('Pick for me', function () { follow('auto'); }); a.id = 'loauto'; a.setAttribute('aria-pressed', String(!dirty() && view.follow === 'auto')); a.disabled = busy; t.appendChild(a);
    }
    if (editable && following() && !dirty()) { var m = btn('Make it mine', makeMine, 'primary'); m.id = 'lomine'; m.disabled = busy; t.appendChild(m); }
    if (editable && (view.follow === '' || dirty())) { var b = btn('Back to the example', function () { follow('example'); }, 'ghost'); b.id = 'loback'; b.disabled = busy; t.appendChild(b); }
    var canUndo = dirty() ? past.length > 0 : view.canUndo;
    var u = btn(dirty() ? 'Undo change' : 'Undo last save', undo, 'ghost'); u.id = 'loundo'; u.disabled = busy || !canUndo; t.appendChild(u);
  }

  function bar() {
    var b = $('lobar'), ed = editing(), s = slots();
    b.setAttribute('data-mode', ed ? 'edit' : 'read');
    window.dLoadoutLanes.render(b, {
      rows: s, editing: ed, view: view, words: words, amounts: amts, problems: problems, tipped: tipped,
      slottable: slottable().map(function (k) { return k.skill; }),
      act: {
        moveTo: moveTo, redraw: function () { render(); },
        remove: function (i) { edit(function () { draft.splice(i, 1); }); },
        setSkill: function (i, name) { edit(function () { draft[i] = rowFor(name); }); },
        addWord: function (i, id) { edit(function () { if (draft[i].words.indexOf(id) < 0) draft[i].words.push(id); }); },
        removeWord: function (i, id) { edit(function () { draft[i].words = draft[i].words.filter(function (x) { return x !== id; }); if (draft[i].amounts) delete draft[i].amounts[id]; }); },
        setAmount: function (i, id, n) { edit(function () { draft[i].amounts = draft[i].amounts || {}; draft[i].amounts[id] = n; }); },
        buy: buy
      }
    });
    var add = $('loaddbar'); clear(add);
    if (ed && s.length < 16) {
      var pick = el('select', 'lo-pick'); pick.id = 'loadd'; pick.setAttribute('aria-label', 'Add a slot');
      pick.appendChild(el('option', '', '+ Add a skill')).value = '';
      slottable().forEach(function (k) { pick.appendChild(el('option', '', k.skill)).value = k.skill; });
      (view.tray || []).filter(function (k) { return k.state === 'unsupported'; }).forEach(function (k) {
        var o = pick.appendChild(el('option', '', k.skill + ' - not supported yet')); o.value = k.skill; o.disabled = true;
      });
      pick.addEventListener('change', function () { if (pick.value) { var n = pick.value; edit(function () { draft.push(rowFor(n)); }); } });
      add.appendChild(pick);
    }
  }

  function wordsCard() {
    var list = (words && words.words) || [], u = $('lowords'); clear(u);
    $('lowordsc').hidden = !list.some(function (w) { return w.state !== 'hidden'; });
    $('lowordsmeta').textContent = words && words.stash ? 'You have ' + gold(words.stash) : '';
    list.forEach(function (w) {
      var li = el('li', 'lo-wordrow'); li.setAttribute('data-word', w.id); li.setAttribute('data-state', w.state);
      li.appendChild(el('span', 'lo-word-name', w.label));
      li.appendChild(el('span', 'lo-word-mean', w.meaning));
      if (w.state !== 'hidden') { var how = tipped(el('span', 'lo-how', '[?]'), w.how); how.setAttribute('role', 'button'); how.setAttribute('aria-label', 'Why ' + w.label + ' showed up'); li.appendChild(how); }
      if (w.state === 'owned') {
        li.appendChild(el('span', 'lo-tag', w.free ? T.free : T.yours));
        if (!w.active) li.appendChild(el('span', 'lo-tag', T.notActive)).setAttribute('data-sev', 'info');
      } else if (w.state === 'hidden') {
        li.appendChild(el('span', 'lo-tag', T.notEarned));
        if (w.how) li.appendChild(el('span', 'lo-cap', w.how));
      } else {
        li.appendChild(el('span', 'lo-price', 'Costs ' + gold(w.price)));
        var b = btn('Learn', function () { buy(w); }, 'primary'); b.setAttribute('aria-label', 'Learn ' + w.label + ' for ' + gold(w.price)); b.disabled = busy || !w.ok;
        li.appendChild(b);
        if (!w.ok && w.why) li.appendChild(el('span', 'lo-tag', w.why)).setAttribute('data-sev', 'warn');
      }
      u.appendChild(li);
    });
  }

  function notes() {
    var u = $('lonotes'); clear(u);
    if (!dirty()) (view.notes || []).forEach(function (n) { if (n.code === 'not_supported_yet') u.appendChild(el('li', 'lo-note', n.skill + ': not supported yet')); });
    if (dirty() && copied) u.appendChild(el('li', 'lo-note', T.copied));
  }

  function tray() {
    var u = $('lotray'); clear(u);
    (view.tray || []).forEach(function (s) {
      var li = el('li', 'lo-chip'); li.setAttribute('data-state', s.state);
      li.appendChild(el('span', 'lo-name', s.skill));
      if (s.points) li.appendChild(el('span', 'lo-pts', String(s.points)));
      if (s.state === 'passive') li.appendChild(el('span', 'lo-tag', 'passive'));
      if (s.state === 'unsupported') li.appendChild(el('span', 'lo-tag', 'not supported yet'));
      if (s.state === 'usable' && editing() && slots().length < 16) {
        var b = btn('+', function () { edit(function () { draft.push(rowFor(s.skill)); }); }, 'ghost'); b.setAttribute('aria-label', 'Add ' + s.skill); li.appendChild(b);
      }
      u.appendChild(li);
    });
  }

  function saveLine() {
    var d = $('losave'); clear(d);
    if (!dirty()) { if (view.saved) d.appendChild(el('span', 'lo-state', T.saved)); return; }
    d.appendChild(el('span', 'lo-state', T.unsaved)).setAttribute('data-sev', 'warn');
    var s = btn('Save', save, 'primary'); s.id = 'losavebtn'; s.disabled = busy; d.appendChild(s);
    var c = btn('Discard', function () { draft = null; past = []; copied = false; problems = {}; render(); }, 'ghost'); c.id = 'lodiscard'; c.disabled = busy; d.appendChild(c);
  }

  // ---- actions ----
  function makeMine() {
    draft = (view.slots || []).filter(function (r) { return r.state !== 'unsupported'; }).map(function (r) { return rowFor(r.skill); });
    copied = (view.slots || []).some(function (r) { return r.sealed && r.sealed.length; });
    past = []; problems = {}; render();
    var first = $('lobar').querySelector('.lo-grip'); if (first) first.focus();
  }

  function undo() {
    if (dirty()) { if (!past.length) return; draft = JSON.parse(past.pop()); problems = {}; render(); return; }
    write('POST', '/api/loadout/undo', { rev: view.rev });
  }

  function save() {
    write('PUT', '/api/loadout', { rev: view.rev, loadout: fileOf(draft) });
  }

  function follow(to) {
    write('PUT', '/api/loadout', { rev: view.rev, loadout: { schema: 'didle.loadout/1', class: view.class, follow: to } });
  }

  function write(method, path, body) {
    if (busy) return;
    busy = true; say(''); render();
    send(method, path, body).then(function (j) {
      busy = false;
      if (j.ok && j.view) { view = j.view; draft = null; past = []; copied = false; problems = {}; render(); return; }
      if (j.code === 'invalid' && j.problems) {
        problems = {};
        j.problems.forEach(function (p) { if (p.slot >= 0) problems[p.slot] = p.text; });
        say(j.problems.filter(function (p) { return p.slot < 0; }).map(function (p) { return p.text; }).join(' ') || 'Some slots cannot be saved; they are marked.');
        render(); return;
      }
      if (j.code === 'conflict') { say(T.conflict); draft = null; past = []; load(); return; }
      say(j.error || ('error ' + j.status)); render();
    }).catch(function () { busy = false; say('d.idle did not answer. Reload the page and try again.'); render(); });
  }

  // a Buy press: one order key per press, the price the page showed (the server pays its own price or refuses)
  function buy(w) {
    if (busy) return;
    busy = true; say(''); render();
    var key = 'w' + Date.now().toString(36) + Math.random().toString(36).slice(2, 6);
    send('POST', '/api/loadout/words', { word: w.id, key: key, price: w.price }).then(function (j) {
      busy = false;
      if (j.ok) say(T.bought + w.label + '.'); else say(j.error || ('error ' + j.status));
      loadWords();
    }).catch(function () { busy = false; say('d.idle did not answer. Reload the page and try again.'); render(); });
  }

  function loadWords() {
    return fetch('/api/loadout/words', { cache: 'no-store' }).then(function (r) { return r.json(); }).then(function (j) {
      words = j && j.schema === 'watch.loadoutwords/1' ? j : null;
      if (view) render();
      if (toWords && words && words.words && words.words.length) { toWords = false; openAdvanced(); $('lowordsc').scrollIntoView(); }
    }).catch(function () { words = null; });
  }

  function load() {
    fetch('/api/loadout', { cache: 'no-store' }).then(function (r) { return r.json().then(function (j) { j.status = r.status; return j; }); }).then(function (j) {
      if (j.schema === 'watch.loadout/1') { view = j; if (!dirty()) render(); return; }
      $('lobar').hidden = true; $('lotools').hidden = true; $('lorule').hidden = true; $('loadvanced').hidden = true;
      var sm = $('losummary'); clear(sm);
      sm.appendChild(el('p', 'lo-line', j.code === 'not-ready' ? T.notReady : j.code === 'off' ? T.off : (j.error || T.off)));
      if (j.code === 'not-ready') setTimeout(load, 5000);
    }).then(function () { if (view) { $('lobar').hidden = false; $('lotools').hidden = false; $('lorule').hidden = false; loadWords(); } })
      .catch(function () { var sm = $('losummary'); clear(sm); sm.appendChild(el('p', 'lo-line', T.off)); });
  }

  // Advanced stays folded unless the address asks for it (?advanced=1, ?words=1) or the click flow frames the page
  function openAdvanced() { var d = $('loadvanced'); if (d) d.open = true; }
  if (/[?&](advanced=1|frame=1)/.test(location.search)) openAdvanced();
  if (window.dPlanBand && $('band')) window.dPlanBand.mount($('band'), { href: '/watch/points' });
  document.addEventListener('click', function () { if (tipFor) hideTip(); });
  document.addEventListener('keydown', function (e) { if (e.key === 'Escape') hideTip(); });
  load();
})();
