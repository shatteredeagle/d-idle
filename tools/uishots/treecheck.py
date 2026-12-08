#!/usr/bin/env python3
"""Headless render check of the Tree tab (card uitreeplan, build pages redesign card 5).

usage: python3 -I tools/uishots/treecheck.py BASE_URL [OUT_DIR]
BASE_URL is a running `uishots serve -class sorceress|paladin` (loopback fixtures only); run it once per class. At 390 and 1280 px it opens
the Tree tab for three heroes (no plan, the plan with Auto-spend on, the plan with Auto-spend off) and asserts: the shared header (one .d-hdr,
one h1), the Tree sub-tab is current, the plan band (plan name, one of the five state words, level meter), with a plan: skills carry a mark
in words, the next point is highlighted on at least one tile and none is marked without a word, the plan's main tree comes first, "On my plan"
and "All" chips exist; without a plan: no marks and no plan chips; one plain line about who spends ("The bot spends" with Auto-spend on, "Auto-spend
is off" with it off); ONE tree visible at a time at 390 px (the tabs choose; three side by side at 1280 px), no control under 44x44 px, no
developer words, no question text (no '?'), no sideways scroll. With OUT_DIR it writes one PNG per page and width (pictures stay out of the
repo). Exit 1 when a check fails."""
import re, sys
import os
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import uiwait
from playwright.sync_api import sync_playwright

base = sys.argv[1].rstrip('/') + '/'
out = sys.argv[2] if len(sys.argv) > 2 else None
JS = """()=>{
 const vis=e=>{const r=e.getBoundingClientRect(),s=getComputedStyle(e);return r.width>0&&r.height>0&&s.visibility!='hidden'&&s.display!='none'};
 const q=(s,r=document)=>[...r.querySelectorAll(s)];
 const small=q('a[href],button,input,select,textarea,summary,[role=tab]').filter(vis).filter(e=>{const r=e.getBoundingClientRect();return r.width<44||r.height<44})
   .map(e=>(e.className||e.tagName)+' '+Math.round(e.getBoundingClientRect().width)+'x'+Math.round(e.getBoundingClientRect().height));
 const main=document.getElementById('sk'), band=main.querySelector('.pb');
 const txt=[...main.querySelectorAll('*')].filter(vis).map(e=>[...e.childNodes].filter(n=>n.nodeType===3).map(n=>n.textContent).join(' ')).join(' ');
 const cards=q('.sk-card',main), shown=cards.filter(vis);
 const tiles=q('.sk-tile',main), marked=tiles.filter(t=>t.dataset.plan&&t.dataset.plan!=='off');
 return {hdrs:q('.d-hdr').length,h1:q('h1').filter(vis).length,sub:(q('.d-subtab[aria-current]')[0]||{}).textContent,
  bandOn:!!band&&vis(band),plan:band&&(band.querySelector('.pb-plan')||{}).textContent,word:band&&(band.querySelector('.pb-word')||{}).textContent,
  meter:!!(band&&band.querySelector('.d-meter')),
  cards:cards.length,shown:shown.length,tabs:q('[role=tab]',main).filter(vis).length,
  mainFirst:cards.length?cards[0].dataset.main==='1':false,mains:cards.filter(c=>c.dataset.main==='1').length,
  marked:marked.length,unworded:marked.filter(t=>!t.querySelector('.sk-pm')).length,
  next:tiles.filter(t=>t.dataset.plan==='next'&&vis(t)).length,nextWord:tiles.filter(t=>t.dataset.plan==='next'&&vis(t)&&/Next/.test((t.querySelector('.sk-pm')||{}).textContent||'')).length,
  chips:q('#planbar .sk-chip',main).filter(vis).map(e=>e.firstChild.textContent),
  line:(document.getElementById('spendline')||{}).textContent,
  small,text:txt,q:(txt.match(/\\?/g)||[]).length,hscroll:document.documentElement.scrollWidth>innerWidth+1}}"""
