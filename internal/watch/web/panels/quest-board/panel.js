// The Quest board drawer (docs/design/quest-board-2026-11-16.md section 4.3; slice S5; its page is the Journey since card uijourney) and
// the logic the quest strip and the Journey share: the words for every state of GET /api/quests, the button each state offers, the action calls and
// the Hand in read-back. Words only: no margin number, no chapter counter. The page decides what happened from the next GET,
// never from a POST reply (the Pause bug of 2026-11-16: a reply without `ok` was shown as "could not do that"); a refusal is
// shown with the reason the API gave. This file is the drawer panel `quest-board`; `quest-strip` and `quest-list` import it.
// textContent only, no timers, no requests of their own (ctx.post, ctx.later).

import { createChoiceUI, choiceFor, statusLine, titleOf, lineOf } from './choice.js';
import { mountJourney } from '../journey/panel.js';

export const KNOB = 'quests.board';
export { choiceFor, createChoiceUI };
export const WORD = { safe: 'safe', risky: 'risky', too_hard: 'too hard' };
export const MODES = [['train', 'Train'], ['idle', 'Idle'], ['farm', 'Farm']];
const ROMAN = ['', 'I', 'II', 'III', 'IV', 'V'];
const HAND_STALE_MS = 6 * 60 * 1000; // the desk gives a hand-in 5 minutes; a longer wait is a lost reply
const NOW = { accepted: 1, in_progress: 1, awaiting_handin: 1, blocked: 1 };

export function actName(n) { return 'Act ' + (ROMAN[n] || n); }
export function wordOf(w) { return WORD[w] || ''; }

// humanize turns a step or chunk id into words: "walk_blood_moor" -> "Walk blood moor".
export function humanize(id) {
  const s = String(id || '').replace(/[_-]+/g, ' ').trim();
  return s ? s[0].toUpperCase() + s.slice(1) : '';
}

const NUM = ['no', 'one', 'two', 'three', 'four', 'five', 'six', 'seven', 'eight', 'nine', 'ten', 'eleven', 'twelve', 'thirteen', 'fourteen', 'fifteen', 'sixteen', 'seventeen', 'eighteen', 'nineteen', 'twenty'];

// levelsText words the level gap of a training target ("two levels to go"); the API sends the count, the page never shows it as
// a digit. Empty when there is no gap.
export function levelsText(n) {
  if (!(n > 0)) return '';
  const w = n < NUM.length ? NUM[n] : 'many';
  return w + (n === 1 ? ' level' : ' levels') + ' to go';
}

// secondsText words the countdown of an auto-start ("12 seconds", "1 second").
export function secondsText(n) {
  const k = Math.max(0, Math.round(n || 0));
  return k + (k === 1 ? ' second' : ' seconds');
}

// stepText is "step 2 of 4" from a run; empty for a chunk of one step or without a step list. A quest of several chunks
// leads with its position in the chain ("part 1 of 4, step 2 of 2"), so a step count never reads as the whole quest.
export function stepText(r) {
  const step = r && r.stepCount > 1 && r.stepNo > 0 ? 'step ' + r.stepNo + ' of ' + r.stepCount : '';
  const part = r && r.partCount > 1 && r.partNo > 0 ? 'part ' + r.partNo + ' of ' + r.partCount : '';
  return [part, step].filter(Boolean).join(', ');
}

// timeText is "14:20  " for an ISO time; empty when it does not parse.
export function timeText(iso) {
  const d = new Date(iso);
  if (isNaN(d.getTime())) return '';
  return String(d.getHours()).padStart(2, '0') + ':' + String(d.getMinutes()).padStart(2, '0') + '  ';
}

export function minutesText(m) {
  if (!Array.isArray(m) || !m[0]) return '';
  return m[1] && m[1] !== m[0] ? 'about ' + m[0] + ' to ' + m[1] + ' min' : 'about ' + m[0] + ' min';
}

// The Vault points (the API's ether kind) the API reports as [{kind, amount}]: `pays` on an offer (what Hand in will pay), `awarded` / `paid` after it.
// Empty while the API omits them (no wallet, or nothing left to earn).
function etherSum(p) {
  return Array.isArray(p) ? p.reduce((n, x) => n + (x && x.kind === 'ether' && x.amount > 0 ? x.amount : 0), 0) : 0;
}
export function paysText(p) {
  const n = etherSum(p);
  return n ? 'pays ' + n + ' Vault points' : '';
}
// awardText is the payoff: '+N Vault points' in the toast and under the reward line of a done quest.
export function awardText(p) {
  const n = etherSum(p);
  return n ? '+' + n + ' Vault points' : '';
}

