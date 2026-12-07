// The Characters page (docs/charselect.md Phase B, docs/charselect-ui.md): list, switch, create, delete (archive first,
// the typed name) and restore, over GET /api/characters (watch.characters/1) and its POST routes. Every text comes from
// /watch/characters.json or the API; textContent only. Every press is read back: the list is fetched again and what it
// says is what the page shows, so a refusal is never drawn as a success. The class table and the name rule come from
// GET /api/characters/rules, never from this file.
export const ROUTE = '/api/characters';
export const RULES = '/api/characters/rules';
const POLL_MS = 2000;
const GIVE_UP_MS = 4 * 60 * 1000; // a switch restarts the bot: polls fail for a while, then the strip says so

export const fmt = (s, o) => String(s || '').replace(/\{(\w+)\}/g, (m, k) => (o && o[k] !== undefined ? o[k] : ''));

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
// when turns a timestamp into words ("3 h ago"); '' when it is not a date.
export function when(iso, nowMs) {
  const t = Date.parse(iso || '');
  if (!isFinite(t)) return '';
  const s = Math.max(0, Math.round(((nowMs === undefined ? Date.now() : nowMs) - t) / 1000));
  if (s < 60) return 'just now';
  if (s < 3600) return Math.floor(s / 60) + ' min ago';
  if (s < 86400) return Math.floor(s / 3600) + ' h ago';
  if (s < 172800) return 'yesterday';
  if (s < 30 * 86400) return Math.floor(s / 86400) + ' days ago';
  const d = new Date(t);
  return d.getUTCDate() + ' ' + MONTHS[d.getUTCMonth()] + ' ' + d.getUTCFullYear();
}

// checkName is the live hint of the name field: the rule of the API (rules.name), then duplicates. level: hint, bad, good.
export function checkName(name, rules, chars, T) {
  const r = (rules && rules.name) || { min: 2, max: 15, separators: '-_' };
  const o = { min: r.min, max: r.max, name };
  if (!name) return { ok: false, level: 'hint', text: fmt(T.nameHint, o) };
  if (name.length < r.min) return { ok: false, level: 'bad', text: fmt(T.nameTooShort, o) };
  if (name.length > r.max) return { ok: false, level: 'bad', text: fmt(T.nameTooLong, o) };
  let sep = 0;
  for (let i = 0; i < name.length; i++) {
    const c = name[i];
    if (/[A-Za-z]/.test(c)) continue;
    if (r.separators.indexOf(c) < 0) return { ok: false, level: 'bad', text: fmt(T.nameChars, o) };
    if (++sep > 1 || i === 0 || i === name.length - 1) return { ok: false, level: 'bad', text: fmt(T.nameSep, o) };
  }
  const low = name.toLowerCase();
  if ((chars || []).some((c) => String(c.name).toLowerCase() === low)) return { ok: false, level: 'bad', text: fmt(T.nameTaken, o) };
  return { ok: true, level: 'good', text: fmt(T.nameOk, o) };
}

// refusalText is the words of a refused press: the page's text for the route's code, else the route's own error.
export function refusalText(j, T) {
  if (!j || typeof j !== 'object') return T.noAnswer;
  return (T.refusals && T.refusals[j.code]) || j.error || T.noAnswer;
}

// strip turns the list view and our own pending press into what the Switching strip shows.
export function strip(v, pend, nowMs, T) {
  const none = { active: false, failed: false, text: '' };
  if (v && v.switch) return { active: true, failed: false, text: fmt(v.switch.creating ? T.stripCreate : T.stripSwitch, { to: v.switch.to, from: v.switch.from }) };
  if (!pend) return none;
  if (v && v.active === pend.to) return none;
  if (nowMs - pend.at > GIVE_UP_MS) return { active: false, failed: true, text: fmt(T.stripFail, { to: pend.to }) };
  return { active: true, failed: false, text: fmt(T.stripWait, { to: pend.to }) };
}

