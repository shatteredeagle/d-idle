#!/usr/bin/env python3
"""Per-hero metrics table for one or more recert run folders (docs/process/progression-levers-2026-12-11.md sections 3-4).

  python3 -I tools/provingground/rowmetrics.py [--json] [--min-clvl 14] RUNDIR|NIGHTDIR ...
  python3 -I tools/provingground/rowmetrics.py --panel [--json] DIR ...   (fixed-age pre-boss panel per arm, panel_scan below)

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
    return "\n".join(L) + "\n"


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("paths", nargs="+")
    ap.add_argument("--json", action="store_true")
    ap.add_argument("--panel", action="store_true", help="fixed-age pre-boss panel (hour 5 to 10 window, cumulative to hour 5) per arm")
    ap.add_argument("--min-clvl", type=int, default=14, help="clvl from which picker states and holdings count (default 14)")
    a = ap.parse_args(argv)
    if a.panel:
        logs = panel_logs(a.paths)
        if not logs:
            print("rowmetrics: no bot.log under %s" % a.paths, file=sys.stderr)
            return 2
        rows = [panel_row(lab, p) for lab, p in logs]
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
