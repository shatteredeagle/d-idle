#!/usr/bin/env python3
"""Headless render check of the Return page (card uiret2).

usage: python3 -I tools/uishots/retcheck.py BASE_URL [OUT_DIR]
BASE_URL is a running `uishots serve` (loopback fixtures only). At 390 and 1280 px it asserts: the shared header is present (one .d-hdr, one h1),
the summary sections exist (at a glance with its figures, waiting for you with the choice link and the hand-in tap, deaths, items kept,
quests done), no question text (no '?' in the page text), no control under 44x44 px anywhere on the page, no sideways scroll.
With OUT_DIR it writes one PNG per width. Exit 1 when a check fails."""
import json, sys
import os
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import uiwait
from playwright.sync_api import sync_playwright

base = sys.argv[1].rstrip('/') + '/'
out = sys.argv[2] if len(sys.argv) > 2 else None
JS = """()=>{
 const vis=e=>{const r=e.getBoundingClientRect(),s=getComputedStyle(e);return r.width>0&&r.height>0&&s.visibility!='hidden'&&s.display!='none'};
 const small=[...document.querySelectorAll('a[href],button,input,select,textarea,[role=tab]')].filter(vis).filter(e=>{const r=e.getBoundingClientRect();return r.width<44||r.height<44})
   .map(e=>(e.className||e.tagName)+' '+Math.round(e.getBoundingClientRect().width)+'x'+Math.round(e.getBoundingClientRect().height));
 const main=document.getElementById('return');
 return {hdrs:document.querySelectorAll('.d-hdr').length,h1:[...document.querySelectorAll('h1')].filter(vis).length,small,
  parts:[...main.querySelectorAll('[data-part]')].map(e=>e.dataset.part),
  stats:[...main.querySelectorAll('.stats dt')].map(e=>e.textContent.trim()),
  mount:!!main.querySelector('a[data-mount=choice]'),handin:!!main.querySelector('button[data-act=handin]'),
  q:(main.innerText.match(/\\?/g)||[]).length,hscroll:document.documentElement.scrollWidth>innerWidth+1}}"""
WANT_PARTS = {"glance", "waiting", "quests", "deaths", "kept"}
WANT_STATS = ["Time away", "Monsters killed", "Deaths", "Close calls", "Town trips", "Quests done", "Items kept"]
bad = []
uiwait.wait_ready(base)
with sync_playwright() as p:
    b = p.chromium.launch()
    for w, hgt in ((390, 844), (1280, 800)):
        ctx = b.new_context(viewport={"width": w, "height": hgt})
        pg = ctx.new_page()
        uiwait.go(pg, base + "watch/return?theme=dark")
        r = pg.evaluate(JS)
        errs = []
        if r["hdrs"] != 1: errs.append(f"{r['hdrs']} headers")
        if r["h1"] != 1: errs.append(f"{r['h1']} h1")
        if not WANT_PARTS <= set(r["parts"]): errs.append("missing sections " + str(sorted(WANT_PARTS - set(r["parts"]))))
        if r["stats"] != WANT_STATS: errs.append("stats " + str(r["stats"]))
        if not r["mount"]: errs.append("no link to the choice card")
        if not r["handin"]: errs.append("no hand-in tap")
        if r["q"]: errs.append(f"{r['q']} question marks in the page text")
        if r["small"]: errs.append("controls under 44 px: " + "; ".join(r["small"]))
        if r["hscroll"]: errs.append("scrolls sideways")
        print(("FAIL " if errs else "ok   ") + f"return-{w}", errs or "")
        bad += [f"{w}: {e}" for e in errs]
        if out: pg.screenshot(path=f"{out}/return-{w}.png", full_page=True)
        ctx.close()
    b.close()
sys.exit(1 if bad else 0)
