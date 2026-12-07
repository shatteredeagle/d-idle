// The Journey page (card uijourney; docs/design/ui-inspiration-decisions-2026-12-06.md decision 3): the run's story in plain words.
// It names the quests that are finished and the one that is current, and shows everything else as empty boxes with a count, never
// as a list (a list of quests not reached yet would tell a newcomer what is coming). Shown in the Quests tab of a phone (quest-list)
// and in the board drawer (quest-board); both import mountJourney. The model is built on boardModel (the one place that turns
// GET /api/quests into rows), so the words of a state stay in one file. textContent only, no timers, no requests of their own.
// The standing Choose button of an imbue / socket / personalize reward stays on its row until the reward is used, also after
// "Decide later" (choice.js is the shared UI of the choice and is not changed here).

import { boardModel, stripModel, shared, settle, act, humanize, stepText, timeText, MODES, createChoiceUI, secondsText } from '../quest-board/panel.js';
import { buttonOf } from '../quest-board/choice.js';

const LIVE = { accepted: 1, in_progress: 1, awaiting_handin: 1, awaiting_choice: 1, blocked: 1 };
const STATE_WORD = { accepted: 'Started', in_progress: 'Running', awaiting_handin: 'Waiting for you', awaiting_choice: 'Waiting for your choice', blocked: 'Parked', ready: 'Ready' };
const BOXES = 12; // empty boxes drawn at most; the count in words is always exact

function plural(n, one, many) { return n + ' ' + (n === 1 ? one : many); }

// reasonOf is the sentence of a part that does not move: the server's reason, else its Why not row, else its why.
function reasonOf(c) { return c.reason || ''; }

// headOf is the part of a quest the page talks about: the live one, else the first.
function headOf(row) { return row.chunks.find((c) => LIVE[c.state]) || row.chunks[0] || { id: '', title: row.title, state: 'ready', action: null }; }

// currentLine says in words why a quest is running, waiting or parked now. run is the view's running / awaiting / blocked record of
// that part (or null); the words never carry a number the page counted itself.
export function currentLine(row, c, run, paused) {
  const reason = run && run.reason && run.reason.text && run.reason.remedy !== 'none' ? run.reason.text : '';
  if (c.state === 'blocked') {
    const why = (run && run.reason && run.reason.text) || (run && run.why) || c.reason || 'the step failed';
    const wake = c.whyNot && c.whyNot.indexOf('wakes when ') >= 0 ? c.whyNot.slice(c.whyNot.indexOf('wakes when ') + 'wakes when '.length).split(';')[0] : '';
    return { word: 'Parked', text: 'Parked: ' + why, wake: wake ? 'Wakes when ' + wake : 'Wakes when you press Try again' };
  }
  if (c.state === 'awaiting_choice') return { word: 'Waiting for your choice', text: 'The reward waits for an item of your choice', wake: '' };
  if (c.state === 'awaiting_handin') return { word: 'Waiting for you', text: 'Waiting at ' + ((run && run.npc) || 'the quest giver') + ' to hand in', wake: 'Wakes when you tap Hand in' };
  if (c.state === 'in_progress' || c.state === 'accepted') {
    if (reason) return { word: 'On hold', text: reason, wake: '' };
    const step = run && run.step ? humanize(run.step) : 'Starting';
    const bits = [run ? stepText(run) : '', step, run && run.npc ? 'next ' + run.npc : ''].filter(Boolean);
    return { word: 'Running', text: bits.join(', '), wake: '' };
  }
  if (paused) return { word: 'Ready', text: 'The hero is paused, so it waits', wake: 'Wakes when you resume' };
  return { word: 'Ready', text: reasonOf(c) || 'Ready when you are', wake: '' };
}