JARGON = re.compile(r"backend|knob|tuning|locked to|not built|fixture|autopilot|variant|table id|[a-z]+[-_][a-z]+\d{2}|endgame\d|\bstars?\b|\bpros\b|\bcons\b|\bnull\b|undefined|\bNaN\b|skill\.id|data-", re.I)
WORDS = {"On plan", "Held point", "Paused", "Blocked", "Off plan"}
PAGES = [("none", "watch/skills?theme=dark"), ("plan", "watch/skills?theme=dark&plan=1"), ("paused", "watch/skills?theme=dark&plan=paused")]
bad = []
uiwait.wait_ready(base)
with sync_playwright() as p:
    b = p.chromium.launch()
    for w, hgt in ((390, 844), (1280, 800)):
        for name, path in PAGES:
            ctx = b.new_context(viewport={"width": w, "height": hgt})
            pg = ctx.new_page()
            uiwait.go(pg, base + path)
            pg.wait_for_selector(".pb .pb-state", timeout=8000)
            pg.wait_for_selector(".sk-card", timeout=8000)
            uiwait.settle(pg)
            r = pg.evaluate(JS)
            e = []
            if r["hdrs"] != 1: e.append(f"{r['hdrs']} headers")
            if r["h1"] != 1: e.append(f"{r['h1']} h1")
            if r["sub"] != "Tree": e.append("current sub-tab is " + str(r["sub"]))
            if not r["bandOn"]: e.append("no plan band")
            if r["word"] not in WORDS: e.append("state word " + str(r["word"]))
            if not r["plan"]: e.append("band has no plan name")
            if r["cards"] != 3: e.append(f"{r['cards']} trees")
            want = 1 if w < 900 else 3
            if r["shown"] != want: e.append(f"{r['shown']} trees visible, want {want}")
            if (r["tabs"] == 3) != (w < 900): e.append(f"{r['tabs']} tree tabs visible at {w} px")
            if r["unworded"]: e.append(f"{r['unworded']} plan marks without a word")
            if name == "none":
                if r["marked"] or r["chips"]: e.append("plan marks or plan chips without a plan")
                if r["mains"]: e.append("a main tree without a plan")
            else:
                if not r["meter"]: e.append("no level meter")
                if r["mains"] != 1 or not r["mainFirst"]: e.append("the plan's main tree is not first")
                if r["marked"] < 1: e.append("no skill carries a plan mark")
                if r["next"] < 1 or r["nextWord"] != r["next"]: e.append(f"next point: {r['next']} highlighted, {r['nextWord']} with the word Next")
                if r["chips"] != ["On my plan", "All"]: e.append("plan chips " + str(r["chips"]))
            if name == "plan":
                if r["word"] != "On plan": e.append("Auto-spend on should read On plan, got " + str(r["word"]))
                if not re.search(r"bot spends", r["line"] or ""): e.append("no 'the bot spends' line: " + str(r["line"]))
            if name == "paused":
                if r["word"] != "Paused": e.append("Auto-spend off should read Paused, got " + str(r["word"]))
                if not re.search(r"Auto-spend is off", r["line"] or ""): e.append("no 'Auto-spend is off' line: " + str(r["line"]))
            if r["q"]: e.append(f"{r['q']} question marks in the page text")
            m = JARGON.search(r["text"])
            if m: e.append("developer text: " + m.group(0))
            if r["small"]: e.append("controls under 44 px: " + "; ".join(r["small"]))
            if r["hscroll"]: e.append("scrolls sideways")
            print(("FAIL " if e else "ok   ") + f"tree-{name}-{w}", e or "")
            bad += [f"{name} {w}: {x}" for x in e]
            if out: pg.screenshot(path=f"{out}/tree-{name}-{w}.png", full_page=True)
            ctx.close()
    b.close()
sys.exit(1 if bad else 0)
