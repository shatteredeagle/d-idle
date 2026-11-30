package main

import (
	"fmt"
	"net/http"
)

// The reveal animation pictures (card revealanim): /__reveal?stage=freeze|hang|card|fly[&reduced=1][&miss=0] mounts the REAL
// reveal.js and reveal-anim.js (served by the watch handler) over a placeholder frame (CSS shapes, no game art) with a fake
// clock, steps the clock to the stage and stops there, so a headless browser can take the picture (revealshots.sh, 1200 and 390
// px wide). Nothing here talks to a bot: the card, the ack and the poll are stubs.
//
//	freeze  500 ms: the picture dims and desaturates, the item has not left the ground
//	hang    2600 ms: the item hangs above the ground spot with its red mark, the card is not there yet
//	card    3700 ms: the card is up
//	fly     Show me pressed, 800 ms into the flight to the Vault link

var revealStages = map[string]int{"freeze": 500, "hang": 2600, "card": 3700, "fly": 3700}

func revealPage(w http.ResponseWriter, r *http.Request) {
	st := r.URL.Query().Get("stage")
	ms, ok := revealStages[st]
	if !ok {
		http.Error(w, "stage must be freeze, hang, card or fly", http.StatusBadRequest)
		return
	}
	miss := "{ v: 1, name: 'Plate Mail', quality: 'rare', w: 2, h: 3, hasPos: true, x: 138, y: 104, heroX: 120, heroY: 100 }"
	if r.URL.Query().Get("miss") == "0" {
		miss = "undefined" // an older bot: the item fades in at the hang spot
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, revealHTML, ms, st, r.URL.Query().Get("reduced") == "1", miss)
}

const revealHTML = `<!doctype html><html lang="en" data-theme="dark"><head><meta charset="utf-8"><title>reveal</title>
<meta name="viewport" content="width=device-width,initial-scale=1">
<link rel="stylesheet" href="/watch/tokens.css"><link rel="stylesheet" href="/watch/reset.css"><link rel="stylesheet" href="/watch/components.css"><link rel="stylesheet" href="/watch/panels/video/panel.css"><link rel="stylesheet" href="/watch/reveal-fx.css">
<style>
body { margin: 0; background: var(--d-bg, #111); color: var(--d-text, #eee); font: 14px system-ui, sans-serif; }
.hdr { display: flex; gap: 12px; padding: 8px 12px; border-bottom: 1px solid var(--d-line, #333); }
.hdr a { color: var(--d-accent-text, #9cf); }
.pn { max-width: 960px; margin: 0 auto; padding: 8px; }
.vtools { display: flex; gap: 6px; padding: 6px 0; }
.shot-fx { position: absolute; inset: 0; background: linear-gradient(#2b3140 0 52%%, #3a3328 52%%); }
.shot-fx i { position: absolute; display: block; }
.shot-fx .mtn { left: 0; right: 0; top: 30%%; height: 22%%; background: #20242f; clip-path: polygon(0 100%%, 8%% 30%%, 18%% 70%%, 32%% 10%%, 46%% 65%%, 60%% 20%%, 74%% 70%%, 88%% 25%%, 100%% 100%%); }
.shot-fx .hero { left: 48%%; top: 50%%; width: 5%%; height: 24%%; background: #8a5a3a; border-radius: 40%% 40%% 6px 6px; }
.shot-fx .mon { left: 66%%; top: 62%%; width: 11%%; height: 12%%; background: #5a2a2a; border-radius: 50%% 50%% 4px 4px; }
.shot-fx .wm { left: 8px; bottom: 6px; font: 600 10px/1 monospace; color: rgb(255 255 255 / .55); }
</style></head><body>
<div class="hdr"><a href="/watch">Dashboard</a><a href="/watch/vault">Vault</a><a href="/watch/inventory">Inventory</a></div>
<div class="pn" data-panel="video"><div class="vtools" id="bar"><button class="d-btn" data-size="sm">Fit</button></div><div class="frame" id="frame" style="position:relative"><div class="shot-fx"><i class="mtn"></i><i class="hero"></i><i class="mon"></i><i class="wm">placeholder frame, no game art</i></div></div></div>
<pre id="out" hidden></pre>
<script type="module">
import { mountReveal } from '/watch/panels/video/reveal.js';
import { T, OUT } from '/watch/panels/video/reveal-anim.js';
const STEP = 16, target = %d, stage = %q, reduced = %t, miss = %s;
let now = 0, id = 0, q = [];
const raf = (cb) => { q.push(cb); return ++id; }, caf = () => { q = []; };
const advance = (ms) => { for (let left = ms; left > 0; left -= STEP) { now += Math.min(STEP, left); const c = q; q = []; for (const f of c) f(now); } };
const el = (t, c, x) => { const e = document.createElement(t); if (c) e.className = c; if (x != null) e.textContent = x; return e; };
const ov = { id: 'vaultshop', title: 'Vault shop', lead: 'No room. Your hero found something and your vault had nowhere to put it, so it stayed behind.',
  how: 'It unlocks the first time your vault has no room for a drop, or when you kill Andariel.', show: '/watch/vault?shop=1', via: 'seen', anim: true,
  target: 'a[href="/watch/vault"]', acked: false, miss, entries: [{ id: 'vaultshop', title: 'Vault shop', text: 'Buy more vault tabs with your hero\'s stash gold. A full tab never sells anything by itself.' }] };
const ctx = { el, get: () => Promise.resolve({ schema: 'watch.reveals/1', pending: [ov], seen: [] }), post: () => Promise.resolve({ ok: true }), later() {}, toast() {} };
const bar = document.getElementById('bar');
const r = mountReveal(ctx, document.getElementById('frame'), (b) => bar.append(b), () => {}, { raf, caf, reduced: () => reduced, hidden: () => false });
await new Promise((res) => setTimeout(res, 50));
advance(target);
if (stage === 'fly') { r.layer.querySelectorAll('button').forEach((b) => { if (b.textContent === 'Show me') b.click(); }); advance(OUT.show.fly0 + 500); }
document.body.dataset.ready = '1';
</script></body></html>`
