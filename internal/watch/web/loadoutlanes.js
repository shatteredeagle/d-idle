// The Loadout tab's lane layout (card loadoutlanes; wireframe v2, user 2026-11-29): the list as rows grouped by lane
// (Casts, Aura, Move). Each row has a drag grip (pointer events), Alt+Up/Down on the grip, up and down buttons and a
// remove button; a row moves only within its lane, so the order across lanes means nothing. Each row shows its
// condition words as chips (card loadoutchips): a chip, or "+ word", opens a picker of the words with their state;
// a word with an amount shows it in words, and choosing the amount is its own earned unlock (card loadoutamounts).
// loadout.js owns the list and the draft; this file only draws it and calls back. Text through textContent only; no
// inline style (CSP): the drag is shown with data attributes.
(function () {
  'use strict';
  var T = {
    plain: 'Plain attack',
    plainUse: 'always there, last',
    noRows: 'No rows in this lane.',
    notSupported: ': not supported yet.',
    lockedSkill: 'Press Make it mine to choose this slot yourself.',
    lockedWhen: 'Conditions can be unlocked later. For now this slot uses the default of its kind: ',
    sealed: 'Words can be learned. This one is not yours yet.',
    notActive: 'not active yet',
    inactive: 'Not active yet: your hero leaves this slot out until the word is.',
    always: '+ word (always applies)',
    addWord: '+ word',
    notEarned: 'Not yet earned',
    amountLocked: 'amount: not yet earned',
    onRow: 'On this row',
    addRow: 'Add to row',
    gold: ' gold'
  };
  var DEFAULT_LANES = [
    { id: 'cast', label: 'Casts', hint: 'the first that has something to do is cast' },
    { id: 'aura', label: 'Aura', hint: 'the first that applies is on' },
    { id: 'move', label: 'Move', hint: 'closes gaps on its own rules' }
  ];

  var openKey = '', drag = null, refs = {}, pending = '';

  function el(t, c, x) { var e = document.createElement(t); if (c) e.className = c; if (x !== undefined) e.textContent = x; return e; }
  function btn(label, fn, variant, aria) {
    var b = el('button', 'd-btn', label); b.type = 'button'; b.setAttribute('data-size', 'sm');
    if (variant) b.setAttribute('data-variant', variant);
    if (aria) b.setAttribute('aria-label', aria);
    b.addEventListener('click', fn); return b;
  }
  function gold(n) { return Number(n || 0).toLocaleString('en-US') + T.gold; }
  function laneOf(r) { return r.lane || 'cast'; }

  // indices (into the whole list) of the rows of one lane, in list order
  function laneIndices(rows, lane) {
    var a = [];
    rows.forEach(function (r, i) { if (laneOf(r) === lane) a.push(i); });
    return a;
  }
  // the list after a row moved to a position within its lane: the lane's rows are re-dealt into the same list indices
  function moveInLane(rows, i, to) {
    var lane = laneOf(rows[i]), idx = laneIndices(rows, lane), from = idx.indexOf(i);
    if (from < 0 || to < 0 || to >= idx.length || to === from) return null;
    var lr = idx.map(function (k) { return rows[k]; }), x = lr.splice(from, 1)[0];
    lr.splice(to, 0, x);
    var out = rows.slice();
    idx.forEach(function (k, p) { out[k] = lr[p]; });
    return { rows: out, index: idx[to] };
  }

  // go moves row i to a position in its lane and remembers where the focus follows it; false when nothing moves
  function go(ctx, i, to, focus) {
    var m = moveInLane(ctx.rows, i, to);
    if (!m) return false;
    pending = focus + ':' + m.index; ctx.act.moveTo(i, to); return true;
  }

  function wordOf(ctx, id) { var l = (ctx.words && ctx.words.words) || []; for (var i = 0; i < l.length; i++) if (l[i].id === id) return l[i]; return null; }
  // the amount of a word on a row, in words: the row's choice, else the word's default; '' for a word with no amount
  function amountWord(w, row) {
    if (!w || !w.n || !w.n.words || !w.n.words.length) return '';
    var n = row.amounts && row.amounts[w.id] ? row.amounts[w.id] : w.n.default, k = (w.n.choices || []).indexOf(n);
    return k >= 0 ? w.n.words[k] : '';
  }
  function amountsShown(ctx) { return ctx.amounts && ctx.amounts.open !== undefined; }

  function render(host, ctx) {
    while (host.firstChild) host.removeChild(host.firstChild);
    refs = {};
    var lanes = (ctx.view.lanes && ctx.view.lanes.length ? ctx.view.lanes : DEFAULT_LANES).slice();
    ctx.rows.forEach(function (r) { if (!lanes.some(function (l) { return l.id === laneOf(r); })) lanes.push({ id: laneOf(r), label: laneOf(r), hint: '' }); });
    lanes.forEach(function (l) { host.appendChild(lane(l, ctx)); });
    if (pending && refs[pending]) {
      var f = refs[pending], k = pending; pending = '';
      if (f.disabled && refs['grip:' + k.split(':')[1]]) f = refs['grip:' + k.split(':')[1]];
      if (f.focus) f.focus();
    }
  }

  function lane(l, ctx) {
    var sec = el('section', 'lo-lane'); sec.setAttribute('data-lane-box', l.id);
    var h = el('div', 'lo-lane-h', l.label); if (l.hint) h.appendChild(el('span', '', l.hint));
    sec.appendChild(h);
    var ul = el('ul', 'lo-rows'); ul.setAttribute('data-lane', l.id); ul.setAttribute('aria-label', l.label);
    var idx = laneIndices(ctx.rows, l.id);
    idx.forEach(function (i, p) { ul.appendChild(row(ctx.rows[i], i, p, idx.length, ctx)); });
    if (l.id === 'cast') {
      var fx = el('li', 'lo-slot lo-fixed'); fx.setAttribute('data-lane', 'cast'); fx.setAttribute('data-fixed', '1');
      fx.appendChild(el('span', 'lo-grip-gap')); fx.appendChild(el('span', 'lo-n', '-'));
      var nm = el('span', 'lo-nm'); nm.appendChild(el('span', 'lo-name', T.plain)); nm.appendChild(el('span', 'lo-use', T.plainUse));
      fx.appendChild(nm); ul.appendChild(fx);
    }
    if (!idx.length && l.id !== 'cast') ul.appendChild(el('li', 'lo-norows', T.noRows));
    (ctx.view.tray || []).filter(function (k) { return k.state === 'unsupported' && (k.lane || 'cast') === l.id; }).forEach(function (k) {
      var b = el('li', 'lo-norows', k.skill + T.notSupported); b.setAttribute('data-blocked', k.skill); ul.appendChild(b);
    });
    sec.appendChild(ul);
    return sec;
  }

  function row(r, i, pos, count, ctx) {
    var ed = ctx.editing, act = ctx.act;
    var li = el('li', 'lo-slot'); li.setAttribute('data-slot', String(i)); li.setAttribute('data-state', r.state); li.setAttribute('data-lane', laneOf(r));
    li.setAttribute('aria-label', 'Slot ' + (i + 1) + ': ' + r.skill + (r.label ? ', ' + r.label : '') + (r.state === 'not-learned' ? ', not learned' : r.state === 'unsupported' ? ', not supported yet' : ''));
    if (ctx.problems[i]) li.setAttribute('data-problem', '1');

    if (ed) {
      var grip = el('button', 'lo-grip', '⋮⋮'); grip.type = 'button'; grip.setAttribute('data-grip', String(i));
      grip.setAttribute('aria-label', 'Move ' + r.skill + ' (drag, or Alt with the arrow keys)');
      refs['grip:' + i] = grip;
      grip.addEventListener('keydown', function (e) {
        if (e.altKey && (e.key === 'ArrowUp' || e.key === 'ArrowDown')) {
          e.preventDefault(); go(ctx, i, pos + (e.key === 'ArrowUp' ? -1 : 1), 'grip');
        }
      });
      grip.addEventListener('pointerdown', function (e) {
        drag = { i: i, pos: pos, over: pos };
        try { grip.setPointerCapture(e.pointerId); } catch (x) { /* a synthetic event has no pointer */ }
        li.setAttribute('data-drag', '1'); if (e.preventDefault) e.preventDefault();
      });
      grip.addEventListener('pointermove', function (e) {
        if (!drag || drag.i !== i) return;
        var items = Array.prototype.slice.call(li.parentNode ? li.parentNode.children : []).filter(function (it) { return it.getAttribute('data-slot') !== null; });
        var over = -1;
        items.forEach(function (it, k) {
          it.removeAttribute('data-over');
          var b = it.getBoundingClientRect(); if (e.clientY >= b.top && e.clientY <= b.bottom) over = k;
        });
        if (over < 0 && items.length) over = e.clientY < items[0].getBoundingClientRect().top ? 0 : items.length - 1;
        if (over < 0) return;
        drag.over = over; items[over].setAttribute('data-over', '1');
      });
      grip.addEventListener('pointerup', function () {
        if (!drag || drag.i !== i) return;
        var d = drag; drag = null;
        if (!go(ctx, i, d.over, 'grip')) act.redraw();
      });
      grip.addEventListener('pointercancel', function () { drag = null; act.redraw(); });
      li.appendChild(grip);
    } else {
      li.appendChild(el('span', 'lo-grip-gap'));
    }

    li.appendChild(el('span', 'lo-n', String(pos + 1)));

    var nm = el('span', 'lo-nm');
    if (ed) {
      var pick = el('select', 'lo-pick lo-name'); pick.setAttribute('aria-label', 'Skill of slot ' + (i + 1));
      var have = ctx.slottable.slice();
      if (have.indexOf(r.skill) < 0) have.unshift(r.skill);
      have.forEach(function (k) { pick.appendChild(el('option', '', k)).value = k; });
      pick.value = r.skill;
      pick.addEventListener('change', function () { act.setSkill(i, pick.value); });
      nm.appendChild(pick);
    } else {
      var name = el('span', 'lo-name lo-locked', r.skill);
      ctx.tipped(name, ctx.view.editable ? T.lockedSkill : ctx.view.ceiling);
      nm.appendChild(name);
    }
    var use = r.label || '';
    if (r.state === 'not-learned') use += ' - not learned';
    if (r.state === 'unsupported') use += ' - not supported yet';
    nm.appendChild(el('span', 'lo-use', use));
    li.appendChild(nm);

    if (ed) {
      var ctl = el('span', 'lo-ctl');
      var up = btn('↑', function () { go(ctx, i, pos - 1, 'up'); }, 'ghost', 'Move ' + r.skill + ' up'); up.disabled = pos === 0; up.setAttribute('data-up', String(i)); refs['up:' + i] = up;
      var dn = btn('↓', function () { go(ctx, i, pos + 1, 'down'); }, 'ghost', 'Move ' + r.skill + ' down'); dn.disabled = pos === count - 1; dn.setAttribute('data-down', String(i)); refs['down:' + i] = dn;
      var x = btn('✕', function () { act.remove(i); }, 'ghost', 'Remove slot ' + (i + 1)); x.setAttribute('data-remove', String(i));
      ctl.appendChild(up); ctl.appendChild(dn); ctl.appendChild(x); li.appendChild(ctl);
    }

    li.appendChild(chips(r, i, ctx));
    if (ctx.problems[i]) { var pr = el('span', 'lo-tag', ctx.problems[i]); pr.setAttribute('data-sev', 'bad'); li.appendChild(pr); }
    if (ed && r.state !== 'unsupported' && openKey === r.skill) li.appendChild(picker(r, i, ctx));
    return li;
  }

  // the condition words of a row: sealed words of a shipped example (greyed), a locked default, the player's own chips
  function chips(r, i, ctx) {
    var box = el('span', 'lo-chips'), ed = ctx.editing;
    if (r.sealed && r.sealed.length) {
      r.sealed.forEach(function (w) {
        var m = (ctx.view.sealed && ctx.view.sealed[w]) ? ctx.view.sealed[w] + '. ' : '';
        box.appendChild(ctx.tipped(el('span', 'lo-word', w), m + T.sealed));
      });
    } else if (r.when && !(r.words && r.words.length)) {
      box.appendChild(ctx.tipped(el('span', 'lo-locked', r.when), T.lockedWhen + r.when + '.'));
    }
    if (r.state === 'unsupported') return box;
    var toggle = function () { openKey = openKey === r.skill ? '' : r.skill; ctx.act.redraw(); };
    (r.words || []).forEach(function (id) {
      var w = wordOf(ctx, id), on = !!(w && w.active), amt = amountWord(w, r);
      var c = el('span', 'lo-myword'); c.setAttribute('data-word', id);
      var label = (w ? w.label : id) + (amt && amountsShown(ctx) ? ': ' + amt : '') + (on ? '' : ' · ' + T.notActive);
      var chip;
      if (ed) {
        chip = el('button', 'lo-chip-btn', label); chip.type = 'button'; chip.setAttribute('aria-label', 'Edit the word ' + id + ' of slot ' + (i + 1));
        chip.setAttribute('aria-expanded', String(openKey === r.skill)); chip.addEventListener('click', toggle);
        refs['chip:' + i + ':' + id] = chip;
      } else {
        chip = ctx.tipped(el('span', '', label), (w ? w.meaning : '') + (on ? '' : ' ' + T.inactive));
      }
      c.appendChild(chip);
      if (ed) {
        var x = btn('✕', function () { ctx.act.removeWord(i, id); }, 'ghost', 'Remove the word ' + id + ' from slot ' + (i + 1));
        x.setAttribute('data-removeword', id); c.appendChild(x);
      }
      box.appendChild(c);
    });
    if (ed) {
      var add = el('button', 'lo-chip-btn lo-chip-add', (r.words && r.words.length) ? T.addWord : T.always);
      add.type = 'button'; add.setAttribute('data-addw', String(i)); add.setAttribute('aria-label', 'Add a word to slot ' + (i + 1));
      add.setAttribute('aria-expanded', String(openKey === r.skill)); add.addEventListener('click', toggle);
      refs['add:' + i] = add;
      box.appendChild(add);
    }
    return box;
  }

  // the picker: every word that fits the row with its state. Owned: add or remove, with an amount choice when the
  // word has one and the amounts are earned. Revealed: Learn with its price. Not yet earned: the earned caption.
  function picker(r, i, ctx) {
    var p = el('div', 'lo-picker'); p.setAttribute('data-picker', String(i)); p.setAttribute('role', 'group'); p.setAttribute('aria-label', 'Words for slot ' + (i + 1));
    p.addEventListener('keydown', function (e) { if (e.key === 'Escape') { e.stopPropagation(); openKey = ''; pending = 'add:' + i; ctx.act.redraw(); } });
    var list = ((ctx.words && ctx.words.words) || []).filter(function (w) {
      return w.state === 'hidden' || (w.fits || []).indexOf(r.label) >= 0 || (r.words || []).indexOf(w.id) >= 0;
    });
    if (!list.length) p.appendChild(el('p', 'd-hint', 'No words fit this slot yet.'));
    list.forEach(function (w) {
      var on = (r.words || []).indexOf(w.id) >= 0, o = el('div', 'lo-wopt'); o.setAttribute('data-word', w.id); o.setAttribute('data-state', w.state);
      o.appendChild(el('span', 'lo-word-name' + (w.state === 'owned' ? '' : ' lo-locked'), w.label));
      o.appendChild(el('span', 'lo-word-mean', w.meaning));
      if (w.state === 'owned') {
        var t = btn(on ? T.onRow : T.addRow, function () { pending = 'toggle:' + i + ':' + w.id; if (on) ctx.act.removeWord(i, w.id); else ctx.act.addWord(i, w.id); }, undefined, (on ? 'Take ' : 'Add ') + w.label + (on ? ' off slot ' : ' to slot ') + (i + 1));
        t.setAttribute('data-toggle', w.id); t.setAttribute('aria-pressed', String(on)); refs['toggle:' + i + ':' + w.id] = t; o.appendChild(t);
        if (on && w.n && w.n.words && amountsShown(ctx)) o.appendChild(amountChoice(r, i, w, ctx));
      } else if (w.state === 'hidden') {
        o.appendChild(el('span', 'lo-tag', T.notEarned));
        if (w.how) o.appendChild(el('span', 'lo-cap', w.how));
      } else {
        o.appendChild(el('span', 'lo-price', gold(w.price)));
        var b = btn('Learn', function () { ctx.act.buy(w); }, 'primary', 'Learn ' + w.label + ' for ' + gold(w.price));
        b.setAttribute('data-learn', w.id); b.disabled = !w.ok; o.appendChild(b);
        if (!w.ok && w.why) { var why = el('span', 'lo-tag', w.why); why.setAttribute('data-sev', 'warn'); o.appendChild(why); }
      }
      p.appendChild(o);
    });
    var done = btn('Done', function () { openKey = ''; pending = 'add:' + i; ctx.act.redraw(); }, 'ghost'); done.setAttribute('data-done', '1');
    p.appendChild(done);
    return p;
  }

  // the amount of a word, a select of words. Locked: the select is disabled at the default and says how it is earned.
  function amountChoice(r, i, w, ctx) {
    var box = el('span', 'lo-amount'), open = ctx.amounts.open === true;
    var s = el('select', 'lo-pick'); s.setAttribute('aria-label', 'Amount for ' + w.label + ' on slot ' + (i + 1)); s.setAttribute('data-amount', w.id);
    w.n.words.forEach(function (lbl, k) { s.appendChild(el('option', '', lbl)).value = String(w.n.choices[k]); });
    s.value = String(r.amounts && r.amounts[w.id] ? r.amounts[w.id] : w.n.default);
    if (!open) s.disabled = true;
    s.addEventListener('change', function () { pending = 'amount:' + i + ':' + w.id; ctx.act.setAmount(i, w.id, Number(s.value)); });
    refs['amount:' + i + ':' + w.id] = s;
    box.appendChild(s);
    if (!open) {
      var c = el('span', 'lo-tag', T.amountLocked); c.setAttribute('data-lockcap', 'amounts'); box.appendChild(c);
      if (ctx.amounts.teaser) { var h = el('span', 'd-hint', ctx.amounts.teaser); h.setAttribute('data-teaser', 'amounts'); box.appendChild(h); }
    }
    return box;
  }

  window.dLoadoutLanes = {
    render: render, laneIndices: laneIndices, moveInLane: moveInLane, amountWord: amountWord,
    focus: function (key) { pending = key; },
    close: function () { openKey = ''; }
  };
})();
