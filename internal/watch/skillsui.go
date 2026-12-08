package watch

// The Skills page, the Tree tab (docs/skilltrees.md; card uitreeplan): the shared shell, the plan band (web/planband.js and the .pb
// rules of web/points.css, served with the Plan page: loaded, not copied), one line about who spends the points and one card per skill
// tree of the hero's class, one tree at a time on a phone. web/skills.js draws /api/skills and the road of /api/hero/build; every text
// goes through textContent and nothing is inline (CSP style-src 'self').

const skillsPage = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="color-scheme" content="dark light"><title>d.idle - skills</title><link rel="icon" href="data:,">
<link rel="stylesheet" href="/watch/tokens.css"><link rel="stylesheet" href="/watch/reset.css"><link rel="stylesheet" href="/watch/shell.css">
<link rel="stylesheet" href="/watch/components.css"><link rel="stylesheet" href="/watch/utilities.css">
<link rel="stylesheet" href="/watch/inventory-tip.css"><link rel="stylesheet" href="/watch/points.css"><link rel="stylesheet" href="/watch/skills.css"><link rel="stylesheet" href="/watch/nav.css">
</head><body>
<div class="d-shell">
<header class="top d-band-status" data-band="status">
 <div class="d-brand"><span class="d-brand-mark" aria-hidden="true"></span><h1>d.idle</h1></div>
 <div class="d-band-main"></div>
 <div class="d-links" data-nav-host>
  <button class="d-btn" data-size="sm" data-variant="ghost" id="btn-theme" type="button" aria-label="Switch colour theme">Theme: dark</button>
 </div>
</header>
<main class="sk-page" id="sk">
 <p class="d-note" data-sev="bad" id="msg" role="status" hidden></p>
 <div class="sk-band" id="band"></div>
 <section class="d-card sk-sum" aria-labelledby="t-sum">
  <div class="d-card-head"><h2 id="t-sum">Skills</h2><span class="meta" id="summeta"></span></div>
  <p class="d-hint" id="spendline"></p>
  <div class="sk-filter" id="planbar" role="group" aria-label="Show skills" hidden></div>
  <details class="sk-more"><summary>Show skills by kind</summary>
   <div class="sk-filter" id="kindbar" role="group" aria-label="Show skills of kind"></div>
   <p class="d-hint" id="kindlegend">Active: cast or used by the hero. Aura: switched on once, stays on. Passive: always on, nothing to cast.</p>
  </details>
  <p class="d-hint" id="treelegend">Solid border: learned. Dashed: needs a level or a prerequisite. Thick border and "Next": where the plan puts the next point. "1 of 8": points now, of the plan's goal.</p>
 </section>
 <div class="sk-tabs" id="treetabs" role="tablist" aria-label="Skill trees"></div>
 <div class="sk-trees" id="trees"></div>
</main>
</div>
<div id="toasts" class="d-toasts" role="status" aria-live="polite"></div>
<script src="/watch/nav.js"></script>
<script type="module" src="/watch/shell.js"></script>
<script src="/watch/sheet.js"></script>
<script src="/watch/planband.js"></script>
<script src="/watch/skills.js"></script></body></html>`
