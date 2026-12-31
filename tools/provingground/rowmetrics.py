#!/usr/bin/env python3
"""Per-hero metrics table for one or more recert run folders (docs/process/progression-levers-2026-12-11.md sections 3-4).

  python3 -I tools/provingground/rowmetrics.py [--json] [--min-clvl 14] RUNDIR|NIGHTDIR ...
  python3 -I tools/provingground/rowmetrics.py --panel [--json] [--write-signals] DIR ...   (fixed-age pre-boss panel per arm, panel_scan below; --json adds the twelve signals per arm, --write-signals writes SIGNALS.json)
  python3 -I tools/provingground/rowmetrics.py --night-table [--control CELL,..] DIR ...   (one table from the SIGNALS.json files)

RUNDIR holds RUN.txt and out/ (bot.log, taps.log, ledger.jsonl); a NIGHTDIR is a folder of such RUNDIRs
(level.*-NNNN). Read-only, stdlib only, one streaming pass over bot.log (a night row is about 240 MB).
Method (same as road-guard-catacombs section 3 and recert-time-budget section 1): one `minute` line per
virtual minute; an interval is charged to the area/step of its first line; the picker state of a minute is
the last `farm picker` line before it; a leveling minute has step "Fighting in ..." or "Quest: fighting (Level up ...".
"""
import argparse
import glob
import gzip
import json
import os
import re
import statistics
import sys

AREAS = {1: "Rogue Encampment", 2: "Blood Moor", 3: "Cold Plains", 4: "Stony Field", 5: "Dark Wood", 6: "Black Marsh",
         7: "Tamoe Highland", 8: "Den of Evil", 9: "Cave 1", 13: "Cave 2", 20: "Underground Passage 1",
         21: "Tower Cellar 1", 22: "Tower Cellar 2", 23: "Tower Cellar 3", 24: "Tower Cellar 4", 25: "Tower Cellar 5",
         26: "Monastery Gate", 27: "Outer Cloister", 28: "Barracks", 29: "Jail 1", 30: "Jail 2", 31: "Jail 3",
         32: "Inner Cloister", 33: "Cathedral", 34: "Catacombs 1", 35: "Catacombs 2", 36: "Catacombs 3", 37: "Catacombs 4"}
CATACOMBS = (34, 35, 36, 37)
WP_WATCH = (27, 29, 32, 35)
MSGS = ("minute", "pace", "farm picker", "shop: bought", "chores done", "town budget", "wp: activated",
        "death autopsy", "poverty mode: on", "boss run")
MSG_RE = re.compile(r'"msg":"((?:[^"\\]|\\.)*)"')
EXIT_RE = re.compile(r"Save and Exit requested \(([a-z/ ]+?)\)")
FIGHT_RE = re.compile(r"combat fight area=(\d+) .*end=(\w+)")


def potion_class(item):
    i = item.lower()
    if "healing potion" in i:
        return "healing"
    if "mana potion" in i:
        return "mana"
    if "rejuvenation" in i:
        return "rejuvenation"
    if "town portal" in i:
        return "tp scroll" if "scroll" in i else "tp tome"
    if "identify" in i:
        return "id scroll" if "scroll" in i else "id tome"
    return "other"


def route_state(guards):
    """closed/open verdict of the road guard from a picker line's `guards` text."""
    for p in guards.split("; "):
        if p.startswith("route="):
            t = p.lower()
            if "healing potion" in t or "potions <" in t:
                return "closed_potions"
            if "portal" in t or "tome" in t:
                return "closed_portal"
            if "mana" in t:
                return "closed_mana"
            return "closed_other"
    return "open"


def med(xs):
    return statistics.median(xs) if xs else None


def scan(botlog, min_clvl):
    m = {"areas": {}, "wp_first": {}, "bought": {}, "gold_spent": 0, "chicken_by_area": {}, "exits": {},
         "levelups": {}, "chores": 0, "heal_chores": 0, "heal_only": 0, "poverty_on": 0, "deaths_autopsy": 0,
         "boss_runs": {}, "paces": 0, "frozen_paces": 0}
    prev = None          # previous minute line fields
    pace_prev = None
    last_pace = None
    picker = ("open", None)
    pick_hold = []       # (state, potions, gold) per picker line at clvl >= min_clvl
    lvl_state = {}       # state -> [minutes, xp] for leveling minutes at clvl >= min_clvl
    area_all, area_hi = {}, {}
    last = None
    with _open_log(botlog) as f:
        for line in f:
            if '"msg":"' not in line:
                continue
            mm = MSG_RE.search(line)
            if not mm:
                continue
            msg = mm.group(1)
            if msg.startswith("combat fight area="):
                fm = FIGHT_RE.search(msg)
                if fm and fm.group(2) == "chicken":
                    a = int(fm.group(1))
                    m["chicken_by_area"][a] = m["chicken_by_area"].get(a, 0) + 1
                continue
            if msg.startswith("d2d: Save and Exit requested"):
                em = EXIT_RE.search(msg)
                k = em.group(1) if em else "other"
                m["exits"][k] = m["exits"].get(k, 0) + 1
                continue
            base = msg
            for pre in ("wp: activated", "death autopsy"):
                if msg.startswith(pre):
                    base = pre
            if base not in MSGS:
                continue
            try:
                o = json.loads(line)
            except ValueError:
                continue
            if base == "minute":
                last = o
                if prev is not None:
                    dxp = max(0, o["xp"] - prev["xp"])
                    a = prev.get("area")
                    for tab in (area_all, area_hi) if prev["clvl"] >= 13 else (area_all,):
                        e = tab.setdefault(a, [0, 0]); e[0] += 1; e[1] += dxp
                    if prev["clvl"] >= min_clvl and (prev.get("step", "").startswith("Fighting in")
                                                     or prev.get("step", "").startswith("Quest: fighting (Level up")):
                        e = lvl_state.setdefault(picker[0], [0, 0]); e[0] += 1; e[1] += dxp
                if prev is None or o["clvl"] != prev["clvl"]:
                    m["levelups"].setdefault(o["clvl"], o.get("age", 0))
                prev = o
            elif base == "pace":
                m["paces"] += 1
                v = o.get("virtual", 0)
                if pace_prev is not None and v == pace_prev:
                    m["frozen_paces"] += 1
                pace_prev = last_pace = v
            elif base == "farm picker":
                picker = (route_state(o.get("guards", "")), o.get("chose"))
                if prev is not None and o.get("level", 0) >= min_clvl:
                    pick_hold.append((picker[0], prev.get("potions", 0), prev.get("gold", 0)))
            elif base == "shop: bought":
                c = potion_class(o.get("item", ""))
                e = m["bought"].setdefault(c, [0, 0]); e[0] += 1; e[1] += o.get("price", 0)
                m["gold_spent"] += o.get("price", 0)
            elif base == "chores done":
                d = o.get("done") or []
                m["chores"] += 1
                if "heal" in d:
                    m["heal_chores"] += 1
                    if not set(d) - {"heal", "belt", "beltafter", "beltbuy"}:
                        m["heal_only"] += 1
            elif base == "wp: activated":
                a = o.get("area")
                if a is None:
                    nm = re.search(r"wp: activated (\d+)", msg)
                    a = int(nm.group(1)) if nm else None
                if a is not None and a not in m["wp_first"]:
                    m["wp_first"][a] = {"vmin": prev.get("age") if prev else 0, "clvl": prev["clvl"] if prev else 0,
                                        "how": o.get("how", "click")}
            elif base == "death autopsy":
                m["deaths_autopsy"] += 1
            elif base == "poverty mode: on":
                m["poverty_on"] += 1
            elif base == "boss run":
                k = o.get("boss", "?")
                e = m["boss_runs"].setdefault(k, [0, 0]); e[0] += 1; e[1] += 1 if o.get("killed") else 0
    m["last"] = last
    m["last_pace"] = last_pace
    m["area_all"], m["area_hi"], m["lvl_state"], m["pick_hold"] = area_all, area_hi, lvl_state, pick_hold
    return m


def _open_log(path):
    """Text handle on a bot log: plain, .gz, or .zst (through `zstd -dc`, stdlib only)."""
    if path.endswith(".gz"):
        return gzip.open(path, "rt", errors="replace")
    if path.endswith(".zst"):
        import subprocess
        return _Proc(subprocess.Popen(["zstd", "-dc", "-q", path], stdout=subprocess.PIPE))
    return open(path, errors="replace")


