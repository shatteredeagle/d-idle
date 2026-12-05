#!/usr/bin/env python3
"""Summarise N seedtwin runs: one row per run dir, decision signature, pairwise first divergence (journal and decision sequence).
usage: seedtwin_summ.py [--ddet PATH] DIR...   (DIR = out dir holding *.bot.log and *.jnl; sibling DIR.log holds the wrapper line)"""
import json, sys, os, glob, subprocess, hashlib, re

DEC = ("zone entry", "arrival", "town trip", "shop: bought", "combat potion", "nav exit", "boss run", "split",
       "quest auto-started", "nav: door used", "back to field: portal in town", "merc:", "cast expect failed")

AGE = None  # set by --age N: outcome is the minute line of that age (rows with no boss kill)

def load(d):
    bl = glob.glob(d + "/*.bot.log")
    r = {"dir": d, "name": os.path.basename(d.rstrip("/"))}
    if not bl: return r
    ev = []; split = None; boss = []; deaths = 0; potions = 0
    for l in open(bl[0], errors="replace"):
        try: j = json.loads(l)
        except Exception: continue
        m = j.get("msg", "")
        if AGE is None and m == "split" and j.get("id") == "andariel" and not j.get("pre"): split = j
        if m == "boss run": boss.append(j)
        if m == "combat potion": potions += 1
        if any(m.startswith(k) for k in DEC):
            key = [m]
            for f in ("area", "to", "item", "kind", "boss", "killed", "reason", "id", "phases", "quest"):
                if f in j: key.append(str(j[f]))
            ev.append("|".join(key))
        if AGE is not None and m == "minute" and j.get("age", 0) >= AGE:
            split = {"min": j["age"], "kills": j.get("kills"), "deaths": j.get("deaths"), "potionsUsed": j.get("potionsUsed"), "clvl": j.get("clvl"), "xp": j.get("xp"), "area": j.get("area")}
            break
        if AGE is None and split is not None: break   # decisions up to and including the Andariel split
    r["events"] = ev
    r["sig"] = hashlib.sha1("\n".join(ev).encode()).hexdigest()[:10]
    r["split"] = split
    r["boss_killed"] = any(b.get("killed") for b in boss)
    r["boss_runs"] = len(boss)
    r["potion_msgs"] = potions
    rj = d.rstrip("/") + "/results.json"
    if os.path.exists(rj):
        try:
            rr = json.load(open(rj))["results"][0]
            r["status"] = rr.get("status"); r["run_wall"] = rr.get("wall_sec")
        except Exception: pass
    w = d.rstrip("/") + ".log"
    if os.path.exists(w):
        t = open(w).read()
        m = re.findall(r"rc (\d+) wall=(\d+) load=([\d.]+)", t)
        if m: r["rc"], r["wall"], r["load"] = m[-1]
    if r.get("run_wall"): r["wall"] = r["run_wall"]   # the run's own seconds, not slot wait plus run
    return r

def firstdiff(a, b):
    n = min(len(a), len(b))
    for i in range(n):
        if a[i] != b[i]: return i
    return None if len(a) == len(b) else n

READ = ("state", "debug ", "dump ", "monsters", "npcs", "ground", "items", "ping", "info", "clock", "screenshot", "caps", "version")

def jload(r):
    """(actions, checkpoints, last_tick) of a run's journal: actions = (tick, command) of every non-read verb."""
    if "_j" in r: return r["_j"]
    f = glob.glob(r["dir"] + "/*.jnl")
    acts, cps, last = [], {}, 0
    if f:
        for l in open(f[0], errors="replace"):
            p = l.rstrip("\n").split("\t")
            if p[0] == ">" and len(p) >= 4:
                t = int(p[1]); last = max(last, t); c = p[2]
                if not c.startswith(READ): acts.append((t, c))
            elif p[0] == "C" and len(p) >= 3:
                cps[int(p[1])] = p[2]
    r["_j"] = (acts, cps, last)
    return r["_j"]

def actdiv(a, b):
    """First difference of the ACTION streams (what the bot sent to the game) and of the state checkpoints."""
    A, CA, LA = jload(a); B, CB, LB = jload(b)
    i = firstdiff(A, B)
    ad = "same" if i is None else ("tick %d (%s | %s)" % (A[i][0] if i < len(A) else -1, A[i][1] if i < len(A) else "end", B[i][1] if i < len(B) else "end"))
    cp = "same"
    for t in sorted(set(CA) & set(CB)):
        if CA[t] != CB[t]: cp = "tick %d" % t; break
    return ad, cp