export function modeLine(mode) {
  return { train: 'Training', idle: 'Idle in town', farm: 'Farming for loot' }[mode] || 'Training';
}

// What the page remembers between polls, shared by every quest panel of the page: the hand-in the player pressed (so the strip
// says "Handing in..." at once, before the next GET), the chunk last seen running or waiting (so its completion is announced
// once), and the chunks already announced.
export const shared = { handing: null, last: null, paid: new Set(), error: null };
export function resetShared() { shared.handing = null; shared.last = null; shared.paid = new Set(); shared.error = null; }

// The video card's quest line. quest-strip sets the text from each GET; the video panel shows it (it has no endpoint of its own).
export const questCaption = { text: '', subs: new Set() };
export function setCaption(t) {
  if (questCaption.text === t) return;
  questCaption.text = t;
  questCaption.subs.forEach((f) => f(t));
}

// captionOf is the quest line for a view: the quest, what the hero does in words and who is next. Empty: no caption.
export function captionOf(v) {
  if (!v || !v.enabled) return '';
  if (v.awaiting) return v.awaiting.questTitle + ': waiting for you at ' + (v.awaiting.npc || 'the quest giver');
  if (v.blocked) return v.blocked.questTitle + ': stuck';
  const r = v.running;
  if (!r) return '';
  return r.questTitle + ': ' + (r.step ? humanize(r.step).toLowerCase() : 'starting') + (r.npc ? ', next ' + r.npc : '');
}

const key = (q, c) => q + '/' + c;

function chunkOf(v, quest, chunk) {
  const q = ((v && v.quests) || []).find((x) => x.id === quest);
  const c = q && (q.chunks || []).find((x) => x.id === chunk);
  return q && c ? { q, c } : null;
}

export function chunkDone(v, quest, chunk) {
  const f = chunkOf(v, quest, chunk);
  return !!f && f.c.state === 'done';
}

function handFor(v, r) { // the hand-in record of the view when it is about this run
  const h = v && v.handIn;
  return h && r && h.quest === r.quest && h.chunk === r.chunk ? h : null;
}