class _Proc:
    def __init__(self, p):
        import io
        self.p, self.f = p, io.TextIOWrapper(p.stdout, errors="replace")

    def __enter__(self):
        return self.f

    def __exit__(self, *a):
        self.f.close()
        self.p.wait()


def hero(rundir, min_clvl):
    out = os.path.join(rundir, "out")
    logs = (glob.glob(os.path.join(out, "*bot.log*")) or glob.glob(os.path.join(rundir, "*bot.log*")))
    if not logs:
        return {"run": os.path.basename(rundir), "error": "no bot.log"}
    run = open(os.path.join(rundir, "RUN.txt")).read() if os.path.exists(os.path.join(rundir, "RUN.txt")) else ""
    m = scan(logs[0], min_clvl)
    last = m["last"] or {}
    vmin = last.get("age", 0)
    seed = re.search(r"seed (\d+)", run)
    cls = re.search(r"class (\w+)", run)
    r = {"run": os.path.basename(rundir), "seed": int(seed.group(1)) if seed else None, "class": cls.group(1) if cls else None,
         "clvl": last.get("clvl"), "xp": last.get("xp"), "virtual_min": vmin, "deaths": last.get("deaths", 0),
         "death_autopsies": m["deaths_autopsy"], "gold_end": last.get("gold"), "levelups_vmin": m["levelups"]}
    r["areas_all"] = {AREAS.get(a, str(a)): {"id": a, "min": v[0], "xp": v[1]} for a, v in sorted(m["area_all"].items(), key=lambda kv: -kv[1][0])}
    r["areas_clvl13plus"] = {AREAS.get(a, str(a)): {"id": a, "min": v[0], "xp": v[1]} for a, v in sorted(m["area_hi"].items(), key=lambda kv: -kv[1][0])}
    tot = sum(v[0] for v in m["lvl_state"].values())
    r["leveling_minutes_by_picker_state"] = {k: {"min": v[0], "xp_per_min": round(v[1] / v[0], 1) if v[0] else 0,
                                                 "share_pct": round(100 * v[0] / tot, 1) if tot else 0} for k, v in m["lvl_state"].items()}
    r["closed_on_potions_pct"] = r["leveling_minutes_by_picker_state"].get("closed_potions", {}).get("share_pct", 0.0)
    r["min_clvl"] = min_clvl
    ph = {}
    for st, p, g in m["pick_hold"]:
        ph.setdefault(st, []).append((p, g))
    r["picks_median_holding"] = {st: {"picks": len(v), "potions": med([p for p, _ in v]), "gold": med([g for _, g in v])} for st, v in ph.items()}
    r["bought"] = {k: {"count": v[0], "gold": v[1]} for k, v in sorted(m["bought"].items())}
    r["gold_spent_shop"] = m["gold_spent"]
    r["chores_visits"] = m["chores"]
    r["heal_chores"] = m["heal_chores"]
    r["heal_only_visits"] = m["heal_only"]
    r["visits_per_hour"] = round(m["chores"] / (vmin / 60), 1) if vmin else None
    r["poverty_on"] = m["poverty_on"]
    r["waypoints_first_active"] = {str(a): m["wp_first"].get(a) for a in WP_WATCH}
    r["waypoints_all"] = {AREAS.get(a, str(a)): v for a, v in sorted(m["wp_first"].items())}
    r["catacombs_min"] = sum(v[0] for a, v in m["area_all"].items() if a in CATACOMBS)
    r["barracks_chickens"] = m["chicken_by_area"].get(28, 0)
    r["chickens_by_area"] = {AREAS.get(a, str(a)): n for a, n in sorted(m["chicken_by_area"].items(), key=lambda kv: -kv[1])}
    r["exits"] = m["exits"]
    taps = glob.glob(os.path.join(out, "*.taps.log")) or glob.glob(os.path.join(out, "taps.txt"))
    tap = {}
    if taps:
        for ln in open(taps[0], errors="replace"):
            tm = re.search(r"tap start (\w+)", ln)
            if tm:
                tap[tm.group(1)] = tap.get(tm.group(1), 0) + 1
    r["tap_starts"] = tap
    ba = m["boss_runs"].get("Andariel", [0, 0])
    r["andariel"] = {"tap_starts": tap.get("andariel", 0), "boss_runs": ba[0], "kills": ba[1]}
    stalled = [ln.strip() for ln in run.splitlines() if ln.startswith(("STALLED", "INVALID-STALLED"))]
    r["stall"] = {"marker": bool(stalled), "run_txt": stalled[:2], "pace_samples": m["paces"], "frozen_pace_samples": m["frozen_paces"]}
    r["rc"] = next((ln for ln in run.splitlines() if ln.startswith("rc ")), None)
    return r


def table(r):
    if "error" in r:
        return "== %s: %s\n" % (r["run"], r["error"])
    L = []
    w = L.append
    w("== %s  seed %s %s  clvl %s  xp %s  %s vmin" % (r["run"], r["seed"], r["class"], r["clvl"], r["xp"], r["virtual_min"]))
    w("   level-ups (vmin): " + " ".join("%s@%s" % (k, v) for k, v in sorted(r["levelups_vmin"].items(), key=lambda kv: int(kv[0]))))
    w("   deaths %s (autopsies %s)  exits %s  poverty-on %s  stall marker %s (frozen pace %s of %s)" % (
        r["deaths"], r["death_autopsies"], r["exits"], r["poverty_on"], "YES" if r["stall"]["marker"] else "no",
        r["stall"]["frozen_pace_samples"], r["stall"]["pace_samples"]))
    w("   areas (all run | clvl13+), minutes/XP:")
    for k, v in list(r["areas_all"].items())[:8]:
        hi = r["areas_clvl13plus"].get(k)
        w("     %-18s %5d min %8d xp   | %s" % (k, v["min"], v["xp"], "%d min %d xp" % (hi["min"], hi["xp"]) if hi else "-"))
    w("   leveling minutes at clvl>=%d by picker state:" % r["min_clvl"])
    for k, v in sorted(r["leveling_minutes_by_picker_state"].items()):
        w("     %-15s %5d min %5.1f%%  %5.1f xp/min" % (k, v["min"], v["share_pct"], v["xp_per_min"]))
    w("   closed on potions: %.1f%%" % r["closed_on_potions_pct"])
    for k, v in sorted(r["picks_median_holding"].items()):
        w("     picks %-15s n=%-4d median potions %s gold %s" % (k, v["picks"], v["potions"], v["gold"]))
    w("   bought: " + ", ".join("%s %d (%d g)" % (k, v["count"], v["gold"]) for k, v in r["bought"].items()) + "  total %d g" % r["gold_spent_shop"])
    w("   town visits %d (%.1f/h)  heal chores %d  heal-only visits %d" % (r["chores_visits"], r["visits_per_hour"] or 0, r["heal_chores"], r["heal_only_visits"]))
    w("   waypoints first active: " + "  ".join("%s=%s" % (a, ("vmin %s clvl %s %s" % (v["vmin"], v["clvl"], v["how"])) if v else "no") for a, v in r["waypoints_first_active"].items()))
    w("   Catacombs min %d  Barracks chickens %d  chickens by area %s" % (r["catacombs_min"], r["barracks_chickens"], dict(list(r["chickens_by_area"].items())[:5])))
    w("   Andariel: tap starts %d, boss runs %d, kills %d  (taps %s)" % (r["andariel"]["tap_starts"], r["andariel"]["boss_runs"], r["andariel"]["kills"], r["tap_starts"]))
    return "\n".join(L) + "\n"


def rundirs(paths):
    out = []
    for p in paths:
        if os.path.exists(os.path.join(p, "RUN.txt")) or glob.glob(os.path.join(p, "out", "*bot.log*")):
            out.append(p)
        else:
            out += sorted(d for d in glob.glob(os.path.join(p, "level.*-[0-9]*")) if os.path.isdir(d))
    return out


