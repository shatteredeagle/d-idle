// Loadout tab (card loadouteditor; design docs/design/combat-loadout-2026-11-28.md section 5): the hero's skill bar from
// GET /api/loadout. Following a preset the bar is read-only and the editable parts are greyed with a dotted underline;
// "Make it mine" copies it into a draft the player orders (drag, Alt+arrow keys, the arrow buttons), Save sends
// PUT /api/loadout with the revision it was loaded at, Undo steps the draft back or, with no draft, restores the save
// before (POST /api/loadout/undo). No game-knowledge hint is shown: only "not learned", "not supported yet", "passive"
// and the notes of the compiled list. Text through textContent only; the only style write is the tooltip transform (CSSOM).
(function () {
  'use strict';
  var $ = function (id) { return document.getElementById(id); };
  var base = null, view = null, draft = null, past = [], busy = false, problems = {}, dragFrom = -1, copied = false, words = null, toWords = /[?&]words=1/.test(location.search);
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
    return { skill: name, lane: s ? s.lane : '', label: s ? s.label : '', when: s ? s.when : '', state: s ? 'usable' : 'not-learned', words: [] };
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
    if (!draft) draft = (view.slots || []).map(function (r) { return { skill: r.skill, lane: r.lane, label: r.label, when: r.when, state: r.state, words: (r.words || []).slice() }; });
    fn(); problems = {}; render();
  }
  function move(i, d) {
    var j = i + d; if (j < 0 || j >= slots().length) return;
    edit(function () { var x = draft.splice(i, 1)[0]; draft.splice(j, 0, x); });
    var tiles = $('lobar').querySelectorAll('[data-slot]'); if (tiles[j]) tiles[j].focus();
    $('lonotes').setAttribute('data-moved', String(j + 1));
  }

  // ---- render ----
  function render() {
    hideTip();
    var v = view;
    $('lometa').textContent = [v.hero, v.class, v.level ? 'level ' + v.level : ''].filter(Boolean).join(' - ');
    var cur = (v.presets || []).filter(function (p) { return p.follow === v.follow; })[0];
    $('lofollow').textContent = dirty() ? 'Your own list (draft)' : v.follow === '' ? 'Your own list' : 'Following: ' + (cur ? cur.label : v.follow);
    $('loceiling').hidden = !v.ceiling; $('loceiling').textContent = v.ceiling || '';
    $('loproblem').hidden = !v.problem; $('loproblem').textContent = v.problem || '';
    tools(); bar(); notes(); tray(); saveLine(); wordsCard();
    $('losurv').textContent = v.survival || '';
    listeners.forEach(function (f) { try { f(); } catch (e) {} });
  }

  // ---- the panels' view of the list (loadoutpanels.js): the list as edited, the saved one, and Apply on the draft ----
  var listeners = [];
  function fileOf(rows) {
    return { schema: 'didle.loadout/1', class: view.class, follow: '', slots: rows.map(function (r) {
      var s = { skill: r.skill }; if (r.words && r.words.length) s.when = r.words.map(function (w) { return { word: w }; }); return s;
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
    apply: applyEdit, on: function (f) { listeners.push(f); }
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
      var a = btn('Auto', function () { follow('auto'); }); a.id = 'loauto'; a.setAttribute('aria-pressed', String(!dirty() && view.follow === 'auto')); a.disabled = busy; t.appendChild(a);
    }
    if (editable && following() && !dirty()) { var m = btn('Make it mine', makeMine, 'primary'); m.id = 'lomine'; m.disabled = busy; t.appendChild(m); }
    if (editable && (view.follow === '' || dirty())) { var b = btn('Back to the example', function () { follow('example'); }, 'ghost'); b.id = 'loback'; b.disabled = busy; t.appendChild(b); }
    var canUndo = dirty() ? past.length > 0 : view.canUndo;
    var u = btn(dirty() ? 'Undo change' : 'Undo last save', undo, 'ghost'); u.id = 'loundo'; u.disabled = busy || !canUndo; t.appendChild(u);
  }

  function bar() {
    var b = $('lobar'); clear(b);
    var ed = editing(), s = slots();
    b.setAttribute('data-mode', ed ? 'edit' : 'read');
    s.forEach(function (r, i) { b.appendChild(tile(r, i, ed, s.length)); });
    var last = el('li', 'lo-slot lo-fixed'); last.setAttribute('data-lane', 'cast');
    last.appendChild(el('span', 'lo-n', '-')); last.appendChild(el('span', 'lo-name', 'Plain attack'));
    last.appendChild(el('span', 'lo-use', 'always there, last'));
    b.appendChild(last);
    if (ed && s.length < 16) {
      var add = el('li', 'lo-slot lo-add'), pick = el('select', 'lo-pick'); pick.id = 'loadd'; pick.setAttribute('aria-label', 'Add a slot');
      pick.appendChild(el('option', '', '+ Add a skill')).value = '';
      slottable().forEach(function (k) { pick.appendChild(el('option', '', k.skill)).value = k.skill; });
      (view.tray || []).filter(function (k) { return k.state === 'unsupported'; }).forEach(function (k) {
        var o = pick.appendChild(el('option', '', k.skill + ' - not supported yet')); o.value = k.skill; o.disabled = true;
      });
      pick.addEventListener('change', function () { if (pick.value) { var n = pick.value; edit(function () { draft.push(rowFor(n)); }); } });
      add.appendChild(pick); b.appendChild(add);
    }
  }

  function tile(r, i, editing, n) {
    var li = el('li', 'lo-slot'); li.setAttribute('data-slot', String(i)); li.setAttribute('data-state', r.state); li.setAttribute('data-lane', r.lane || '');
    li.setAttribute('aria-label', 'Slot ' + (i + 1) + ': ' + r.skill + (r.label ? ', ' + r.label : '') + (r.state === 'not-learned' ? ', not learned' : r.state === 'unsupported' ? ', not supported yet' : ''));
    if (problems[i]) li.setAttribute('data-problem', '1');
    li.appendChild(el('span', 'lo-n', String(i + 1)));
    if (editing) {
      li.tabIndex = 0; li.draggable = true;
      var pick = el('select', 'lo-pick lo-name'); pick.setAttribute('aria-label', 'Skill of slot ' + (i + 1));
      var have = slottable().map(function (k) { return k.skill; });
      if (have.indexOf(r.skill) < 0) have.unshift(r.skill);
      have.forEach(function (k) { pick.appendChild(el('option', '', k)).value = k; });
      pick.value = r.skill;
      pick.addEventListener('change', function () { var nm = pick.value; edit(function () { draft[i] = rowFor(nm); }); });
      li.appendChild(pick);
      li.addEventListener('keydown', function (e) {
        if (e.target !== li) return;
        if ((e.altKey || e.ctrlKey) && (e.key === 'ArrowLeft' || e.key === 'ArrowUp')) { e.preventDefault(); move(i, -1); }
        else if ((e.altKey || e.ctrlKey) && (e.key === 'ArrowRight' || e.key === 'ArrowDown')) { e.preventDefault(); move(i, 1); }
        else if (e.key === 'Delete' || e.key === 'Backspace') { e.preventDefault(); edit(function () { draft.splice(i, 1); }); }
      });
      li.addEventListener('dragstart', function (e) { dragFrom = i; li.setAttribute('data-drag', '1'); if (e.dataTransfer) { e.dataTransfer.effectAllowed = 'move'; e.dataTransfer.setData('text/plain', String(i)); } });
      li.addEventListener('dragend', function () { dragFrom = -1; li.removeAttribute('data-drag'); });
      li.addEventListener('dragover', function (e) { if (dragFrom >= 0) { e.preventDefault(); li.setAttribute('data-over', '1'); } });
      li.addEventListener('dragleave', function () { li.removeAttribute('data-over'); });
      li.addEventListener('drop', function (e) { e.preventDefault(); var from = dragFrom; dragFrom = -1; if (from >= 0 && from !== i) move(from, i - from); });
    } else {
      var name = el('span', 'lo-name lo-locked', r.skill);
      tipped(name, view.editable ? T.lockedSkill : view.ceiling);
      li.appendChild(name);
    }
    var lane = r.lane && r.lane !== 'cast' ? laneLabel(r.lane) : '';
    li.appendChild(el('span', 'lo-use', (r.label || '') + (lane && lane !== r.label ? ' · ' + lane : '')));
    var when = el('span', 'lo-when');
    if (r.sealed && r.sealed.length) {
      r.sealed.forEach(function (w) {
        var m = (view.sealed && view.sealed[w]) ? view.sealed[w] + '. ' : '';
        when.appendChild(tipped(el('span', 'lo-word', w), m + T.sealed));
      });
    } else if (r.when) {
      when.appendChild(tipped(el('span', 'lo-locked', r.when), T.lockedWhen + r.when + '.'));
    }
    if (r.state !== 'unsupported') slotWords(when, r, i, editing);
    li.appendChild(when);
    if (r.state === 'not-learned') li.appendChild(el('span', 'lo-tag', 'not learned'));
    if (r.state === 'unsupported') li.appendChild(el('span', 'lo-tag', 'not supported yet'));
    if (problems[i]) li.appendChild(el('span', 'lo-tag', problems[i])).setAttribute('data-sev', 'bad');
    if (editing) {
      var ctl = el('span', 'lo-ctl');
      var l = btn('◀', function () { move(i, -1); }, 'ghost'); l.setAttribute('aria-label', 'Move slot ' + (i + 1) + ' left'); l.disabled = i === 0;
      var rr = btn('▶', function () { move(i, 1); }, 'ghost'); rr.setAttribute('aria-label', 'Move slot ' + (i + 1) + ' right'); rr.disabled = i === n - 1;
      var x = btn('✕', function () { edit(function () { draft.splice(i, 1); }); }, 'ghost'); x.setAttribute('aria-label', 'Remove slot ' + (i + 1));
      ctl.appendChild(l); ctl.appendChild(rr); ctl.appendChild(x); li.appendChild(ctl);
    }
    return li;
  }

  // the words of an own slot: chips (marked "not active yet" only for a word the hero's play does not read), and in a
  // draft a picker with the hero's revealed words that fit the slot (owned: selectable; not bought: a locked entry with
  // its price, bought in the Words card)
  function slotWords(when, r, i, editing) {
    (r.words || []).forEach(function (id, k) {
      var w = wordOf(id), c = el('span', 'lo-myword'); c.setAttribute('data-word', id);
      var on = !!(w && w.active);
      c.appendChild(tipped(el('span', '', (w ? w.label : id) + (on ? '' : ' · ' + T.notActive)), (w ? w.meaning : '') + (on ? '' : ' ' + T.inactive)));
      if (editing) { var x = btn('✕', function () { edit(function () { draft[i].words.splice(k, 1); }); }, 'ghost'); x.setAttribute('aria-label', 'Remove the word ' + id + ' from slot ' + (i + 1)); c.appendChild(x); }
      when.appendChild(c);
    });
    var fit = ((words && words.words) || []).filter(function (w) { return (w.state === 'hidden' || (w.fits || []).indexOf(r.label) >= 0) && (r.words || []).indexOf(w.id) < 0; });
    if (!editing || !fit.length) return;
    var p = el('select', 'lo-pick lo-wordpick'); p.setAttribute('aria-label', 'Add a word to slot ' + (i + 1));
    p.appendChild(el('option', '', '+ word')).value = '';
    fit.forEach(function (w) {
      var o = p.appendChild(el('option', '', w.state === 'owned' ? w.label + (w.active ? '' : ' (' + T.notActive + ')') : w.state === 'hidden' ? w.label + ': ' + T.notEarned : w.label + ': ' + w.meaning + ' ' + gold(w.price)));
      o.value = w.id; o.disabled = w.state !== 'owned'; o.title = w.meaning;
    });
    p.addEventListener('change', function () { var id = p.value; if (id) edit(function () { draft[i].words.push(id); }); });
    when.appendChild(p);
  }

  function wordsCard() {
    var list = (words && words.words) || [], u = $('lowords'); clear(u);
    $('lowordsc').hidden = !list.some(function (w) { return w.state !== 'hidden'; });
    $('lowordsmeta').textContent = words && words.stash ? 'stash ' + gold(words.stash) : '';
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
        li.appendChild(el('span', 'lo-price', gold(w.price)));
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
    var first = $('lobar').querySelector('[data-slot]'); if (first) first.focus();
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
    }).catch(function () { busy = false; say('The answer route is not reachable.'); render(); });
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
    }).catch(function () { busy = false; say('The answer route is not reachable.'); render(); });
  }

  function loadWords() {
    return fetch('/api/loadout/words', { cache: 'no-store' }).then(function (r) { return r.json(); }).then(function (j) {
      words = j && j.schema === 'watch.loadoutwords/1' ? j : null;
      if (view) render();
      if (toWords && words && words.words && words.words.length) { toWords = false; $('lowordsc').scrollIntoView(); }
    }).catch(function () { words = null; });
  }

  function load() {
    fetch('/api/loadout', { cache: 'no-store' }).then(function (r) { return r.json().then(function (j) { j.status = r.status; return j; }); }).then(function (j) {
      if (j.schema === 'watch.loadout/1') { view = j; if (!dirty()) render(); return; }
      $('lobar').hidden = true; $('lotools').hidden = true; $('lorule').hidden = true;
      $('lofollow').textContent = j.code === 'not-ready' ? T.notReady : j.code === 'off' ? T.off : (j.error || T.off);
      if (j.code === 'not-ready') setTimeout(load, 5000);
    }).then(function () { if (view) { $('lobar').hidden = false; $('lotools').hidden = false; $('lorule').hidden = false; loadWords(); } })
      .catch(function () { $('lofollow').textContent = T.off; });
  }

  document.addEventListener('click', function () { if (tipFor) hideTip(); });
  document.addEventListener('keydown', function (e) { if (e.key === 'Escape') hideTip(); });
  load();
})();