// stripModel is what the strip tile says and offers for one view. local is `shared` (or a test's copy); now is Date.now().
// Returns {kind, label, head, sub, primary, secondary, quest, chunk}: kind is one of gone, off, handingin, confirming, failed,
// awaiting, blocked, running, offer, training, idle. A button is {label, verb, quest, chunk, confirm, disabled, why}.
export function stripModel(v, local = shared, now = Date.now()) {
  if (!v) return { kind: 'gone', label: '', head: 'The quest board did not answer', sub: '', primary: null, secondary: null };
  if (!v.enabled) return { kind: 'off', label: 'Quest board', head: 'The quest board is off', sub: offText(v), primary: null, secondary: null };
  const paused = !!v.paused;
  const btn = (label, verb, r, extra) => Object.assign({ label, verb, quest: r.quest, chunk: r.chunk }, extra || {});
  const aw = v.awaiting, bl = v.blocked, run = v.running;
  const who = (r) => r.npc || 'the quest giver';
  if (aw) {
    const h = handFor(v, aw);
    const handing = local.handing && local.handing.quest === aw.quest && local.handing.chunk === aw.chunk && now - local.handing.at < HAND_STALE_MS;
    const m = { quest: aw.quest, chunk: aw.chunk, secondary: null };
    if (h && h.state === 'confirming') return Object.assign(m, { kind: 'confirming', label: 'Handed in', head: 'Handed in to ' + who(aw) + '. Checking that the game agrees', sub: aw.questTitle, primary: null });
    if (h && h.state === 'running' || handing && !(h && (h.state === 'failed' || h.state === 'blocked'))) {
      return Object.assign(m, { kind: 'handingin', label: 'Handing in', head: 'Handing in ' + aw.questTitle + '...', sub: 'Talking to ' + who(aw) + '. The picture shows it', primary: btn('Handing in...', 'handin', aw, { disabled: true }) });
    }
    if (h && (h.state === 'failed' || h.state === 'blocked') || local.error && local.error.quest === aw.quest) {
      const why = (h && h.reason) || (local.error && local.error.reason) || 'the hand-in did not go through';
      return Object.assign(m, { kind: 'failed', label: 'Hand-in failed', head: 'Could not hand in ' + aw.questTitle, sub: why, primary: btn('Try again', 'handin', aw) });
    }
    return Object.assign(m, { kind: 'awaiting', label: 'Waiting for you', head: who(aw) + ' is waiting: hand in ' + aw.questTitle, sub: 'The hero stands there and waits for your tap', primary: btn('Hand in', 'handin', aw) });
  }
  if (bl) {
    return { kind: 'blocked', label: 'Stuck', quest: bl.quest, chunk: bl.chunk, head: bl.questTitle + ' is stuck', sub: (bl.reason && bl.reason.text) || bl.why || 'the step failed',
      primary: btn('Try again', 'retry', bl), secondary: btn('Stop', 'cancel', bl, { confirm: true }) };
  }
  if (run && run.reason && run.reason.text && run.reason.remedy !== 'none') { // a hold: the hero is not on the quest's own step (B.4)
    return { kind: 'held', label: 'On hold', quest: run.quest, chunk: run.chunk, head: run.questTitle + ': on hold', sub: run.reason.text,
      primary: btn('Stop', 'cancel', run, { confirm: true }), secondary: null };
  }
  if (run) {
    const step = run.step ? humanize(run.step) : 'Starting';
    const sub = [stepText(run), step, run.npc ? 'next: ' + run.npc : '', run.auto ? 'started by itself' : ''].filter(Boolean).join(', ');
    return { kind: 'running', label: 'Running', quest: run.quest, chunk: run.chunk, head: 'Running: ' + run.questTitle, sub: sub || run.title,
      primary: btn('Stop', 'cancel', run, { confirm: true }), secondary: null };
  }
  const cd = v.autoStart && v.autoStart.countdown;
  if (cd) { // an opted-in offer counts down: the player can still stop it
    return { kind: 'countdown', label: 'Starting', quest: cd.quest, chunk: cd.chunk, head: cd.questTitle + ' starts by itself in ' + secondsText(cd.secondsLeft),
      sub: 'It is safe for your hero. Cancel to wait for your own tap', primary: btn('Cancel', 'cancel', cd), secondary: null };
  }
  const ch = v.choice;
  if (ch && !ch.deferred && ch.quest) { // an item pick waits for the player (imbue, sockets, personalize): never picked for them
    return { kind: 'choosing', label: 'Waiting for you', quest: ch.quest, chunk: ch.chunk, head: titleOf(ch), sub: statusLine(ch) + '. ' + lineOf(ch),
      primary: { label: 'Choose an item', verb: 'choose', quest: ch.quest, chunk: ch.chunk }, secondary: { label: 'Decide later', verb: 'skip', quest: ch.quest, chunk: ch.chunk }, choice: ch };
  }
  const offers = v.offers || [];
  const ok = offers.filter((o) => o.startable);
  const best = ok.find((o) => o.readiness === 'safe') || ok[0];
  if (best) {
    const w = wordOf(best.readiness);
    const sub = best.sentence || ((best.reasons || [])[0] || {}).text || best.title;
    return { kind: 'offer', label: 'Offer', quest: best.quest, chunk: best.chunk, head: 'Offer: ' + best.questTitle + (w ? ', ' + w : ''), sub,
      primary: btn('Start', 'start', best, paused ? { disabled: true, why: 'Paused: resume the bot first' } : {}), secondary: null };
  }
  const hard = offers[0];
  if (hard && v.mode !== 'idle') {
    const why = ((hard.reasons || [])[0] || {}).text || hard.why || hard.sentence || '';
    const mt = v.meter && v.meter.target === hard.quest ? v.meter.levelsToGo : 0;
    const lv = levelsText(mt || hard.levelsToGo);
    return { kind: 'training', label: modeLine(v.mode), head: (v.mode === 'farm' ? 'Farming before ' : 'Training toward ') + hard.questTitle, sub: lv || why || 'Not ready for it yet', primary: null, secondary: null };
  }
  return { kind: 'idle', label: modeLine(v.mode), head: modeLine(v.mode), sub: offers.length ? 'Quests wait for you in the board' : noQuestText(v.next), primary: null, secondary: null };
}

// noQuestText is the empty state of the board: no quest on offer, and what the nearest locked one waits for. The sentence comes from the
// server (View.next, a pure function of the quest data and the hero); the mode and the pause never change it.
export function noQuestText(next) {
  if (!next || !next.text) return 'No quest available';
  return next.kind === 'allDone' ? next.text : 'No quest available. ' + next.text;
}

export function offText(v) {
  if (v && v.reason && !/quests\.board|knob/i.test(v.reason)) return v.reason;
  return 'Turn on the Quest board in settings: set ' + KNOB + ' to 1';
}

