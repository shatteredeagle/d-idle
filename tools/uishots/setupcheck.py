#!/usr/bin/env python3
"""Headless render check of the Setup page (cards uisetup and uisetupplan).

usage: python3 -I tools/uishots/setupcheck.py BASE_URL [OUT_DIR]
BASE_URL is a running `uishots serve` (loopback fixtures only). At 390 and 1280 px, for the Sorceress and the Paladin, it opens
/watch/characters with an empty hero list (the first run opens Setup by itself) and walks all six steps with the KEYBOARD only (Tab,
Space, arrows, Enter, typing), checking on every step: the shared header is there once, no control under 44x44 px (a radio or checkbox counts by
its label), no question text, the page does not scroll sideways, the step's Next/Start button is reachable by Tab, and Start is never
pressed. The plan list and the game check come from the fixture viewer (the real /api/plans handler over the real catalogue, and
GET /api/setup/gamecheck).
On the plan step: exactly one radio is checked and it is the first vetted plan (the default, marked Suggested once), "No plan" is the
last radio and not checked, the community group is folded with nothing checked in it (and its controls are 44 px or more once opened),
every card shows three "You will see" lines and a name that is not repeated or prefixed with the class, Tab lands on the default and the
arrow keys move the pick and back, and no developer word, question or "Not measured" line is on the page.
With OUT_DIR it writes one PNG per step, class and width. Exit 1 when a check fails."""
import json, sys
import os
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import uiwait
from playwright.sync_api import sync_playwright

base = sys.argv[1].rstrip('/') + '/'
out = sys.argv[2] if len(sys.argv) > 2 else None
JARGON = r"\b(clvl|tables?|variants?|auto-?spend|backend|json|api|adr|stars?|rating|pros|cons|undefined|null|NaN)\b|_|Not measured on a played hero"
JS = """()=>{
 const vis=e=>{const r=e.getBoundingClientRect(),s=getComputedStyle(e);return r.width>0&&r.height>0&&s.visibility!='hidden'&&s.display!='none'};
 const root=document.getElementById('cs-setup');
 const hit=e=>{const t=(e.type==='radio'||e.type==='checkbox')?(e.closest('label')||e):e;return t.getBoundingClientRect()};
 const ctl=[...root.querySelectorAll('a[href],button,input,select,textarea,summary')].filter(e=>vis((e.type==='radio'||e.type==='checkbox')?(e.closest('label')||e):e));
 const small=ctl.filter(e=>{const r=hit(e);return r.width<44||r.height<44}).map(e=>(e.dataset.key||e.className||e.tagName)+' '+Math.round(hit(e).width)+'x'+Math.round(hit(e).height));
 const text=[...root.querySelectorAll('*')].filter(vis).map(e=>[...e.childNodes].filter(n=>n.nodeType===3).map(n=>n.textContent).join(' ')).join(' ');
 return {step:root.dataset.step,hidden:root.hidden,hdrs:document.querySelectorAll('.d-hdr').length,small,question:/\\?/.test(text),
  hscroll:document.documentElement.scrollWidth>innerWidth+1,head:(document.getElementById('cs-setup-h')||{}).textContent,n:ctl.length}}"""
PLANJS = """()=>{
 const vis=e=>{const r=e.getBoundingClientRect();return r.width>0&&r.height>0};
 const root=document.getElementById('cs-setup');
 const rs=[...root.querySelectorAll('input[name=cs-plan]')];
 const comm=root.querySelector('details.cs-comm');
 const first=rs.find(r=>!(comm&&comm.contains(r))&&r.value!=='');
 const cards=[...root.querySelectorAll('label.cs-plan')];
 return {n:rs.length,checked:rs.filter(r=>r.checked).map(r=>r.value),first:first?first.value:null,last:rs.length?rs[rs.length-1].value:null,
  lastChecked:rs.length?rs[rs.length-1].checked:null,comm:!!comm,commOpen:comm?comm.open:null,commChecked:comm?[...comm.querySelectorAll('input')].filter(r=>r.checked).length:0,
  commN:comm?comm.querySelectorAll('input').length:0,
  see:cards.map(c=>c.querySelectorAll('.cs-see li').length),names:cards.map(c=>c.querySelector('.cs-opt-name').textContent),
  hdef:root.querySelectorAll('.cs-chip-def').length,
  jarg:new RegExp(%s,"i").test([...root.querySelectorAll('*')].filter(vis).map(e=>[...e.childNodes].filter(n=>n.nodeType===3).map(n=>n.textContent).join(' ')).join(' ')),
  named:rs.every(r=>r.getAttribute('aria-labelledby')||!r.closest('.cs-plan'))}}""" % json.dumps(JARGON)
UPDJS = """()=>{
 const root=document.getElementById('cs-setup');
 const sw=[...root.querySelectorAll('input[data-key=setup-update-auto]')];
 const t=root.innerText;
 return {n:sw.length,checked:sw.length?sw[0].checked:null,check:root.querySelectorAll('[data-key=setup-update-check]').length,
  words:/GitHub/.test(t)&&/internet address/.test(t)&&/version/.test(t)&&/off unless you turn it on/i.test(t)&&/skip this step it stays off/.test(t),
  jarg:new RegExp(%s,"i").test(t)}}""" % json.dumps(JARGON)
bad = []

def tab_to(pg, key, limit=40):
    for _ in range(limit):
        if pg.evaluate("document.activeElement&&document.activeElement.dataset&&document.activeElement.dataset.key") == key:
            return True
        pg.keyboard.press("Tab")
    return False

