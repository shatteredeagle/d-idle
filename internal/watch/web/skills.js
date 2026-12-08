// Skills page, the Tree tab (docs/skilltrees.md; card uitreeplan, build pages redesign 2026-12-08): the hero's class skill trees from
// GET /api/skills drawn with the plan: the plan band (web/planband.js, loaded, not copied) on top, a mark on every skill the plan's
// road reaches (done, next, later) from the road of GET /api/hero/build, the next point highlighted, one tree at a time on a phone
// (tabs, the plan's main tree first), and one plain line about who spends the points. Read only unless the player turned
// Auto-spend off and the allocate flag is on. Text through textContent
// only; the only inline style writes are the tooltip transform (CSSOM, allowed under style-src 'self'); tile placement is
// by class names. Icons are the user's own game art decoded at request time (/watch/art/skill-<class>-<cel>.png, see
// docs/paperdoll-art-build.md); a missing icon leaves a text tile. The tooltip is one element, refilled on hover or focus.
(function () {
  'use strict';
  var $ = function (id) { return document.getElementById(id); };
  var view = null, road = null, sig = '', roadSig = '', tip = null, openId = null, kindSel = 'all', planSel = 'plan', treeSel = 0, confirmId = 0, plan = noPlan();
  // Skill kinds (n.kind from skills.txt flags, internal/skilltree KindOf): label, glyph, one-line explanation. A node with
  // no known kind gets no badge and is counted only under All.
  var KINDS = [
    { k: 'active', label: 'Active', glyph: '\u25B6', note: 'cast or used by the hero' },
    { k: 'aura', label: 'Aura', glyph: '\u25CE', note: 'switched on once, stays on' },
    { k: 'passive', label: 'Passive', glyph: '\u25C6', note: 'always on, nothing to cast' }
  ];
  function kindInfo(k) { for (var i = 0; i < KINDS.length; i++) if (KINDS[i].k === k) return KINDS[i]; return null; }
  try { var saved = localStorage.getItem('sk.kind'); if (saved === 'all' || kindInfo(saved)) kindSel = saved; } catch (e) { /* storage blocked */ }
  try { if (localStorage.getItem('sk.plan') === 'all') planSel = 'all'; } catch (e) { /* storage blocked */ }

  // The plan, from the road (internal/points/road.go: rows of "Skill +N" with a state, and the next point). Skills are matched by
  // name: the road speaks in words. goal = points the plan puts in a skill over all its rows; first = character level of its first
  // row that is not done; next = skills of the next point.
  function noPlan() { return { has: false, goal: {}, first: {}, next: {}, nextLvl: 0 }; }
  function skillWord(s) { var m = /^(.*) \+(\d+)$/.exec(s); return m ? { name: m[1], pts: +m[2] } : { name: s, pts: 1 }; }
  function planOf(r) {
    var p = noPlan();
    if (!r || !r.road || !r.road.length) return p;
    r.road.forEach(function (row) {
      (row.skills || []).forEach(function (t) {
        var w = skillWord(t);
        p.goal[w.name] = (p.goal[w.name] || 0) + w.pts; p.has = true;
        if (row.state !== 'done' && p.first[w.name] === undefined) p.first[w.name] = row.clvl;
      });
    });
    if (r.next) { p.nextLvl = r.next.clvl; (r.next.skills || []).forEach(function (t) { p.next[skillWord(t).name] = true; }); }
    return p;
  }
  // mark: the plan's word for one skill, or null (no plan). Next wins, then done, then later; a skill off the plan is quiet.
  function markOf(n) {
    if (!plan.has) return null;
    var g = plan.goal[n.name];
    if (g === undefined) return { k: 'off', goal: 0 };
    if (plan.next[n.name]) return { k: 'next', goal: g, text: 'Next' };
    if (n.base >= g) return { k: 'done', goal: g, text: 'Done' };
    return { k: 'later', goal: g, text: 'Later' };
  }
  // spending by hand exists only when Auto-spend is off and the allocate flag is on; with Auto-spend on the bot spends.
  function autoOn() { return !!(road && road.autoSpend && road.autoSpend.on); }
  function handSpend(v) { return !!(v && v.allocate) && !autoOn(); }

  function el(t, c, x) { var e = document.createElement(t); if (c) e.className = c; if (x !== undefined) e.textContent = x; return e; }
  function clear(n) { while (n.firstChild) n.removeChild(n.firstChild); }
  function say(t) { var m = $('msg'); m.textContent = t || ''; m.hidden = !t; }
  function pct(v, of) { return (Math.round(v / of * 10000) / 100) + '%'; }
  function num(x) { return Math.round(x * 100) / 100; }
  function abbr(n) { return n.split(/\s+/).map(function (w) { return w.charAt(0); }).join('').slice(0, 3).toUpperCase(); }

  // lines returns [{k, t}] for one node: the same facts the page tiles show plus what the tables give.
  function lines(n) {
    var L = [], add = function (k, t) { if (t) L.push({ k: k, t: t }); };
    add('desc', n.short);
    add('desc', n.long && n.long !== n.short ? n.long : '');
    var ki = kindInfo(n.kind); add('type', ki ? ki.label + ': ' + ki.note : '');
    add('req', 'Required level: ' + n.reqLevel);
    (n.prereqs || []).forEach(function (p) { add(p.have ? 'req' : 'bad', 'Requires: ' + p.name + (p.have ? '' : ' (not learned)')); });
    var cur = 'Skill level: ' + n.base + (n.bonus ? ' (+' + n.bonus + ' from items, level ' + n.level + ')' : '') + ' of ' + n.maxLevel;
    add(n.base || n.bonus ? 'good' : 'dim', cur);
    if (n.manaNow !== undefined) add('base', 'Mana cost now: ' + num(n.manaNow));
    if (n.manaNext !== undefined) add('base', 'Mana cost at level ' + (n.level + 1) + ': ' + num(n.manaNext));
    if (n.synergy && n.synergy.length) add('dim', 'Synergies: ' + n.synergy.join(', '));
    if (!n.canAdd && n.why && n.base === 0) add('bad', 'Cannot learn yet: ' + n.why);
    var m = markOf(n);
    if (m && m.k === 'off') add('dim', 'Not on your plan.');
    else if (m) {
      add('plan', 'Your plan takes it to level ' + m.goal + ' (now ' + n.base + ').');
      if (m.k === 'next') add('plan', 'The plan puts the next point here at level ' + plan.nextLvl + '.');
      else if (m.k === 'later' && plan.first[n.name] !== undefined) add('plan', 'The plan puts its next point here at level ' + plan.first[n.name] + '.');
      else if (m.k === 'done') add('plan', 'The plan is done with it.');
    }
    return L;
  }

  function tipEl() {
    if (tip) return tip;
    tip = el('div', 'inv-tip sk-tip'); tip.id = 'sk-tip'; tip.setAttribute('role', 'tooltip'); tip.hidden = true;
    document.body.appendChild(tip);
    return tip;
  }
  function showTip(tile, n) {
    var t = tipEl();
    clear(t);
    t.appendChild(el('div', 'tip-name q-normal', n.name));
    lines(n).forEach(function (l) { t.appendChild(el('div', 'tip-line', l.t)).setAttribute('data-k', l.k); });
    t.hidden = false; openId = n.id;
    tile.setAttribute('aria-describedby', 'sk-tip');
    var r = tile.getBoundingClientRect(), w = t.offsetWidth, h = t.offsetHeight, vw = document.documentElement.clientWidth, vh = window.innerHeight, m = 8;
    var x = r.right + m; if (x + w > vw - m) x = r.left - m - w; if (x < m) { x = Math.max(m, Math.min(vw - w - m, r.left)); }
    var y = Math.max(m, Math.min(vh - h - m, r.top));
    if (x < r.right && x + w > r.left) y = r.bottom + m + h < vh ? r.bottom + m : Math.max(m, r.top - m - h); // overlaps the tile: below or above
    t.style.transform = 'translate(' + Math.round(x) + 'px,' + Math.round(y) + 'px)';
  }
  function hideTip() {
    if (tip) tip.hidden = true;
    openId = null;
    var d = document.querySelectorAll('[aria-describedby="sk-tip"]');
    for (var i = 0; i < d.length; i++) d[i].removeAttribute('aria-describedby');
  }

  function tile(n, allocOn, tr) {
    var d = el('div', 'sk-tile');
    d.style.setProperty('--l', pct(n.x, tr.w)); d.style.setProperty('--t', pct(n.y, tr.h)); d.style.setProperty('--w', pct(n.w, tr.w));
    d.tabIndex = 0; d.setAttribute('role', 'group'); d.setAttribute('data-state', n.state); d.setAttribute('data-id', n.id);
    var mk = markOf(n), lockLv = n.state === 'locked' && n.reqLevel > (view ? view.level : 0) ? 'Level ' + n.reqLevel : '';
    d.setAttribute('aria-label', n.name + ', level ' + n.base + (n.bonus ? ' plus ' + n.bonus : '') + ' of ' + n.maxLevel + (kindInfo(n.kind) ? ', ' + kindInfo(n.kind).label.toLowerCase() : '') + (n.state === 'locked' ? ', locked' + (lockLv ? ', needs ' + lockLv.toLowerCase() : '') : '') +
      (mk ? (mk.k === 'off' ? ', not on your plan' : mk.k === 'next' ? ', the plan\'s next point goes here' : ', on your plan, ' + mk.k + ', goal ' + mk.goal) : ''));
    if (mk) d.setAttribute('data-plan', mk.k);
    if (allocOn && n.canAdd) d.setAttribute('data-act', '1');
    var ab = el('span', 'sk-ab', n.icon ? '' : abbr(n.name));
    if (n.icon) {
      var img = new Image(); img.alt = ''; img.decoding = 'async'; img.loading = 'lazy'; img.src = '/watch/art/' + n.icon + '.png';
      img.addEventListener('error', function () { img.remove(); ab.textContent = abbr(n.name); });
      d.appendChild(img);
    }
    d.appendChild(ab);
    var ki = kindInfo(n.kind);
    if (ki) {
      d.setAttribute('data-kind', ki.k);
      var b = el('span', 'sk-kind'); b.setAttribute('data-kind', ki.k);
      var g = el('span', 'sk-kg', ki.glyph); g.setAttribute('aria-hidden', 'true');
      b.appendChild(g); b.appendChild(el('span', 'sk-kt', ki.label));
      d.appendChild(b);
    }
    var cnt = n.bonus ? n.base + '+' + n.bonus : String(n.base);
    if (mk && mk.k !== 'off') d.appendChild(el('span', 'sk-lv', cnt + ' of ' + mk.goal));
    else if (n.level > 0) d.appendChild(el('span', 'sk-lv', cnt));
    var word = mk && mk.k === 'next' ? 'Next' : lockLv || (mk && mk.k !== 'off' ? mk.text : '');
    if (word) { var pm = el('span', 'sk-pm', word); pm.setAttribute('data-k', mk && mk.k === 'next' ? 'next' : lockLv ? 'lock' : mk.k); d.appendChild(pm); }
    d.addEventListener('mouseenter', function () { showTip(d, n); });
    d.addEventListener('mouseleave', hideTip);
    d.addEventListener('focus', function () { showTip(d, n); });
    d.addEventListener('blur', hideTip);
    d.addEventListener('click', function (e) {
      if (d.getAttribute('data-act') === '1') { allocate(n.id, confirmId === n.id); return; }
      if (e.pointerType === 'touch' || e.pointerType === 'pen') { if (openId === n.id) hideTip(); else showTip(d, n); }
    });
    return d;
  }

  // The allocation control spends one point through POST /api/hero/points/skill (docs/points.md). A skill the hero cannot
  // use yet that is an attack asks once: the reply says needsConfirm and the page asks the player before it sends confirm.
  function allocate(id, confirm) {
    fetch('/api/config', { cache: 'no-store' }).then(function (r) { return r.json(); }).then(function (c) {
      var u = c.answerBase ? c.answerBase : location.protocol + '//' + location.hostname + ':' + c.answerPort;
      return fetch(u + '/api/hero/points/skill', { method: 'POST', credentials: 'include', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ skill: id, confirm: !!confirm }) });
    }).then(function (r) {
      return r.json().then(function (j) {
        if (j.needsConfirm && !confirm) { confirmId = id; say(j.reason + ' Press the skill again to spend the point there anyway.'); return; }
        if (!r.ok) throw new Error(j.reason || j.error || ('error ' + r.status));
        confirmId = 0; say(''); load(true);
      });
    }).catch(function (e) { say(e.message); });
  }

  var SVGNS = 'http://www.w3.org/2000/svg';
  // arrows draws the prerequisite lines from the numbers the server sent (edge midpoints of the two tiles, grid units).
  // One SVG with the board's own viewBox, stretched to the board like the tiles are: nothing is measured, so the first
  // paint is final and a resize or a late image changes nothing.
  function arrows(tree) {
    var svg = document.createElementNS(SVGNS, 'svg');
    svg.setAttribute('class', 'sk-arrows'); svg.setAttribute('aria-hidden', 'true');
    svg.setAttribute('viewBox', '0 0 ' + tree.w + ' ' + tree.h); svg.setAttribute('preserveAspectRatio', 'none');
    (tree.links || []).forEach(function (l) {
      var have = l.have ? '1' : '0', ln = document.createElementNS(SVGNS, 'line');
      ['x1', 'y1', 'x2', 'y2'].forEach(function (k) { ln.setAttribute(k, l[k]); });
      ln.setAttribute('data-have', have); ln.setAttribute('data-from', l.from); ln.setAttribute('data-to', l.to);
      svg.appendChild(ln);
      var hd = document.createElementNS(SVGNS, 'polygon'), dx = l.x2 - l.x1, dy = l.y2 - l.y1, len = Math.sqrt(dx * dx + dy * dy) || 1;
      var ux = dx / len, uy = dy / len, bx = l.x2 - ux * 9, by = l.y2 - uy * 9;
      var r2 = function (v) { return Math.round(v * 100) / 100; };
      hd.setAttribute('points', r2(l.x2) + ',' + r2(l.y2) + ' ' + r2(bx - uy * 4.5) + ',' + r2(by + ux * 4.5) + ' ' + r2(bx + uy * 4.5) + ',' + r2(by - ux * 4.5));
      hd.setAttribute('data-have', have);
      svg.appendChild(hd);
    });
    return svg;
  }

  function chip(label, count, pressed, attr, onClick) {
    var c = el('button', 'd-chip sk-chip'); c.type = 'button'; c.setAttribute('data-kind', attr);
    c.setAttribute('aria-pressed', pressed ? 'true' : 'false');
    c.appendChild(el('span', '', label)); c.appendChild(el('b', '', String(count)));
    c.addEventListener('click', onClick);
    return c;
  }
  // kindBar draws the filter chips with their counts (All first); the counts cover every tree of the hero.
  function kindBar(v) {
    var bar = $('kindbar'); if (!bar) return;
    clear(bar);
    var counts = { all: 0 };
    KINDS.forEach(function (x) { counts[x.k] = 0; });
    (v.trees || []).forEach(function (tr) { tr.nodes.forEach(function (n) { counts.all++; if (kindInfo(n.kind)) counts[n.kind]++; }); });
    [{ k: 'all', label: 'All' }].concat(KINDS).forEach(function (x) {
      bar.appendChild(chip(x.label, counts[x.k], kindSel === x.k, x.k, function () {
        kindSel = x.k;
        try { localStorage.setItem('sk.kind', kindSel); } catch (e) { /* storage blocked */ }
        render(view);
      }));
    });
  }
  // planBar: "On my plan" (default for a plan hero) and "All". Skills off the plan stay visible but quiet; no plan, no bar.
  function planBar(v) {
    var bar = $('planbar'); if (!bar) return;
    clear(bar); bar.hidden = !plan.has;
    if (!plan.has) return;
    var on = 0, all = 0;
    v.trees.forEach(function (tr) { tr.nodes.forEach(function (n) { all++; if (plan.goal[n.name] !== undefined) on++; }); });
    [['plan', 'On my plan', on], ['all', 'All', all]].forEach(function (x) {
      bar.appendChild(chip(x[1], x[2], planSel === x[0], x[0], function () {
        planSel = x[0];
        try { localStorage.setItem('sk.plan', planSel); } catch (e) { /* storage blocked */ }
        render(view);
      }));
    });
  }
  // spendLine: who spends the points, in one plain sentence.
  function spendLine(v) {
    var e = $('spendline'); if (!e) return;
    var t = '';
    if (road && autoOn()) t = 'The bot spends your skill points for you, following your plan.';
    else if (handSpend(v)) t = 'Auto-spend is off. Press a skill that can be learned to spend a point on it yourself.';
    else if (road && road.autoSpend) t = 'Auto-spend is off, so points stay unspent until you place them on the Plan page.';
    else t = 'Press a skill to read about it.';
    e.textContent = t;
  }

  // order puts the plan's main tree (the one holding most of the plan's points) first; without a plan the game's order stays.
  function order(trees) {
    var pts = trees.map(function (tr) { return tr.nodes.reduce(function (a, n) { return a + (plan.goal[n.name] || 0); }, 0); });
    var best = -1, bi = -1;
    pts.forEach(function (p, i) { if (p > best) { best = p; bi = i; } });
    var out = trees.map(function (tr, i) { return { tr: tr, main: plan.has && best > 0 && i === bi }; });
    out.sort(function (a, b) { return (b.main ? 1 : 0) - (a.main ? 1 : 0) || a.tr.tab - b.tr.tab; });
    return out;
  }

  function treeTabs(items) {
    var bar = $('treetabs'); if (!bar) return;
    clear(bar);
    items.forEach(function (it, i) {
      var b = el('button', 'sk-tab'); b.type = 'button'; b.setAttribute('role', 'tab'); b.id = 'tab-' + it.tr.tab;
      b.setAttribute('aria-controls', 'tree-' + it.tr.tab); b.setAttribute('aria-selected', i === treeSel ? 'true' : 'false');
      b.tabIndex = i === treeSel ? 0 : -1;
      b.setAttribute('aria-label', 'Tree ' + it.tr.tab + (it.main ? ", the plan's main tree" : '') + ', ' + it.tr.spent + ' point' + (it.tr.spent === 1 ? '' : 's') + ' spent');
      b.appendChild(el('span', 'sk-tab-name', 'Tree ' + it.tr.tab));
      b.appendChild(el('span', 'sk-tab-sub', it.main ? "Plan's main" : it.tr.spent + ' point' + (it.tr.spent === 1 ? '' : 's')));
      b.addEventListener('click', function () { treeSel = i; render(view); });
      b.addEventListener('keydown', function (e) {
        var d = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0;
        if (!d) return;
        treeSel = (i + d + items.length) % items.length; render(view);
        var t = $('treetabs'); if (t && t.children[treeSel] && t.children[treeSel].focus) t.children[treeSel].focus();
        if (e.preventDefault) e.preventDefault();
      });
      bar.appendChild(b);
    });
  }

  function render(v) {
    var host = $('trees'); clear(host); hideTip();
    var meta = $('summeta');
    if (!v.available) {
      kindBar(v.trees ? v : { trees: [] }); var pb = $('planbar'); if (pb) pb.hidden = true; var tt = $('treetabs'); if (tt) clear(tt);
      meta.textContent = ''; spendLine(v);
      host.appendChild(el('p', 'd-hint', 'No skill trees yet. They show once the hero is in a game.'));
      return;
    }
    plan = planOf(road);
    kindBar(v); planBar(v); spendLine(v);
    var left = v.unspent;
    meta.textContent = 'Level ' + v.level + ' ' + v.class + '. ' + left + ' skill point' + (left === 1 ? '' : 's') + ' to spend, ' + v.spent + ' spent.';
    var items = order(v.trees);
    if (treeSel >= items.length) treeSel = 0;
    treeTabs(items);
    var quiet = plan.has && planSel === 'plan', hand = handSpend(v);
    items.forEach(function (it, i) {
      var tr = it.tr, card = el('section', 'd-card sk-card'), head = el('div', 'd-card-head'), h = el('h2', '', 'Tree ' + tr.tab);
      h.id = 'tree-' + tr.tab; card.setAttribute('aria-labelledby', h.id);
      card.setAttribute('data-on', i === treeSel ? '1' : '0');
      if (it.main) card.setAttribute('data-main', '1');
      head.appendChild(h); head.appendChild(el('span', 'meta', (it.main ? "The plan's main tree. " : '') + tr.spent + ' point' + (tr.spent === 1 ? '' : 's') + ' spent'));
      card.appendChild(head);
      var board = el('div', 'sk-board'); if (kindSel !== 'all') board.setAttribute('data-filtered', '1'); board.setAttribute('role', 'group'); board.setAttribute('aria-label', 'Skills of tree ' + tr.tab);
      board.appendChild(arrows(tr));
      tr.nodes.forEach(function (n) {
        var t = tile(n, hand, tr);
        if (kindSel !== 'all' && n.kind !== kindSel) t.hidden = true;
        if (quiet && plan.goal[n.name] === undefined) t.setAttribute('data-quiet', '1');
        board.appendChild(t);
      });
      card.appendChild(board); host.appendChild(card);
    });
  }
  function load(force) {
    return fetch('/api/skills', { cache: 'no-store' }).then(function (r) {
      if (!r.ok) throw new Error(r.status === 503 ? 'The skills page is off or the hero is not known yet.' : 'Could not read the skill trees (' + r.status + ').');
      return r.text();
    }).then(function (txt) {
      say('');
      if (txt === sig && !force) return; // unchanged: no rewrite, no reflow, an open tooltip stays
      sig = txt; view = JSON.parse(txt); render(view);
    }).catch(function (e) { say(e.message); });
  }
  // setRoad takes the road the plan band already fetched (one request for both) and redraws only when it changed.
  function setRoad(r) {
    var k = JSON.stringify(r || null);
    if (k === roadSig) return;
    roadSig = k; road = r || null;
    if (view) render(view);
  }
  function bandFetch(u, o) {
    return fetch(u, o).then(function (res) {
      res.clone().json().then(function (j) { setRoad(j && j.road ? j.road : null); }, function () { setRoad(null); });
      return res;
    });
  }
  function band() {
    var host = $('band');
    if (host && window.dPlanBand) window.dPlanBand.mount(host, { fetch: bandFetch, every: 5000 });
  }
  document.addEventListener('keydown', function (e) { if (e.key === 'Escape') hideTip(); });
  document.addEventListener('click', function (e) { if (!e.target.closest || !e.target.closest('.sk-tile')) hideTip(); });
  band(); load(); setInterval(load, 5000);
})();