// journeyModel: what the page shows for one view. current rows come first (a quest the hero runs, waits at or is parked on, and any
// reward that waits for a choice), then the finished quests by act, then only the count of the rest.
export function journeyModel(v, local = shared, now = Date.now()) {
  const m = boardModel(v, local, now);
  if (!m.acts) return m;
  const runs = [v.running, v.awaiting, v.blocked].filter(Boolean);
  const runOf = (q, ch) => runs.find((r) => r.quest === q && r.chunk === ch) || null;
  const current = [], finished = [];
  let ahead = 0;
  for (const a of m.acts) {
    const done = [];
    for (const row of a.rows) {
      const head = headOf(row);
      const choice = row.chunks.find((c) => c.choice);
      if (row.group === 'now' || row.chunks.some((c) => c.state === 'awaiting_choice') || (choice && row.group !== 'done')) {
        current.push({ row, head, line: currentLine(row, head, runOf(row.id, head.id), m.paused), choice: choice ? choice.choice : null });
      } else if (row.group === 'done') {
        const bits = [];
        if (row.paid) bits.push('Earned ' + row.paid.replace(/^\+/, ''));
        done.push({ id: row.id, title: row.title, reward: bits.join(', ') || 'Done', choice: choice ? choice.choice : null, row, head });
      } else ahead++;
    }
    if (done.length) finished.push({ act: a.act, name: a.name, rows: done });
  }
  // a deferred or open choice on a finished quest keeps its button (the reward is still unused)
  for (const f of finished) for (const d of f.rows) if (d.choice) current.push({ row: d.row, head: d.head, line: currentLine(d.row, { state: 'awaiting_choice' }, null, false), choice: d.choice });
  const cd = v.autoStart && v.autoStart.countdown;
  if (cd && !current.some((x) => x.row.id === cd.quest)) { // an opted-in quest counts down to its start: the player can still cancel
    const row = m.acts.flatMap((a) => a.rows).find((r) => r.id === cd.quest);
    if (row) { current.push({ row, head: headOf(row), line: { word: 'Starting', text: 'Starts by itself in ' + secondsText(cd.secondsLeft), wake: 'It is safe for your hero. Cancel to wait for your own tap' }, choice: null, cd }); ahead--; }
  }
  let next = null;
  if (!current.length) {
    const ready = m.acts.flatMap((a) => a.rows).find((r) => r.group === 'ready');
    if (ready) { const head = headOf(ready); next = { row: ready, head, line: currentLine(ready, head, null, m.paused) }; ahead--; }
  }
  const idle = !current.length && !next ? stripModel(v, local, now) : null;
  const total = finished.reduce((n, f) => n + f.rows.length, 0);
  return { actLabel: m.actLabel, current, next, idle, finished, ahead: Math.max(0, ahead), done: total, mode: m.mode, modeActs: m.modeActs, auto: m.auto, away: m.away, stopped: m.stopped, paused: m.paused };
}

// aheadText counts what is left without naming it.
export function aheadText(n) {
  return n > 0 ? plural(n, 'quest', 'quests') + ' not reached yet' : 'Nothing further to show yet';
}

export function mount(root, ctx) { return mountJourney(root, ctx, true); }

