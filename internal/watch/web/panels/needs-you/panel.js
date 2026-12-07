// "What the hero sees" at the top of the cockpit rail (card uilive2, ADR 0034: no live questions): at most three one-line
// statements, each with a shape by severity and the text with a muted sub text. No buttons and no questions: a need of
// kind question, proposal or quest_* is the bot's own decision and is left out here (the Return page lists it). A fourth
// line "+N more" and the "..." in the header open the full list in a popover, where the notification switch lives (off
// by default; a desktop notification for a NEW red row only). With no rows the panel is hidden and takes no height. From
// GET /api/glance (needs). textContent only.
const RANK = { danger: 3, warn: 2, event: 1.5, info: 1 }; // event: a quest waits for the player (accent, not an alarm)
const SHOWN = 3;
const SHOWN_SHORT = 2; // a short window (the cockpit's COCKPIT_SHORT, not a phone): Orders keeps its room

// ordered is the needs, worst first (stable inside a severity); a severity this page does not know counts as info.
export function ordered(needs) {
  const r = (n) => RANK[n.sev] || 1;
  return (needs || []).map((n, i) => [n, i]).sort((a, b) => r(b[0]) - r(a[0]) || a[1] - b[1]).map((x) => x[0]);
}

// isStatement is true for a need that states a fact; a question, a proposal or a quest offer is a decision of the bot and is not shown.
export function isStatement(n) { return !/^(question|proposal|quest_.*)$/.test(n.kind || ''); }

// statements are the needs the page may show, as facts (a broken weapon is mended by the hero itself, ADR 0034).
export function statements(needs) {
  return (needs || []).filter(isStatement).map((n) => (n.kind === 'gear' ? { ...n, sub: (n.sub ? n.sub + '. ' : '') + 'The hero repairs it itself on the next town visit' } : n));
}

export function overflow(needs, shown = SHOWN) { return Math.max(0, (needs || []).length - shown); }

export function sevOf(n) { return RANK[n.sev] ? n.sev : 'info'; }

// fresh are the red rows of `needs` that were not red in `seen` (a Set of ids).
export function fresh(needs, seen) { return (needs || []).filter((n) => n.sev === 'danger' && !seen.has(n.id)); }

export function mount(root, ctx) {
  const head = ctx.el('div', 'n-head');
  const dots = ctx.el('button', 'n-dots', '...');
  dots.type = 'button';
  dots.dataset.key = 'menu';
  dots.setAttribute('aria-label', 'All notes and notification setting');
  dots.setAttribute('aria-haspopup', 'true');
  head.append(ctx.el('span', '', 'What the hero sees'), dots);
  const list = ctx.el('div', 'n-list');
  list.setAttribute('data-scroll', ''); // a long question or five answers on a short box scroll inside the list
  const pop = ctx.el('div', 'n-pop');
  pop.setAttribute('popover', 'auto');
  pop.setAttribute('role', 'dialog');
  pop.setAttribute('aria-label', 'Everything the hero sees');
  ctx.body.append(head, list, pop);

  const notify = ctx.store('notify');
  let on = notify.get() === '1';
  let sig = ''; // the last drawn reply: an identical poll leaves the rows (and a focused button) alone
  let seen = null; // red ids of the last reply; null until the first one (a page that opens on a red row does not ping)
  const toggle = () => { if (pop.togglePopover) pop.togglePopover(); };
  dots.addEventListener('click', toggle);

  function row(n) {
    const e = ctx.el('div', 'n-row');
    e.dataset.need = sevOf(n);
    e.dataset.id = n.id;
    if (/^quest_/.test(n.kind)) e.dataset.kind = n.kind;
    e.title = n.text + (n.sub ? ' - ' + n.sub : '');
    const t = ctx.el('span', 'n-t');
    t.append(ctx.el('b', '', n.text));
    if (n.sub) t.append(ctx.el('span', 'n-s', ' ' + n.sub));
    e.append(ctx.el('span', 'n-shape'), t);
    return e;
  }

  function sw() {
    const b = ctx.el('button', 'n-sw', 'Desktop notification for a new red alert');
    b.type = 'button';
    b.dataset.key = 'notify';
    b.setAttribute('role', 'switch');
    b.setAttribute('aria-checked', String(on));
    b.dataset.on = on ? '1' : '0';
    b.append(ctx.el('em', '', on ? 'on' : 'off'));
    b.addEventListener('click', () => {
      on = !on;
      notify.set(on ? '1' : '0');
      b.setAttribute('aria-checked', String(on));
      b.dataset.on = on ? '1' : '0';
      b.lastChild.textContent = on ? 'on' : 'off';
      if (on && typeof Notification !== 'undefined' && Notification.permission === 'default') Notification.requestPermission();
    });
    return b;
  }

  function ping(needs) {
    const now = new Set(needs.filter((n) => n.sev === 'danger').map((n) => n.id));
    if (seen && on && typeof Notification !== 'undefined' && Notification.permission === 'granted') {
      for (const n of fresh(needs, seen)) new Notification(n.text, { body: n.sub || '', tag: n.id });
    }
    seen = now;
  }

  return {
    update(v) {
      if (!v || !Array.isArray(v.needs)) { sig = ''; ctx.hide(true); return; }
      const needs = ordered(statements(v.needs));
      ping(needs);
      const shown = ctx.short && ctx.short() ? SHOWN_SHORT : SHOWN; // a short window shows two rows: Orders keeps its room
      const now = JSON.stringify([needs, shown]);
      if (now === sig) return;
      sig = now;
      ctx.ui.clear(list);
      ctx.ui.clear(pop);
      if (!needs.length) { ctx.hide(true); ctx.state('ready'); return; }
      ctx.hide(false);
      needs.slice(0, shown).forEach((n) => list.append(row(n)));
      // the "+N more" link takes the place of the "..." in the header: the same popover, no line of its own
      const extra = overflow(needs, shown);
      dots.textContent = extra ? '+' + extra + ' more' : '...';
      dots.dataset.more = extra ? '1' : '';
      const all = ctx.el('div', 'n-all');
      needs.forEach((n) => all.append(row(n)));
      pop.append(all, sw());
      ctx.state('ready');
    },
  };
}
