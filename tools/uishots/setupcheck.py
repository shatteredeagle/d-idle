#!/usr/bin/env python3
"""Headless render check of the Setup page (card uisetup).

usage: python3 -I tools/uishots/setupcheck.py BASE_URL [OUT_DIR]
BASE_URL is a running `uishots serve` (loopback fixtures only). At 390 and 1280 px it opens /watch/characters with an empty hero
list (the first run opens Setup by itself) and walks all five steps with the KEYBOARD only (Tab, Space, Enter, typing), checking on
every step: the shared header is there once, no control under 44x44 px (a radio counts by its label), no question text, the page
does not scroll sideways, the step's Next/Start button is reachable by Tab, and Start is never pressed. The plan list and the game check are stubbed
GET /api/plans?class=... and GET /api/setup/gamecheck (the fixture viewer has no bot). With OUT_DIR it writes one PNG per step and width. Exit 1 when a check fails."""
import json, sys
from playwright.sync_api import sync_playwright

base = sys.argv[1].rstrip('/') + '/'
out = sys.argv[2] if len(sys.argv) > 2 else None
PLANS = {"schema": "watch.setup.plans/1", "class": "paladin", "plans": [
    {"id": "paladin-normal30-v2", "name": "Paladin Hammerdin", "class": "paladin", "identity": "The magic-hammer Paladin.",
     "playStyle": "Fights up close with hammers that circle the hero.", "proof": ""},
    {"id": "paladin_zeal", "name": "Paladin Zealot", "class": "paladin", "identity": "Fights up close.",
     "playStyle": "Fights in melee and keeps swinging.", "proof": "Measured on played heroes."}]}
GAMECHECK = {"schema": "watch.setup.gamecheck/1", "installed": True, "ready": True, "found": True, "version": "1.14d", "verdict": "ok",
             "summary": "The game files are in place.", "fix": "", "problems": []}
JS = """()=>{
 const vis=e=>{const r=e.getBoundingClientRect(),s=getComputedStyle(e);return r.width>0&&r.height>0&&s.visibility!='hidden'&&s.display!='none'};
 const root=document.getElementById('cs-setup');
 const hit=e=>{const t=e.type==='radio'?(e.closest('label')||e):e;return t.getBoundingClientRect()};
 const ctl=[...root.querySelectorAll('a[href],button,input,select,textarea')].filter(e=>vis(e.type==='radio'?(e.closest('label')||e):e));
 const small=ctl.filter(e=>{const r=hit(e);return r.width<44||r.height<44}).map(e=>(e.dataset.key||e.className||e.tagName)+' '+Math.round(hit(e).width)+'x'+Math.round(hit(e).height));
 const text=[...root.querySelectorAll('*')].filter(vis).map(e=>[...e.childNodes].filter(n=>n.nodeType===3).map(n=>n.textContent).join(' ')).join(' ');
 return {step:root.dataset.step,hidden:root.hidden,hdrs:document.querySelectorAll('.d-hdr').length,small,question:/\\?/.test(text),
  hscroll:document.documentElement.scrollWidth>innerWidth+1,head:(document.getElementById('cs-setup-h')||{}).textContent,n:ctl.length}}"""
bad = []

def tab_to(pg, key, limit=30):
    for _ in range(limit):
        if pg.evaluate("document.activeElement&&document.activeElement.dataset&&document.activeElement.dataset.key") == key:
            return True
        pg.keyboard.press("Tab")
    return False

with sync_playwright() as p:
    b = p.chromium.launch()
    for w, hgt in ((390, 844), (1280, 800)):
        ctx = b.new_context(viewport={"width": w, "height": hgt})
        ctx.route("**/api/plans*", lambda r: r.fulfill(status=200, content_type="application/json", body=json.dumps(PLANS)))
        ctx.route("**/api/setup/gamecheck", lambda r: r.fulfill(status=200, content_type="application/json", body=json.dumps(GAMECHECK)))
        pg = ctx.new_page()
        pg.goto(base + "watch/characters?theme=dark&chars=empty", wait_until="load")
        pg.wait_for_selector("#cs-setup:not([hidden])", timeout=8000)
        seen = []
        for i in range(5):
            pg.wait_for_timeout(400)
            r = pg.evaluate(JS)
            errs = []
            if r["step"] != ["game", "name", "class", "plan", "mode"][i]: errs.append("step is " + str(r["step"]))
            if r["hdrs"] != 1: errs.append(f"{r['hdrs']} headers")
            if r["small"]: errs.append("controls under 44 px: " + "; ".join(r["small"]))
            if r["question"]: errs.append("question text on the page")
            if r["hscroll"]: errs.append("scrolls sideways")
            last = i == 4
            # keyboard: do this step's work, then reach Next (or Start) by Tab only
            if r["step"] == "name":
                pg.keyboard.type("Newb")
            elif r["step"] in ("class", "plan"):
                pg.keyboard.press("Tab")
                if r["step"] == "class":  # Paladin, by the arrow keys of the radio group
                    for _ in range(pg.evaluate("[...document.querySelectorAll('#cs-setup input[name=cs-class]')].findIndex(x=>x.value==='paladin')")):
                        pg.keyboard.press("ArrowDown")
                else:
                    pg.keyboard.press("Space")
                    if pg.evaluate("document.querySelectorAll('#cs-setup input[name=cs-plan]').length") < 3: errs.append("the Paladin plan cards did not show")
            if not tab_to(pg, "setup-next"): errs.append("Next is not reachable by Tab")
            if not pg.evaluate("!document.querySelector('[data-key=setup-next]').disabled"): errs.append("Next is off after the step's work")
            tag = f"setup-{r['step']}-{w}"
            print(("FAIL " if errs else "ok   ") + tag, json.dumps({"head": r["head"], "controls": r["n"]}), errs or "")
            bad += [tag + ": " + e for e in errs]
            if out: pg.screenshot(path=f"{out}/{tag}.png")
            if not last:
                pg.keyboard.press("Enter")
        ctx.close()
    b.close()
sys.exit(1 if bad else 0)
