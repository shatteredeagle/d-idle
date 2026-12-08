#!/usr/bin/env python3
"""Headless render check of the Vault page (card uivault2).

usage: python3 -I tools/uishots/vaultcheck.py BASE_URL [OUT_DIR]
BASE_URL is a running `uishots serve` (loopback fixtures only). For each fixture state at 390 and 1280 px wide it asserts: exactly
one shared header (.d-hdr), no sideways scrolling, no visible control under 44x44 px, no question text, and none of the jargon in
DENY on the page. With OUT_DIR it writes one PNG per state and width. Exit 1 when a check fails."""
import json, re, sys
import os
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import uiwait
from playwright.sync_api import sync_playwright

base = sys.argv[1].rstrip('/') + '/'
out = sys.argv[2] if len(sys.argv) > 2 else None
STATES = ["pop", "empty", "eth", "eth-short", "revealing"]
DENY = re.compile(r"\bEther\b(?!eal)", re.I)
JS = """()=>{const vis=e=>{const r=e.getBoundingClientRect(),s=getComputedStyle(e);return r.width>0&&r.height>0&&s.visibility!='hidden'&&s.display!='none'};
 const small=[...document.querySelectorAll('a[href],button,input,select,textarea,[role=tab],[role=menuitem]')].filter(vis).filter(e=>{const r=e.getBoundingClientRect();return r.width<44||r.height<44}).map(e=>(e.className||e.tagName)+' '+Math.round(e.getBoundingClientRect().width)+'x'+Math.round(e.getBoundingClientRect().height));
 const t=document.body.innerText;
 return {small,hs:document.documentElement.scrollWidth>innerWidth+1,hdrs:document.querySelectorAll('.d-hdr').length,text:t,
  labels:[...document.querySelectorAll('[aria-label],[title],[placeholder]')].map(e=>(e.getAttribute('aria-label')||'')+' '+(e.getAttribute('title')||'')+' '+(e.getAttribute('placeholder')||'')).join(' ')}}"""
bad = []
uiwait.wait_ready(base)
with sync_playwright() as p:
    b = p.chromium.launch()
    for w, h in ((390, 844), (1280, 800)):
        for st in STATES:
            pg = b.new_page(viewport={"width": w, "height": h})
            uiwait.go(pg, base + f"watch/vault?theme=dark&vault={st}")
            r = pg.evaluate(JS)
            errs = []
            if r["hdrs"] != 1: errs.append(f"{r['hdrs']} headers")
            if r["hs"]: errs.append("scrolls sideways")
            if r["small"]: errs.append("controls under 44 px: " + "; ".join(r["small"][:6]))
            qs = [l for l in r["text"].splitlines() if len(l.strip()) > 1 and l.strip().endswith("?")]
            if qs: errs.append("question text: " + "; ".join(qs[:3]))
            m = DENY.search(r["text"] + " " + r["labels"])
            if m: errs.append("jargon on the page: " + m.group(0))
            tag = f"vault-{st}-{w}"
            print(("FAIL " if errs else "ok   ") + tag, errs or "")
            bad += [tag + ": " + e for e in errs]
            if out: pg.screenshot(path=f"{out}/{tag}.png")
            pg.close()
    b.close()
sys.exit(1 if bad else 0)