// settle looks at a view for the Hand in payoff and returns {title, text} once per finished chunk, else null. The chunk last
// seen running, waiting or stuck is remembered; the view saying it is done is the proof (not a reply).
export function settle(v, local = shared, now = Date.now()) {
  if (!v || !v.enabled) return null;
  const cur = v.awaiting || v.blocked || v.running;
  if (local.handing) {
    const h = handFor(v, local.handing);
    const stale = now - local.handing.at >= HAND_STALE_MS;
    if (stale || chunkDone(v, local.handing.quest, local.handing.chunk) || (h && (h.state === 'failed' || h.state === 'blocked' || h.state === 'done'))) local.handing = null;
  }
  if (local.error && (!v.awaiting || v.awaiting.quest !== local.error.quest)) local.error = null;
  let out = null;
  if (local.last && chunkDone(v, local.last.quest, local.last.chunk)) {
    const k = key(local.last.quest, local.last.chunk);
    if (!local.paid.has(k)) {
      local.paid.add(k);
      const pays = awardText(v.handIn && handFor(v, local.last) ? v.handIn.awarded : null);
      out = { title: local.last.title, text: 'Done: ' + local.last.title + (pays ? '   ' + pays : '') };
    }
    local.last = null;
  }
  if (cur) local.last = { quest: cur.quest, chunk: cur.chunk, title: cur.questTitle };
  else if (local.last && !chunkDone(v, local.last.quest, local.last.chunk)) local.last = null; // cancelled or reset: nothing to announce
  return out;
}

// act is the one place a button reaches the API: it posts, shows a refusal with the API's own reason and asks for a fresh GET.
// It returns the reply (or null when the route is unreachable; ctx.post has said so already).
export async function act(ctx, verb, quest, chunk, local = shared, redraw = null, confirmed = false) {
  const mode = verb === 'mode';
  const path = mode ? '/api/quests/mode' : verb === 'dismiss' ? '/api/quests/away/dismiss' : '/api/quests/' + encodeURIComponent(quest) + '/' + verb;
  // the auto switch (slice S8, POST /api/quests/<id>/auto) sends {on: bool} in the place of a chunk
  const body = mode ? { mode: chunk } : verb === 'auto' ? { on: !!chunk } : chunk ? { chunk } : {};
  if (confirmed && (verb === 'cancel' || verb === 'try')) body.confirm = true; // the second tap of a Stop (only recorded) or of Try anyway (required)
  if (verb === 'handin') { local.handing = { quest, chunk, at: Date.now() }; local.error = null; if (redraw) redraw(); }
  const j = await ctx.post(path, body);
  if (j && j.ok === false) {
    const reason = j.reason || j.error || 'refused with code ' + (j.code || 'unknown') + ' and no reason';
    if (verb === 'handin') { local.handing = null; local.error = { quest, chunk, reason }; }
    ctx.toast('warn', reason);
  } else if (!j && verb === 'handin') local.handing = null;
  else if (j && j.ok && verb === 'cancel' && !j.already && j.reason) ctx.toast('good', j.reason); // the Stop took effect
  if (redraw) redraw();
  ctx.refresh();
  return j;
}

// ---- the board ----

const GROUPS = [['ready', 'Ready'], ['available', 'Not yet'], ['locked', 'Locked'], ['done', 'Done'], ['skipped', 'Skipped']];
const GROUP_OF = (s) => (NOW[s] ? 'now' : s === 'ready' || s === 'available' || s === 'locked' || s === 'done' || s === 'skipped' ? s : 'locked');

// bossLine is the readiness line of an act boss quest in player words: "Andariel: not ready yet, needs level 15 and a body armour".
// It reads only what the board already says (the offer's word and reasons; the act gate rows of internal/plandata/actgates.json arrive
// there as gate_* reasons), so no number here is the page's own. A reason of another kind is quoted as the board wrote it.
export function bossLine(boss, offers) {
  if (!boss || !offers || !offers.length) return '';
  const name = humanize(boss);
  const o = offers.find((x) => x.readiness !== 'safe') || offers[0];
  if (o.readiness === 'safe') return name + ': ready';
  const NEED = {
    gate_level: (t) => { const m = /level (\d+)/.exec(t || ''); return m ? 'level ' + m[1] : 'more levels'; },
    gate_torso: () => 'a body armour',
    gate_potions: () => 'more healing potions',
    gate_resist: () => 'better resists',
  };
  const reasons = o.reasons || [];
  const needs = reasons.filter((r) => NEED[r.code]).map((r) => NEED[r.code](r.text));
  const list = needs.length === 1 ? needs[0] : needs.length ? needs.slice(0, -1).join(', ') + ' and ' + needs[needs.length - 1] : '';
  const other = !list && (o.sentence || (reasons[0] || {}).text);
  return name + ': not ready yet' + (list ? ', needs ' + list : other ? ', ' + other : '');
}