uiwait.wait_ready(base)
with sync_playwright() as p:
    b = p.chromium.launch()
    for cls in ("sorceress", "paladin"):
        for w, hgt in ((390, 844), (1280, 800)):
            ctx = b.new_context(viewport={"width": w, "height": hgt})
            pg = ctx.new_page()
            uiwait.go(pg, base + "watch/characters?theme=dark&chars=empty")
            pg.wait_for_selector("#cs-setup:not([hidden])", timeout=8000)
            for i in range(6):
                pg.wait_for_timeout(400)
                r = pg.evaluate(JS)
                errs = []
                if r["step"] != ["game", "name", "class", "plan", "updates", "mode"][i]: errs.append("step is " + str(r["step"]))
                if r["hdrs"] != 1: errs.append(f"{r['hdrs']} headers")
                if r["small"]: errs.append("controls under 44 px: " + "; ".join(r["small"]))
                if r["question"]: errs.append("question text on the page")
                if r["hscroll"]: errs.append("scrolls sideways")
                last = i == 5
                info = {"head": r["head"], "controls": r["n"]}
                tag = f"setup-{r['step']}-{cls}-{w}"
                # keyboard: do this step's work, then reach Next (or Start) by Tab only
                if r["step"] == "name":
                    pg.keyboard.type("Newb")
                elif r["step"] == "class":
                    pg.keyboard.press("Tab")
                    for _ in range(pg.evaluate("[...document.querySelectorAll('#cs-setup input[name=cs-class]')].findIndex(x=>x.value===%s)" % json.dumps(cls))):
                        pg.keyboard.press("ArrowDown")
                elif r["step"] == "plan":
                    q = pg.evaluate(PLANJS)
                    info.update({"plans": q["names"], "checked": q["checked"], "community": q["commN"]})
                    if q["n"] < 3: errs.append("the plan cards did not show")
                    if not q["first"] or q["checked"] != [q["first"]]: errs.append(f"the default is not the only checked radio: {q['checked']} vs first {q['first']}")
                    if q["last"] != "" or q["lastChecked"]: errs.append("No plan is not last and unchecked")
                    if q["hdef"] != 1: errs.append(f"{q['hdef']} cards are marked Suggested")
                    if not q["see"] or any(x != 3 for x in q["see"]): errs.append(f"every plan card needs three You will see lines: {q['see']}")
                    if not q["comm"] or q["commOpen"] or q["commChecked"] or q["commN"] < 2: errs.append("the community group is not folded, empty of picks and listed")
                    if len(set(q["names"])) != len(q["names"]): errs.append("two plan cards share a name")
                    if any(cls in n.lower() for n in q["names"]): errs.append("the class name is repeated in a plan title")
                    if q["jarg"]: errs.append("developer word, question or Not measured line on the plan step")
                    if not q["named"]: errs.append("a plan radio has no aria-labelledby")
                    if out: pg.screenshot(path=f"{out}/{tag}.png", full_page=True)
                    # keyboard: Tab lands on the preselected radio, arrows move the pick, then back to the default
                    pg.keyboard.press("Tab")
                    if pg.evaluate("document.activeElement.value") != q["first"]: errs.append("Tab does not land on the default plan")
                    pg.keyboard.press("ArrowDown"); pg.keyboard.press("ArrowUp")
                    if pg.evaluate(PLANJS)["checked"] != [q["first"]]: errs.append("arrow keys did not return to the default")
                    # the community group opened: its controls are 44 px or more and the pick is unchanged; folded again after
                    pg.click("details.cs-comm summary")
                    pg.wait_for_timeout(150)
                    r2 = pg.evaluate(JS)
                    if r2["small"]: errs.append("controls under 44 px with the community group open: " + "; ".join(r2["small"]))
                    if r2["hscroll"]: errs.append("scrolls sideways with the community group open")
                    q2 = pg.evaluate(PLANJS)
                    if q2["checked"] != [q["first"]] or q2["jarg"]: errs.append("opening the community group changed the pick or showed a developer word")
                    if out: pg.screenshot(path=f"{out}/{tag}-community.png", full_page=True)
                    pg.click("details.cs-comm summary")
                elif r["step"] == "updates":
                    u = pg.evaluate(UPDJS)
                    info.update({"switch": u["checked"]})
                    if u["n"] != 1 or u["checked"]: errs.append(f"the update switch must exist once and start off: {u}")
                    if not u["words"]: errs.append("the step does not say GitHub sees the address and version, off by default, skip keeps it off")
                    if u["jarg"]: errs.append("developer word or question on the updates step")
                    if u["check"] != 1: errs.append("no Check now button")
                    if out: pg.screenshot(path=f"{out}/{tag}.png", full_page=True)
                    # keyboard: Tab reaches the switch, Space turns it on, Space again turns it off (the server keeps it: one source with Settings)
                    if not tab_to(pg, "setup-update-auto"): errs.append("the switch is not reachable by Tab")
                    pg.keyboard.press("Space"); pg.wait_for_timeout(400)
                    if not pg.evaluate(UPDJS)["checked"]: errs.append("Space did not turn the switch on")
                    pg.keyboard.press("Space"); pg.wait_for_timeout(400)
                    if pg.evaluate(UPDJS)["checked"]: errs.append("Space did not turn the switch off again")
                if not tab_to(pg, "setup-next"): errs.append("Next is not reachable by Tab")
                if not pg.evaluate("!document.querySelector('[data-key=setup-next]').disabled"): errs.append("Next is off after the step's work")
                print(("FAIL " if errs else "ok   ") + tag, json.dumps(info), errs or "")
                bad += [tag + ": " + e for e in errs]
                if out and r["step"] != "plan": pg.screenshot(path=f"{out}/{tag}.png")
                if not last:
                    pg.keyboard.press("Enter")
            ctx.close()
    b.close()
sys.exit(1 if bad else 0)
