package watch

import (
	"io"
	"net/http"
)

// The Loadout tab of the Skills area (card loadouteditor, design section 5): the lanes (Casts, Aura, Move) of rows the player
// orders, drawn by web/loadout.js from GET /api/loadout. Every text goes through textContent and nothing is inline
// (CSP style-src 'self'). The page is served even when the loadout is off; the script then says so.

const loadoutPage = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="color-scheme" content="dark light"><title>d.idle - loadout</title><link rel="icon" href="data:,">
<link rel="stylesheet" href="/watch/tokens.css"><link rel="stylesheet" href="/watch/reset.css"><link rel="stylesheet" href="/watch/shell.css">
<link rel="stylesheet" href="/watch/components.css"><link rel="stylesheet" href="/watch/utilities.css"><link rel="stylesheet" href="/watch/loadout.css"><link rel="stylesheet" href="/watch/nav.css">
</head><body>
<div class="d-shell">
<header class="top d-band-status" data-band="status">
 <div class="d-brand"><span class="d-brand-mark" aria-hidden="true"></span><h1>d.idle</h1></div>
 <div class="d-band-main"></div>
 <div class="d-links" data-nav-host>
  <button class="d-btn" data-size="sm" data-variant="ghost" id="btn-theme" type="button" aria-label="Switch colour theme">Theme: dark</button>
 </div>
</header>
<main class="lo-page" id="lo">
 <p class="d-note" data-sev="bad" id="msg" role="status" hidden></p>
 <section class="d-card" aria-labelledby="t-lo">
  <div class="d-card-head"><h2 id="t-lo">Loadout</h2><span class="meta" id="lometa"></span></div>
  <p class="d-hint" id="lofollow"></p>
  <p class="d-note" data-sev="info" id="loceiling" hidden></p>
  <p class="d-note" data-sev="warn" id="loproblem" hidden></p>
  <div class="lo-tools" id="lotools" role="group" aria-label="Loadout choices"></div>
  <p class="d-hint" id="lorule">Each lane picks the first row that has something to do, top to bottom. Drag the grip, press Alt with the arrow keys, or use the arrow buttons. The order across lanes means nothing.</p>
  <div class="lo-lanes" id="lobar" role="group" aria-label="Skill lanes"></div>
  <div class="lo-addbar" id="loaddbar"></div>
  <ul class="lo-notes" id="lonotes" aria-live="polite"></ul>
  <div class="lo-save" id="losave"></div>
 </section>
 <section class="d-card" aria-labelledby="t-tray">
  <div class="d-card-head"><h2 id="t-tray">Skills you have</h2></div>
  <ul class="lo-tray" id="lotray"></ul>
 </section>
 <section class="d-card" id="lowordsc" aria-labelledby="t-words" hidden>
  <div class="d-card-head"><h2 id="t-words">Words</h2><span class="meta" id="lowordsmeta"></span></div>
  <p class="d-hint">Words are conditions you can put on a slot of your own list. Your hero finds them by playing; your stash gold teaches them once for every hero.</p>
  <ul class="lo-words" id="lowords"></ul>
 </section>
 <section class="d-card" id="lopreviewc" aria-labelledby="t-pv" hidden>
  <div class="d-card-head"><h2 id="t-pv">Preview</h2></div>
  <p class="d-hint" id="lopvintro"></p>
  <div class="lo-tools" id="lopvpresets" role="group" aria-label="Sample situations"></div>
  <div class="lo-tweaks" id="lopvtweaks"></div>
  <div class="lo-pv" id="lopvout" aria-live="polite"></div>
 </section>
 <section class="d-card" id="loadvc" aria-labelledby="t-adv" hidden>
  <div class="d-card-head"><h2 id="t-adv">Advisor notes</h2><span class="lo-tag" id="loadvapply"></span></div>
  <label class="lo-switch"><input type="checkbox" id="loadvon"> Show advisor notes <span class="d-hint">(account setting, off by default)</span></label>
  <ul class="lo-advnotes" id="loadvnotes" aria-live="polite"></ul>
 </section>
 <section class="d-card" aria-labelledby="t-surv">
  <div class="d-card-head"><h2 id="t-surv">Survival</h2></div>
  <p class="d-hint" id="losurv"></p>
  <div id="losurvp" hidden>
   <p class="d-hint" id="losvintro"></p>
   <div class="lo-tools lo-dial" id="lodial" role="group" aria-label="How boldly the hero looks after itself"></div>
   <div class="lo-sliders" id="losliders"></div>
   <div class="lo-compare" id="locompare" aria-live="polite"></div>
   <p class="d-hint" id="losvalways"></p>
   <div class="lo-save"><button class="d-btn" data-size="sm" data-variant="primary" id="losvsave" type="button" disabled>Save</button><button class="d-btn" data-size="sm" data-variant="ghost" id="losvrevert" type="button" disabled>Revert</button></div>
  </div>
 </section>
</main>
</div>
<div id="lo-tip" class="lo-tip" role="tooltip" hidden></div>
<div id="toasts" class="d-toasts" role="status" aria-live="polite"></div>
<script src="/watch/nav.js"></script>
<script type="module" src="/watch/shell.js"></script>
<script src="/watch/loadoutlanes.js"></script>
<script src="/watch/loadout.js"></script>
<script src="/watch/loadoutpanels.js"></script></body></html>`

// mountLoadoutPage serves the page and its two assets on m.
func mountLoadoutPage(m *http.ServeMux) {
	m.HandleFunc("/watch/loadout", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", pageCSP)
		io.WriteString(w, loadoutPage)
	})
	for _, f := range []struct{ name, ct string }{{"loadoutlanes.js", "text/javascript; charset=utf-8"}, {"loadout.js", "text/javascript; charset=utf-8"}, {"loadoutpanels.js", "text/javascript; charset=utf-8"}, {"loadout.css", "text/css; charset=utf-8"}} {
		m.HandleFunc("/watch/"+f.name, func(w http.ResponseWriter, r *http.Request) {
			b, _ := webFS.ReadFile("web/" + f.name)
			w.Header().Set("Content-Type", f.ct)
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Write(b)
		})
	}
}

// MountLoadoutPage serves the page without a desk behind it, for the screenshot suite's fixture viewer.
func MountLoadoutPage(m *http.ServeMux) { mountLoadoutPage(m) }
