package watch

import (
	"io"
	"net/http"
)

// The Plan page (docs/points.md, card uiplanpage; the default tab of the Skills area): the plan band, the road of the plan table, the ONE
// Auto-spend switch, the attributes, the plan switcher and the trail of what came through the API. web/points.js draws it from
// GET /api/hero/build (road), GET /api/hero/points and GET /api/plans; web/planband.js draws the band. Plus buttons exist only while the
// player spends by hand. every text goes through textContent and nothing is inline (CSP style-src 'self').

const pointsPage = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="color-scheme" content="dark light"><title>d.idle - plan</title><link rel="icon" href="data:,">
<link rel="stylesheet" href="/watch/tokens.css"><link rel="stylesheet" href="/watch/reset.css"><link rel="stylesheet" href="/watch/shell.css">
<link rel="stylesheet" href="/watch/components.css"><link rel="stylesheet" href="/watch/utilities.css"><link rel="stylesheet" href="/watch/points.css"><link rel="stylesheet" href="/watch/nav.css">
</head><body>
<div class="d-shell">
<header class="top d-band-status" data-band="status">
 <div class="d-brand"><span class="d-brand-mark" aria-hidden="true"></span><h1>d.idle</h1></div>
 <div class="d-band-main"></div>
 <div class="d-links" data-nav-host>
  <button class="d-btn" data-size="sm" data-variant="ghost" id="btn-theme" type="button" aria-label="Switch colour theme">Theme: dark</button>
 </div>
</header>
<main class="pt-page" id="pt">
 <p class="d-note" data-sev="bad" id="msg" role="status" hidden></p>
 <div class="pt-band" id="band"></div>
 <section class="d-card pt-held" id="held" aria-labelledby="t-held" hidden>
  <div class="d-card-head"><h2 id="t-held">Held points</h2></div>
  <p class="d-hint" id="heldtext"></p>
 </section>
 <section class="d-card pt-auto" aria-labelledby="t-auto">
  <div class="d-card-head"><h2 id="t-auto">Auto-spend</h2></div>
  <div id="autospend"></div>
 </section>
 <section class="d-card pt-road" id="road" aria-labelledby="t-road">
  <div class="d-card-head"><h2 id="t-road">The road</h2><span class="meta" id="roadmeta"></span></div>
  <div id="roadbox"></div>
 </section>
 <section class="d-card pt-attrs" aria-labelledby="t-stats">
  <div class="d-card-head"><h2 id="t-stats">Attributes</h2><span class="meta" id="statmeta"></span></div>
  <div id="attrs"></div>
  <p class="d-hint" id="attrnote"></p>
  <details class="pt-gear-box"><summary>What your gear asks for</summary><ul class="pt-gear" id="gear"></ul></details>
 </section>
 <section class="d-card pt-plans" id="plans" aria-labelledby="t-plans">
  <div class="d-card-head"><h2 id="t-plans" tabindex="-1">Change plan</h2></div>
  <p class="d-hint" id="plangold"></p>
  <p class="d-note" data-sev="bad" id="plansmsg" role="status" hidden></p>
  <div id="planlist"></div>
 </section>
 <section class="d-card pt-recent" aria-labelledby="t-trail">
  <details><summary id="t-trail">What changed lately</summary><ul class="pt-trail" id="trail"></ul></details>
 </section>
</main>
</div>
<div id="toasts" class="d-toasts" role="status" aria-live="polite"></div>
<script src="/watch/nav.js"></script>
<script type="module" src="/watch/shell.js"></script>
<script src="/watch/sheet.js"></script>
<script src="/watch/planband.js"></script>
<script src="/watch/buildcards.js"></script>
<script src="/watch/points.js"></script></body></html>`

// MountPointsPage serves the page and its two assets without a desk behind them, for the screenshot suite's fixture viewer.
func MountPointsPage(m *http.ServeMux) {
	m.HandleFunc("/watch/points", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, pointsPage)
	})
	for _, f := range []struct{ name, ct string }{{"points.js", "text/javascript; charset=utf-8"}, {"planband.js", "text/javascript; charset=utf-8"}, {"buildcards.js", "text/javascript; charset=utf-8"}, {"points.css", "text/css; charset=utf-8"}} {
		m.HandleFunc("/watch/"+f.name, func(w http.ResponseWriter, r *http.Request) {
			b, _ := webFS.ReadFile("web/" + f.name)
			w.Header().Set("Content-Type", f.ct)
			w.Write(b)
		})
	}
}