export function mountJourney(root, ctx, tab) {
  const box = ctx.el('div', 'qb-box jn-box');
  ctx.body.append(box);
  let sig = '', stopArm = '', last = null;
  const local = shared;
  box.dataset.tab = tab ? '1' : '0';
  const choiceUI = createChoiceUI(ctx, { redraw: () => redraw() });

  function btn(text, cls, k, fn, label) {
    const b = ctx.el('button', cls, text);
    b.type = 'button';
    b.dataset.key = k;
    if (label) b.setAttribute('aria-label', label);
    if (fn) b.addEventListener('click', () => fn(b));
    return b;
  }
  function press(verb, quest, chunk, confirm, b) {
    const id = verb + quest + chunk;
    if (confirm && stopArm !== id) { // a stop asks once by arming the button: the second press within four seconds does it
      stopArm = id;
      redraw();
      ctx.later(() => { if (stopArm === id) { stopArm = ''; redraw(); } }, 4000);
      return;
    }
    stopArm = '';
    b.disabled = true;
    act(ctx, verb, quest, chunk, local, redraw, !!confirm).then(() => { b.disabled = false; });
  }
  // a button that is off says why in a visible line beside it, named by aria-describedby (web/why.js audits it)
  function whyLine(b, text) {
    const w = ctx.el('p', 'd-why', text);
    w.id = 'jn-why-' + b.dataset.key;
    b.setAttribute('aria-describedby', w.id);
    return w;
  }

  function modeBar(m) {
    const bar = ctx.el('div', 'jn-mode');
    bar.setAttribute('role', 'radiogroup');
    bar.setAttribute('aria-label', 'What the hero does between quests');
    for (const [id, label] of MODES) {
      const b = btn(label, 'jn-seg', 'mode-' + id, () => { b.disabled = true; act(ctx, 'mode', '', id, local, redraw).then(() => { b.disabled = false; }); });
      b.setAttribute('role', 'radio');
      b.setAttribute('aria-checked', String(m.mode === id));
      b.dataset.on = m.mode === id ? '1' : '0';
      bar.append(b);
    }
    return bar;
  }

  function autoCell(m, row) {
    if (!m.auto.available || row.autoOk === false) return null;
    const on = !!row.auto;
    const b = btn('Start by itself: ' + (on ? 'on' : 'off'), 'jn-btn jn-sw', 'auto-' + row.id, () => { b.disabled = true; act(ctx, 'auto', row.id, !on, local, redraw).then(() => { b.disabled = false; }); }, 'Start ' + row.title + ' by itself when you are away and it is safe');
    b.setAttribute('role', 'switch');
    b.setAttribute('aria-checked', String(on));
    b.dataset.on = on ? '1' : '0';
    return b;
  }

  function actionBtn(row, c, multiLabel) {
    const a = c.action;
    if (!a) return null;
    const armed = a.confirm && stopArm === a.verb + row.id + c.id;
    const b = btn(armed ? (a.confirmLabel || 'Stop it?') : a.label, a.verb === 'try' ? 'jn-btn' : 'jn-btn jn-p', a.verb + '-' + row.id + '-' + c.id, (x) => press(a.verb, row.id, c.id, a.confirm, x), a.label + ' ' + row.title + multiLabel);
    if (armed) b.dataset.armed = '1';
    return b;
  }

  // one current row: the quest by name, its state in a word, why it is in that state, its one button and the standing Choose
  function currentRow(m, x, next) {
    const { row, head, line, choice, cd } = x;
    const li = ctx.el('li', 'jn-cur');
    li.dataset.state = head.state;
    const t = ctx.el('span', 'jn-t');
    t.append(ctx.el('b', '', row.title));
    li.append(t);
    const w = ctx.el('span', 'jn-w', next ? 'Next up' : line.word);
    w.dataset.w = head.state;
    li.append(w);
    li.append(ctx.el('span', 'jn-r', line.text));
    if (line.wake) li.append(ctx.el('span', 'jn-r jn-wake', line.wake));
    if (head.whyNot && head.state !== 'blocked') li.append(ctx.el('span', 'jn-r', head.whyNot.replace(/^Why not: /, '')));
    const multi = row.chunks.length > 1 ? ', ' + head.title : '';
    const b = cd ? btn('Cancel', 'jn-btn jn-p', 'now-cancel', (y) => press('cancel', cd.quest, cd.chunk, false, y), 'Cancel the start of ' + row.title) : actionBtn(row, head, multi);
    if (b) {
      li.append(b);
      if (head.action && (head.action.disabled || (head.action.verb === 'start' && m.paused))) { b.disabled = true; li.append(whyLine(b, head.action.why || 'Paused: resume the bot first')); }
    }
    if (choice) {
      li.append(ctx.el('span', 'jn-r', choice.deferred ? 'Reward unused, you can use it any time' : 'Waiting for your choice'));
      li.append(btn(buttonOf(choice), 'jn-btn jn-p', 'choice-' + row.id, (y) => choiceUI.open(choice, y), buttonOf(choice) + ': ' + row.title));
    }
    const sw = !LIVE[head.state] ? autoCell(m, row) : null;
    if (sw) li.append(sw);
    return li;
  }

  function redraw() { sig = ''; render(last); }

  function render(v) {
    last = v;
    const m = journeyModel(v, local);
    ctx.ui.clear(box);
    if (!m.current) { // the board is off, or did not answer: say how to fix it
      const e = ctx.el('div', 'jn-empty');
      e.dataset.kind = m.off ? 'off' : 'gone';
      e.append(ctx.el('b', '', m.off ? 'The quest board is off' : 'The quest board did not answer'), ctx.el('p', '', m.empty));
      box.append(e);
      return;
    }
    const head = ctx.el('div', 'jn-head');
    head.append(ctx.el('span', 'jn-act', m.actLabel), ctx.el('span', 'jn-count', plural(m.done, 'quest', 'quests') + ' finished'));
    box.append(head);
    if (v.choice && !v.choice.deferred && !tab) box.append(choiceUI.card(v.choice)); // the Live card: above the story, never picked for the player

    for (const x of m.stopped) { // a quest stopped from the API in the last day
      const c = ctx.el('p', 'jn-note');
      c.append(ctx.el('b', '', x.title + ': '), x.text);
      box.append(c);
    }
    if (m.away) {
      const c = ctx.el('div', 'jn-note jn-away');
      c.append(ctx.el('b', '', 'While you were away'));
      for (const e of m.away.events.slice(0, 4)) c.append(ctx.el('span', 'jn-r', timeText(e.at) + e.text));
      c.append(btn('Got it', 'jn-btn', 'away-dismiss', (b) => { b.disabled = true; act(ctx, 'dismiss', '', '', local, redraw).then(() => { b.disabled = false; }); }));
      box.append(c);
    }

    const cur = ctx.el('section', 'jn-sec jn-current');
    cur.setAttribute('aria-labelledby', 'jn-h-now');
    const h = ctx.el('h3', '', 'Now');
    h.id = 'jn-h-now';
    cur.append(h);
    const ul = ctx.el('ul', 'jn-rows');
    for (const x of m.current) ul.append(currentRow(m, x, false));
    if (m.next) ul.append(currentRow(m, m.next, true));
    if (ul.children.length) cur.append(ul);
    else cur.append(ctx.el('p', 'jn-r jn-idle', (m.idle && m.idle.head) + (m.idle && m.idle.sub ? '. ' + m.idle.sub : '')));
    box.append(cur);

    const fin = ctx.el('section', 'jn-sec jn-finished');
    fin.setAttribute('aria-labelledby', 'jn-h-done');
    const fh = ctx.el('h3', '', 'Finished');
    fh.id = 'jn-h-done';
    fin.append(fh);
    if (!m.finished.length) fin.append(ctx.el('p', 'jn-r', 'Nothing finished yet'));
    for (const a of m.finished) {
      fin.append(ctx.el('h4', 'jn-actname', a.name));
      const fl = ctx.el('ul', 'jn-rows');
      for (const d of a.rows) {
        const li = ctx.el('li', 'jn-done');
        li.append(ctx.el('b', '', d.title), ctx.el('span', 'jn-r', d.reward));
        fl.append(li);
      }
      fin.append(fl);
    }
    box.append(fin);

    const ah = ctx.el('section', 'jn-sec jn-ahead');
    ah.setAttribute('aria-labelledby', 'jn-h-ahead');
    const hh = ctx.el('h3', '', 'Still ahead');
    hh.id = 'jn-h-ahead';
    ah.append(hh);
    const boxes = ctx.el('span', 'jn-boxes');
    boxes.setAttribute('aria-hidden', 'true');
    for (let i = 0; i < Math.min(m.ahead, BOXES); i++) boxes.append(ctx.el('i', 'jn-empty-box'));
    ah.append(boxes, ctx.el('p', 'jn-r jn-aheadtext', aheadText(m.ahead)));
    box.append(ah);

    const md = ctx.el('section', 'jn-sec jn-between');
    md.setAttribute('aria-labelledby', 'jn-h-mode');
    const mh = ctx.el('h3', '', 'Between quests');
    mh.id = 'jn-h-mode';
    md.append(mh, modeBar(m));
    box.append(md);
  }

  return {
    update(v) {
      const paid = settle(v, local);
      if (paid) ctx.toast('good', paid.text);
      choiceUI.update(v);
      const s = JSON.stringify([v && Object.assign({}, v, { generated: 0 }), local.handing, local.error, stopArm]);
      if (s === sig) { ctx.state('ready'); return; }
      sig = s;
      render(v);
      ctx.state('ready');
    },
  };
}
