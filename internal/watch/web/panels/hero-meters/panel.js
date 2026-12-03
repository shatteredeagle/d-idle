// Life and mana in the top band (the approved mockup's status tile): who and where in one line, two thin meters with
// their numbers, from GET /api/hero. A value the bot has not reported shows as a dash, never as zero.
export function level(cur, max) {
  if (!max) return '';
  const p = (100 * cur) / max;
  return p < 25 ? 'bad' : p < 50 ? 'warn' : '';
}

// whoLine is the hero strip of the band (UX review D1): name, class and level, difficulty, place, gold and deaths of this
// session. Every part the bot has not reported is left out (never a zero for an unknown). The act is not in /api/hero, so it is not shown.
export function whoLine(h, deaths) {
  const num = (n) => Number(n).toLocaleString('en-US');
  const parts = [h.name, h.class ? h.class + (h.level ? ', level ' + h.level : '') : (h.level ? 'level ' + h.level : ''), h.difficulty, h.area];
  if (typeof h.gold === 'number') parts.push(num(h.gold) + ' gold');
  if (typeof deaths === 'number') parts.push(deaths + (deaths === 1 ? ' death' : ' deaths'));
  return parts.filter(Boolean).join(' \u00b7 ');
}

const DEATHS_EVERY_MS = 10000;

export function mount(root, ctx) {
  const where = ctx.el('span', 'where');
  const life = ctx.ui.meter('life', 'life'), mana = ctx.ui.meter('mana', 'mana');
  life.root.classList.add('thin');
  mana.root.classList.add('thin');
  life.root.dataset.key = 'life';
  mana.root.dataset.key = 'mana';
  // in the cockpit band (the shell marks the root) the panel is slim: two thin bars and one number each, no line of words
  const slim = root.dataset.cockpitPanel === 'band';
  const who = ctx.el('span', 'who');
  who.dataset.key = 'hero-strip';
  // in the cockpit the strip is its own row under the band (shell.css: [data-who]); elsewhere the "where" line carries the words
  let shell = null;
  if (slim) {
    root.dataset.slim = '1';
    shell = root.closest && root.closest('.d-shell');
    const band = shell && shell.querySelector(':scope > .d-band-status');
    if (band) {
      const row = ctx.el('div', 'd-herostrip');
      row.setAttribute('aria-label', 'Your hero');
      row.setAttribute('role', 'group');
      row.append(who);
      band.after(row);
    } else shell = null;
  } else root.append(where);
  let deaths = null, deathsAt = -Infinity, last = null;
  const draw = () => { if (shell) shell.dataset.who = last ? '1' : ''; if (last) { who.textContent = whoLine(last, deaths); who.title = who.textContent + (typeof deaths === 'number' ? ' (deaths count this session)' : ''); } };
  const readDeaths = () => {
    if (typeof ctx.get !== 'function' || Date.now() - deathsAt < DEATHS_EVERY_MS) return;
    deathsAt = Date.now();
    Promise.resolve(ctx.get('/api/uptime')).then((u) => { if (u && typeof u.deaths === 'number') { deaths = u.deaths; draw(); } }).catch(() => {});
  };
  root.append(life.root, mana.root);
  return {
    update(h) {
      if (!h || !h.known) { last = null; draw(); ctx.hide(true); return; }
      ctx.hide(false);
      last = h;
      draw();
      readDeaths();
      where.textContent = [h.name, h.class ? h.class + (h.level ? ' lvl ' + h.level : '') : '', h.area].filter(Boolean).join(', ');
      const lt = slim ? (h.life) : h.life + '/' + h.maxLife, mt = slim ? h.mana : h.mana + '/' + h.maxMana;
      life.set(h.maxLife ? (100 * h.life) / h.maxLife : 0, h.maxLife ? String(lt) : '-', level(h.life, h.maxLife));
      mana.set(h.maxMana ? (100 * h.mana) / h.maxMana : 0, h.maxMana ? String(mt) : '-');
      if (slim && h.maxLife) life.root.title = 'life ' + h.life + ' of ' + h.maxLife;
      if (slim && h.maxMana) mana.root.title = 'mana ' + h.mana + ' of ' + h.maxMana;
    },
  };
}