# ---- the fixed-age pre-boss panel (R3 6.1 and 6.3, card panel2) ----
# One pass over a bot.log (.zst read by stream). Windows by minute age: "cum" is age <= 300 (game hour 0 to 5), "win" is
# 300 < age <= 600 (hour 5 to 10). An event (shop line, death autopsy, refused portal cast, yield) belongs to the window of
# the last `minute` line before it, the same cut the lane-lab scratch scripts use (snapshot taken when the first minute with
# age > 300 arrives). Counter deltas (kills, deaths, lifeLost) come from the minute lines of the same window.
PANEL_CUT = (300, 600)
SKILL_RE = re.compile(r'"skill":"((?:[^"\\]|\\.)*)"')
AREA_RE = re.compile(r'"area":"((?:[^"\\]|\\.)*)"')
INV_RE = re.compile(r'"msg":"invariant ([a-z-]+)"')


def _win(age):
    return "cum" if age <= PANEL_CUT[0] else ("win" if age <= PANEL_CUT[1] else None)


def _new_bucket():
    return {"lifeLost": 0, "kills": 0, "deaths": 0, "hp": 0, "mp": 0, "scrolls": 0, "refused": 0, "yields": 0, "areas": {}, "drinks": {}, "drink_rules": {}}


def _new_boss():
    return {"runs": 0, "killed": 0, "retreats": 0, "obs_kills": 0}


def _field(line, key):
    """Value of `key` in a slog JSON line or in a text line (`key=value`, value ends at the next ` word=`)."""
    if line.lstrip().startswith("{"):
        try:
            v = json.loads(line).get(key)
        except ValueError:
            return None
        return v
    m = re.search(r"\b%s=(.*?)(?= \w+=|$)" % re.escape(key), line)
    return m.group(1).strip() if m else None


def _boss_kill(line):
    """Monster of an observer `combat kill` line flagged boss (text `boss=true` or JSON "boss":true), else None."""
    if _field(line, "boss") not in (True, "true"):
        return None
    return _field(line, "monster")


def _kill_monster(line):
    return _field(line, "monster")


