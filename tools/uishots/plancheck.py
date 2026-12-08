#!/usr/bin/env python3
"""Headless render check of the Plan page (card uiplanpage, build pages redesign card 4).

usage: python3 -I tools/uishots/plancheck.py BASE_URL [OUT_DIR]
BASE_URL is a running `uishots serve -class sorceress|paladin` (loopback fixtures only); run it once per class. At 390 and 1280 px it opens
the page for three heroes (no plan, the plan with Auto-spend on, the plan with Auto-spend off) and asserts: the shared header (one .d-hdr, one h1),
the Plan sub-tab is current, the plan band with its plan name, one of the five state words and a level meter, the road with exactly one marked
next point (a plan hero), exactly one Auto-spend switch and no "autopilot" word, plus buttons only while the player spends by hand, the plan
list with Choose buttons and the community orders folded and nothing preselected (no plan hero), "Waiting on you" only while Auto-spend is off,
no control under 44x44 px, no developer words, no question text (no '?'), no sideways scroll. With OUT_DIR it writes one PNG per page and width
(pictures stay out of the repo). Exit 1 when a check fails."""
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
 const main=document.getElementById('pt'), band=main.querySelector('.pb');
 const txt=[...main.querySelectorAll('*')].filter(vis).map(e=>[...e.childNodes].filter(n=>n.nodeType===3).map(n=>n.textContent).join(' ')).join(' ');
 const com=main.querySelector('.pl-community');
 return {hdrs:q('.d-hdr').length,h1:q('h1').filter(vis).length,sub:(q('.d-subtab[aria-current]')[0]||{}).textContent,
  tabs:q('.d-subtab').map(e=>e.textContent),
  bandOn:!!band&&vis(band),plan:band&&(band.querySelector('.pb-plan')||{}).textContent,word:band&&(band.querySelector('.pb-word')||{}).textContent,
  meter:!!(band&&band.querySelector('.d-meter')),next:band&&(band.querySelector('.pb-next')||{}).textContent,
  rows:q('.pr-row[data-kind=row]',main).length,marked:q('.pr-row[data-next="1"]',main).length,
  switches:q('[role=switch]',main).length,plus:q('.pa-plus',main).filter(vis).length,
  held:(q('#held')[0]&&!q('#held')[0].hidden)?q('#t-held')[0].textContent:'',
  why:((main.querySelector('.pl-why')||{}).textContent)||'',open:q('.pl-item[data-group=vetted] .pl-choose',main).filter(e=>!e.disabled).length,
  plans:q('.pl-item[data-group=vetted]',main).length,choose:q('.pl-item[data-group=vetted] .pl-choose',main).filter(vis).length,
  comFolded:!!com&&!com.open,comN:q('.pl-item[data-group=community]',main).length,
  preselected:q('.pl-item[data-current="1"]',main).length,
  small,text:txt,q:(txt.match(/\\?/g)||[]).length,hscroll:document.documentElement.scrollWidth>innerWidth+1}}"""
JARGON = re.compile(r"backend|knob|tuning|locked to|not built|fixture|autopilot|variant|table id|[a-z]+[-_][a-z]+\d{2}|endgame\d|\bstars?\b|\bpros\b|\bcons\b|\bnull\b|undefined|\btally\b", re.I)
WORDS = {"On plan", "Held point", "Paused", "Blocked", "Off plan"}
PAGES = [("none", "watch/points?theme=dark"), ("plan", "watch/points?theme=dark&plan=1"), ("paused", "watch/points?theme=dark&plan=paused"),
         ("switch", "watch/points?theme=dark&plan=switch"), ("switchgold", "watch/points?theme=dark&plan=switchgold"),
         ("default", "watch/points?theme=dark&plan=default")]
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
            pg.wait_for_selector(".pl-item", timeout=8000)
            uiwait.settle(pg)
            r = pg.evaluate(JS)
            e = []
            if r["hdrs"] != 1: e.append(f"{r['hdrs']} headers")
            if r["h1"] != 1: e.append(f"{r['h1']} h1")
            if r["tabs"] != ["Plan", "Tree", "Fighting"]: e.append("sub-tabs " + str(r["tabs"]))
            if r["sub"] != "Plan": e.append("current sub-tab is " + str(r["sub"]))
            if not r["bandOn"]: e.append("no plan band")
            if r["word"] not in WORDS: e.append("state word " + str(r["word"]))
            if not r["plan"]: e.append("band has no plan name")
            if r["switches"] != 1: e.append(f"{r['switches']} Auto-spend switches")
            if r["plans"] < 1: e.append("plan list is empty")
            if not r["comFolded"] or r["comN"] < 1: e.append("community orders are not a folded group")
            if name == "none":
                if r["word"] != "Off plan": e.append("no plan should read Off plan, got " + str(r["word"]))
                if r["preselected"]: e.append("a plan is preselected")
                if r["choose"] != r["plans"]: e.append(f"{r['choose']} Choose buttons for {r['plans']} plans")
            else:
                if r["rows"] < 1 or r["marked"] != 1: e.append(f"road has {r['rows']} steps, {r['marked']} marked next")
                if not r["meter"]: e.append("no level meter")
                if not r["next"]: e.append("band has no next point")
                if r["preselected"] != 1: e.append("the current plan is not marked")
            if name == "plan" or name == "switch" or name == "switchgold":
                if r["word"] != "On plan": e.append("Auto-spend on should read On plan, got " + str(r["word"]))
                if r["plus"]: e.append("plus buttons while Auto-spend is on")
                if r["held"] == "Waiting on you" or re.search(r"waiting for you", r["text"], re.I): e.append("waiting wording while Auto-spend is on")
            # the player's plan switch (card planrespecgo): closed with its reason, or open and the confirm sheet says what is spent
            if name in ("plan", "paused"):
                if r["open"]: e.append(f"{r['open']} Choose buttons open while a plan is locked and no respec is possible")
                if name == "plan" and "not available yet" not in r["why"]: e.append("no reason why Choose is closed: " + r["why"])
            if name in ("switch", "switchgold"):
                if r["open"] != r["plans"] - 1: e.append(f"{r['open']} open Choose buttons for {r['plans']} plans")
                if r["why"]: e.append("a reason is shown although the switch is open: " + r["why"])
                want = "This spends your free respec at Akara." if name == "switch" else "This costs 2400 gold from your stash."
                btn = pg.query_selector(".pl-item[data-group=vetted]:not([data-current]) .pl-choose:not([disabled])")
                if btn:
                    btn.click()
                    try:
                        pg.wait_for_selector("[role=dialog]:visible", timeout=8000)
                        txt = pg.inner_text("[role=dialog]:visible")
                        if want not in txt: e.append("confirm sheet lacks '" + want + "': " + txt[:200])
                        if "Switch plan" not in txt: e.append("confirm sheet has no Switch plan button")
                        if name == "switch" and "gold" in txt: e.append("free switch sheet mentions gold")
                        if out: pg.screenshot(path=f"{out}/plan-{name}-sheet-{w}.png")
                    except Exception as ex:
                        e.append("no confirm sheet: " + str(ex)[:80])
            if name == "default":
                if "Using the default plan: change anytime" not in r["text"]: e.append("no default-plan line: " + r["text"][:160])
                if r["open"] < 1 or r["why"]: e.append(f"choosing must be open and free: {r['open']} open, why '{r['why']}'")
            if name == "paused":
                if r["word"] != "Paused": e.append("Auto-spend off should read Paused, got " + str(r["word"]))
                if r["held"] != "Waiting on you": e.append("no Waiting on you while Auto-spend is off")
            if r["q"]: e.append(f"{r['q']} question marks in the page text")
            m = JARGON.search(r["text"])
            if m: e.append("developer text: " + m.group(0))
            if r["small"]: e.append("controls under 44 px: " + "; ".join(r["small"]))
            if r["hscroll"]: e.append("scrolls sideways")
            print(("FAIL " if e else "ok   ") + f"plan-{name}-{w}", e or "")
            bad += [f"{name} {w}: {x}" for x in e]
            if out: pg.screenshot(path=f"{out}/plan-{name}-{w}.png", full_page=True)
            ctx.close()
    b.close()
sys.exit(1 if bad else 0)
