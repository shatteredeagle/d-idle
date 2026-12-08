#!/usr/bin/env python3
"""Headless render check of the Hall of Fame page (card hallfit).

usage: python3 -I tools/uishots/hallcheck.py BASE_URL [OUT_DIR]
BASE_URL is a running `uishots serve` (loopback fixtures only). At 390 and 1280 px wide it asserts: the shared header (one .d-hdr, one h1),
no scrolling sideways, every visible control (a, button, input, select) at least 44x44 px, no '?' in the page text, and every hero card
fully readable: each card lies inside the viewport width, none of its texts is clipped (scrollWidth within clientWidth), and the six
column words (Kills, Deaths, Time in game, Real time, Best find, How it ended) are present with a value. With OUT_DIR it writes one PNG per
width. Exit 1 when a check fails."""
import sys
import os
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import uiwait
from playwright.sync_api import sync_playwright

base = sys.argv[1].rstrip('/') + '/'
out = sys.argv[2] if len(sys.argv) > 2 else None
LABELS = ["Kills", "Deaths", "Time in game", "Real time", "Best find", "How it ended"]
JS = """()=>{
 const vis=e=>{const r=e.getBoundingClientRect(),s=getComputedStyle(e);return r.width>0&&r.height>0&&s.visibility!='hidden'&&s.display!='none'};
 const small=[...document.querySelectorAll('a[href],button,input,select,textarea,[role=tab]')].filter(vis).filter(e=>{const r=e.getBoundingClientRect();return r.width<43.5||r.height<43.5}).map(e=>(e.className||e.tagName)+' '+Math.round(e.getBoundingClientRect().width)+'x'+Math.round(e.getBoundingClientRect().height));
 const cards=[...document.querySelectorAll('.hero')].map(c=>{const r=c.getBoundingClientRect();
   const clipped=[...c.querySelectorAll('*')].filter(e=>e.scrollWidth>e.clientWidth+1&&getComputedStyle(e).display!='inline').map(e=>e.tagName+'.'+e.className);
   const labels=[...c.querySelectorAll('dt')].map(d=>({k:d.textContent.trim(),v:(d.nextElementSibling||{}).textContent||''}));
   return {name:(c.querySelector('h2')||{}).textContent,left:Math.round(r.left),right:Math.round(r.right),clipped,labels}});
 return {hdrs:document.querySelectorAll('.d-hdr').length,h1:[...document.querySelectorAll('h1')].filter(vis).length,small,cards,
  q:document.body.innerText.includes('?'),hscroll:document.documentElement.scrollWidth>innerWidth+1,w:innerWidth}}"""
bad = []
uiwait.wait_ready(base)
with sync_playwright() as p:
    b = p.chromium.launch()
    for w, hgt in ((390, 844), (1280, 800)):
        ctx = b.new_context(viewport={"width": w, "height": hgt})
        pg = ctx.new_page()
        uiwait.go(pg, base + "watch/hall?theme=dark")
        r = pg.evaluate(JS)
        errs = []
        if r["hdrs"] != 1: errs.append(f"{r['hdrs']} headers")
        if r["h1"] != 1: errs.append(f"{r['h1']} h1")
        if r["hscroll"]: errs.append("scrolls sideways")
        if r["small"]: errs.append("controls under 44 px: " + "; ".join(r["small"]))
        if r["q"]: errs.append("a '?' in the page text")
        if len(r["cards"]) < 3: errs.append(f"{len(r['cards'])} hero cards, want 3")
        for c in r["cards"]:
            if c["left"] < 0 or c["right"] > w: errs.append(f"card {c['name']} outside the viewport ({c['left']}..{c['right']})")
            if c["clipped"]: errs.append(f"card {c['name']} clips: {c['clipped']}")
            got = [l["k"] for l in c["labels"]]
            if got != LABELS: errs.append(f"card {c['name']} labels {got}")
            if any(not l["v"].strip() for l in c["labels"]): errs.append(f"card {c['name']} has an empty value")
        print(("FAIL " if errs else "ok   ") + f"hall-{w}", errs or "")
        bad += [f"{w}: {e}" for e in errs]
        if out: pg.screenshot(path=f"{out}/hall-{w}.png", full_page=True)
        ctx.close()
    b.close()
sys.exit(1 if bad else 0)
