// "N to read" in the cockpit band (ADR 0034: nothing waits for the player): a link to the Return page, toned by the worst
// severity among the notes; "all quiet" and muted at zero. From GET /api/glance (needs). The rows themselves are the
// "What the hero sees" panel's; this is only the count.
const RANK = { info: 1, warn: 2, danger: 3 };

// worst is the highest severity of the needs ('' for none).
export function worst(needs) {
  let w = '';
  for (const n of needs || []) if ((RANK[n.sev] || 1) > (RANK[w] || 0)) w = RANK[n.sev] ? n.sev : 'info';
  return w;
}

export function label(n) { return n ? n + (n > 1 ? ' notes' : ' note') : 'all quiet'; }

// notes are the needs that state a fact; a question, a proposal or a quest offer is the bot's own decision and is not counted.
export function notes(needs) { return (needs || []).filter((n) => !/^(question|proposal|quest_.*)$/.test(n.kind || '')); }

export function mount(root, ctx) {
  const pill = ctx.el('a', 'pill', '...');
  pill.href = '/watch/return';
  pill.dataset.n = '0';
  pill.dataset.tone = 'none';
  root.append(pill);
  return {
    update(v) {
      if (!v || !Array.isArray(v.needs)) { ctx.hide(true); return; }
      ctx.hide(false);
      const list = notes(v.needs), n = list.length;
      pill.dataset.n = String(n);
      pill.dataset.tone = n ? worst(list) : 'none';
      pill.textContent = label(n);
      pill.title = n ? 'Open the Return page: ' + list.map((x) => x.text).filter(Boolean).join('; ') : '';
    },
  };
}
