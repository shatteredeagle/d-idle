#!/usr/bin/env python3
"""Headless render check of the shared header (card uihdr).

usage: python3 -I tools/uishots/hdrcheck.py BASE_URL [OUT_DIR]
BASE_URL is a running `uishots serve` (loopback fixtures only). For every page at 390 and 1280 px wide it asserts: exactly one
.d-hdr, exactly one h1 on the page, the hero, plan and state slots filled (a stubbed /api/hero carries the plan), no scrolling
sideways, and every visible control (a, button, input, select, [role=tab]) at least 44x44 px INSIDE the header and the nav bar.
Controls elsewhere on the page belong to the later page cards and are only counted. With OUT_DIR it writes one PNG per page and width.
Exit 1 when a check fails."""
import json, sys
import os
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import uiwait
from playwright.sync_api import sync_playwright

base = sys.argv[1].rstrip('/') + '/'
out = sys.argv[2] if len(sys.argv) > 2 else None
PAGES = [("live", "watch?first=0&theme=dark&needs=0"), ("gear", "watch/inventory?theme=dark"), ("skills", "watch/skills?theme=dark"),
         ("points", "watch/points?theme=dark"), ("loadout", "watch/loadout?theme=dark"), ("vault", "watch/vault?theme=dark&vault=pop"),
         ("characters", "watch/characters?theme=dark&chars=3"), ("return", "watch/return?theme=dark"), ("policy", "watch/policy?theme=dark"),
         ("hall", "watch/hall?theme=dark")]
HERO = {"schema": "hero/1", "known": True, "name": "Tazmo", "class": "sorceress", "level": 12, "state": "progress", "stateLabel": "fighting",
        "life": 90, "maxLife": 120, "mana": 40, "maxMana": 60, "xp": 0, "xpLevel": 0, "xpNext": 0, "xpPct": None, "xpPerHour": None, "gold": None, "stashGold": None,
        "activity": "", "goal": None, "queue": [], "why": {},
        "plan": {"name": "Lightning Sorceress", "style": "fights from range"}}
JS = """()=>{
 const vis=e=>{const r=e.getBoundingClientRect(),s=getComputedStyle(e);return r.width>0&&r.height>0&&s.visibility!='hidden'&&s.display!='none'};
 const sel='a[href],button,input,select,textarea,[role=tab]';
 const inHdr=e=>e.closest('.d-hdr,nav.d-nav');
 const small=[],all=[...document.querySelectorAll(sel)].filter(vis);
 for(const e of all){ if(!inHdr(e))continue; const r=e.getBoundingClientRect(); if(r.width<44||r.height<44) small.push((e.className||e.tagName)+' '+Math.round(r.width)+'x'+Math.round(r.height)); }
 const h=document.querySelector('.d-hdr'), q=c=>{const n=h&&h.querySelector(c);return n&&!n.hidden?n.textContent.trim():''};
 return {hdrs:document.querySelectorAll('.d-hdr').length,h1:[...document.querySelectorAll('h1')].filter(vis).map(x=>x.textContent.trim()),
  title:q('.d-hdr-title'),hero:q('.d-hdr-hero'),cls:q('.d-hdr-class'),plan:q('.d-hdr-plan'),state:q('.d-hdr-word'),
  hdrBox:h?Math.round(h.getBoundingClientRect().height):0,small,otherSmall:all.filter(e=>!inHdr(e)).filter(e=>{const r=e.getBoundingClientRect();return r.width<44||r.height<44}).length,
  hscroll:document.documentElement.scrollWidth>innerWidth+1,navs:document.querySelectorAll('nav[aria-label]').length,
  tabFirst:null}}"""
bad = []
uiwait.wait_ready(base)
with sync_playwright() as p:
    b = p.chromium.launch()
    for w, hgt in ((390, 844), (1280, 800)):
        ctx = b.new_context(viewport={"width": w, "height": hgt})
        ctx.route("**/api/hero", lambda r: r.fulfill(status=200, content_type="application/json", body=json.dumps(HERO)))
        for name, path in PAGES:
            pg = ctx.new_page()
            uiwait.go(pg, base + path)
            r = pg.evaluate(JS)
            # keyboard: the skip link is the first stop in the document order (nothing before it can take the focus)
            r["firstStop"] = pg.evaluate("""()=>{const f=[...document.querySelectorAll('a[href],button,input,select,textarea,[tabindex]')].filter(e=>e.tabIndex>=0&&!e.closest('[hidden]'));return f.length?f[0].className:''}""")
            tag = f"{name}-{w}"
            errs = []
            if r["hdrs"] != 1: errs.append(f"{r['hdrs']} headers")
            if len(r["h1"]) != 1: errs.append(f"h1 count {r['h1']}")
            for k in ("title", "hero", "plan", "state"):
                if not r[k]: errs.append("empty " + k)
            if r["small"]: errs.append("controls under 44 px in the header: " + "; ".join(r["small"]))
            if r["hscroll"]: errs.append("scrolls sideways")
            if "d-hdr-skip" not in (r["firstStop"] or ""): errs.append("first Tab stop is " + str(r["firstStop"]))
            print(("FAIL " if errs else "ok   ") + tag, json.dumps({k: r[k] for k in ("title", "hero", "cls", "plan", "state", "hdrBox", "otherSmall")}), errs or "")
            bad += [tag + ": " + e for e in errs]
            if out: pg.screenshot(path=f"{out}/{tag}.png")
            pg.close()
        ctx.close()
    b.close()
sys.exit(1 if bad else 0)
