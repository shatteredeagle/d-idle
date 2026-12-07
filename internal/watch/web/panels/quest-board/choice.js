// The item choice UI (docs/design/imbue-socket-ui-2026-12-07.md section 4, card choiceui): the words and the sheet for Charsi's
// imbue, Larzuk's sockets and Anya's personalize, from `choice` / `choices` of GET /api/quests. The player picks one item in a
// radio list, confirms in a dialog (the reward is permanent) and the page posts choose with the view's nonce and confirm:true;
// "Decide later" posts choose/skip and never uses the reward. The score hint is a guide, labelled so, never preselected and never
// "recommended". No colour-only signal: every state has words. textContent only; requests go through ctx.post.

const TITLE = { imbue: 'Choose your imbue', sockets: 'Choose your sockets', personalize: 'Choose an item to personalize' };
const BUTTON = { imbue: 'Use your imbue', sockets: 'Use your sockets', personalize: 'Personalize an item' };
const VERB = { imbue: 'imbue', sockets: 'add sockets to', personalize: 'personalize' };
const SORTS = [['hint', 'By score hint'], ['slot', 'By slot'], ['name', 'By name']];

// What each typed refusal says. Codes are the API's (docs/questboard.md "Item choice") and the game's own spend refusals.
export const REFUSAL = {
  list_changed: 'The list changed (an item moved or was sold). It is refreshed: check it and choose again.',
  not_a_candidate: 'That item can no longer take the reward. The list is refreshed: choose again.',
  choice_taken: 'Another item is already chosen. Cancel that choice first if you want to change it.',
  reward_spent: 'This reward has already been used.',
  not_choosing: 'Nothing is waiting for a choice any more.',
  choice_unavailable: 'The game cannot list items right now. Try again in a moment.',
  already_applied: 'It already started, so it cannot be cancelled or put off.',
  not_in_range: 'Your hero will walk to the NPC first.',
  reward_unavailable: 'The game says this reward is not available (it may already be used).',
  cursor_busy: 'The hero is holding something on the cursor. It will retry when the hand is free.',
  no_such_item: 'The item is gone. Choose again.',
  not_eligible: 'The game does not accept that item for this reward. Choose another.',
};
const STALE = { list_changed: 1, not_a_candidate: 1, no_such_item: 1, not_eligible: 1 };

export const refusalText = (j) => (j && REFUSAL[j.code]) || (j && (j.reason || j.error)) || 'The game did not take that. Try again.';

export function titleOf(c) { return TITLE[c.service] || 'Choose an item'; }
export function buttonOf(c) { return BUTTON[c.service] || 'Choose an item'; }
export function hintText(h) {
  if (!h || typeof h.gearScoreDelta !== 'number') return '';
  const d = h.gearScoreDelta;
  return 'Score hint ' + (d > 0 ? '+' : d < 0 ? '-' : '') + Math.abs(d).toFixed(1) + ' (guide only)';
}
export function lineOf(c) {
  const who = c.npc || 'The NPC';
  if (c.deferred) return 'Reward unused, you can use it any time.';
  const act = { imbue: 'imbue', sockets: 'add sockets to', personalize: 'personalize' }[c.service] || 'use the reward on';
  return who + ' will ' + act + ' one item. It happens once and cannot be undone. Nothing is picked for you.';
}
export function statusLine(c) { return c && !c.deferred ? 'Waiting for you: ' + (c.service === 'imbue' ? 'choose the imbue' : c.service === 'sockets' ? 'choose the sockets' : 'choose an item to personalize') : ''; }

// choiceFor finds the choice of one chunk in a view (Journey rows), or null.
export function choiceFor(v, quest, chunk) {
  return ((v && v.choices) || []).find((c) => c.quest === quest && c.chunk === chunk) || null;
}

// sortCands: a new array; the order never implies a recommendation, so the key is shown next to it.
export function sortCands(items, key) {
  const a = (items || []).slice();
  const byName = (x, y) => String(x.name).localeCompare(String(y.name));
  if (key === 'name') return a.sort(byName);
  if (key === 'slot') return a.sort((x, y) => String(x.slot || '').localeCompare(String(y.slot || '')) || byName(x, y));
  const h = (x) => (x.hint && typeof x.hint.gearScoreDelta === 'number' ? x.hint.gearScoreDelta : -Infinity);
  return a.sort((x, y) => h(y) - h(x) || byName(x, y));
}