def jdiv(ddet, a, b):
    ja = glob.glob(a["dir"] + "/*.jnl"); jb = glob.glob(b["dir"] + "/*.jnl")
    if not ja or not jb: return "n/a"
    p = subprocess.run([ddet, "compare", ja[0], jb[0], "-context", "0", "-ignore", "state"], capture_output=True, text=True)
    out = p.stdout + p.stderr
    if p.returncode == 0: return "identical"
    m = re.search(r"tick\s+(\d+)", out)
    cls = re.search(r"(COMMAND|REPLY|STATE HASH|bot|game)[^\n]*", out)
    return "tick %s" % (m.group(1) if m else "?") + (" " + cls.group(0)[:60] if cls else "")

if __name__ == "__main__":
    args = sys.argv[1:]; ddet = "d2ddet"
    while args and args[0] in ("--ddet", "--age"):
        if args[0] == "--ddet": ddet = args[1]
        else: AGE = int(args[1])
        args = args[2:]
    runs = [load(d) for d in args]
    print("run\toutcome\tsplit_min\tkills\tdeaths\tpotionsUsed\tclvl\twall_s\tload\tn_events\tsig")
    for r in runs:
        s = r.get("split")
        if s is None: print(f"{r['name']}\tNO-SPLIT\t-\t-\t-\t-\t-\t{r.get('wall','-')}\t{r.get('load','-')}\t{len(r.get('events',[]))}\t{r.get('sig','-')}"); continue
        print(f"{r['name']}\t{('KILL' if r['boss_killed'] else 'split-no-boss-kill') if AGE is None else 'age%s xp=%s area=%s' % (s.get('min'), s.get('xp'), s.get('area'))}\t{s.get('min')}\t{s.get('kills')}\t{s.get('deaths')}\t{s.get('potionsUsed')}\t{s.get('clvl')}\t{r.get('wall','-')}\t{r.get('load','-')}\t{len(r['events'])}\t{r['sig']}")
    print("\npair\tdecision_first_diff_idx\tjournal_first_divergence\taction_first_diff\tcheckpoint_first_diff\tlast_tick_A\tlast_tick_B")
    base = runs[0]
    for r in runs[1:]:
        fd = firstdiff(base.get("events", []), r.get("events", []))
        ad, cp = actdiv(base, r)
        print(f"{base['name']}~{r['name']}\t{'same' if fd is None else fd}\t{jdiv(ddet, base, r)}\t{ad}\t{cp}\t{jload(base)[2]}\t{jload(r)[2]}")

def allpairs(runs):
    """All-pairs table: first action-stream difference tick, first checkpoint difference tick, identical outcome tuple."""
    rows = []
    for i in range(len(runs)):
        for j in range(i + 1, len(runs)):
            A, _, _ = jload(runs[i]); B, _, _ = jload(runs[j])
            k = firstdiff(A, B)
            t = None if k is None else (A[k][0] if k < len(A) else B[k][0])
            _, CA, _ = jload(runs[i]); _, CB, _ = jload(runs[j])
            cp = next((x for x in sorted(set(CA) & set(CB)) if CA[x] != CB[x]), None)
            def oc(r):
                s = r.get("split") or {}
                return (r.get("boss_killed"), s.get("min"), s.get("kills"), s.get("deaths"), s.get("potionsUsed"))
            # approximate tick limit of the compared span: one game minute before the earlier split (1500 ticks a minute); the tail
            # after a split is the stop request (a wall-timed watcher), not bot behaviour
            mi, mj = (runs[i].get("split") or {}).get("min"), (runs[j].get("split") or {}).get("min")
            lim = (min(mi, mj) - 1) * 1500 if mi and mj else None
            same_to_split = lim is not None and (t is None or t >= lim) and (cp is None or cp >= lim)
            rows.append((runs[i]["name"], runs[j]["name"], t, cp, oc(runs[i]) == oc(runs[j]), runs[i].get("sig") == runs[j].get("sig"), same_to_split))
    return rows

def stats(runs):
    """One line of repeat statistics for a group of runs of the same row and seed."""
    import statistics as st
    ok = [r for r in runs if r.get("split")]
    mins = [r["split"]["min"] for r in ok]
    rows = allpairs(runs)
    n = len(rows)
    ts = sorted((x[2] if x[2] is not None else 10**9) for x in rows)
    cs = sorted((x[3] if x[3] is not None else 10**9) for x in rows)
    q = lambda a, f: a[min(len(a) - 1, int(f * len(a)))] if a else None
    return {"runs": len(runs), "done": len(ok), "min_mean": round(st.mean(mins), 1) if mins else None, "min_sd": round(st.pstdev(mins), 1) if len(mins) > 1 else None,
            "pairs": n, "outcome_same": sum(x[4] for x in rows), "sig_same": sum(x[5] for x in rows),
            "act_first_diff_min": ts[0] if ts else None, "act_first_diff_med": q(ts, .5), "act_first_diff_max": ts[-1] if ts else None,
            "ckpt_first_diff_med": q(cs, .5), "act_identical_pairs": sum(1 for x in rows if x[2] is None), "identical_to_split": sum(1 for x in rows if x[6])}