def panel_scan(botlog):
    b = {"cum": _new_bucket(), "win": _new_bucket()}
    edge = {"cum": None, "win": None}   # last minute row inside each window
    skills, inv, pauses, attempts, kg = {}, {}, [], [], []
    last = {}
    pause_open, paused_min = None, 0    # age of the open death-rate pause; game minutes spent paused (card econstall)
    first_hp = None                     # life percent of the first hp drink of the log (card drinkevents)
    prev_k = prev_d = 0                 # kills and deaths of the previous minute row, for deltas
    boss, killtime = {}, {}             # per boss: boss run lines (JSON), observer boss kills; killtime lines per monster
    boss_life = []                      # Andariel `boss decision` bossLife values since the last attempt
    with _open_log(botlog) as f:
        for line in f:
            age = last.get("age", 0)
            if '"msg":"minute"' in line:
                try:
                    o = json.loads(line)
                except ValueError:
                    continue
                w = _win(o.get("age", 0))
                if w:
                    x = b[w]
                    x["lifeLost"] += o.get("lifeLost", 0) or 0
                    x["kills"] += max(0, (o.get("kills", 0) or 0) - prev_k)
                    x["deaths"] += max(0, (o.get("deaths", 0) or 0) - prev_d)
                    edge[w] = o
                prev_k, prev_d = o.get("kills", 0) or 0, o.get("deaths", 0) or 0
                last = o
            elif '"code":"attack"' in line and '"ev":"engage"' in line:
                m = SKILL_RE.search(line)
                if m:
                    skills[m.group(1)] = skills.get(m.group(1), 0) + 1
            elif '"msg":"potion: drank"' in line:
                try:
                    o = json.loads(line)
                except ValueError:
                    continue
                k, lp = o.get("kind", "?"), o.get("life_pct")
                if k == "hp" and first_hp is None and isinstance(lp, int):
                    first_hp = lp
                w = _win(age)
                if w and isinstance(lp, int):
                    bins = b[w]["drinks"].setdefault(k, {})
                    bins[lp // 5 * 5] = bins.get(lp // 5 * 5, 0) + 1
                    rk = "%s/%s/%s" % (k, o.get("rule", "?"), o.get("source", "?"))
                    b[w]["drink_rules"][rk] = b[w]["drink_rules"].get(rk, 0) + 1
            elif '"msg":"shop: bought"' in line:
                w = _win(age)
                try:
                    it = json.loads(line).get("item", "")
                except ValueError:
                    continue
                if w:
                    if "Town Portal" in it and "Tome" not in it:
                        b[w]["scrolls"] += 1
                    elif "Healing" in it:
                        b[w]["hp"] += 1
                    elif "Mana" in it:
                        b[w]["mp"] += 1
            elif '"msg":"death autopsy' in line:
                w = _win(age)
                m = AREA_RE.search(line)
                if w:
                    a = m.group(1) if m else "?"
                    b[w]["areas"][a] = b[w]["areas"].get(a, 0) + 1
            elif '"msg":"kitgate-trip"' in line:
                kg.append(age)
            elif '"msg":"nav stalled by monsters, yielding"' in line:
                w = _win(age)
                if w:
                    b[w]["yields"] += 1
            elif '"msg":"portal cast refused' in line:
                w = _win(age)
                if w:
                    b[w]["refused"] += 1
            elif '"msg":"invariant ' in line:
                m = INV_RE.search(line)
                if m:
                    inv.setdefault(m.group(1), []).append(age)
            elif '"msg":"paused after too many deaths"' in line:
                pauses.append({"age": age, "deaths": last.get("deaths"), "after_600": age > PANEL_CUT[1]})
                if pause_open is None:
                    pause_open = age
            elif '"msg":"self pause ended by timeout' in line and pause_open is not None:
                paused_min, pause_open = paused_min + max(0, age - pause_open), None
            elif '"msg":"combat kill"' in line or line.startswith("combat kill ") or " combat kill " in line or 'msg="combat kill"' in line:
                m = _boss_kill(line)
                if m:
                    boss.setdefault(m, _new_boss())["obs_kills"] += 1
            elif '"msg":"killtime"' in line or "killtime " in line:
                m = _kill_monster(line)
                if m:
                    killtime[m] = killtime.get(m, 0) + 1
            elif '"msg":"boss decision"' in line and '"boss":"Andariel"' in line:
                try:
                    bl = json.loads(line).get("bossLife", -1)
                except ValueError:
                    continue
                if isinstance(bl, (int, float)) and bl >= 0:
                    boss_life.append(bl)
            elif '"msg":"boss run"' in line:
                try:
                    o = json.loads(line)
                except ValueError:
                    continue
                e = boss.setdefault(str(o.get("boss", "?")), _new_boss())
                e["runs"] += 1
                e["killed"] += 1 if o.get("killed") else 0
                e["retreats"] += 1 if "stage-retreat" in str(o.get("phases", "")) else 0
                if o.get("boss") != "Andariel":
                    continue
                attempts.append({"age": age, "clvl": last.get("clvl"), "life": last.get("life"), "maxLife": last.get("maxLife"),
                                 "gold": last.get("gold"), "killed": bool(o.get("killed")),
                                 "lowest_boss_life_pct": min(boss_life) if boss_life else None})
                boss_life = []
    if pause_open is not None:          # still paused at the end of the log
        paused_min += max(0, last.get("age", 0) - pause_open)
    return {"paused_min": paused_min, "b": b, "edge": edge, "skills": skills, "inv": inv, "pauses": pauses, "attempts": attempts, "kitgate": kg, "last": last, "first_hp_drink_life_pct": first_hp,
            "boss": boss, "killtime": killtime}


def _rate(n, minutes):
    return round(n * 60.0 / minutes, 2) if minutes > 0 else None


def panel_row(label, botlog):
    s = panel_scan(botlog)
    last = s["last"]
    end = last.get("age", 0)
    top = sorted(s["skills"].items(), key=lambda kv: (-kv[1], kv[0]))[:3]
    r = {"arm": label, "log_age": end, "clvl_end": last.get("clvl"), "build": [k for k, _ in top], "build_counts": dict(top)}
    spans = {"cum": min(end, PANEL_CUT[0]), "win": max(0, min(end, PANEL_CUT[1]) - PANEL_CUT[0])}
    for w in ("cum", "win"):
        x, mins = s["b"][w], spans[w]
        e = s["edge"][w] or {}
        r[w] = {"minutes": mins, "life_lost_per_kill": round(x["lifeLost"] / x["kills"], 2) if x["kills"] else None,
                "kills": x["kills"], "healing_per_vh": _rate(x["hp"], mins), "mana_per_vh": _rate(x["mp"], mins),
                "scrolls_per_vh": _rate(x["scrolls"], mins), "deaths": x["deaths"],
                "deaths_by_area": dict(sorted(x["areas"].items(), key=lambda kv: -kv[1])),
                "clvl": e.get("clvl"), "gold": e.get("gold"), "yields": x["yields"], "portal_refused": x["refused"],
                "portal_refused_per_vh": _rate(x["refused"], mins),
                "drinks": {k: {"n": sum(v.values()), "per_vh": _rate(sum(v.values()), mins),
                               "by_life_pct_bin": {str(i): v[i] for i in sorted(v)}} for k, v in sorted(x["drinks"].items())},
                "drinks_by_rule": dict(sorted(x["drink_rules"].items()))}
    r["first_hp_drink_life_pct"] = s["first_hp_drink_life_pct"]
    r["pauses"] = s["pauses"]
    r["paused_min"] = s["paused_min"]
    r["andariel_attempts"] = s["attempts"]
    r.update(boss_metrics(s))
    r["andariel_first"] = s["attempts"][0] if s["attempts"] else None
    r["kitgate"] = {"trips": len(s["kitgate"]), "per_game_min": round(len(s["kitgate"]) / end, 4) if end else None}
    r["invariants"] = {k: len(v) for k, v in sorted(s["inv"].items())}
    # R3 6.3 gates a single arm can answer. leavefall and manatripgate compare with the previous group or need a per-trip
    # scroll balance the journal does not carry, so they stay null.
    refused = r["win"]["portal_refused_per_vh"]
    r["gates"] = {"stallroot_zero_mode_no_exit": len(s["inv"].get("mode-no-exit", [])) == 0,
                  "stall_invariant_count": sum(len(v) for k, v in s["inv"].items() if k.startswith("stall")),
                  "threatobs_refused_per_vh_lt_2": None if refused is None else refused < 2,
                  "leavefall_repeat_verdicts_down_80pct": None, "manatripgate_trips_returning_less_lt_25pct": None}
    return r


def boss_metrics(s):
    """boss_runs, boss_runs_killed, boss_stage_retreats per boss from the JSON `boss run` lines, plus the observer text
    form (`combat kill boss=true ... monster=X`, `killtime ... monster=X`) that results.json asserts, and a mismatch flag."""
    # boss=true also flags uniques and champions; only bosses with a `boss run` line are compared, the rest is one count
    b = {n: v for n, v in s["boss"].items() if v["runs"]}
    other = sum(v["obs_kills"] for n, v in s["boss"].items() if not v["runs"])
    names = sorted(b)
    obs = {n: b[n]["obs_kills"] for n in names}
    kt = {n: s["killtime"].get(n, 0) for n in names}
    mism = sorted(n for n in names if b[n]["killed"] != obs[n])
    return {"boss_runs": {n: b[n]["runs"] for n in names}, "boss_runs_killed": {n: b[n]["killed"] for n in names},
            "boss_stage_retreats": {n: b[n]["retreats"] for n in names},
            "boss_observer_kills": obs, "boss_killtime_lines": kt, "boss_kill_mismatch": mism,
            "boss_flag_kills_without_run": other}


def panel_logs(paths):
    """(label, botlog) for every run folder under paths: a directory that holds *bot.log* itself or in its out/."""
    out = []
    for root in paths:
        root = os.path.abspath(root)
        for dp, dns, fns in os.walk(root):
            dns.sort()
            hit = sorted(fn for fn in fns if re.search(r"bot\.log(\.zst|\.gz)?$", fn))
            if hit:
                lab = os.path.relpath(dp, os.path.dirname(root))
                out.append((re.sub(r"/out$", "", lab), os.path.join(dp, hit[0])))
                dns[:] = []
    return out


def _f(v, n=2):
    return "-" if v is None else ("%.*f" % (n, v) if isinstance(v, float) else str(v))


def panel_table(rows):
    L = []
    for w, title in (("win", "window: game age 300..600 min (hour 5 to 10)"), ("cum", "cumulative: age 0..300 min (hour 0 to 5)")):
        L.append(title)
        L.append("%-40s %-30s %7s %6s %6s %6s %6s %6s %5s %s" % ("arm", "build (top 3 by casts)", "hp/kill", "kills", "hp/vh", "mp/vh", "scr/vh", "deaths", "clvl", "deaths by area"))
        for r in rows:
            x = r[w]
            L.append("%-40s %-30s %7s %6s %6s %6s %6s %6s %5s %s" % (r["arm"][-40:], ", ".join(r["build"])[:30], _f(x["life_lost_per_kill"]), x["kills"],
                     _f(x["healing_per_vh"], 1), _f(x["mana_per_vh"], 1), _f(x["scrolls_per_vh"], 1), x["deaths"], _f(x["clvl"]),
                     ", ".join("%s %d" % kv for kv in x["deaths_by_area"].items()) or "-"))
        L.append("")
    L.append("drinks (potion: drank lines) per kind, binned by life percent before the drink (5 percent steps; bin 70 = 70..74)")
    for w in ("win", "cum"):
        for r in rows:
            x = r[w]
            for k, d in x["drinks"].items():
                L.append("%-4s %-40s %-3s n=%-5d per_vh=%-6s %s" % (w, r["arm"][-40:], k, d["n"], _f(d["per_vh"], 1),
                         " ".join("%s:%d" % kv for kv in d["by_life_pct_bin"].items())))
            if x["drinks_by_rule"]:
                L.append("%-4s %-40s rules %s" % (w, r["arm"][-40:], ", ".join("%s=%d" % kv for kv in x["drinks_by_rule"].items())))
        L.append("")
    L.append("first hp drink at life pct: " + ", ".join("%s=%s" % (r["arm"][-40:], _f(r["first_hp_drink_life_pct"])) for r in rows))
    L.append("")
    L.append("pause, first Andariel attempt, kitgate, yields, gates")
    L.append("%-40s %6s %-22s %-34s %-14s %6s %s" % ("arm", "age", "pause age/deaths/vs600", "Andariel age clvl maxlife gold bosslow%", "kitgate (/min)", "yield", "gates"))
    for r in rows:
        ps = "; ".join("%s/%s/%s" % (p["age"], p["deaths"], "after" if p["after_600"] else "before") for p in r["pauses"]) or "-"
        a = r["andariel_first"]
        at = "%s %s %s %s %s%s" % (a["age"], a["clvl"], a["maxLife"], a["gold"], _f(a["lowest_boss_life_pct"]), " kill" if a["killed"] else "") if a else "-"
        g = r["gates"]
        gs = "noexit0=%s stallinv=%s refused<2=%s" % (g["stallroot_zero_mode_no_exit"], g["stall_invariant_count"], g["threatobs_refused_per_vh_lt_2"])
        L.append("%-40s %6s %-22s %-34s %-14s %6s %s" % (r["arm"][-40:], r["log_age"], ps[:22], at[:34], "%d (%s)" % (r["kitgate"]["trips"], _f(r["kitgate"]["per_game_min"], 3)),
                 r["win"]["yields"] + r["cum"]["yields"], gs))
    if any(r["pauses"] for r in rows):  # only when an arm paused, so a table without a pause is unchanged
        L.append("")
        L.append("death-rate pauses: count, game minutes from the pause line to the resume line or the end of the log (a frozen arm is a defect)")
        for r in rows:
            if r["pauses"]:
                L.append("%-40s pauses=%d paused_min=%d" % (r["arm"][-40:], len(r["pauses"]), r["paused_min"]))
    L.append("")
    L.append("boss runs per arm (JSON `boss run` lines): runs/killed/stage-retreats; observer kills (combat kill boss=true); MISMATCH when killed != observer")
    for r in rows:
        bs = ["%s %d/%d/%d obs=%d%s" % (n, r["boss_runs"][n], r["boss_runs_killed"][n], r["boss_stage_retreats"][n], r["boss_observer_kills"][n],
              " MISMATCH" if n in r["boss_kill_mismatch"] else "") for n in r["boss_runs"]]
        L.append("%-40s %s" % (r["arm"][-40:], "; ".join(bs) or "no boss run"))
    sl = signal_lines(rows)
    if sl:
        L.append("")
        L += sl
    return "\n".join(L) + "\n"


def signal_lines(rows):
    """Death and refusal lines of the text panel from each arm's end-read signals: flat-low-life deaths (no potion left, life at most
    FLAT_LOW_PCT percent 10 s before, no drink in the life trail) per run, deaths per boss run, refusals per virtual hour by reason."""
    L = []
    for r in rows:
        e = (r.get("signals") or {}).get("end")
        if not e:
            continue
        d, f = e["deaths"], e["refusals"]
        if not L:
            L.append("deaths and refusals per arm (end of log): flat-low = beltHP 0 and packHP 0, life <= %d%% 10 s before, no drink in lifeTrail10s; refusals per virtual hour" % FLAT_LOW_PCT)
        L.append("%-40s deaths=%s flat_low=%s deaths/boss_run=%s" % (r["arm"][-40:], d["count"], d["flat_low_no_potion"], _f(d["per_boss_run"])))
        mc = f.get("minute_counters")
        pv = dict(f["per_vh_by_reason"])
        if mc:
            pv.update({"minute " + k: v for k, v in mc["per_vh_by_reason"].items()})
        L.append("    refusals total=%s step=%s hold=%s  %s" % (f["total"], "-" if not mc else mc["step"], "-" if not mc else mc["hold"],
                 ", ".join("%s=%s/vh" % (k, _f(v)) for k, v in pv.items()) or "none"))
    return L


# ---- SIGNALS.json: the twelve signals of one arm (docs/research/test-scope-plan-2026-12-25.md sections 2 and 3.1, card tssignals) ----
# One streaming pass over the bot.log. A snapshot is taken when the first `minute` line with age > 600 arrives (the
# minute-600 read; stopread.sh) and at the end of the log. An event belongs to the last `minute` line before it.
# Top-level keys life_lost_per_kill, potions_bought_per_vh, boss_decisions, paused, stalled, game_min are the names
# stopread.sh reads from results.json. Rates are per virtual hour (60 game minutes); null when the denominator is 0.
SIGNAL_KEYS = ("pin", "engine", "row", "class", "seed", "cell", "arm", "knobs", "config_hash", "table", "label", "writes_after_start",
               "read", "game_min", "pace", "deaths", "refusals", "supply", "stalls", "bow_ammo", "time_to_kill", "build",
               "boss_attempts", "hit_source", "engine_health", "life_lost_per_kill", "potions_bought_per_vh", "boss_decisions", "paused", "stalled")
FLAT_LOW_PCT = 50       # a death is "flat low life, no potion" when life was at most this percent 10 s before and no healing potion was left
DRINK_JUMP = 15         # life percent gained between two trail samples that counts as a drink
KILL_BAND = 5           # clvl band width of the time-to-kill median
WHY_RE = re.compile(r'"why":"((?:[^"\\]|\\.)*)"')


def _median(xs):
    return round(statistics.median(xs), 2) if xs else None


def _reason(why):
    """Stable key of a `step refused` why: parenthesised detail and digits dropped, "not ready: x" keeps its first word group."""
    t = re.sub(r"\s*\([^)]*\)", "", why)
    t = re.sub(r"\d+", "", t)
    parts = [x.strip() for x in t.split(":")]
    key = ": ".join(parts[:2]) if parts[0] == "not ready" and len(parts) > 1 else parts[0]
    key = re.sub(r"\s+", " ", re.sub(r"[<>]", "", key)).strip()
    return key or "?"


def _trail_first_pct(trail):
    """Life percent at the oldest sample of a death line's `lifeTrail10s` ("9:82,8:84,...": seconds ago:percent), else None."""
    try:
        pts = [(int(a), int(b)) for a, b in (p.split(":") for p in str(trail).split(","))]
    except ValueError:
        return None
    return max(pts)[1] if pts else None


def _trail_drank(trail):
    """True when a death line's `lifeTrail10s` shows a drink: life rose by DRINK_JUMP percent or more between two samples. None when unreadable."""
    try:
        pts = sorted((int(a), int(b)) for a, b in (p.split(":") for p in str(trail).split(",")))
    except ValueError:
        return None
    if not pts:
        return None
    ordered = [b for _, b in reversed(pts)]       # oldest first (largest seconds-ago first)
    return any(y - x >= DRINK_JUMP for x, y in zip(ordered, ordered[1:]))


def _refused_by(text):
    """`refusedBy` of the minute line ("step:<need>:n,hold:<need>:n", cumulative) as {"step:<need>": n}; unreadable parts are skipped."""
    out = {}
    for part in str(text or "").split(","):
        k, _, n = part.rpartition(":")
        if k and n.isdigit():
            out[k] = int(n)
    return out


class _Sig:
    def __init__(self):
        self.last = {}
        self.clvl_h5 = self.clvl_h10 = None
        self.splits, self.deaths, self.refused = [], [], {}
        self.bought = {"hp": 0, "mp": 0, "scrolls": 0, "other": 0}
        self.drinks = self.towns = self.nav_stuck = self.planner = 0
        self.inv, self.pauses, self.pause_open, self.paused_min = {}, 0, None, 0
        self.weapon = {"problem_lines": 0, "by_why": {}, "first_age": None}
        self.kt = []                    # (clvl band, total seconds) of `killtime` lines
        self.skills, self.boss, self.boss_life, self.decisions = {}, [], [], 0
        self.has_weapon = self.has_ammo = False

    def feed(self, line):
        age = self.last.get("age", 0)
        if '"msg":"minute"' in line:
            try:
                o = json.loads(line)
            except ValueError:
                return
            a = o.get("age", 0)
            if a <= 300:
                self.clvl_h5 = o.get("clvl")
            if a <= 600:
                self.clvl_h10 = o.get("clvl")
            self.has_weapon |= "weapon" in o
            self.has_ammo |= "ammo" in o
            self.last = o
        elif '"msg":"character died"' in line:
            try:
                o = json.loads(line)
            except ValueError:
                return
            first = _trail_first_pct(o.get("lifeTrail10s"))
            potions = (o.get("beltHP") or 0) + (o.get("packHP") or 0)
            drank = bool(_trail_drank(o.get("lifeTrail10s"))) or bool(o.get("potionsDrunk"))
            self.deaths.append({"age": age, "area": o.get("area"), "killer": o.get("killer"), "last_damage": o.get("lastDamage"),
                                "potions_left": potions, "life_pct_10s_before": first, "drank_in_trail": drank,
                                "flat_low_no_potion": potions == 0 and first is not None and first <= FLAT_LOW_PCT and not drank})
        elif '"msg":"step refused"' in line:
            m = WHY_RE.search(line)
            k = "step: " + _reason(m.group(1) if m else "?")
            self.refused[k] = self.refused.get(k, 0) + 1
        elif '"msg":"portal cast refused' in line or '"msg":"combat escape blocked' in line:
            k = "portal cast refused" if "portal cast" in line else "combat escape blocked"
            self.refused[k] = self.refused.get(k, 0) + 1
        elif '"msg":"shop: bought"' in line:
            try:
                it = json.loads(line).get("item", "")
            except ValueError:
                return
            k = "scrolls" if "Town Portal" in it and "Tome" not in it else "hp" if "Healing" in it else "mp" if "Mana" in it else "other"
            self.bought[k] += 1
        elif '"msg":"potion: drank"' in line:
            self.drinks += 1
        elif '"msg":"town entry"' in line:
            self.towns += 1
        elif '"msg":"nav stuck"' in line:
            self.nav_stuck += 1
        elif '"msg":"planner shadow' in line:
            self.planner += 1
        elif '"msg":"invariant ' in line:
            m = INV_RE.search(line)
            if m:
                self.inv[m.group(1)] = self.inv.get(m.group(1), 0) + 1
        elif '"msg":"paused after too many deaths"' in line:
            self.pauses += 1
            if self.pause_open is None:
                self.pause_open = age
        elif '"msg":"self pause ended by timeout' in line and self.pause_open is not None:
            self.paused_min, self.pause_open = self.paused_min + max(0, age - self.pause_open), None
        elif '"msg":"combat weapon problem' in line:
            w = self.weapon
            w["problem_lines"] += 1
            w["first_age"] = age if w["first_age"] is None else w["first_age"]
            m = WHY_RE.search(line)
            k = m.group(1) if m else "?"
            w["by_why"][k] = w["by_why"].get(k, 0) + 1
            try:
                o = json.loads(line)
                w["last_weapon"], w["last_ammo"] = o.get("weapon"), o.get("ammo")
            except ValueError:
                pass
        elif '"msg":"killtime"' in line:
            try:
                t = json.loads(line).get("total")
            except ValueError:
                return
            if isinstance(t, (int, float)):
                self.kt.append(((self.last.get("clvl") or 0) // KILL_BAND, t))
        elif '"code":"attack"' in line and '"ev":"engage"' in line:
            m = SKILL_RE.search(line)
            if m:
                self.skills[m.group(1)] = self.skills.get(m.group(1), 0) + 1
        elif '"msg":"split"' in line:
            try:
                o = json.loads(line)
            except ValueError:
                return
            self.splits.append({"id": o.get("id"), "dmin": o.get("dmin"), "clvl": o.get("clvl"), "deaths": o.get("deaths")})
        elif '"msg":"boss decision"' in line:
            self.decisions += 1
            try:
                bl = json.loads(line).get("bossLife", -1)
            except ValueError:
                return
            if isinstance(bl, (int, float)) and bl >= 0:
                self.boss_life.append(bl)
        elif '"msg":"boss run"' in line:
            try:
                o = json.loads(line)
            except ValueError:
                return
            ph = str(o.get("phases", "")).split(",")
            self.boss.append({"boss": o.get("boss"), "age": age, "clvl": self.last.get("clvl"), "gold": self.last.get("gold"),
                              "killed": bool(o.get("killed")), "end": "killed" if o.get("killed") else (ph[-1] or "?"),
                              "lowest_boss_life_pct": min(self.boss_life) if self.boss_life else None})
            self.boss_life = []

    def snapshot(self):
        L = self.last
        end = L.get("age", 0)
        hours = end / 60.0
        rate = lambda n: round(n / hours, 2) if hours > 0 else None
        stall_inv = sum(n for k, n in self.inv.items() if k.startswith("stall")) + self.inv.get("mode-no-exit", 0)
        paused = self.paused_min + (max(0, end - self.pause_open) if self.pause_open is not None else 0)
        kills = L.get("kills") or 0
        bought_pot = self.bought["hp"] + self.bought["mp"]
        bands = {}
        for b, t in self.kt:
            bands.setdefault(b, []).append(t)
        top = sorted(self.skills.items(), key=lambda kv: (-kv[1], kv[0]))[:3]
        by_killer = {}
        for d in self.deaths:
            by_killer[str(d["killer"])] = by_killer.get(str(d["killer"]), 0) + 1
        nd = len(self.deaths)
        mr = None
        if "refusedBy" in L or "refusedStep" in L:       # minute lines of the card tslogminute; older logs have none (null)
            by = _refused_by(L.get("refusedBy"))
            mr = {"step": L.get("refusedStep") or 0, "hold": L.get("refusedHold") or 0, "by_reason": dict(sorted(by.items())),
                  "per_vh_by_reason": {k: rate(n) for k, n in sorted(by.items())}}
        by_boss = {}
        for a in self.boss:
            e = by_boss.setdefault(str(a["boss"]), {"runs": 0, "killed": 0})
            e["runs"] += 1
            e["killed"] += 1 if a["killed"] else 0
        w = self.weapon
        return {
            "game_min": end, "table": L.get("table"),
            "pace": {"clvl_end": L.get("clvl"), "clvl_h5": self.clvl_h5 if end >= 300 else None,
                     "clvl_h10": self.clvl_h10 if end >= 600 else None, "xp": L.get("xp"), "splits": self.splits[:40]},
            "deaths": {"count": nd, "counter": L.get("deaths"), "per_1000_min": round(nd * 1000.0 / end, 2) if end else None,
                       "flat_low_no_potion": sum(1 for d in self.deaths if d["flat_low_no_potion"]),
                       "per_boss_run": round(nd / float(len(self.boss)), 2) if self.boss else None, "list": self.deaths[:40]},
            "refusals": {"total": sum(self.refused.values()), "per_vh_by_reason": {k: rate(n) for k, n in sorted(self.refused.items())},
                         "by_reason": dict(sorted(self.refused.items())), "minute_counters": mr},
            "supply": {"potions_used": L.get("potionsUsed"), "drink_lines": self.drinks, "bought": dict(self.bought),
                       "potions_bought_per_vh": rate(bought_pot), "scrolls_bought_per_vh": rate(self.bought["scrolls"]),
                       "trips": self.towns, "trips_per_vh": rate(self.towns), "gold": L.get("gold"), "stash_gold": L.get("stashGold"),
                       "pack_hp": L.get("packHP"), "pack_mp": L.get("packMP"), "belt": L.get("beltBoxes")},
            "stalls": {"stall_invariant_hits": stall_inv, "invariants": dict(sorted(self.inv.items())), "pauses": self.pauses,
                       "paused_min": paused, "nav_stuck": self.nav_stuck},
            "bow_ammo": {"weapon": L.get("weapon") if self.has_weapon else None, "ammo": L.get("ammo") if self.has_ammo else None,
                         "launcher_ammo_zero": (L.get("weapon") == "launcher" and L.get("ammo") == 0) if self.has_weapon and self.has_ammo else None,
                         "problem_lines": w["problem_lines"], "by_why": dict(sorted(w["by_why"].items())), "first_age": w["first_age"],
                         "last_weapon": w.get("last_weapon"), "last_ammo": w.get("last_ammo")},
            "time_to_kill": {"n": len(self.kt), "median_s": _median([t for _, t in self.kt]),
                             "by_clvl_band": {"%d-%d" % (b * KILL_BAND, b * KILL_BAND + KILL_BAND - 1): {"n": len(v), "median_s": _median(v)} for b, v in sorted(bands.items())}},
            "build": {"top_skills": [k for k, _ in top], "counts": dict(top), "planner_shadow_lines": self.planner},
            "boss_attempts": {"runs": len(self.boss), "by_boss": by_boss, "attempts": self.boss[:40], "decisions": self.decisions},
            "hit_source": {"basis": "death line only", "by_killer": dict(sorted(by_killer.items(), key=lambda kv: (-kv[1], kv[0]))),
                           "dmg_taken": L.get("dmgTaken"), "hits_taken": L.get("hitsTaken")},
            "engine_health": {"restarts": L.get("restarts"), "bounces": L.get("bounces"), "nav_stuck": self.nav_stuck,
                              "invariant_hits": sum(self.inv.values())},
            "life_lost_per_kill": round((L.get("lifeLost") or 0) / kills, 2) if kills else None,
            "potions_bought_per_vh": rate(bought_pot), "boss_decisions": self.decisions, "paused": paused > 0, "stalled": stall_inv > 0,
        }


def signals_scan(botlog):
    """{"min600": snapshot or None, "end": snapshot}: the minute-600 read is taken before the first minute line with age > 600."""
    s, at600 = _Sig(), None
    with _open_log(botlog) as f:
        for line in f:
            if at600 is None and '"msg":"minute"' in line and s.last.get("age", 0) >= PANEL_CUT[1]:
                try:
                    if json.loads(line).get("age", 0) > PANEL_CUT[1]:
                        at600 = s.snapshot()
                except ValueError:
                    pass
            s.feed(line)
    return {"min600": at600, "end": s.snapshot()}


def _kv_file(path):
    """`key value...` lines of ARM.txt or RUN.txt: first word is the key (the first occurrence wins)."""
    out = {}
    try:
        with open(path, errors="replace") as f:
            for ln in f:
                k, _, v = ln.rstrip("\n").partition(" ")
                if k and k not in out:
                    out[k] = v
    except OSError:
        pass
    return out


def _json_file(path):
    try:
        with open(path) as f:
            return json.load(f)
    except (OSError, ValueError):
        return {}


def signals_identity(botlog):
    """pin, engine, row, class, seed, cell, knobs, config_hash, label, writes_after_start from ARM.txt (up to 3 levels above the
    run folder), RUN.txt, the ledger line and the effcfg.json next to the log. A missing source gives null, never a guess."""
    out_dir = os.path.dirname(botlog)
    rundir = os.path.dirname(out_dir) if os.path.basename(out_dir) == "out" else out_dir
    arm, d = {}, rundir
    for _ in range(4):
        if os.path.isfile(os.path.join(d, "ARM.txt")):
            arm = _kv_file(os.path.join(d, "ARM.txt"))
            break
        d = os.path.dirname(d)
    run = _kv_file(os.path.join(rundir, "RUN.txt"))
    led = {}
    for p in (os.path.join(out_dir, "ledger.jsonl"), os.path.join(rundir, "ledger.jsonl")):
        if os.path.isfile(p):
            with open(p) as f:
                for ln in f:
                    if ln.strip().startswith("{"):
                        try:
                            led = json.loads(ln)
                        except ValueError:
                            continue
            break
    eff = {}
    for fn in sorted(os.listdir(out_dir)) if os.path.isdir(out_dir) else []:
        if fn.endswith(".effcfg.json"):
            eff = _json_file(os.path.join(out_dir, fn))
            break
    m = re.match(r"row (\S+) class (\S+) seed (\d+)", "row " + run.get("row", "")) if run.get("row") else None
    seed = led.get("seed", int(m.group(3)) if m else None)
    knobs = arm.get("knobs")
    return {"pin": arm.get("pin") or run.get("tip") or led.get("bot_commit"),
            "engine": run.get("engine") or ((eff.get("engine") or {}).get("pin") or {}).get("commit", "")[:8] or None,
            "row": arm.get("row") or led.get("scenario") or (m.group(1) if m else None),
            "class": led.get("class") or (m.group(2) if m else None), "seed": seed, "cell": arm.get("cell"), "arm": arm.get("arm"),
            "knobs": sorted(knobs.split(",")) if knobs else [], "config_hash": eff.get("hash"),
            "label": led.get("run_label"), "writes_after_start": led.get("writes_after_start"),
            "ledger": {"pace": led.get("pace"), "load1": led.get("load1"), "verdict": led.get("verdict")}}


def signals_row(botlog):
    ident, scan = signals_identity(botlog), signals_scan(botlog)
    out = {}
    for name in ("min600", "end"):
        snap = scan[name]
        if snap is None:
            out[name] = None
            continue
        r = {k: ident[k] for k in ("pin", "engine", "row", "class", "seed", "cell", "arm", "knobs", "config_hash")}
        r["table"] = snap.pop("table")
        r["label"], r["writes_after_start"] = ident["label"], ident["writes_after_start"]
        r["read"] = name
        r.update(snap)
        r["engine_health"]["ledger"] = ident["ledger"]
        out[name] = r
    return out


def write_signals(botlog, sig=None):
    """Write SIGNALS.min600.json (when the log passed minute 600) and SIGNALS.json (the end) beside out/; returns the paths."""
    out_dir = os.path.dirname(botlog)
    rundir = os.path.dirname(out_dir) if os.path.basename(out_dir) == "out" else out_dir
    sig, paths = sig or signals_row(botlog), []
    for name, fn in (("min600", "SIGNALS.min600.json"), ("end", "SIGNALS.json")):
        if sig[name] is not None:
            p = os.path.join(rundir, fn)
            with open(p, "w") as f:
                json.dump(sig[name], f, indent=1)
                f.write("\n")
            paths.append(p)
    return paths


# One night table: rows = scalar signals, columns = cells, the class control beside its treatments.
TABLE_ROWS = (("clvl_h5", ("pace", "clvl_h5")), ("clvl_h10", ("pace", "clvl_h10")), ("clvl_end", ("pace", "clvl_end")),
              ("game_min", ("game_min",)), ("deaths", ("deaths", "count")), ("deaths/1000min", ("deaths", "per_1000_min")),
              ("flat low no potion", ("deaths", "flat_low_no_potion")), ("deaths/boss run", ("deaths", "per_boss_run")),
              ("refusals", ("refusals", "total")), ("refused step", ("refusals", "minute_counters", "step")), ("refused hold", ("refusals", "minute_counters", "hold")),
              ("potions bought/vh", ("supply", "potions_bought_per_vh")), ("trips/vh", ("supply", "trips_per_vh")),
              ("gold", ("supply", "gold")), ("stall hits", ("stalls", "stall_invariant_hits")), ("paused min", ("stalls", "paused_min")),
              ("weapon problems", ("bow_ammo", "problem_lines")), ("weapon", ("bow_ammo", "weapon")), ("ammo", ("bow_ammo", "ammo")), ("kill time med s", ("time_to_kill", "median_s")),
              ("boss runs", ("boss_attempts", "runs")), ("boss decisions", ("boss_attempts", "decisions")),
              ("life lost/kill", ("life_lost_per_kill",)), ("restarts", ("engine_health", "restarts")), ("nav stuck", ("engine_health", "nav_stuck")))


def _dig(d, path):
    for k in path:
        d = d.get(k) if isinstance(d, dict) else None
    return d


def night_table(sigs, control=()):
    """Text table of SIGNALS.json dicts. Columns are grouped by class; inside a class the control comes first (a cell named in
    `control`, else the cell with the fewest knobs) and is marked (ctl)."""
    by_class = {}
    for s in sigs:
        by_class.setdefault(s.get("class") or "?", []).append(s)
    cols = []
    for cls in sorted(by_class):
        arms = by_class[cls]
        ctl = [a for a in arms if a.get("cell") in control] or [min(arms, key=lambda a: (len(a.get("knobs") or []), str(a.get("cell"))))]
        rest = sorted((a for a in arms if a not in ctl), key=lambda a: (str(a.get("cell")), str(a.get("seed"))))
        cols += [(a, True) for a in ctl] + [(a, False) for a in rest]
    head = ["%s %s%s/%s" % (a.get("class", "?")[:4], a.get("cell"), " (ctl)" if c else "", a.get("seed")) for a, c in cols]
    wid = max([len(h) for h in head] + [8])
    L = ["%-20s " % "signal" + " ".join("%*s" % (wid, h) for h in head)]
    L.append("%-20s " % "pin" + " ".join("%*s" % (wid, str(a.get("pin"))[:8]) for a, _ in cols))
    L.append("%-20s " % "label" + " ".join("%*s" % (wid, str(a.get("label"))) for a, _ in cols))
    L.append("%-20s " % "writes after start" + " ".join("%*s" % (wid, str(a.get("writes_after_start"))) for a, _ in cols))
    for name, path in TABLE_ROWS:
        L.append("%-20s " % name + " ".join("%*s" % (wid, _f(_dig(a, path))) for a, _ in cols))
    return "\n".join(L) + "\n"


def load_signals(paths):
    """SIGNALS.json files (the end read) under files or folders."""
    out = []
    for p in paths:
        if os.path.isfile(p):
            out.append(_json_file(p))
        for dp, dns, fns in os.walk(p):
            dns.sort()
            if "SIGNALS.json" in fns:
                out.append(_json_file(os.path.join(dp, "SIGNALS.json")))
    return [s for s in out if s]


# ---- the attempt table (card attempts, lab redesign A.2): a boss run is the unit, not the arm ----
# Pooled over the stored arm folders (night/ARM/.../out/*bot.log[.zst], ARM.txt, ledger.jsonl). V: reproduces the 2,276
# Andariel runs of the nights 12-24 AD, 12-24 AF and 12-26 RN1.
MIN_PER_SIDE = 8     # arms per cell below which a rate is a read, not a result (R3 6.1)


def wilson(k, n, z=1.96):
    """Wilson score interval (lo, hi) of k kills in n attempts; (None, None) for n == 0."""
    if n <= 0:
        return (None, None)
    p = k / n
    d = 1 + z * z / n
    c = (p + z * z / (2 * n)) / d
    h = z * ((p * (1 - p) / n + z * z / (4 * n * n)) ** 0.5) / d
    return (max(0.0, c - h), min(1.0, c + h))


def _kv(path):
    out = {}
    try:
        with open(path, errors="replace") as f:
            for ln in f:
                k, _, v = ln.rstrip("\n").partition(" ")
                if k and k not in out:
                    out[k] = v
    except OSError:
        pass
    return out


def attempt_arms(paths):
    """Arm folders (they hold ARM.txt) under paths, as [(night, armdir)]; a path that is itself an arm folder counts."""
    out = []
    for root in paths:
        root = os.path.abspath(root)
        if os.path.exists(os.path.join(root, "ARM.txt")):
            out.append((os.path.basename(os.path.dirname(root)), root))
            continue
        for d in sorted(glob.glob(os.path.join(root, "*"))):
            if os.path.exists(os.path.join(d, "ARM.txt")):
                out.append((os.path.basename(root), d))
    return out


def arm_attempts(night, armdir, boss="Andariel"):
    """One arm: its identity (class, cell, pin, knobs) and its `boss run` lines for `boss`; None when the arm has no bot log."""
    logs = sorted(glob.glob(os.path.join(armdir, "*", "out", "*bot.log*")) + glob.glob(os.path.join(armdir, "out", "*bot.log*")))
    if not logs:
        return None
    info = _kv(os.path.join(armdir, "ARM.txt"))
    led = {}
    try:
        with open(os.path.join(os.path.dirname(logs[0]), "ledger.jsonl"), errors="replace") as f:
            led = json.loads(f.readline() or "{}")
    except (OSError, ValueError):
        pass
    cls = led.get("class")
    if not cls:    # an arm still running has no ledger yet; RUN.txt names the class on its `row .. class X seed N` line
        for rt in glob.glob(os.path.join(armdir, "*", "RUN.txt")) + glob.glob(os.path.join(armdir, "RUN.txt")):
            m = re.search(r"\bclass (\w+)", open(rt, errors="replace").read())
            if m:
                cls = m.group(1)
                break
    runs = []
    with _open_log(logs[0]) as f:
        for line in f:
            if '"msg":"boss run"' not in line:
                continue
            try:
                d = json.loads(line)
            except ValueError:
                continue
            if d.get("boss") == boss:
                runs.append(d)
    knobs = [k for k in info.get("knobs", "").split(",") if k]
    return {"night": night, "arm": info.get("arm") or os.path.basename(armdir), "cell": info.get("cell", "?"),
            "class": cls or "?", "pin": (info.get("pin") or led.get("bot_commit") or "?")[:10],
            "knobs": knobs, "runs": len(runs), "kills": sum(1 for r in runs if r.get("killed")),
            "retreat": sum(1 for r in runs if (r.get("class"), r.get("cause"), r.get("detail")) == ("behaviour", "misfire", "retreat")),
            "void": sum(1 for r in runs if r.get("class") == "void")}


def attempt_rows(paths, boss="Andariel"):
    return [a for a in (arm_attempts(n, d, boss) for n, d in attempt_arms(paths)) if a]


def _pool(arms, keyf):
    g = {}
    for a in arms:
        for k in keyf(a):
            e = g.setdefault(k, {"arms": 0, "runs": 0, "kills": 0, "arms_kill": 0, "retreat": 0, "void": 0})
            e["arms"] += 1
            e["runs"] += a["runs"]
            e["kills"] += a["kills"]
            e["arms_kill"] += 1 if a["kills"] else 0
            e["retreat"] += a["retreat"]
            e["void"] += a["void"]
    return g


def attempt_report(arms, boss="Andariel"):
    """Text report: the A.2 table by class, then kill per attempt by class, pin, knob and class+pin with a Wilson interval."""
    L = ["attempt table, boss %s: %d arms, %d runs" % (boss, len(arms), sum(a["runs"] for a in arms)), ""]
    cls = _pool(arms, lambda a: [a["class"]])
    L.append("%-12s %5s %6s %6s %9s %9s %9s" % ("class", "arms", "runs", "armsK", "runs/kill", "retreat", "void"))
    tot = {"arms": 0, "runs": 0, "kills": 0, "arms_kill": 0, "retreat": 0, "void": 0}
    for k, e in sorted(cls.items(), key=lambda kv: kv[1]["runs"] / max(kv[1]["kills"], 1)):
        for x in tot:
            tot[x] += e[x]
        L.append("%-12s %5d %6d %6d %9s %9d %9d" % (k, e["arms"], e["runs"], e["arms_kill"], "%.0f" % (e["runs"] / e["kills"]) if e["kills"] else "-", e["retreat"], e["void"]))
    pct = lambda a, b: "%.0f%%" % (100.0 * a / b) if b else "-"
    L.append("%-12s %5d %6d %6d %9s %9s %9s" % ("All", tot["arms"], tot["runs"], tot["arms_kill"], "%.0f" % (tot["runs"] / tot["kills"]) if tot["kills"] else "-", pct(tot["retreat"], tot["runs"]), pct(tot["void"], tot["runs"])))
    L.append("")
    L.append("kill per attempt (pooled runs; Wilson 95% interval treats runs as independent, they are not: attempts cluster in a hero)")
    L.append("'read' = fewer than %d arms in the cell: a direction, not a result" % MIN_PER_SIDE)
    for title, keyf in (("class", lambda a: [a["class"]]), ("pin", lambda a: [a["pin"]]),
                        ("knob (each knob of the arm; arms with no knob under '-')", lambda a: a["knobs"] or ["-"]),
                        ("class x pin", lambda a: ["%s %s" % (a["class"], a["pin"])])):
        L.append("")
        L.append("by " + title)
        L.append("  %-46s %5s %6s %5s %8s %-16s" % ("cell", "arms", "runs", "kills", "kill/run", "95% interval"))
        for k, e in sorted(_pool(arms, keyf).items()):
            lo, hi = wilson(e["kills"], e["runs"])
            iv = "-" if lo is None else "%.1f%% to %.1f%%" % (100 * lo, 100 * hi)
            rate = "%.2f%%" % (100.0 * e["kills"] / e["runs"]) if e["runs"] else "-"
            L.append("  %-46s %5d %6d %5d %8s %-16s%s" % (k[:46], e["arms"], e["runs"], e["kills"], rate, iv, "  read" if e["arms"] < MIN_PER_SIDE else ""))
    return "\n".join(L) + "\n"


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("paths", nargs="+")
    ap.add_argument("--json", action="store_true")
    ap.add_argument("--panel", action="store_true", help="fixed-age pre-boss panel (hour 5 to 10 window, cumulative to hour 5) per arm")
    ap.add_argument("--write-signals", action="store_true", help="with --panel: write SIGNALS.min600.json and SIGNALS.json into every run folder")
    ap.add_argument("--attempts", action="store_true", help="attempt table and pooled kill per attempt by class, pin and knob from the arm folders (night folders or arm folders)")
    ap.add_argument("--boss", default="Andariel", help="with --attempts: the boss (default Andariel)")
    ap.add_argument("--night-table", action="store_true", help="print one night table from the SIGNALS.json files under the paths (no log read)")
    ap.add_argument("--control", default="", help="with --night-table: comma list of control cells (default: the cell with fewest knobs per class)")
    ap.add_argument("--min-clvl", type=int, default=14, help="clvl from which picker states and holdings count (default 14)")
    a = ap.parse_args(argv)
    if a.attempts:
        arms = attempt_rows(a.paths, a.boss)
        if not arms:
            print("rowmetrics: no arm folder with a bot.log under %s" % a.paths, file=sys.stderr)
            return 2
        if a.json:
            json.dump(arms, sys.stdout, indent=1)
            print()
        else:
            sys.stdout.write(attempt_report(arms, a.boss))
        return 0
    if a.night_table:
        sigs = load_signals(a.paths)
        if not sigs:
            print("rowmetrics: no SIGNALS.json under %s" % a.paths, file=sys.stderr)
            return 2
        sys.stdout.write(night_table(sigs, tuple(c for c in a.control.split(",") if c)))
        return 0
    if a.panel:
        logs = panel_logs(a.paths)
        if not logs:
            print("rowmetrics: no bot.log under %s" % a.paths, file=sys.stderr)
            return 2
        rows = [panel_row(lab, p) for lab, p in logs]
        for r, (_, p) in zip(rows, logs):    # the twelve signals of each arm as `signals` ({min600, end}); the text panel prints death and refusal lines from them
            r["signals"] = signals_row(p)
            if a.write_signals:
                for w in write_signals(p, r["signals"]):
                    print("wrote " + w, file=sys.stderr)
        if a.json:
            json.dump(rows, sys.stdout, indent=1)
            print()
        else:
            sys.stdout.write(panel_table(rows))
        return 0
    dirs = rundirs(a.paths)
    if not dirs:
        print("rowmetrics: no run folder under %s" % a.paths, file=sys.stderr)
        return 2
    res = [hero(d, a.min_clvl) for d in dirs]
    if a.json:
        json.dump(res, sys.stdout, indent=1, default=str)
        print()
    else:
        for r in res:
            sys.stdout.write(table(r))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
