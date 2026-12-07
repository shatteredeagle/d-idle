// The one navigation (docs/ui-design-system.md "Navigation", review docs/design/fable-review-2026-11-22 section B3).
// web/nav.json lists the five destinations; this script draws them on EVERY page: a bottom bar under 700 px, links in the
// top band above (a band the page already has, else one this script adds), one aria-current, and the More sheet
// (the pages that do not fit the bar, plus whatever the page registers with dNav.group). Text goes through textContent only.
// Classic script: window.dNav on a page, module.exports for the node test (internal/watch/testdata/nav_test.cjs).
(function (g) {
  'use strict';

  const trim = (p) => (p.length > 1 && p.endsWith('/') ? p.slice(0, -1) : p);

  // pickCurrent maps an address to the destination and, inside an area, the sub-tab. Unknown addresses mark nothing.
  function pickCurrent(cfg, pathname, search) {
    const p = trim(pathname || '/');
    let dest = null;
    for (const d of cfg.destinations) if ((d.match || []).some((m) => trim(m) === p)) { dest = d.id; break; }
    let sub = null;
    const area = dest && cfg.areas && cfg.areas[dest];
    if (area) {
      const tab = new URLSearchParams(search || '').get('tab');
      const hit = area.find((s) => { const u = new URL(s.href, 'http://x'); return trim(u.pathname) === p && (u.searchParams.get('tab') || '') === (tab || ''); })
        || area.find((s) => trim(new URL(s.href, 'http://x').pathname) === p && !new URL(s.href, 'http://x').searchParams.get('tab'));
      sub = hit ? hit.id : null;
    }
    return { dest, sub };
  }

  // createNav draws into env.doc. env: { doc, cfg, loc: {pathname, search}, narrow(): bool, store: {get, set}, onNarrow(fn) }
  function createNav(env) {
    const doc = env.doc, cfg = env.cfg, T = cfg.texts || {};
    const el = (tag, cls, text) => { const e = doc.createElement(tag); if (cls) e.className = cls; if (text !== undefined) e.textContent = text; return e; };
    const cur = pickCurrent(cfg, env.loc.pathname, env.loc.search);
    const nav = el('nav', 'd-nav');
    nav.setAttribute('aria-label', T.main || 'Main');
    nav.dataset.nav = '';
    const sheet = el('div', 'd-menu-pop d-navsheet');
    sheet.id = 'menu-more';
    sheet.setAttribute('role', 'dialog');
    sheet.setAttribute('aria-label', T.moreTitle || 'More');
    sheet.setAttribute('popover', 'manual');
    sheet.hidden = true;
    const primary = el('div', 'd-menu-primary'); primary.dataset.slot = 'primary'; // Reset and Pause go here (the live screen); empty it takes no room
    const body = el('div', 'd-menu-body'); body.dataset.scroll = '1';
    sheet.append(primary, body);
    let moreBtn = null, host = null, band = null;
    const groups = new Map();

    const item = (d) => {
      const a = el(d.sheet ? 'button' : 'a', 'd-nav-i');
      a.dataset.nav = d.id;
      a.append(el('span', 'd-nav-g'), el('span', 'd-nav-t', d.label));
      if (d.sheet) { a.type = 'button'; a.id = 'btn-more'; a.setAttribute('aria-haspopup', 'dialog'); a.setAttribute('aria-expanded', 'false'); a.setAttribute('aria-controls', sheet.id); }
      else a.href = d.href;
      if (cur.dest === d.id) a.setAttribute('aria-current', 'page');
      return a;
    };
    for (const d of cfg.destinations) { const a = item(d); if (d.sheet) moreBtn = a; nav.appendChild(a); }

    // ---- the sheet ----
    const place = () => {
      if (!moreBtn || !moreBtn.getBoundingClientRect) return;
      const r = moreBtn.getBoundingClientRect(), w = env.width ? env.width() : 1024;
      sheet.style.setProperty('--menu-top', Math.round(r.bottom + 4) + 'px');
      sheet.style.setProperty('--menu-end', Math.max(8, Math.round(w - r.right)) + 'px');
    };
    const shown = (on) => { try { if (on && !sheet.matches(':popover-open')) sheet.showPopover(); if (!on && sheet.matches(':popover-open')) sheet.hidePopover(); } catch (e) { /* no popover support: the z-index layer stands in */ } };
    // the "more" hint under a scrolling body: set when the body has content below the fold
    const syncMore = () => { body.dataset.more = body.scrollHeight - body.clientHeight > 1 && body.scrollTop + body.clientHeight < body.scrollHeight - 1 ? '1' : '0'; };
    body.addEventListener('scroll', syncMore);
    const isOpen = () => !sheet.hidden;
    function close(back) {
      sheet.hidden = true; shown(false);
      if (moreBtn) moreBtn.setAttribute('aria-expanded', 'false');
      if (back && moreBtn) moreBtn.focus({ preventScroll: true });
    }
    function open() {
      sheet.hidden = false; place(); shown(true); syncMore();
      if (env.later) env.later(syncMore);
      if (moreBtn) moreBtn.setAttribute('aria-expanded', 'true');
      doc.dispatchEvent && doc.dispatchEvent(new g.CustomEvent('d2:nav-sheet', { detail: { open: true } }));
      const first = firstFocus();
      if (first) first.focus({ preventScroll: true });
    }
    const firstFocus = () => {
      for (const grp of groups.values()) { if (grp.body.hidden) continue; for (const n of grp.body.children) if (!n.hidden && n.focus) return n; }
      return primary.children[0] || null;
    };
    if (moreBtn) moreBtn.addEventListener('click', () => (isOpen() ? close(false) : open()));
    sheet.addEventListener('keydown', (e) => { if (e.key === 'Escape' && isOpen()) { e.preventDefault(); e.stopPropagation(); close(true); } });
    doc.addEventListener('click', (e) => { if (isOpen() && !sheet.contains(e.target) && !(moreBtn && moreBtn.contains(e.target))) close(false); });
    sheet.addEventListener('click', (e) => { const t = e.target && e.target.closest ? e.target.closest('a, button:not(.d-menu-gh)') : null; if (t) close(false); });
    if (env.onResize) env.onResize(() => { if (isOpen()) { place(); syncMore(); } });

    // a group is a titled, foldable list of nodes (the old "..." menu's Hero / Tools / Layout)
    function group(id, title, nodes, openNow) {
      let grp = groups.get(id);
      if (!grp) {
        const box = el('div', 'd-menu-group'), gb = el('div', 'd-menu-gb');
        const h = el('button', 'd-menu-gh', title);
        h.type = 'button'; h.dataset.group = id;
        h.addEventListener('click', () => { gb.hidden = !gb.hidden; h.setAttribute('aria-expanded', String(!gb.hidden)); syncMore(); });
        box.append(h, gb); body.appendChild(box);
        grp = { box, body: gb, head: h }; groups.set(id, grp);
        gb.hidden = openNow === false;
        h.setAttribute('aria-expanded', String(openNow !== false));
      }
      grp.body.replaceChildren(...nodes);
      return grp;
    }
    // the shared list: links from nav.json; an item with an id answers 'd2:nav' first (the live screen opens Help in place)
    const links = (cfg.more || []).map((m) => {
      const a = el('a', 'd-btn', m.label);
      a.dataset.size = 'sm'; a.dataset.variant = 'ghost'; a.dataset.nav = m.id; a.dataset.key = m.key || 'menu-' + m.id; a.href = m.href;
      if (cur.dest === 'more' && trim(m.href.split('?')[0]) === trim(env.loc.pathname)) a.setAttribute('aria-current', 'page');
      a.addEventListener('click', (e) => {
        const ev = new g.CustomEvent('d2:nav', { cancelable: true, detail: { id: m.id } });
        doc.dispatchEvent(ev);
        if (ev.defaultPrevented) e.preventDefault();
        else if (m.id === 'settings' && env.settings) { e.preventDefault(); env.settings(a, 'rules'); } // the Settings sheet opens in place on every page
      });
      return a;
    });
    group('pages', T.pages || 'Pages', links, true);
    if (cur.dest === 'more' && moreBtn) moreBtn.setAttribute('aria-current', 'page');

    // the theme button: a page that already has #btn-theme (the shell pages: shell.js owns its click) lends it, else this makes one
    const theme = doc.getElementById && doc.getElementById('btn-theme') || (() => {
      const b = el('button', 'd-btn', (T.theme || 'Theme: ') + 'dark'); b.id = 'btn-theme'; b.type = 'button';
      b.dataset.size = 'sm'; b.dataset.variant = 'ghost';
      b.setAttribute('aria-label', 'Switch colour theme');
      let t = (env.store && env.store.get('d2theme')) || 'dark';
      const q = new URLSearchParams(env.loc.search || '').get('theme');
      if (/^(dark|light|auto)$/.test(q || '')) t = q;
      const apply = (v) => { if (v !== 'light' && v !== 'auto') v = 'dark'; t = v; doc.documentElement.dataset.theme = v; b.textContent = (T.theme || 'Theme: ') + v; };
      b.addEventListener('click', () => { apply({ dark: 'light', light: 'auto', auto: 'dark' }[t] || 'dark'); if (env.store) env.store.set('d2theme', t); });
      apply(t);
      return b;
    })();
    group('settings', 'Settings', [theme], true);

    // ---- placement: the bar sits in <body> on a phone (nothing between it and the viewport can capture it), in the band above ----
    function mount() {
      host = env.header ? env.header.host : doc.querySelector('[data-nav-host]') || doc.querySelector('.d-band-status .d-links');
      if (!host) { // a page without a band gets one
        band = el('header', 'd-navband');
        const brand = el('div', 'd-navbrand'); brand.append(el('span', 'd-navmark'), el('b', '', 'd.idle'));
        host = el('div', 'd-navhost');
        band.append(brand, host);
        doc.body.insertBefore(band, doc.body.firstChild);
      }
      doc.body.appendChild(sheet);
      settle();
      env.onNarrow(settle);
    }
    function settle() {
      const narrow = env.narrow();
      if (narrow) doc.body.appendChild(nav); else host.insertBefore(nav, host.firstChild);
      if (band) band.hidden = narrow;
      doc.body.dataset.nav = narrow ? 'bar' : 'band';
      if (isOpen()) place();
    }
    return { nav, sheet, primary, body, group, open, close, isOpen, mount, current: cur, moreButton: () => moreBtn,
      hide(id, on) { for (const a of links) if (a.dataset.nav === id) a.hidden = !!on; },
      drop(id) { this.hide(id, true); } };
  }


  // ---- the shared header (card uihdr): ONE header on every page: the app mark, the page title, who is playing (name, class, level),
  // the plan chip (name and one line of play style), a status dot with the state in plain words, and the nav on a wide window.
  // The phone gets the bottom bar from createNav. Text goes through textContent only; nothing here is a control except the skip link
  // and the nav items that createNav puts into .host. Hero, plan and state come from GET /api/hero (name, class, level, stateLabel,
  // state, and the additive plan: {name, style}); a missing field leaves its slot out, it never shows a placeholder or a number.
  const STATE_WORDS = { progress: 'Playing', death: 'Died, getting back up', recovery: 'Recovering', stall: 'Waiting in town', idle: 'Waiting for an order' };
  const STATE_LEVEL = { progress: 'ok', idle: 'warn', death: 'bad', recovery: 'warn', stall: 'warn' };
  const CLASS_WORDS = { ama: 'Amazon', sor: 'Sorceress', nec: 'Necromancer', pal: 'Paladin', bar: 'Barbarian', dru: 'Druid', ass: 'Assassin' };

  // heroLine turns a /api/hero reply into the words of the "who" row: { who, plan, planStyle } ('' when unknown).
  function heroLine(h) {
    if (!h || !h.known || !h.name) return { who: '', plan: '', planStyle: '' };
    const raw = String(h.className || h.class || ''), cls = CLASS_WORDS[raw.toLowerCase()] || (raw.charAt(0).toUpperCase() + raw.slice(1));
    const bits = [cls, h.level ? 'level ' + h.level : ''].filter(Boolean).join(', ');
    const p = h.plan && h.plan.name ? h.plan : null;
    return { who: h.name, cls: bits, plan: p ? String(p.name) : '', planStyle: p && p.style ? String(p.style) : '' };
  }

  // stateWords: the status as { word, level }. A state the table does not know shows the server's own label.
  function stateWords(h) {
    if (!h) return { word: 'Cannot reach the game', level: 'bad' };
    const w = STATE_WORDS[h.state] || h.stateLabel || 'Connecting';
    return { word: w, level: STATE_LEVEL[h.state] || 'info' };
  }

  // createHeader builds the header into env.doc. env: { doc, adopt (an existing h1 to reuse, or null), title }
  function createHeader(env) {
    const doc = env.doc;
    const el = (tag, cls, text) => { const e = doc.createElement(tag); if (cls) e.className = cls; if (text !== undefined) e.textContent = text; return e; };
    const root = el('header', 'd-hdr');
    root.dataset.hdr = '';
    const skip = el('a', 'd-hdr-skip', 'Skip to the page'); skip.href = '#main';
    const app = el('span', 'd-hdr-app'); app.append(el('span', 'd-navmark'), el('b', '', 'd.idle'));
    app.firstChild.setAttribute('aria-hidden', 'true');
    // the page keeps one h1: the band pages' old brand h1 moves in here, every other page already owns its h1 and gets a plain title
    const title = env.adopt || el('p', '');
    title.className = 'd-hdr-title'; title.textContent = env.title || '';
    const who = el('p', 'd-hdr-who'); who.hidden = true;
    const hero = el('b', 'd-hdr-hero'), cls = el('span', 'd-hdr-class'), plan = el('span', 'd-hdr-plan');
    who.append(hero, cls, plan);
    const state = el('p', 'd-hdr-state'); state.setAttribute('role', 'status'); state.setAttribute('aria-live', 'polite');
    const dot = el('span', 'd-hdr-dot'); dot.setAttribute('aria-hidden', 'true'); dot.dataset.level = 'info';
    const word = el('span', 'd-hdr-word', 'Connecting');
    state.append(dot, word);
    const host = el('div', 'd-hdr-host'); host.dataset.navHost = '';
    root.append(skip, app, title, who, state, host);
    return {
      el: root, host, title, skip,
      setTitle(t) { if (t) title.textContent = t; },
      setHero(h) {
        const l = heroLine(h);
        who.hidden = !l.who;
        hero.textContent = l.who; cls.textContent = l.cls || '';
        cls.hidden = !l.cls;
        plan.hidden = !l.plan;
        plan.textContent = l.plan ? l.plan + (l.planStyle ? ': ' + l.planStyle : '') : '';
        plan.title = plan.textContent;
        who.setAttribute('aria-label', l.who ? ['Hero', l.who, l.cls, l.plan ? 'plan ' + plan.textContent : ''].filter(Boolean).join(', ') : '');
        const s = stateWords(h);
        word.textContent = s.word; dot.dataset.level = s.level;
        state.setAttribute('aria-label', 'State: ' + s.word);
      },
    };
  }

  // sub-tabs of an area (Skills: Tree, Points, Build): links, the current one marked; inserted after the page's band
  function subtabs(env, cur) {
    const area = cur.dest && env.cfg.areas && env.cfg.areas[cur.dest];
    if (!area) return null;
    const doc = env.doc, T = env.cfg.texts || {};
    const bar = doc.createElement('nav');
    bar.className = 'd-subtabs'; bar.setAttribute('aria-label', T.area || 'Section'); bar.dataset.subtabs = cur.dest;
    for (const s of area) {
      const a = doc.createElement('a');
      a.className = 'd-subtab'; a.href = s.href; a.textContent = s.label; a.dataset.sub = s.id;
      if (cur.sub === s.id) a.setAttribute('aria-current', 'page');
      bar.appendChild(a);
    }
    doc.body.dataset.subtab = cur.sub || '';
    return bar;
  }

  // openSettings loads the sheet, toast and settings scripts once (a page that has them already skips them) and opens the Settings sheet.
  function openSettings(doc, store, opener, section) {
    const load = (name, have) => have ? Promise.resolve() : new Promise((res, rej) => {
      const s = doc.createElement('script'); s.src = '/watch/' + name; s.onload = res; s.onerror = rej; doc.head.appendChild(s);
    });
    return Promise.all([load('sheet.js', g.dSheet), load('toast.js', g.dToast)]).then(() => load('settings.js', g.dSettings)).then(() => {
      const base = () => g.fetch('/api/config', { credentials: 'same-origin' }).then((r) => r.json())
        .then((c) => c.answerBase || (c.answerPort ? g.location.protocol + '//' + g.location.hostname + ':' + c.answerPort : '')).catch(() => '');
      return g.dSettings.open({ doc, sheet: g.dSheet, toast: g.dToast, fetch: g.fetch.bind(g), base, store, notif: g.Notification || null, opener, section });
    });
  }

  // startFeed loads the alert feed (web/alerts-feed.js): the pages after the pre-shell one play the stored Alerts settings. It does nothing while both are off.
  function startFeed(doc) {
    const load = (name, have) => have ? Promise.resolve() : new Promise((res, rej) => { const s = doc.createElement('script'); s.src = '/watch/' + name; s.onload = res; s.onerror = rej; doc.head.appendChild(s); });
    load('toast.js', g.dToast).then(() => load('alerts-feed.js', false)).catch(() => {});
    // browser notifications for a death and a new question (notify-tab.js, card notiftray); its one-time ask uses the sheet
    load('sheet.js', g.dSheet).then(() => load('notify-tab.js', false)).catch(() => {});
  }

  const nav0 = (cfg, loc) => pickCurrent(cfg, loc.pathname, loc.search).dest || '';

  // ---- boot (a browser only) ----
  function boot() {
    const doc = g.document;
    let readyRes;
    const ready = new Promise((r) => { readyRes = r; });
    const api = g.dNav = { ready, nav: null };
    const store = { get(k) { try { return g.localStorage.getItem(k); } catch (e) { return null; } }, set(k, v) { try { g.localStorage.setItem(k, v); } catch (e) { /* storage blocked */ } } };
    // the header is built at once (before the nav list arrives), so the page does not jump when it appears
    const brand = doc.querySelector('.d-band-status .d-brand'), old = brand && brand.querySelector('h1');
    const hdr = createHeader({ doc, adopt: old || null, title: '' });
    if (brand) brand.remove();
    doc.body.insertBefore(hdr.el, doc.body.firstChild);
    // the skip link finds <main> when it is pressed: Vault and Characters draw theirs after this script ran
    hdr.skip.addEventListener('click', (e) => {
      const main = doc.querySelector('main');
      if (!main) return;
      e.preventDefault();
      main.tabIndex = -1;
      main.focus({ preventScroll: false });
    });
    const pollHero = () => g.fetch('/api/hero', { cache: 'no-store', credentials: 'same-origin' }).then((r) => (r.ok ? r.json() : null)).catch(() => null).then((h) => hdr.setHero(h));
    pollHero();
    const tick = g.setInterval(() => { if (!doc.hidden) pollHero(); }, 10000);
    if (tick && tick.unref) tick.unref();
    const start = async () => {
      let cfg;
      try { cfg = await (await g.fetch('/watch/nav.json', { cache: 'no-store', credentials: 'same-origin' })).json(); } catch (e) { return; }
      const mq = g.matchMedia('(max-width: ' + (cfg.breakpoint - 0.02) + 'px)');
      const here = (cfg.titles || {})[g.location.pathname.replace(/(.)\/$/, '$1')];
      if (here) { hdr.setTitle(here); doc.body.dataset.page = nav0(cfg, g.location); }
      const env = { doc, cfg, header: hdr, loc: g.location, narrow: () => mq.matches, width: () => g.innerWidth, store, later: (fn) => g.requestAnimationFrame(fn),
        onNarrow(fn) { mq.addEventListener('change', fn); }, onResize(fn) { g.addEventListener('resize', fn); } };
      env.settings = (opener, section) => openSettings(doc, store, opener, section);
      const nav = createNav(env);
      nav.mount();
      const want = new URLSearchParams(g.location.search).get('settings');
      if (want) openSettings(doc, store, null, want);
      startFeed(doc);
      const strip = subtabs(env, nav.current);
      if (strip) { const h = doc.querySelector('.d-band-status, .d-hdr'); const at = h || null; if (at && at.after) at.after(strip); else doc.body.insertBefore(strip, doc.body.firstChild); }
      Object.assign(api, nav, { nav });
      readyRes(api);
    };
    if (doc.readyState === 'loading') doc.addEventListener('DOMContentLoaded', start); else start();
  }

  if (typeof module !== 'undefined' && module.exports) module.exports = { pickCurrent, createNav, subtabs, createHeader, heroLine, stateWords };
  else if (g.document) boot();
})(typeof window !== 'undefined' ? window : globalThis);
