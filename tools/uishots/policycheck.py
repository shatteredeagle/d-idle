#!/usr/bin/env python3
"""Headless render check of the Policy page (card policycheck).

usage: python3 -I tools/uishots/policycheck.py BASE_URL [OUT_DIR]
BASE_URL is a running `uishots serve -class sorceress|paladin` (loopback fixtures only); the build is read from the plan card, so run it once
per build (tools/uishots/pagechecks.sh does both). At 390 and 1280 px it asserts: one shared header (.d-hdr) and one h1, no sideways scroll,
no visible control under 44x44 px, no question text, none of the jargon in DENY, the plan card shows the plan name and the play style (and the
proof line when the plan has one), the plan card carries the plan band (mounted from /api/hero/build) and an 'Open plan' link to the Plan tab, the locked options of the fixture each show an unlock price, the gold balance and an Unlock tap (off while the balance is short), and at 390 px the page is
no taller than MAX_H.
MAX_H: the height leaves out the lock lines the fixture adds (a real hero has few or none); the brief measured about 1,240 px, this fixture 1,320 px at 390 px (eight cards, the locked buttons still in); card uipolicyplan added the plan band and the Open plan row (about 230 px at 390 px, 1,547 px measured), so the bound is 1,600 px (about 3 percent spare), where it was 1,400 px (6 percent over 1,320 px); the bound still fails when a row, a preview or a card is added without anyone noticing. Raise it only with a reason.
With OUT_DIR it writes one full-page PNG per width. Exit 1 when a check fails."""
import re, sys
import os
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import uiwait
from playwright.sync_api import sync_playwright

base = sys.argv[1].rstrip('/') + '/'
out = sys.argv[2] if len(sys.argv) > 2 else None
MAX_H = 1400
# the audit's jargon list; the same strings as policyDeny in tools/uishots/policy_page_test.go (the Go test checks the template, this the render)
DENY = ["partly wired", "not wired", "(U)", "docs/", ".md", "user decision", "pickit", "t1.", "risk dial", "today's rule", "Knobs", "knob", "tally"]
JS = """()=>{
 const vis=e=>{const r=e.getBoundingClientRect(),s=getComputedStyle(e);return r.width>0&&r.height>0&&s.visibility!='hidden'&&s.display!='none'};
 const small=[...document.querySelectorAll('a[href],button,input,select,textarea,[role=tab]')].filter(vis).filter(e=>{const r=e.getBoundingClientRect();return r.width<44||r.height<44})
   .map(e=>(e.className||e.tagName)+' '+Math.round(e.getBoundingClientRect().width)+'x'+Math.round(e.getBoundingClientRect().height));
 const main=document.getElementById('policy'),plan=main.querySelector('.plan');
 return {hdrs:document.querySelectorAll('.d-hdr').length,h1:[...document.querySelectorAll('h1')].filter(vis).length,small,
  name:plan&&plan.querySelector('strong')?plan.querySelector('strong').textContent.trim():'',
  style:plan&&plan.querySelector('.d-hint')?plan.querySelector('.d-hint').textContent.trim():'',
  proof:[...main.querySelectorAll('section:first-of-type p.d-hint')].map(e=>e.textContent.trim()).filter(t=>/^Proof/.test(t)),
  proofAny:[...main.querySelectorAll('p')].some(e=>/^Proof/.test(e.textContent.trim())),
  locks:[...main.querySelectorAll('p.lock')].map(e=>({text:e.innerText,tap:!!e.querySelector('button[data-act=buy]')})),
  disabled:main.querySelectorAll('.seg button[disabled]').length,
  band:(()=>{const b=main.querySelector('#pband .pb');return b?{state:b.dataset.state,text:b.innerText}:null})(),
  open:[...main.querySelectorAll('a')].filter(a=>/^Open plan$/.test(a.textContent.trim())).map(a=>a.getAttribute('href')),
  buys:[...main.querySelectorAll('button[data-act=buy]')].map(b=>b.disabled),
  text:document.body.innerText,q:(main.innerText.match(/\\?/g)||[]).length,
  labels:[...document.querySelectorAll('[aria-label],[title],[placeholder]')].map(e=>(e.getAttribute('aria-label')||'')+' '+(e.getAttribute('title')||'')+' '+(e.getAttribute('placeholder')||'')).join(' '),
  height:document.documentElement.scrollHeight-[...main.querySelectorAll('p.lock')].reduce((a,e)=>a+e.getBoundingClientRect().height+16,0),hscroll:document.documentElement.scrollWidth>innerWidth+1}}"""
bad = []
uiwait.wait_ready(base)
with sync_playwright() as p:
    b = p.chromium.launch()
    for w, hgt in ((390, 844), (1280, 800)):
        pg = b.new_page(viewport={"width": w, "height": hgt})
        uiwait.go(pg, base + "watch/policy?theme=dark")
        r = pg.evaluate(JS)
        build = (r["name"].split() or ["?"])[0].lower()
        errs = []
        if r["hdrs"] != 1: errs.append(f"{r['hdrs']} headers")
        if r["h1"] != 1: errs.append(f"{r['h1']} h1")
        if r["hscroll"]: errs.append("scrolls sideways")
        if r["small"]: errs.append("controls under 44 px: " + "; ".join(r["small"][:6]))
        if r["q"]: errs.append(f"{r['q']} question marks in the page text")
        hits = [d for d in DENY if d.lower() in (r["text"] + " " + r["labels"]).lower()]
        if hits: errs.append("jargon on the page: " + ", ".join(hits))
        if len(r["name"].split()) < 2: errs.append("plan card has no plan name: " + repr(r["name"]))
        if not r["style"]: errs.append("plan card has no play style")
        if r["proofAny"] and not r["proof"]: errs.append("proof line is not on the plan card")
        if not r["band"]: errs.append("no plan band on the plan card")
        elif not r["band"]["text"].strip(): errs.append("plan band is empty")
        if r["open"] != ["/watch/points"]: errs.append("Open plan link missing or wrong: " + repr(r["open"]))
        if "To change the plan" not in r["text"]: errs.append("no pointer to the Plan tab for changing the plan")
        if "How much risk the hero takes" not in r["text"]: errs.append("Boldness has no plain explanation line")
        if not r["locks"]: errs.append("no locked option in the fixture (nothing to check)")
        for l in r["locks"]:
            if not re.search(r"\b\d+ points", l["text"]): errs.append("locked option without a price: " + l["text"].strip()[:60])
            if not re.search(r"You have \d+", l["text"]): errs.append("locked option without the balance: " + l["text"].strip()[:60])
            if not l["tap"]: errs.append("locked option without an Unlock tap")
        if True in r["buys"] and False not in r["buys"]: errs.append("every buy tap is off although the fixture balance covers one price")
        if r["disabled"] != len(r["locks"]): errs.append(f"{r['disabled']} disabled options but {len(r['locks'])} lock lines")
        if w == 390 and r["height"] > MAX_H: errs.append(f"page is {r['height']} px tall at 390 px without lock lines (bound {MAX_H})")
        tag = f"policy-{build}-{w}"
        print(("FAIL " if errs else "ok   ") + tag, f"h={round(r['height'])}", errs or "")
        bad += [f"{tag}: {e}" for e in errs]
        if out: pg.screenshot(path=f"{out}/{tag}.png", full_page=True)
        pg.close()
    b.close()
sys.exit(1 if bad else 0)
