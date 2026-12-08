#!/usr/bin/env python3
"""Headless render check of the Fighting page (card uifighting, build pages redesign card 6).

usage: python3 -I tools/uishots/fightcheck.py BASE_URL [OUT_DIR]
BASE_URL is a running `uishots serve` (loopback fixtures only); the Sorceress and the Paladin come from the page's own fixture mode (lo=sorceress,
lo=paladin), so one run covers both. At 390 and 1280 px it opens the page and asserts: the shared header (one .d-hdr, one h1), the Fighting
sub-tab is current, the plan band with its plan name and one of the five state words, the plain summary ("Your Sorceress fights with ..."),
Advanced collapsed by default (the page stays under 1400 px at 390 px while it is), no Survival dial, presets or sliders anywhere, no question
text, no developer words, no control under 44x44 px (collapsed, and again with Advanced opened), no sideways scroll. A third pass opens the
Advisor notes of a fixture whose Apply is locked and asserts the lock says how it is earned or its price against the gold balance (and never the
word tally). With OUT_DIR it writes one PNG per page and width (pictures stay out of the repo). Exit 1 when a check fails."""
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
 const small=q('a[href],button,input,select,textarea,summary,[role=tab],[role=button],[role=switch],[tabindex="0"]').filter(vis).filter(e=>!e.classList.contains('lo-slot')).filter(e=>{const r=e.getBoundingClientRect();return r.width<43.5||r.height<43.5})
   .map(e=>(e.className||e.tagName)+' '+Math.round(e.getBoundingClientRect().width)+'x'+Math.round(e.getBoundingClientRect().height));
 const main=document.getElementById('lo'), band=main.querySelector('.pb'), adv=document.getElementById('loadvanced');
 const txt=[...main.querySelectorAll('*')].filter(vis).map(e=>[...e.childNodes].filter(n=>n.nodeType===3).map(n=>n.textContent).join(' ')).join(' ');
 return {hdrs:q('.d-hdr').length,h1:q('h1').filter(vis).length,sub:(q('.d-subtab[aria-current]')[0]||{}).textContent,tabs:q('.d-subtab').map(e=>e.textContent),
  bandOn:!!band&&vis(band),plan:band&&(band.querySelector('.pb-plan')||{}).textContent,word:band&&(band.querySelector('.pb-word')||{}).textContent,
  summary:q('#losummary .lo-line').map(e=>e.textContent),advOpen:!!adv&&adv.open,advVis:!!adv&&vis(adv),
  dial:q('#lodial,#losliders,#losvsave,.lo-dial,.lo-slider,input[type=range]').length,survH:q('h2,h3').filter(e=>/survival/i.test(e.textContent)).length,
  lock:(document.getElementById('loadvlock')||{}).textContent||'',lockVis:!!document.getElementById('loadvlock')&&vis(document.getElementById('loadvlock')),
  height:document.documentElement.scrollHeight,small,text:txt,q:(txt.match(/\\?/g)||[]).length,hscroll:document.documentElement.scrollWidth>innerWidth+1}}"""
JARGON = re.compile(r"backend|knob|tuning|tally|survival|boldness|\bnull\b|undefined|experimental|[a-z]+[-_][a-z]+\d{2}", re.I)
WORDS = {"On plan", "Held point", "Paused", "Blocked", "Off plan"}
CASES = [("sorceress", "Sorceress", "lo=sorceress"), ("paladin", "Paladin", "lo=paladin")]
bad = []
uiwait.wait_ready(base)
with sync_playwright() as p:
    b = p.chromium.launch()
    for w, hgt in ((390, 844), (1280, 800)):
        for name, cls, q in CASES + [("locked", "Sorceress", "lo=panelssorc&advanced=1")]:
            ctx = b.new_context(viewport={"width": w, "height": hgt})
            pg = ctx.new_page()
            uiwait.go(pg, base + f"watch/loadout?theme=dark&plan=1&{q}")
            pg.wait_for_selector(".pb .pb-state", timeout=8000)
            pg.wait_for_selector("#losummary .lo-line", timeout=8000)
            uiwait.settle(pg)
            r = pg.evaluate(JS)
            e = []
            if r["hdrs"] != 1: e.append(f"{r['hdrs']} headers")
            if r["h1"] != 1: e.append(f"{r['h1']} h1")
            if r["tabs"] != ["Plan", "Tree", "Fighting"]: e.append("sub-tabs " + str(r["tabs"]))
            if r["sub"] != "Fighting": e.append("current sub-tab is " + str(r["sub"]))
            if not r["bandOn"]: e.append("no plan band")
            if r["word"] not in WORDS: e.append("state word " + str(r["word"]))
            if not r["plan"]: e.append("band has no plan name")
            if r["dial"] or r["survH"]: e.append("a Survival dial, slider or heading is on the page")
            if name != "locked":
                first = r["summary"][0] if r["summary"] else ""
                if not re.match(rf"Your {cls} fights with .+\.$", first): e.append("summary starts: " + first)
                if len(r["summary"]) < 2: e.append("summary has one line")
                # card fightmerc: a merc line and a gear line, each a read value or "not read yet", never an empty word
                ml = [x for x in r["summary"] if x.startswith("Mercenary: ")]
                gl = [x for x in r["summary"] if x.startswith("Gear: ")]
                if len(ml) != 1 or len(gl) != 1: e.append(f"summary needs one Mercenary and one Gear line, has {len(ml)} and {len(gl)}")
                elif name == "sorceress" and not (re.match(r"Mercenary: .+, level \d+, alive\.$", ml[0]) and re.match(r"Gear: .+ \(weapon\), .+ \(armor\), gear tier (\d|normal|exceptional|elite)\.$", gl[0])): e.append("merc/gear lines: " + ml[0] + " / " + gl[0])
                elif name == "paladin" and gl[0] != "Gear: not read yet.": e.append("paladin gear line should say not read yet: " + gl[0])
                if r["advOpen"] or not r["advVis"]: e.append("Advanced is not collapsed by default")
                if w == 390 and r["height"] > 1400: e.append(f"page is {r['height']} px tall at 390 px with Advanced collapsed")
                if r["small"]: e.append("controls under 44 px (collapsed): " + "; ".join(r["small"]))
                m = JARGON.search(r["text"])
                if m: e.append("developer text: " + m.group(0))
                if r["q"]: e.append(f"{r['q']} question marks in the page text")
                # the same page with Advanced open: the whole editor meets the 44 px rule and has no developer words
                if out: pg.screenshot(path=f"{out}/fighting-{name}-{w}.png", full_page=True)
                pg.evaluate("document.getElementById('loadvanced').open=true")
                pg.wait_for_timeout(300)
                r2 = pg.evaluate(JS)
                if r2["small"]: e.append("controls under 44 px (Advanced open): " + "; ".join(r2["small"]))
                m = JARGON.search(r2["text"])
                if m: e.append("developer text (Advanced open): " + m.group(0))
                if r2["hscroll"]: e.append("scrolls sideways with Advanced open")
            else:
                if not r["advOpen"]: e.append("advanced=1 did not open Advanced")
                if not r["lockVis"]: e.append("the locked Apply says nothing")
                elif not re.search(r"\d[\d,]* gold", r["lock"]) or "tally" in r["lock"].lower(): e.append("locked Apply has no price and balance: " + r["lock"])
                if r["small"]: e.append("controls under 44 px: " + "; ".join(r["small"]))
            if r["hscroll"]: e.append("scrolls sideways")
            print(("FAIL " if e else "ok   ") + f"fighting-{name}-{w}", e or "")
            bad += [f"{name} {w}: {x}" for x in e]
            if out: pg.screenshot(path=f"{out}/fighting-{name}{'-open' if name != 'locked' else ''}-{w}.png", full_page=True)
            ctx.close()
    b.close()
sys.exit(1 if bad else 0)