export function mountCharacters(d) {
  const doc = d.doc || document, T = d.texts, now = d.now || Date.now;
  const el = (tag, cls, text) => { const e = doc.createElement(tag); if (cls) e.className = cls; if (text !== undefined) e.textContent = text; return e; };
  const btn = (label, o) => {
    const b = el('button', 'd-btn', label);
    b.type = 'button';
    b.dataset.size = (o && o.size) || 'md';
    if (o && o.variant) b.dataset.variant = o.variant;
    if (o && o.key) b.dataset.key = o.key;
    return b;
  };
  const S = { view: null, rules: null, err: null, pend: null, waiting: false, last: '', keys: {}, sheet: null, setup: null, auto: false };

  // ---- the page frame ----
  const root = d.root || doc.body;
  const head = el('header', 'cs-head');
  const title = el('h1', '', T.title);
  const nowEl = el('span', 'cs-now', '');
  const newTop = btn(T.newHero, { variant: 'primary', key: 'new-top' });
  head.append(title, nowEl, newTop);
  const stripEl = el('div', 'cs-strip', '');
  stripEl.setAttribute('role', 'status'); stripEl.hidden = true; stripEl.dataset.key = 'strip';
  const noteEl = el('div', 'cs-note', '');
  noteEl.hidden = true;
  const noteText = el('span', 'cs-note-text', '');
  const noteX = btn(T.dismiss, { variant: 'ghost', key: 'note-x' });
  noteEl.append(noteText, noteX);
  const main = el('main', 'cs-main');
  main.id = 'cs-main'; main.tabIndex = -1; main.dataset.vscroll = '1';
  const setupEl = el('section', 'cs-setup');
  setupEl.id = 'cs-setup'; setupEl.hidden = true; setupEl.dataset.vscroll = '1';
  setupEl.setAttribute('aria-labelledby', 'cs-setup-h');
  const sheetWrap = el('div', 'cs-sheet');
  sheetWrap.id = 'cs-sheet'; sheetWrap.hidden = true;
  sheetWrap.setAttribute('role', 'dialog'); sheetWrap.setAttribute('aria-modal', 'true'); sheetWrap.setAttribute('aria-labelledby', 'cs-sheet-title');
  const sheetCard = el('div', 'cs-sheet-card');
  sheetCard.dataset.vscroll = '1';
  sheetWrap.appendChild(sheetCard);
  root.append(head, stripEl, noteEl, main, setupEl, sheetWrap);

  const setNote = (sev, text) => {
    noteEl.hidden = !text;
    noteEl.dataset.sev = sev || 'info';
    noteEl.setAttribute('role', sev === 'warn' ? 'alert' : 'status');
    noteText.textContent = text || '';
  };
  noteX.addEventListener('click', () => { setNote('', ''); main.focus(); });

  const caps = () => (S.view && S.view.caps) || {};
  const busy = () => !!(S.view && S.view.switch) || !!S.pend;
  const className = (id, fallback) => {
    const c = S.rules && (S.rules.classes || []).find((x) => x.id === id);
    return c ? c.name : fallback || id || '';
  };

  // ---- the list ----
  function card(c) {
    const li = el('li', 'cs-card');
    li.dataset.class = c.class || ''; li.dataset.key = 'char-' + c.name;
    if (c.active) li.dataset.active = '1';
    const top = el('div', 'cs-top');
    const mark = el('span', 'cs-mark', (c.className || c.class || '?').slice(0, 1));
    mark.setAttribute('aria-hidden', 'true');
    const id = el('div', 'cs-id');
    const name = el('h3', 'cs-name', c.name);
    id.append(name, el('p', 'cs-sub', fmt(T.level, { level: c.level, class: c.className || c.class })));
    top.append(mark, id);
    if (c.active) { const b = el('span', 'cs-badge', T.playing); b.dataset.key = 'badge-active'; top.appendChild(b); }
    const chips = el('div', 'cs-chips');
    const chip = (text, lvl) => { const s = el('span', 'cs-chip', text); if (lvl) s.dataset.level = lvl; chips.appendChild(s); };
    chip(c.expansion ? T.expansion : T.classic);
    if (c.hardcore) chip(T.hardcore, 'warn');
    if (c.died) chip(T.died, 'bad');
    if (c.damaged) chip(T.damaged, 'bad');
    if (c.archived && c.archived.length) chip(fmt(T.archivedCopies, { n: c.archived.length }));
    const w = when(c.lastPlayed, now());
    const last = el('p', 'cs-last', w ? fmt(T.lastPlayed, { when: w }) : T.lastUnknown);
    const acts = el('div', 'cs-acts');
    const del = btn(T.delete, { variant: 'danger', key: 'delete-' + c.name });
    del.setAttribute('aria-label', T.delete + ' ' + c.name);
    del.disabled = busy() && !c.active;
    del.addEventListener('click', () => openDelete(c, del));
    S.keys[del.dataset.key] = del;
    if (!c.active) { // the hero in the game has the badge instead of a Switch
      const sw = btn(T.switch, { variant: 'primary', key: 'switch-' + c.name });
      sw.setAttribute('aria-label', fmt(T.switchTo, { name: c.name }));
      sw.disabled = !caps().switch || !!c.damaged || busy();
      sw.addEventListener('click', () => openSwitch(c, sw));
      S.keys[sw.dataset.key] = sw;
      acts.appendChild(sw);
    }
    acts.appendChild(del);
    li.append(top, chips, last);
    if (c.damaged) li.appendChild(el('p', 'cs-warn', c.damaged));
    li.appendChild(acts);
    return li;
  }

  // a hero the game has not saved yet is not in the folder listing (docs/charselect.md): the one just created, or playing, shows as "Creating"
  // with the reason, and a parked hero with no save (v.unsaved) says "not saved yet" instead of looking like nothing happened
  function pendingCard(name) {
    const li = el('li', 'cs-card cs-pending');
    li.dataset.key = 'char-pending-' + name; li.dataset.state = 'unsaved';
    const top = el('div', 'cs-top'), id = el('div', 'cs-id');
    id.append(el('h3', 'cs-name', name), el('p', 'cs-sub', fmt(T.pendingSub, { name })));
    top.append(el('span', 'cs-mark', name.slice(0, 1)), id);
    const chips = el('div', 'cs-chips'); chips.appendChild(el('span', 'cs-chip', T.unsavedChip));
    li.append(top, chips);
    return li;
  }
  function unsavedCard(name) {
    const li = el('li', 'cs-card cs-unsaved');
    li.dataset.key = 'char-unsaved-' + name; li.dataset.state = 'unsaved';
    const top = el('div', 'cs-top'), id = el('div', 'cs-id');
    id.append(el('h3', 'cs-name', name), el('p', 'cs-sub', T.unsavedSub));
    top.append(el('span', 'cs-mark', name.slice(0, 1)), id);
    const chips = el('div', 'cs-chips'); chips.appendChild(el('span', 'cs-chip', T.unsavedChip));
    li.append(top, chips);
    return li;
  }

  function newTile() {
    const li = el('li', 'cs-card cs-newcard');
    li.dataset.key = 'new-tile';
    const b = btn(T.newTile, { key: 'new-tile-btn' });
    b.classList.add('cs-newbtn');
    b.disabled = !S.rules || !caps().create || busy();
    b.addEventListener('click', () => openSetup(b));
    S.keys['new-tile-btn'] = b;
    li.append(b, el('p', 'cs-sub', T.newTileSub));
    return li;
  }

  function deletedRow(a) {
    const li = el('li', 'cs-delrow');
    li.dataset.key = 'deleted-' + a.id;
    const text = el('div', 'cs-deltext');
    text.append(el('b', '', a.name), el('span', 'cs-sub', delMeta(a)));
    const b = btn(T.restore, { key: 'restore-' + a.id });
    b.setAttribute('aria-label', T.restore + ' ' + a.name);
    b.disabled = !caps().restore || busy();
    b.addEventListener('click', () => openRestore(a, b));
    S.keys[b.dataset.key] = b;
    li.append(text, b);
    return li;
  }
  const delMeta = (a) => {
    const w = when(a.archivedAt, now());
    return a.level ? fmt(T.deletedMeta, { level: a.level, class: className(a.class, a.class), when: w }) : fmt(T.deletedMetaNoLevel, { when: w });
  };

  function panel(titleText, body, retry) {
    const p = el('section', 'cs-state');
    p.setAttribute('role', 'status');
    p.append(el('h2', '', titleText), el('p', '', body));
    if (retry) { const b = btn(T.retry, { variant: 'primary', key: 'retry' }); b.addEventListener('click', () => refresh()); p.appendChild(b); }
    return p;
  }

  function draw() {
    S.keys = {};
    const kids = [];
    const v = S.view;
    if (!v && !S.err) kids.push(panel(T.title, T.loading));
    else if (!v) {
      const e = S.err;
      const m = { off: [T.errOffTitle, T.errOffBody], no_save_dir: [T.errNoSaveTitle, T.errNoSaveBody], noanswer: [T.errNoAnswerTitle, T.errNoAnswerBody] }[e.code];
      kids.push(m ? panel(m[0], m[1], e.code !== 'off') : panel(T.errOtherTitle, e.text || T.noAnswer, true));
    } else {
      nowEl.textContent = v.active ? fmt(T.playingNow, { name: v.active }) : '';
      const sec = el('section', 'cs-sec');
      const h = el('h2', '', T.heroes);
      sec.appendChild(h);
      const c = caps();
      if (!c.switch && c.why) { const w = el('p', 'cs-why', fmt(T.switchOff, { why: c.why })); w.id = 'cs-why'; sec.appendChild(w); }
      const listed = (n) => (v.characters || []).some((x) => String(x.name).toLowerCase() === String(n).toLowerCase());
      const creating = (v.switch && v.switch.creating && v.switch.to) || (S.pend && S.pend.creating && S.pend.to) || '';
      const waiting = creating && !listed(creating) ? creating : (v.active && !listed(v.active) ? v.active : '');
      const unsaved = (v.unsaved || []).filter((n) => !listed(n) && n !== waiting);
      if (!(v.characters || []).length && !waiting && !unsaved.length) sec.appendChild(panel(T.emptyTitle, T.emptyBody));
      const ul = el('ul', 'cs-grid');
      ul.setAttribute('aria-label', T.heroes);
      if (waiting) ul.appendChild(pendingCard(waiting));
      for (const ch of v.characters || []) ul.appendChild(card(ch));
      for (const n of unsaved) ul.appendChild(unsavedCard(n));
      ul.appendChild(newTile());
      sec.appendChild(ul);
      kids.push(sec);
      const del = el('section', 'cs-sec cs-deleted');
      del.appendChild(el('h2', '', T.deleted + ((v.deleted || []).length ? ' (' + v.deleted.length + ')' : '')));
      if (!(v.deleted || []).length) del.appendChild(el('p', 'cs-sub', T.deletedEmpty));
      else { const dl = el('ul', 'cs-dellist'); for (const a of v.deleted) dl.appendChild(deletedRow(a)); del.appendChild(dl); }
      kids.push(del);
    }
    main.replaceChildren(...kids);
    newTop.hidden = !v || !!S.setup;
    newTop.disabled = !v || !S.rules || !caps().create || busy();
    S.keys['new-top'] = newTop;
    const st = strip(v, S.pend, now(), T);
    stripEl.hidden = !st.active && !st.failed;
    stripEl.textContent = st.text;
    stripEl.dataset.state = st.failed ? 'failed' : 'busy';
    return st;
  }

  // ---- reading ----
  let timer = null, since = 0;
  async function refresh() {
    const j = await d.get(ROUTE);
    if (j && j.schema === 'watch.characters/1') {
      S.view = j; S.err = null; S.waiting = false;
      if (S.pend && !j.switch && j.active === S.pend.to) { setNote('good', fmt(T.doneSwitch, { name: j.active })); S.pend = null; }
    } else if (S.pend) {
      S.waiting = true; // the bot is restarting: keep the last view, the strip says so
    } else if (j && j.code) S.err = { code: j.code, text: refusalText(j, T) }, S.view = null;
    else S.err = { code: 'noanswer' }, S.view = null;
    const st = draw();
    if (S.setup && STEPS[S.setup.step] === 'game') drawSetup(false); // the other steps keep what is typed
    schedule(st);
    applyPendingPlan();
    return j;
  }
  function schedule(st) {
    if (timer) return;
    if (st.active && (!since || now() - since < GIVE_UP_MS)) {
      if (!since) since = now();
      timer = d.later(() => { timer = null; refresh(); }, POLL_MS);
    } else if (!st.active) since = 0;
  }
  async function loadRules() {
    const j = await d.get(RULES);
    S.rules = j && j.schema === 'watch.characters.rules/1' ? j : null;
  }

  // ---- the sheet: one modal at a time, Escape and the scrim close it, Tab stays inside ----
  function closeSheet() {
    if (!S.sheet) return;
    const key = S.sheet.opener;
    S.sheet = null;
    sheetWrap.hidden = true;
    sheetCard.replaceChildren();
    const t = (key && S.keys[key]) || (key === 'new-top' ? newTop : null);
    (t && !t.disabled ? t : main).focus();
  }
  function openSheet(o) {
    S.sheet = { opener: o.opener, focus: [] };
    const h = el('h2', '', o.title);
    h.id = 'cs-sheet-title';
    const err = el('p', 'cs-err', '');
    err.hidden = true; err.setAttribute('role', 'alert');
    const row = el('div', 'cs-row');
    const no = btn(o.noLabel || T.cancel, { variant: 'ghost', key: 'sheet-cancel' });
    no.addEventListener('click', closeSheet);
    row.appendChild(no);
    let go = null;
    if (o.goLabel) {
      go = btn(o.goLabel, { variant: o.danger ? 'danger' : 'primary', key: 'sheet-go' });
      go.id = 'cs-go';
      go.disabled = !!o.goOff;
      row.appendChild(go);
    }
    sheetCard.replaceChildren(h, ...(o.body || []), err, row);
    sheetWrap.dataset.kind = o.kind;
    sheetWrap.hidden = false;
    S.sheet.focus = [...(o.fields || []), no, go].filter(Boolean);
    S.sheet.err = err; S.sheet.go = go; S.sheet.no = no;
    (o.first || go || no).focus();
    if (go) go.addEventListener('click', async () => {
      go.disabled = true; no.disabled = true;
      err.hidden = true;
      const out = await o.run();
      no.disabled = false;
      if (out && out.ok) { closeSheet(); return; }
      go.disabled = o.goOff ? o.goOff() : false;
      err.hidden = false; err.textContent = out && out.text ? out.text : T.noAnswer;
      refresh(); // read back: the list shows what really is
    });
    return S.sheet;
  }
  sheetWrap.addEventListener('click', (e) => { if (e.target === sheetWrap) closeSheet(); });
  sheetWrap.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') { e.preventDefault(); closeSheet(); return; }
    if (e.key === 'Tab' && S.sheet) {
      const f = S.sheet.focus.filter((n) => !n.hidden && !n.disabled);
      if (!f.length) return;
      const i = f.indexOf(doc.activeElement), n = e.shiftKey ? (i <= 0 ? f.length - 1 : i - 1) : (i === f.length - 1 ? 0 : i + 1);
      e.preventDefault();
      f[n].focus();
    }
  });
  doc.addEventListener && doc.addEventListener('keydown', (e) => { if (e.key === 'Escape' && S.sheet && !sheetWrap.contains(e.target)) closeSheet(); });

  // a press: post, then read the list back; the result is judged by what the list says
  async function act(route, body, verify, ok) {
    const j = await d.post(route, body);
    if (!j || j.ok === false || j.schema !== 'watch.characters.result/1') {
      refresh();
      return { ok: false, text: refusalText(j, T) };
    }
    await ok(j);
    const v = await refresh();
    const bad = v && v.schema === 'watch.characters/1' ? verify(v, j) : '';
    if (bad) setNote('warn', bad);
    return { ok: true };
  }

  function openSwitch(c, opener) {
    const run = () => act(ROUTE + '/switch', { name: c.name }, () => '', (j) => {
      S.pend = { to: c.name, from: S.view && S.view.active, at: now() };
      setNote('good', fmt(T.startedSwitch, { name: c.name }));
    });
    openSheet({ kind: 'switch', opener: opener.dataset.key, title: fmt(T.switchTitle, { name: c.name }), body: [el('p', '', fmt(T.switchBody, { name: c.name }))], goLabel: fmt(T.switchTo, { name: c.name }), run });
  }

  function openDelete(c, opener) {
    if (c.active) {
      openSheet({ kind: 'delete-active', opener: opener.dataset.key, title: fmt(T.deleteActiveTitle, { name: c.name }), body: [el('p', '', fmt(T.deleteActive, { name: c.name }))], noLabel: T.close });
      return;
    }
    const lab = el('label', 'cs-label', fmt(T.deleteTypeLabel, { name: c.name }));
    const input = doc.createElement('input');
    input.className = 'cs-input'; input.id = 'cs-typed'; input.type = 'text';
    input.setAttribute('autocomplete', 'off'); input.setAttribute('autocapitalize', 'off'); input.setAttribute('spellcheck', 'false');
    lab.htmlFor = 'cs-typed';
    const body = [el('p', '', fmt(T.deleteBody1, { name: c.name })), el('p', '', fmt(T.deleteBody2, { name: c.name })), lab, input];
    const sh = openSheet({
      kind: 'delete', opener: opener.dataset.key, title: fmt(T.deleteTitle, { name: c.name }), body, fields: [input], first: input, danger: true,
      goLabel: fmt(T.deleteGo, { name: c.name }), goOff: () => input.value !== c.name,
      run: () => act(ROUTE + '/delete', { name: c.name, confirm: input.value }, (v) => ((v.characters || []).some((x) => x.name === c.name) ? fmt(T.gone, { name: c.name }) : ''),
        (j) => setNote('good', fmt(T.doneDelete, { name: c.name, archive: j.archive || '' }))),
    });
    const sync = () => { sh.go.disabled = input.value !== c.name; };
    input.addEventListener('input', sync);
    input.addEventListener('keydown', (e) => { if (e.key === 'Enter' && !sh.go.disabled) { e.preventDefault(); sh.go.click(); } });
  }

  function openRestore(a, opener) {
    openSheet({
      kind: 'restore', opener: opener.dataset.key, title: fmt(T.restoreTitle, { name: a.name }), body: [el('p', '', fmt(T.restoreBody, { name: a.name, meta: delMeta(a) }))], goLabel: fmt(T.restoreGo, { name: a.name }),
      run: () => act(ROUTE + '/restore', { archive: a.id }, (v) => ((v.characters || []).some((x) => x.name === a.name) ? '' : fmt(T.missing, { name: a.name })),
        () => setNote('good', fmt(T.doneRestore, { name: a.name }))),
    });
  }

  // ---- the Setup page: one view in place of the list, five steps, a button per step (card uisetup, ADR 0034) ----
  // The steps: the game is ready, the name, the class, the plan from the vetted list, softcore or hardcore (with the summary and Start).
  // Nothing here asks a live question: every pick is made once, here. The plan list is read from the build picker the hero
  // already has (GET /api/hero/build); a class that is not playing yet has no list, and the page says so in words.
  const STEPS = ['game', 'name', 'class', 'plan', 'mode'];
  const PLAN_KEY = 'd2setupplan';
  const planStore = () => d.store || { get: () => '', set: () => {} };

  function planOptions(view, cls) {
    const out = [];
    for (const c of (view && view.cards) || []) {
      if (String(c.class || '').toLowerCase() !== cls) continue;
      const vs = c.variants || [];
      const v = vs.find((x) => x.recommended) || vs.find((x) => x.default) || vs[0];
      if (!v) continue;
      out.push({ build: v.name, name: c.name, style: c.identity || '', tested: v.tier === 'supported' });
    }
    return out;
  }

  // gameState says in plain words whether a hero can be made now; text is '' when it can.
  function gameState() {
    if (!S.view) {
      const e = S.err || {};
      const code = e.code === 'off' ? T.gameOff : e.code === 'no_save_dir' ? T.gameNoSave : T.gameNoAnswer;
      return { ok: false, text: code, retry: true };
    }
    if (!S.rules) return { ok: false, text: T.rulesMissing, retry: true };
    if (!caps().create) return { ok: false, text: fmt(T.createOff, { why: caps().why || '' }), retry: true };
    if (busy()) return { ok: false, text: T.gameBusy, retry: true };
    return { ok: true, text: T.gameOk };
  }

  function closeSetup() {
    if (!S.setup) return;
    const opener = S.setup.opener;
    S.setup = null;
    setupEl.hidden = true; setupEl.replaceChildren();
    main.hidden = false; title.textContent = T.title;
    draw();
    const t = (opener && S.keys[opener]) || (opener === 'new-top' ? newTop : null);
    (t && !t.disabled ? t : main).focus();
  }

  function openSetup(opener) {
    if (S.setup) return;
    S.setup = { step: 0, name: '', cls: '', plan: '', hard: false, plans: [], planErr: false, err: '', opener: opener && opener.dataset ? opener.dataset.key : opener || '' };
    main.hidden = true; newTop.hidden = true; setupEl.hidden = false;
    title.textContent = T.setupTitle;
    drawSetup(true);
  }

  const stepOk = (u) => {
    const r = S.rules;
    const k = STEPS[u.step];
    if (k === 'game') return gameState().ok;
    if (k === 'name') return !!r && checkName(u.name, r, S.view && S.view.characters, T).ok;
    if (k === 'class') return !!u.cls;
    return true;
  };

  function radio(group, value, label, sub, checked, off, onPick) {
    const lb = el('label', 'cs-opt');
    lb.dataset.value = value;
    const rd = doc.createElement('input');
    rd.type = 'radio'; rd.name = group; rd.value = value; rd.checked = !!checked; rd.disabled = !!off;
    rd.addEventListener('change', () => onPick(value));
    const tx = el('span', 'cs-opt-text');
    tx.append(el('b', 'cs-opt-name', label));
    for (const s of [].concat(sub || [])) if (s) tx.append(el('span', 'cs-opt-sub', s));
    lb.append(rd, tx);
    return { lb, rd };
  }

  async function loadPlans(u) {
    u.plans = []; u.planErr = false;
    if (!u.cls) return;
    const j = await d.get('/api/hero/build');
    u.plans = j && !j.code ? planOptions(j, u.cls) : [];
    u.planErr = !j || !!j.code;
    if (S.setup === u && STEPS[u.step] === 'plan') drawSetup(false);
  }

  function drawSetup(focusHead) {
    const u = S.setup;
    if (!u) return;
    const r = S.rules, k = STEPS[u.step], last = u.step === STEPS.length - 1;
    const focus = [];
    const head = el('h2', 'cs-setup-h', T.steps[k].title);
    head.id = 'cs-setup-h'; head.tabIndex = -1;
    const prog = el('p', 'cs-step', fmt(T.setupStep, { n: u.step + 1, total: STEPS.length, what: T.steps[k].short }));
    prog.setAttribute('role', 'status');
    const body = el('div', 'cs-setup-body');
    if (T.steps[k].intro) body.append(el('p', 'cs-sub', T.steps[k].intro));
    const hint = el('p', 'cs-hint', '');
    hint.id = 'cs-hint'; hint.setAttribute('role', 'status');
    const err = el('p', 'cs-err', u.err || '');
    err.hidden = !u.err; err.setAttribute('role', 'alert');
    const row = el('div', 'cs-row');
    const back = btn(u.step === 0 ? T.setupLeave : T.back, { variant: 'ghost', key: 'setup-back' });
    back.addEventListener('click', () => { if (u.step === 0) closeSetup(); else { u.step--; u.err = ''; drawSetup(true); } });
    const go = btn(last ? T.startBlank : T.next, { variant: 'primary', key: 'setup-next' });
    go.id = 'cs-go';
    row.append(back, go);
    const syncGo = () => { go.disabled = !stepOk(u); };

    if (k === 'game') {
      const g = gameState();
      const box = el('p', g.ok ? 'cs-gameok' : 'cs-gamebad', g.text);
      box.setAttribute('role', 'status'); box.dataset.state = g.ok ? 'ok' : 'problem';
      body.append(box);
      if (g.retry) {
        const again = btn(T.gameAgain, { key: 'setup-recheck' });
        again.addEventListener('click', async () => { again.disabled = true; await Promise.all([loadRules(), refresh()]); drawSetup(false); });
        body.append(again); focus.push(again);
      }
    } else if (k === 'name') {
      const lab = el('label', 'cs-label', T.nameLabel);
      const input = doc.createElement('input');
      input.className = 'cs-input'; input.id = 'cs-name'; input.type = 'text'; lab.htmlFor = 'cs-name'; input.value = u.name;
      input.setAttribute('autocomplete', 'off'); input.setAttribute('autocapitalize', 'off'); input.setAttribute('spellcheck', 'false');
      input.setAttribute('aria-describedby', 'cs-hint');
      const sync = () => {
        u.name = input.value;
        const n = checkName(u.name, r, S.view && S.view.characters, T);
        hint.textContent = n.text; hint.dataset.level = n.level;
        input.setAttribute('aria-invalid', String(n.level === 'bad'));
        syncGo();
      };
      input.addEventListener('input', sync);
      input.addEventListener('keydown', (e) => { if (e.key === 'Enter' && !go.disabled) { e.preventDefault(); go.click(); } });
      body.append(lab, input, hint); focus.push(input);
      u.first = input;
      sync();
    } else if (k === 'class') {
      const fs = el('fieldset', 'cs-opts');
      fs.append(el('legend', '', T.classLabel));
      for (const c of (r && r.classes) || []) {
        const o = radio('cs-class', c.id, c.name, '', u.cls === c.id, false, (v) => { u.cls = v; u.plan = ''; syncGo(); });
        o.lb.dataset.class = c.id;
        fs.append(o.lb); focus.push(o.rd);
      }
      body.append(fs);
    } else if (k === 'plan') {
      const fs = el('fieldset', 'cs-opts');
      fs.append(el('legend', '', T.steps.plan.title));
      for (const p of u.plans) {
        const o = radio('cs-plan', p.build, p.name, [p.style, p.tested ? T.planTested : T.planNewer], u.plan === p.build, false, (v) => { u.plan = v; });
        o.lb.dataset.plan = p.build;
        fs.append(o.lb); focus.push(o.rd);
      }
      const own = radio('cs-plan', '', T.planOwn, T.planOwnSub, u.plan === '', false, (v) => { u.plan = v; });
      own.lb.dataset.plan = 'own';
      fs.append(own.lb); focus.push(own.rd);
      body.append(fs);
      if (!u.plans.length) body.append(el('p', 'cs-sub', fmt(T.planNone, { class: className(u.cls, u.cls) })));
    } else if (k === 'mode') {
      const fs = el('fieldset', 'cs-opts');
      fs.append(el('legend', '', T.steps.mode.title));
      const soft = radio('cs-mode', 'soft', T.softcore, T.softcoreSub, !u.hard, false, () => { u.hard = false; });
      const hardOff = !(r && r.hardcore);
      const hard = radio('cs-mode', 'hard', T.hardcoreName, hardOff ? T.hardcoreNote : T.hardcoreSub, u.hard && !hardOff, hardOff, () => { u.hard = true; });
      soft.lb.dataset.mode = 'soft'; hard.lb.dataset.mode = 'hard';
      fs.append(soft.lb, hard.lb); focus.push(soft.rd, hard.rd);
      body.append(fs, el('p', 'cs-sub', T.modeSame));
      const sum = el('dl', 'cs-sum');
      const plan = u.plans.find((p) => p.build === u.plan);
      for (const [a, b] of [[T.nameLabel, u.name], [T.classLabel, className(u.cls, u.cls)], [T.planLabel, plan ? plan.name : T.planOwn]]) sum.append(el('dt', '', a), el('dd', '', b));
      body.append(sum, el('p', 'cs-sub', fmt(T.startNote, { name: u.name })));
      go.textContent = fmt(T.startGo, { name: u.name });
    }
    go.addEventListener('click', async () => {
      if (go.disabled) return;
      if (!last) { u.step++; u.err = ''; if (STEPS[u.step] === 'plan') { u.plans = []; loadPlans(u); } drawSetup(true); return; }
      go.disabled = true; back.disabled = true;
      const res = await act(ROUTE, { name: u.name, class: u.cls, hardcore: !!u.hard }, () => '', () => {
        S.pend = { to: u.name, from: S.view && S.view.active, at: now(), creating: true };
        if (u.plan) planStore().set(PLAN_KEY, JSON.stringify({ hero: u.name, build: u.plan, plan: (u.plans.find((p) => p.build === u.plan) || {}).name || '' }));
        setNote('good', fmt(T.startedCreate, { name: u.name }));
      });
      if (res.ok) { closeSetup(); return; }
      u.err = res.text; back.disabled = false; go.disabled = false;
      drawSetup(false);
    });
    setupEl.replaceChildren(prog, head, body, err, row);
    setupEl.dataset.step = k;
    S.setup.focus = [...focus, back, go];
    if (k !== 'game' || !gameState().ok) syncGo(); else go.disabled = false;
    if (focusHead) (k === 'name' && u.first ? u.first : head).focus();
  }
  setupEl.addEventListener('keydown', (e) => { if (e.key === 'Escape') { e.preventDefault(); closeSetup(); } });

  // The plan picked at setup is set once the new hero is playing (the create call takes no plan): read the picker, post the pick,
  // keep it until the hero is in the game; a refusal other than "not in a game yet" is said in words and dropped.
  let planBusy = false;
  async function applyPendingPlan() {
    if (planBusy) return;
    let p = null;
    try { p = JSON.parse(planStore().get(PLAN_KEY) || 'null'); } catch (e) { p = null; }
    if (!p || !S.view || S.view.switch || S.view.active !== p.hero) return;
    planBusy = true;
    try {
      const j = await d.post('/api/hero/build', { build: p.build, confirm: false });
      if (j && j.ok) { planStore().set(PLAN_KEY, ''); setNote('good', fmt(T.planSet, { name: p.hero, plan: p.plan })); return; }
      if (j && j.code === 'no_hero') return; // not in a game yet: the next read tries again
      planStore().set(PLAN_KEY, '');
      setNote('warn', fmt(T.planNotSet, { name: p.hero, why: (j && (j.reason || j.error)) || T.noAnswer }));
    } finally { planBusy = false; }
  }
  newTop.addEventListener('click', () => openSetup(newTop));

  if (d.overlays) d.overlays.register('characters-sheet', sheetWrap, closeSheet); // the page's one modal: Escape and the one-at-a-time rule are the manager's (docs/ui-overlays.md)

  async function start() {
    draw();
    await Promise.all([loadRules(), refresh()]);
    draw();
    // the first run: no hero at all, or the link asked for it (?new=1), opens the Setup page once
    const v = S.view;
    if (!S.auto) {
      S.auto = true;
      const empty = !!v && !(v.characters || []).length && !v.active && !(v.unsaved || []).length;
      if ((d.openNew || empty) && gameState().ok) openSetup('new-top');
    }
    return S;
  }
  return { start, refresh, draw, state: S, openSetup, closeSetup, closeSheet, main, setupEl };
}