// createChoiceUI makes the sheet and the dialog of one panel. hooks.redraw() re-renders the panel after a change.
export function createChoiceUI(ctx, hooks = {}) {
  const st = { open: false, quest: '', chunk: '', sel: 0, sort: 'hint', say: '', confirm: false, nonce: '', busy: false, focus: '', choice: null };
  // The shell owns overlays: the sheet is the panel's tile sheet (covers its tile, floats over a short one).
  const ts = ctx.tileSheet ? ctx.tileSheet('self') : { el: ctx.el('div', 'ch-sheet-host'), place() {} }, back = ts.el;
  back.hidden = true;
  const live = ctx.el('div', 'ch-live');
  live.setAttribute('role', 'status');
  live.setAttribute('aria-live', 'polite');
  ctx.body.append(live);
  let sig = '';

  function say(t) { st.say = t; live.textContent = t; }
  function btn(text, cls, key, fn) {
    const b = ctx.el('button', cls, text);
    b.type = 'button';
    b.dataset.key = key;
    b.addEventListener('click', () => fn(b));
    return b;
  }
  const route = (q, tail) => '/api/quests/' + encodeURIComponent(q) + '/choose' + tail;
  const cur = () => st.choice;
  const item = () => ((cur() && cur().candidates) || []).find((x) => x.item === st.sel) || null;

  async function skip(c) {
    const j = await ctx.post(route(c.quest, '/skip'), { chunk: c.chunk });
    if (j && j.ok === false) { ctx.toast('warn', refusalText(j)); say(refusalText(j)); }
    else if (j) { say('Decided later. The reward is unused and the Journey keeps it.'); close(); }
    ctx.refresh();
    return j;
  }
  async function cancelPick(c) {
    const j = await ctx.post(route(c.quest, '/cancel'), { chunk: c.chunk });
    if (j && j.ok === false) { ctx.toast('warn', refusalText(j)); say(refusalText(j)); } else if (j) say('Choice cancelled.');
    ctx.refresh();
    return j;
  }
  // The one place choose is posted: only from the confirm dialog's second button, with the nonce the dialog opened on.
  async function confirmChoose() {
    const c = cur(), it = item();
    if (!c || !it || st.busy) return null;
    st.busy = true;
    const body = { chunk: c.chunk, item: it.item, nonce: st.nonce, confirm: true };
    const j = await ctx.post(route(c.quest, ''), body);
    st.busy = false;
    st.confirm = false;
    if (j && j.ok === false) {
      say(refusalText(j));
      if (STALE[j.code]) st.sel = 0;
      ctx.toast('warn', refusalText(j));
    } else if (j) {
      say('Choice recorded. ' + (c.npc || 'The NPC') + ' will get to it: your hero walks there first if needed.');
    }
    st.focus = '';
    draw();
    ctx.refresh();
    return j;
  }

  function open(c, opener) {
    st.open = true;
    st.quest = c.quest;
    st.chunk = c.chunk;
    st.choice = c;
    st.nonce = c.nonce;
    st.sel = 0;
    st.confirm = false;
    st.sort = (c.candidates || []).some((x) => x.hint) ? 'hint' : 'name';
    st.opener = opener || null;
    st.focus = 'close';
    ts.place();
    draw(true);
  }
  function close() {
    st.open = false;
    st.confirm = false;
    back.hidden = true;
    sig = '';
    ctx.ui.clear(back);
    if (st.opener && st.opener.focus) st.opener.focus();
  }

  // update takes the latest view: a changed list while the sheet is open drops the selection and says so.
  function update(v) {
    if (!st.open) return;
    const c = choiceFor(v, st.quest, st.chunk) || (v && v.choice && v.choice.quest === st.quest && v.choice.chunk === st.chunk ? v.choice : null);
    if (!c) { say('Nothing is waiting for a choice any more.'); close(); return; }
    if (c.nonce !== st.nonce || (st.sel && !(c.candidates || []).some((x) => x.item === st.sel))) {
      if (st.sel || st.confirm) say('The list changed (an item moved or was sold). It is refreshed: choose again.');
      st.sel = 0;
      st.confirm = false;
      st.nonce = c.nonce;
    }
    st.choice = c;
    draw();
  }

  function trap(e) {
    const k = e.key;
    if (k === 'Escape') {
      if (e.preventDefault) e.preventDefault();
      if (st.confirm) { st.confirm = false; st.focus = 'sel'; draw(true); } else close();
      return;
    }
    if (k !== 'Tab') return;
    const fs = focusables([...back.children][0] || back);
    if (!fs.length) return;
    const first = fs[0], last = fs[fs.length - 1], at = e.target;
    if (e.shiftKey && at === first) { if (e.preventDefault) e.preventDefault(); last.focus(); }
    else if (!e.shiftKey && at === last) { if (e.preventDefault) e.preventDefault(); first.focus(); }
  }
  function focusables(n) {
    const o = [];
    (function w(x) { if ((x.tag === 'button' || x.tag === 'input' || x.tagName === 'BUTTON' || x.tagName === 'INPUT') && !x.disabled && !x.hidden) o.push(x); (x.children ? [...x.children] : []).forEach(w); })(n);
    return o;
  }
  back.addEventListener('keydown', trap);
  back.addEventListener('focusin', (e) => { if (e.target && e.target.dataset && e.target.dataset.key) st.focus = e.target.dataset.key; });

  function candCard(it, c, grp) {
    const lab = ctx.el('label', 'ch-cand');
    lab.dataset.item = String(it.item);
    lab.dataset.quality = it.quality || '';
    const r = ctx.el('input', 'ch-radio');
    r.type = 'radio';
    r.name = 'ch-pick';
    r.value = String(it.item);
    r.checked = st.sel === it.item;
    r.dataset.key = 'pick-' + it.item;
    r.addEventListener('change', () => { st.sel = it.item; st.focus = 'pick-' + it.item; draw(); });
    const body = ctx.el('span', 'ch-body');
    const head = ctx.el('span', 'ch-name');
    head.append(ctx.el('b', '', it.name), ctx.el('span', 'ch-where', ' ' + [it.quality, it.slot, it.where === 'worn' ? 'worn' : 'in your pack'].filter(Boolean).join(', ')));
    body.append(head);
    if ((it.stats || []).length) { const s = ctx.el('span', 'ch-stats'); s.append(ctx.el('span', 'ch-k', 'Now: '), ctx.el('span', '', it.stats.join('; '))); body.append(s); }
    const a = ctx.el('span', 'ch-adds');
    a.append(ctx.el('span', 'ch-k', 'The reward adds: '), ctx.el('span', '', (it.adds && it.adds.text) || ''));
    body.append(a);
    if (it.adds && it.adds.pool && it.adds.pool.length) {
      const d = ctx.el('details', 'ch-pool');
      d.append(ctx.el('summary', '', 'What it can roll'), ctx.el('span', '', it.adds.pool.join(', ')));
      body.append(d);
    }
    const h = hintText(it.hint);
    if (h) {
      const d = ctx.el('details', 'ch-hint');
      d.append(ctx.el('summary', '', h), ctx.el('span', '', (it.hint.basis || '') + ' Informational only: it does not pick for you.'));
      body.append(d);
    }
    for (const w of it.warns || []) body.append(ctx.el('span', 'ch-warn', 'Warning: ' + w));
    lab.append(r, body);
    grp.append(lab);
  }

  function draw(force) {
    const c = cur();
    if (!st.open || !c) return;
    const s = JSON.stringify([c, st.sel, st.sort, st.confirm, st.busy, st.say]);
    if (!force && s === sig) return;
    sig = s;
    back.hidden = false;
    ctx.ui.clear(back);
    const sh = ctx.el('div', 'ch-sheet');
    sh.setAttribute('role', 'dialog');
    sh.setAttribute('aria-modal', 'true');
    sh.setAttribute('aria-labelledby', 'ch-title');
    const title = ctx.el('h2', 'ch-title', titleOf(c));
    title.id = 'ch-title';
    const top = ctx.el('div', 'ch-top');
    top.append(title, btn('Close', 'ch-btn', 'close', () => close()));
    sh.append(top, ctx.el('p', 'ch-line', lineOf(c)));
    if (c.stale) sh.append(ctx.el('p', 'ch-note', 'This list may be old: the hero is away from town or the pack was read a while ago.'));
    if (c.error) sh.append(ctx.el('p', 'ch-note ch-err', c.error));
    if (st.say) { const m = ctx.el('p', 'ch-note', st.say); m.dataset.say = '1'; sh.append(m); }
    if (c.chosen) {
      const ch = (c.candidates || []).find((x) => x.item === c.chosen.item);
      const w = ctx.el('p', 'ch-note ch-busy', (c.npc || 'The NPC') + ' is on it' + (ch ? ': ' + ch.name : '') + '. ' + (c.chosen.phase === 'queued' ? 'Your hero will walk to ' + (c.npc || 'them') + ' first.' : 'The messages were sent; the game decides.'));
      w.dataset.phase = c.chosen.phase;
      sh.append(w);
      if (c.chosen.phase === 'queued') sh.append(btn('Cancel this choice', 'ch-btn', 'cancel', () => cancelPick(c)));
    } else if (!(c.candidates || []).length) {
      const e = ctx.el('p', 'ch-note ch-empty', c.empty || 'Nothing in your pack can take this reward (it needs a normal or superior item without sockets). The quest stays open; pick something up and this card returns.');
      sh.append(e);
    } else {
      const bar = ctx.el('div', 'ch-sort');
      bar.setAttribute('role', 'group');
      bar.setAttribute('aria-label', 'Sort the list');
      for (const [k, l] of SORTS) {
        const b = btn(l, 'ch-btn ch-seg', 'sort-' + k, () => { st.sort = k; st.focus = 'sort-' + k; draw(); });
        b.setAttribute('aria-pressed', String(st.sort === k));
        bar.append(b);
      }
      const key = SORTS.find((x) => x[0] === st.sort)[1].toLowerCase();
      sh.append(bar, ctx.el('p', 'ch-key', 'Sorted ' + key + '. The order is not a recommendation. ' + (c.hintNote || '')));
      const grp = ctx.el('div', 'ch-list');
      grp.setAttribute('role', 'radiogroup');
      grp.setAttribute('aria-label', 'Items that can take the reward');
      for (const it of sortCands(c.candidates, st.sort)) candCard(it, c, grp);
      sh.append(grp);
    }
    const row = ctx.el('div', 'ch-row');
    const go = btn('Choose this item', 'ch-btn ch-p', 'choose', () => { st.confirm = true; st.focus = 'back'; draw(true); });
    go.disabled = !st.sel || st.busy || !!c.chosen;
    row.append(go);
    if (!c.chosen && !c.deferred) row.append(btn('Decide later', 'ch-btn', 'skip', () => skip(c)));
    sh.append(row);
    if (!st.confirm) back.append(sh); // the confirm dialog takes the whole sheet: nothing behind it can be reached
    if (st.confirm) {
      const it = item();
      const dlg = ctx.el('div', 'ch-dialog');
      dlg.dataset.dialog = 'confirm';
      dlg.setAttribute('role', 'alertdialog');
      dlg.setAttribute('aria-modal', 'true');
      dlg.setAttribute('aria-labelledby', 'ch-ctitle');
      dlg.setAttribute('aria-describedby', 'ch-cdesc');
      const t = ctx.el('h2', 'ch-title', (BUTTON[c.service] ? { imbue: 'Imbue this item?', sockets: 'Add sockets to this item?', personalize: 'Personalize this item?' }[c.service] : 'Use the reward on this item?') + ' This cannot be undone.');
      t.id = 'ch-ctitle';
      const d = ctx.el('div', 'ch-cdesc');
      d.id = 'ch-cdesc';
      d.append(ctx.el('b', 'ch-cname', it ? it.name : ''), ctx.el('span', '', it ? ' (' + [it.quality, it.slot].filter(Boolean).join(', ') + '): ' + ((it.adds && it.adds.text) || '') : ''),
        ctx.el('p', '', 'This is permanent. ' + (c.npc || 'The NPC') + ' can ' + VERB[c.service] + ' only one item for this reward.'));
      const r = ctx.el('div', 'ch-row');
      r.append(btn('Back', 'ch-btn ch-p', 'back', () => { st.confirm = false; st.focus = 'choose'; draw(true); }),
        btn(({ imbue: 'Imbue ', sockets: 'Add sockets to ', personalize: 'Personalize ' }[c.service] || 'Use on ') + (it ? it.name : ''), 'ch-btn ch-danger', 'confirm', () => confirmChoose()));
      dlg.append(t, d, r);
      back.append(dlg);
    }
    const f = back.children.length && st.focus ? focusables(back).find((x) => x.dataset && x.dataset.key === st.focus) : null;
    if (f && f.focus) f.focus();
  }

  // card is the standing card (the drawer's Live card and the Journey row's button share its words).
  function card(c) {
    const el = ctx.el('div', 'ch-card');
    el.dataset.service = c.service;
    el.dataset.deferred = c.deferred ? '1' : '0';
    el.setAttribute('role', 'region');
    el.setAttribute('aria-label', titleOf(c));
    const t = ctx.el('span', 'ch-ct');
    t.append(ctx.el('b', '', c.deferred ? 'Reward unused' : titleOf(c)), ctx.el('span', 'ch-r', lineOf(c)));
    el.append(t);
    const opener = btn(c.deferred ? buttonOf(c) : 'Choose an item', 'ch-btn ch-p', 'choice-open-' + c.quest, (b) => open(c, b));
    el.append(opener);
    if (!c.deferred && !c.chosen) el.append(btn('Decide later', 'ch-btn', 'choice-skip-' + c.quest, () => skip(c)));
    return el;
  }

  return { card, open, close, update, skip, state: st };
}