// boardModel: the quests grouped by act, each with its state group and chunk rows, plus the Now line, the history and the mode.
export function boardModel(v, local = shared, now = Date.now()) {
  if (!v) return { empty: 'The quest board did not answer. Trying again.' };
  if (!v.enabled) return { empty: offText(v), off: true };
  // whyNotText is the "Why not?" row of a chunk that waits: the guard's words or the need, what wakes it, when it was last refused.
  const whyNotText = (w) => {
    if (!w) return '';
    const parts = [w.admission || (w.need || '').replace(/_/g, ' '), w.wake ? 'wakes when ' + w.wake : ''].filter(Boolean);
    if (w.lastRefused) { const d = new Date(w.lastRefused); if (!isNaN(d)) parts.push('last refused ' + d.toTimeString().slice(0, 5)); }
    return parts.length ? 'Why not: ' + parts.join('; ') : '';
  };
  const offerOf = (q, c) => (v.offers || []).find((o) => o.quest === q && o.chunk === c);
  const acts = new Map();
  for (const q of v.quests || []) {
    const chunks = (q.chunks || []).map((c) => {
      const o = offerOf(q.id, c.id);
      const w = wordOf(c.readiness || (o && o.readiness));
      const reason = (c.reason && c.reason.text) || (o && (o.sentence || ((o.reasons || [])[0] || {}).text)) || c.why || '';
      const lv = o && o.readiness !== 'safe' ? levelsText(o.levelsToGo) : '';
      return { id: c.id, title: c.title, state: c.state, choice: choiceFor(v, q.id, c.id), action: c.action || null, word: w, reason: lv || reason, minutes: o ? minutesText(o.minutes) : '', startable: !!(o && o.startable), why: o && !o.startable ? o.why : '', pays: o ? paysText(o.pays) : '', whyNot: whyNotText(c.whyNot) };
    });
    const g = GROUP_OF(q.state);
    if (!acts.has(q.act)) acts.set(q.act, []);
    acts.get(q.act).push({ id: q.id, title: q.title, act: q.act, state: q.state, group: g, auto: !!q.auto, autoOk: q.autoOk !== false, paid: awardText(q.paid), chunks,
      boss: g === 'done' || g === 'skipped' ? '' : bossLine(q.boss, (v.offers || []).filter((o) => o.quest === q.id)) });
  }
  const order = (g) => (g === 'now' ? -1 : GROUPS.findIndex((x) => x[0] === g));
  const list = [...acts.keys()].sort((a, b) => a - b).map((n) => ({ act: n, name: actName(n), rows: acts.get(n).sort((a, b) => order(a.group) - order(b.group)) }));
  const cur = stripModel(v, local, now);
  const nowRow = ['running', 'held', 'awaiting', 'blocked', 'handingin', 'confirming', 'failed', 'countdown'].includes(cur.kind) ? cur : null;
  const away = v.whileAway && (v.whileAway.events || []).length ? { events: v.whileAway.events.map((e) => ({ at: e.at, text: e.text + (awardText(e.awarded) ? ', ' + awardText(e.awarded) : '') })) } : null;
  const hist = (v.history || []).slice(0, 5).map((h) => ({ title: h.title, text: (h.confirmed ? 'handed in' : 'started') + (awardText(h.paid) ? ', ' + awardText(h.paid) : '') }));
  // a stop the player made in the last day stays on the board, so a surprise stop is visible (the server drops it after 24 h)
  const stopped = (v.stopped || []).map((x) => ({ title: x.questTitle || x.quest, text: 'Stopped by you at ' + timeText(x.at).trim() })).filter((x) => x.text.length > 'Stopped by you at '.length);
  const open = list.find((a) => a.rows.some((r) => r.group !== 'done' && r.group !== 'skipped'));
  return { acts: list, now: nowRow, history: hist, stopped, mode: v.mode || 'train', modeActs: !!v.modeActs, actLabel: (open ? open.name : list.length ? list[list.length - 1].name : 'Quests') + ', ' + humanize(v.difficulty || 'normal'),
    auto: v.autoStart || { available: false, note: '' }, away, paused: !!v.paused, empty: list.length ? '' : 'No quests to show yet' };
}

// mount builds the drawer panel: the Journey page (panels/journey), the same view as the phone's Quests tab.
export function mount(root, ctx) { return mountJourney(root, ctx, false); }