// ---- the page in a browser ----
// planLocal keeps the plan picked at setup until the new hero plays (localStorage; a blocked store falls back to memory).
function planLocal() {
  let mem = '';
  return {
    get: (k) => { try { return localStorage.getItem(k) || mem; } catch (e) { return mem; } },
    set: (k, v) => { mem = v; try { if (v) localStorage.setItem(k, v); else localStorage.removeItem(k); } catch (e) { /* memory only */ } },
  };
}
async function boot() {
  const doc = document, qs = new URLSearchParams(location.search);
  let theme = 'dark';
  try { theme = localStorage.getItem('d2theme') || 'dark'; } catch (e) { /* storage blocked */ }
  if (/^(dark|light|auto)$/.test(qs.get('theme') || '')) theme = qs.get('theme');
  doc.documentElement.dataset.theme = /^(light|auto)$/.test(theme) ? theme : 'dark';
  const json = (r) => r.json().catch(() => null);
  const get = (p) => fetch(p, { cache: 'no-store' }).then(json).catch(() => null);
  let cfg = {};
  try { cfg = (await get('/api/config')) || {}; } catch (e) { /* the post says so */ }
  const base = cfg.answerBase || (cfg.answerPort ? location.protocol + '//' + location.hostname + ':' + cfg.answerPort : '');
  const post = (p, b) => fetch(base + p, { method: 'POST', credentials: 'include', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(b || {}) }).then(json).catch(() => null);
  const texts = await get('/watch/characters.json');
  const root = doc.getElementById('cs-root');
  if (!texts || !root) { if (root) root.textContent = 'The Characters page could not load its texts.'; return; }
  let overlays = null;
  try { overlays = (await import('/watch/overlay.js')).overlays; } catch (e) { /* the sheet closes itself on Escape */ }
  mountCharacters({ doc, root, overlays, get, post, openNew: qs.get('new') === '1', store: planLocal(), later: (f, ms) => setTimeout(f, ms), texts, now: Date.now }).start();
}
if (typeof document !== 'undefined' && document.body && document.body.dataset && document.body.dataset.chars !== undefined) boot();
