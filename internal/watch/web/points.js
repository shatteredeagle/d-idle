// Plan page (card uiplanpage; docs/points.md): the plan band, the road, the ONE Auto-spend switch, the attributes and the plan switcher.
// Reads GET /api/hero/build (road, words, cards), GET /api/hero/points (the sheet) and GET /api/plans (the facts of each plan); writes go to
// the answer route (another port) and always read the state back afterwards. Text through textContent only; the pieces are pure builders in
// web/buildcards.js and web/planband.js.
(function () {
  'use strict';
  var $ = function (id) { return document.getElementById(id); };
  var base = null, busy = false, BC = window.dBuildCards, PB = window.dPlanBand;
  var bview = null, sheet = { stats: [] }, plans = null, plansClass = '', lastKey = '', modal = null;

  function el(t, c, x) { var e = document.createElement(t); if (c) e.className = c; if (x !== undefined) e.textContent = x; return e; }
  function clear(n) { while (n.firstChild) n.removeChild(n.firstChild); }
  function say(t) { var m = $('msg'); m.textContent = t || ''; m.hidden = !t; }
  var num = BC.num;

  function answerBase() {
    if (base) return Promise.resolve(base);
    return fetch('/api/config', { cache: 'no-store' }).then(function (r) { return r.json(); }).then(function (c) {
      base = c.answerBase ? c.answerBase : location.protocol + '//' + location.hostname + ':' + c.answerPort;
      return base;
    });
  }
  function post(path, body) {
    return answerBase().then(function (u) {
      return fetch(u + path, { method: 'POST', credentials: 'include', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
    }).then(function (r) { return r.json().then(function (j) { j.status = r.status; return j; }); });
  }
  function act(path, body, done) {
    if (busy) return;
    busy = true; say('');
    post(path, body).then(function (j) {
      if (!j.ok) say(j.reason || j.error || ('error ' + j.status));
      else if (done) done(j);
    }).catch(function () { say('d.idle did not answer. Reload the page and try again.'); }).then(function () { busy = false; lastKey = ''; load(); });
  }

  // ---- the parts ----
  function roadOf() { return (bview && bview.road) || (sheet && sheet.road) || null; }
  function planFacts(road) {
    var name = road && road.plan;
    var all = ((plans && plans.plans) || []).concat((plans && plans.community) || []);
    for (var i = 0; i < all.length; i++) if (all[i].name === name) return all[i].facts || null;
    return null;
  }

  function renderHeld(road) {
    var box = $('held');
    if (!road) { box.hidden = true; return; }
    var off = road.autoSpend && !road.autoSpend.on;
    var held = (bview && bview.held) || [];
    var lines = held.map(function (x) { return x.skill + ' (level ' + x.clvl + '): ' + x.reason; });
    if (!off && !held.length && !(road.next && road.next.held)) { box.hidden = true; return; }
    // ADR 0034: the old "waiting" wording never shows while Auto-spend is on; a held point then is the plan's own, shown as held
    $('t-held').textContent = off ? 'Waiting on you' : 'Held points';
    var p = $('heldtext'); clear(p);
    p.appendChild(document.createTextNode(off ? (road.waiting || 'Points wait until you place them.') : (road.next && road.next.held ? road.next.text : '')));
    lines.forEach(function (l) { p.appendChild(document.createElement('br')); p.appendChild(document.createTextNode(l)); });
    if (off && sheet.skillPoints > 0) {
      var a = el('a', 'd-btn pt-tree', 'Spend skill points on the Tree');
      a.href = sheet.skillsPage || '/watch/skills';
      p.appendChild(document.createElement('br')); p.appendChild(a);
    }
    box.hidden = false;
  }

  function renderSwitch(road) {
    var host = $('autospend'); clear(host);
    if (!road) { host.appendChild(el('p', 'd-hint', 'The switch appears once the hero is in a game.')); return; }
    host.appendChild(BC.switchNode(document, road.autoSpend, { handoff: road.handoff && road.handoff.label, onToggle: function (on, btn) {
      btn.disabled = true;
      act('/api/hero/build/autospend', { on: on, rev: road.autoSpend.rev || 0 }, function () { /* reload below */ });
    } }));
  }

  function renderRoad(road) {
    var host = $('roadbox'); clear(host);
    $('roadmeta').textContent = road && road.meter && road.meter.total ? road.meter.text : '';
    host.appendChild(BC.roadNode(document, road, planFacts(road), {}));
  }

  function renderAttrs(road) {
    var byHand = !!road && ((road.autoSpend && !road.autoSpend.on) || (road.status && road.status.code === 'held'));
    var s = sheet;
    $('statmeta').textContent = s.statPoints ? s.statPoints + ' unspent' : '';
    var host = $('attrs'); clear(host);
    host.appendChild(BC.attrsNode(document, s, { byHand: byHand, onAdd: function (key) { act('/api/hero/points/stat', { stat: key }); } }));
    var canPlace = !!s.enabled && (s.stats || []).some(function (r) { return r.canAdd; });
    var note = byHand
      ? (canPlace ? 'You place the points. Each plus adds one.' : 'Points cannot be placed right now, so they wait.')
      : (s.statPoints > 0 ? 'The plan places these as the hero reaches each step.' : 'Placed by the plan.');
    $('attrnote').textContent = note;
    var g = $('gear'); clear(g);
    (s.gear || []).forEach(function (x) {
      var t = x.item + ' (' + x.slot + '): ' + [x.str ? x.str + ' Strength' : '', x.dex ? x.dex + ' Dexterity' : ''].filter(Boolean).join(', ');
      if (x.shortStr || x.shortDex) t += ' - you lack ' + [x.shortStr ? x.shortStr + ' Strength' : '', x.shortDex ? x.shortDex + ' Dexterity' : ''].filter(Boolean).join(' and ');
      g.appendChild(el('li', '', t));
    });
    if (!(s.gear || []).length) g.appendChild(el('li', '', 'Nothing you wear has a requirement.'));
  }

  function planReason(road) {
    if (!bview) return '';
    if (!bview.autoAlloc) return 'Plan choice is switched off for this hero, so you can read the plans but not pick one.';
    if (road && road.status && road.gold && road.gold.button !== 'none' && road.gold.button !== 'ready') return road.gold.text;
    return '';
  }
  function renderPlans(road) {
    var gold = $('plangold');
    var g = road && road.gold;
    gold.textContent = road && road.default
      ? 'Using the default plan: change anytime. Pick another plan below and the hero follows it from now on.'
      : g && g.button === 'none'
      ? 'Pick one plan and the hero puts every new point where it says. Changing it later is a respec' + (g.price ? ': ' + num(g.price) + ' gold, and you have ' + num(g.have) + ' gold.' : ', and it is free right now.')
      : '';
    gold.hidden = !gold.textContent;
    var host = $('planlist'); clear(host);
    var data = plans;
    if (!data || !((data.plans || []).length || (data.community || []).length)) {
      // an older bot without /api/plans: the catalogue cards stand in, vetted, with no facts
      data = { plans: ((bview && bview.cards) || []).map(function (c) { return { id: c.id, name: c.name, class: c.class, group: 'vetted', identity: c.identity, facts: {} }; }), community: [] };
    }
    host.appendChild(BC.planListNode(document, data, { current: road && road.plan, reason: planReason(road), onChoose: choose }));
  }

  function paint() {
    var road = roadOf();
    var key = JSON.stringify([bview, sheet, plans]);
    if (key === lastKey) return;
    lastKey = key;
    var band = $('band'); clear(band);
    band.appendChild(PB.node(document, road, {}));
    renderHeld(road); renderSwitch(road); renderRoad(road); renderAttrs(road); renderPlans(road);
    var tr = $('trail'); clear(tr);
    (sheet.recent || []).forEach(function (e) {
      var li = el('li', '', new Date(e.at).toLocaleTimeString() + ' - ' + e.action + (e.target ? ' ' + e.target : '') + ' - ' + (e.ok ? 'done' : (e.reason || 'refused')));
      li.setAttribute('data-ok', e.ok ? '1' : '0'); tr.appendChild(li);
    });
    if (!(sheet.recent || []).length) tr.appendChild(el('li', '', 'Nothing yet.'));
  }

  // ---- choosing a plan: the plan's detail (its variants), then ONE confirm sheet, then the lock ----
  function choose(p, btn) {
    var id = p.buildId || p.id;
    fetch('/api/hero/build?detail=' + encodeURIComponent(id), { cache: 'no-store' }).then(function (r) { return r.json(); }).then(function (det) {
      if (det.code || det.error) { var m = $('plansmsg'); m.textContent = det.error || 'The plan is not available.'; m.hidden = false; return; }
      $('plansmsg').hidden = true;
      var exp = function (n) { return (det.variants || []).some(function (v) { return v.name === n && v.tier === 'experimental'; }); };
      var o = { opener: btn, onCancel: function () { modal = null; }, onConfirm: function (name) { modal = null; pickPlan(name, exp(name)); } };
      if (p.buildId) { o.pick = p.id; o.title = 'Choose ' + p.name + '?'; }
      var sw = locked() && !isDefault() && bview.respec && bview.respec.switch;
      if (sw && sw.legal) { // a plan is chosen already: the switch is a respec, and the sheet says exactly what it spends
        o.lines = [sw.sentence + ' Every skill and stat point is refunded, then spent again on the new plan.'];
        o.confirmText = 'Switch plan'; o.title = 'Switch to ' + det.name + '?';
        o.onConfirm = function (name) { modal = null; switchPlan(name, sw.spend); };
      }
      modal = BC.chooseSheet(document, det, bview && bview.respec ? bview.respec.price : undefined, o);
    }).catch(function () { say('Could not read the plan details. Try again.'); });
  }
  function isDefault() { return !!(bview && bview.state && bview.state.source === 'default'); }
  function locked() { return !!(bview && bview.state && bview.state.locked); }
  // The respec order: the page names what it showed (spend), so a token spent meanwhile is told, never turned into gold.
  function switchPlan(name, spend) {
    post('/api/respec', { build: name, confirm: true, spend: spend }).then(function (j) {
      say(j.ok ? 'The respec is ordered. It runs in town, then the points are spent on the new plan.' : (j.reason || j.error || ('error ' + j.status)));
      lastKey = ''; load();
      var h = $('t-plans'); if (h) h.focus();
    }).catch(function () { say('d.idle did not answer. Reload the page and try again.'); });
  }
  function pickPlan(name, confirmed) {
    post('/api/hero/build', { build: name, confirm: confirmed }).then(function (j) {
      if (j.needsConfirm && !confirmed) { pickPlan(name, true); return; }
      say(j.ok ? '' : (j.reason || j.error || ('error ' + j.status)));
      lastKey = ''; load();
      var h = $('t-plans'); if (h) h.focus();
    }).catch(function () { say('d.idle did not answer. Reload the page and try again.'); });
  }

  // ---- loading ----
  function loadPlans(cls) {
    if (!cls || cls === plansClass) return Promise.resolve();
    return fetch('/api/plans?class=' + encodeURIComponent(cls.toLowerCase()), { cache: 'no-store' }).then(function (r) { return r.ok ? r.json() : null; })
      .then(function (j) { plans = j && (j.plans || j.community) ? j : null; plansClass = cls; }).catch(function () { plans = null; plansClass = cls; });
  }
  function load() {
    if (modal) return; // a sheet is open: do not redraw under it
    var b = fetch('/api/hero/build', { cache: 'no-store' }).then(function (r) { return r.json(); }).then(function (j) { bview = j.code ? null : j; }).catch(function () { bview = null; });
    var p = fetch('/api/hero/points', { cache: 'no-store' }).then(function (r) { return r.json(); }).then(function (j) {
      if (j.code) { say(j.error || 'The points desk is not available.'); return; }
      sheet = j;
    }).catch(function () { say('Could not read the points.'); });
    Promise.all([b, p]).then(function () { return loadPlans(bview && bview.class); }).then(paint);
  }
  load();
  setInterval(function () { if (!busy && !document.hidden) load(); }, 5000);
})();
