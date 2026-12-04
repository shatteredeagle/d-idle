#!/usr/bin/env python3
"""Summarise N seedtwin runs: one row per run dir, decision signature, pairwise first divergence (journal and decision sequence).
usage: seedtwin_summ.py [--ddet PATH] DIR...   (DIR = out dir holding *.bot.log and *.jnl; sibling DIR.log holds the wrapper line)"""
import json, sys, os, glob, subprocess, hashlib, re

DEC = ("zone entry", "arrival", "town trip", "shop: bought", "combat potion", "nav exit", "boss run", "split",
       "quest auto-started", "nav: door used", "back to field: portal in town", "merc:", "cast expect failed")

def load(d):
    bl = glob.glob(d + "/*.bot.log")
    r = {"dir": d, "name": os.path.basename(d.rstrip("/"))}
    if not bl: return r
    ev = []; split = None; boss = []; deaths = 0; potions = 0
    for l in open(bl[0], errors="replace"):
        try: j = json.loads(l)
        except Exception: continue
        m = j.get("msg", "")
        if m == "split" and j.get("id") == "andariel" and not j.get("pre"): split = j
        if m == "boss run": boss.append(j)
        if m == "combat potion": potions += 1
        if any(m.startswith(k) for k in DEC):
            key = [m]
            for f in ("area", "to", "item", "kind", "boss", "killed", "reason", "id", "phases", "quest"):
                if f in j: key.append(str(j[f]))
            ev.append("|".join(key))
        if split is not None: break   # decisions up to and including the Andariel split
    r["events"] = ev
    r["sig"] = hashlib.sha1("\n".join(ev).encode()).hexdigest()[:10]
    r["split"] = split
    r["boss_killed"] = any(b.get("killed") for b in boss)
    r["boss_runs"] = len(boss)
    r["potion_msgs"] = potions
    w = d.rstrip("/") + ".log"
    if os.path.exists(w):
        t = open(w).read()
        m = re.findall(r"rc (\d+) wall=(\d+) load=([\d.]+)", t)
        if m: r["rc"], r["wall"], r["load"] = m[-1]
    return r

def firstdiff(a, b):
    n = min(len(a), len(b))
    for i in range(n):
        if a[i] != b[i]: return i
    return None if len(a) == len(b) else n

def jdiv(ddet, a, b):
    ja = glob.glob(a["dir"] + "/*.jnl"); jb = glob.glob(b["dir"] + "/*.jnl")
    if not ja or not jb: return "n/a"
    p = subprocess.run([ddet, "compare", ja[0], jb[0], "-context", "0"], capture_output=True, text=True)
    out = p.stdout + p.stderr
    if p.returncode == 0: return "identical"
    m = re.search(r"tick\s+(\d+)", out)
    cls = re.search(r"(COMMAND|REPLY|STATE HASH|bot|game)[^\n]*", out)
    return "tick %s" % (m.group(1) if m else "?") + (" " + cls.group(0)[:60] if cls else "")

if __name__ == "__main__":
    args = sys.argv[1:]; ddet = "d2ddet"
    if args and args[0] == "--ddet": ddet = args[1]; args = args[2:]
    runs = [load(d) for d in args]
    print("run\toutcome\tsplit_min\tkills\tdeaths\tpotionsUsed\tclvl\twall_s\tload\tn_events\tsig")
    for r in runs:
        s = r.get("split")
        if s is None: print(f"{r['name']}\tNO-SPLIT\t-\t-\t-\t-\t-\t{r.get('wall','-')}\t{r.get('load','-')}\t{len(r.get('events',[]))}\t{r.get('sig','-')}"); continue
        print(f"{r['name']}\t{'KILL' if r['boss_killed'] else 'split-no-boss-kill'}\t{s.get('min')}\t{s.get('kills')}\t{s.get('deaths')}\t{s.get('potionsUsed')}\t{s.get('clvl')}\t{r.get('wall','-')}\t{r.get('load','-')}\t{len(r['events'])}\t{r['sig']}")
    print("\npair\tdecision_first_diff_idx\tjournal_first_divergence")
    base = runs[0]
    for r in runs[1:]:
        fd = firstdiff(base.get("events", []), r.get("events", []))
        print(f"{base['name']}~{r['name']}\t{'same' if fd is None else fd}\t{jdiv(ddet, base, r)}")
