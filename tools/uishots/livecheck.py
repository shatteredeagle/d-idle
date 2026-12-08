#!/usr/bin/env python3
"""Headless render check of the Live page (card uilive2).

usage: python3 -I tools/uishots/livecheck.py BASE_URL [OUT_DIR]
BASE_URL is a running `uishots serve` (loopback fixtures only). At 390 and 1280 px wide /watch must show: no question text (ADR 0034:
"repair now?", "need you", "Questions can", "not ready for this hero"), the Now line, the counter row with its four cells, the Why feed,
no sideways scroll and no control under 44 px (the zone map's node rows, a graph that is another card's, are only counted).
With OUT_DIR it writes one PNG per width. Exit 1 when a check fails."""
import re, sys
import os
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import uiwait
from playwright.sync_api import sync_playwright

base = sys.argv[1].rstrip('/') + '/'
out = sys.argv[2] if len(sys.argv) > 2 else None
QUESTION = re.compile(r"repair now\?|need you|needs you|Questions can|not ready for this hero|Go for Blood Raven\?", re.I)
JS = """()=>{
 const vis=e=>{const r=e.getBoundingClientRect(),s=getComputedStyle(e);return r.width>0&&r.height>0&&s.visibility!='hidden'&&s.display!='none'};
 const t=s=>{const n=document.querySelector(s);return n&&vis(n)?n.textContent.trim():''};
 const small=[...document.querySelectorAll('a[href],button,input,select,textarea,[role=tab]')].filter(vis).filter(e=>!e.closest('[data-panel="zone-map"]'))
   .filter(e=>{const r=e.getBoundingClientRect();return r.width<44||r.height<44}).map(e=>(e.className||e.tagName)+' '+Math.round(e.getBoundingClientRect().width)+'x'+Math.round(e.getBoundingClientRect().height));
 return {text:document.body.innerText,now:t('[data-panel="counters"] .c-now'),
  cells:[...document.querySelectorAll('[data-panel="counters"] .c-cell')].filter(vis).map(c=>c.querySelector('.c-l').textContent),
  why:[...document.querySelectorAll('[data-panel="counters"] .c-why dd')].filter(vis).length,small,
  hscroll:document.documentElement.scrollWidth>innerWidth+1}}"""
bad = []
uiwait.wait_ready(base)
with sync_playwright() as p:
    b = p.chromium.launch()
    for w, hgt in ((390, 844), (1280, 800)):
        pg = b.new_context(viewport={"width": w, "height": hgt}).new_page()
        uiwait.go(pg, base + "watch?first=0&theme=dark")
        r = pg.evaluate(JS)
        errs = []
        m = QUESTION.search(r["text"])
        if m: errs.append("question text: " + m.group(0))
        if not r["now"]: errs.append("no Now line")
        if r["cells"] != ["Session time", "Town trips", "Close calls", "Deaths"]: errs.append("counter row " + str(r["cells"]))
        if not r["why"]: errs.append("no Why feed")
        if r["small"]: errs.append("controls under 44 px: " + "; ".join(r["small"]))
        if r["hscroll"]: errs.append("scrolls sideways")
        print(("FAIL " if errs else "ok   ") + f"live-{w}", errs or "")
        bad += [f"live-{w}: {e}" for e in errs]
        if out: pg.screenshot(path=f"{out}/live-{w}.png")
        pg.close()
    b.close()
sys.exit(1 if bad else 0)
