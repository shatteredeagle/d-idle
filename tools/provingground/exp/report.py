#!/usr/bin/env python3
"""One command for an experiment table with provenance (card expreport; lab trust: provenance and one command).

  python3 -I tools/provingground/exp/report.py DIR [--boss Andariel] [--evaluate] [--json]

DIR is a manifest-night folder (MANIFEST.json, MANIFEST.sha256, ARM.txt, seeds.json, run folders with RUN.txt and out/) or a
door-bench out folder (results.tsv, one KEY-VARIANT-SEED run folder each). Read-only, stdlib only, tolerates unfinished runs
(printed as `running`) and arms with no folder yet (`not started`).

Per run, no hand assembly: label (results.json official.label, else ledger run_label), pin (bot_commit or the manifest pin),
manifest hash (MANIFEST.sha256, else `none (door bench)`), seed source (seed-ledger draw experiment + line, a registered block
of data/seeds/heldout.d, the manifest's seeds.json, or `unregistered`), writes after start (ledger), runner verdict (status +
reason prefix) and RUN.txt markers (CAPPED, stopread, stall, rc). Then per group (arm or variant): runs, kills with a Wilson 95%
interval (rowmetrics.wilson), deaths, boss-run attempts from the bot log, and the cancel causes per run
(`boss run cancelled from outside` cause=). --evaluate appends the assert evaluator counts (nice 19 subprocess).
"""
import argparse
import glob
import json
import os
import random
import re
import statistics
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
PG = os.path.dirname(HERE)
REPO = os.path.dirname(os.path.dirname(PG))
sys.path.insert(0, PG)
import rowmetrics  # noqa: E402

SEED_LEDGER = os.environ.get("SEEDPOOL_LEDGER") or os.path.expanduser("~/.cache/andyrecert/seed-ledger.jsonl")
HELDOUT = os.environ.get("EXPREPORT_HELDOUT", os.path.join(REPO, "data/seeds/heldout.d"))


def read(path):
    try:
        with open(path, errors="replace") as f:
            return f.read()
    except OSError:
        return ""


def jload(path):
    try:
        return json.loads(read(path) or "null")
    except ValueError:
        return None


def jsonl(path):
    out = []
    for ln in read(path).splitlines():
        try:
            out.append(json.loads(ln))
        except ValueError:
            pass
    return out


def arm_blocks(path):
    """ARM.txt: blank-line separated `key value` blocks, one per arm seed."""
    blocks, cur = [], {}
    for ln in read(path).splitlines():
        if not ln.strip():
            if cur:
                blocks.append(cur)
            cur = {}
            continue
        k, _, v = ln.partition(" ")
        cur.setdefault(k, v)
    if cur:
        blocks.append(cur)
    return [b for b in blocks if "arm" in b]


def seed_ledger():
    """seed -> (experiment, 1-based line); a seed is spent once."""
    out = {}
    for i, ln in enumerate(read(SEED_LEDGER).splitlines(), 1):
        try:
            d = json.loads(ln)
        except ValueError:
            continue
        out.setdefault(d.get("seed"), (d.get("experiment"), i))
    return out


def heldout_blocks():
    """seed -> 'file:block' for every registered list under data/seeds/heldout.d (registered_before_any_run true)."""
    out = {}
    for f in sorted(glob.glob(os.path.join(HELDOUT, "*.json"))):
        d = jload(f) or {}
        for key, v in d.items():
            if not isinstance(v, dict) or not v.get("registered_before_any_run"):
                continue
            seeds = v.get("seeds")
            groups = seeds.items() if isinstance(seeds, dict) else [("", seeds or [])]
            for name, lst in groups:
                for s in lst if isinstance(lst, list) else []:
                    out.setdefault(s, "%s%s" % (key, "/" + name if name else ""))
    return out


def seed_source(seed, ledger, blocks, night_seeds):
    if seed in ledger:
        return "pool draw %s line %d" % ledger[seed]
    if seed in night_seeds:
        return "registered block %s (seeds.json)" % night_seeds[seed]
    if seed in blocks:
        return "registered block %s" % blocks[seed]
    return "unregistered"


def run_txt(path):
    kv, markers = {}, []
    txt = read(path)
    for ln in txt.splitlines():
        k, _, v = ln.partition(" ")
        kv.setdefault(k, v)
    for pat, name in ((r"CAPPED", "CAPPED"), (r"stop-?read|stopread", "stopread"), (r"stall", "stall")):
        if re.search(pat, txt, re.I):
            markers.append(name)
    return kv, markers


GODUR = re.compile(r"(\d+(?:\.\d+)?)(ms|us|\u00b5s|ns|h|m|s)")
GOUNIT = {"h": 3600.0, "m": 60.0, "s": 1.0, "ms": 1e-3, "us": 1e-6, "\u00b5s": 1e-6, "ns": 1e-9}


def go_seconds(text):
    """Go duration string ('40s', '1m2.5s', '250ms') in seconds; None when it does not parse."""
    t = (text or "").strip()
    parts = GODUR.findall(t)
    if not t or "".join(n + u for n, u in parts) != t:
        return None
    return sum(float(n) * GOUNIT[u] for n, u in parts)


def scan_log(path, boss):
    """One streaming pass over the bot log for `boss`: attempts (`boss run` lines), cancel causes and the continuous per-fight metrics.

    boss_hp_end: bossLife (percent of the boss life left) of the last `boss decision` line with bossLife >= 0 at or before the
    last attempt's end (-1 is unknown and ignored); None when the fight has none.
    attempt_s: `elapsed` of each `boss run` line; ttd_s: `ran` of a `boss run cancelled from outside` line with cause
    `character died` (time into that attempt; the log does not carry a separate death clock).
    potions_used: sum of the drops of the decision lines' `potions` field between consecutive decisions (a rise is a purchase
    and is ignored), a lower bound: potions drunk after the last decision, or between two decisions with a purchase in
    between, are missed. The cancel lines' healing/rejuv counts are holdings, not use, so they are not summed.
    """
    att = kill = 0
    cancels = {}
    ttd = []
    elapsed = []
    hp = None
    last_pot = None
    used = 0
    try:
        with rowmetrics._open_log(path) as f:
            for line in f:
                if '"msg":"boss ' not in line:
                    continue
                try:
                    d = json.loads(line)
                except ValueError:
                    continue
                if d.get("boss") != boss:
                    continue
                m = d.get("msg")
                if m == "boss run":
                    att += 1
                    kill += 1 if d.get("killed") else 0
                    e = go_seconds(d.get("elapsed"))
                    if e is not None:
                        elapsed.append(e)
                elif m == "boss run cancelled from outside":
                    c = re.sub(r"^bot: ", "", d.get("cause") or "?")
                    cancels[c] = cancels.get(c, 0) + 1
                    if c == "character died" and go_seconds(d.get("ran")) is not None:
                        ttd.append(go_seconds(d.get("ran")))
                elif m == "boss decision":
                    bl = d.get("bossLife")
                    if isinstance(bl, (int, float)) and bl >= 0:
                        hp = bl
                    p = d.get("potions")
                    if isinstance(p, (int, float)):
                        if last_pot is not None and p < last_pot:
                            used += last_pot - p
                        last_pot = p
    except OSError:
        pass
    return att, kill, cancels, {"boss_hp_end": hp, "attempt_s": elapsed, "ttd_s": ttd, "potions_used": used if last_pot is not None else None}


def bootstrap_median(xs, n=2000, seed=20261226):
    """(median, lo, hi): percentile bootstrap 95% interval of the median, resampling the values (one per fight)."""
    xs = [x for x in xs if x is not None]
    if not xs:
        return (None, None, None)
    rng = random.Random(seed)
    meds = sorted(statistics.median([xs[rng.randrange(len(xs))] for _ in xs]) for _ in range(n))
    return (statistics.median(xs), meds[int(0.025 * n)], meds[int(0.975 * n) - 1])


def boss_killed(res):
    for a in (res or {}).get("asserts") or []:
        if a.get("kind") == "boss_killed":
            return bool(a.get("ok"))
    return None


def run_row(d, ctx, boss, doorbench, pool=True):
    kv, markers = run_txt(os.path.join(d, "RUN.txt"))
    out = os.path.join(d, "out")
    res0 = jload(os.path.join(out, "results.json")) or {}
    res = (res0.get("results") or [{}])[0] if res0 else {}
    led = (jsonl(os.path.join(out, "ledger.jsonl")) or [{}])[0]
    off = res.get("official") or {}
    m = re.search(r"\bseed (\d+)", kv.get("row", "")) or re.search(r"-(\d+)$", os.path.basename(d))
    seed = int(m.group(1)) if m else res.get("seed")
    km = re.search(r"\bkey (\S+) variant (\S+)", kv.get("row", ""))
    if doorbench:
        full = km.group(2) if km else "?"
        group = full.split("@")[0] if pool else full  # VARIANT@BLOCK (doorbench.py): the blocks of one variant pool unless --by-block
    else:
        group = full = ctx["arm_of_seed"].get(seed, "?")
    rc = kv.get("rc")
    if res:
        verdict = res.get("status") or "?"
        reason = (res.get("reason") or "").split(":")[0]
    elif rc is None:
        verdict, reason = "running", ""
    else:
        verdict, reason = "no result", "rc " + rc
    if rc not in (None, "0", "3") and res:  # 3 = RED row exit (U: seen on every RED door-bench run)
        markers.append("rc " + rc)
    logs = sorted(glob.glob(os.path.join(out, "*bot.log*")))
    att, akill, cancels, cont = scan_log(logs[0], boss) if logs else (0, 0, {}, {})
    stopped = off.get("stopped_on") or ""
    return {
        "dir": os.path.basename(d), "group": group, "key": km.group(1) if km else None, "seed": seed,
        "label": off.get("label") or led.get("run_label") or "-",
        "pin": (off.get("bot_commit") or led.get("bot_commit") or kv.get("tip") or ctx["pin"] or "?")[:10],
        "manifest": ctx["manifest"],
        "seed_source": seed_source(seed, ctx["ledger"], ctx["blocks"], ctx["night_seeds"]),
        "writes": led.get("writes_after_start", "-"),
        "verdict": verdict, "reason": reason, "markers": markers,
        "kill": boss_killed(res), "died": "death" in stopped or (ctx["tsv"].get((km.group(1), full, seed)) == "died" if km else False),
        "attempts": att, "attempt_kills": akill, "cancels": cancels,
        "boss_hp_end": cont.get("boss_hp_end"), "attempt_s": cont.get("attempt_s", []), "ttd_s": cont.get("ttd_s", []),
        "potions_used": cont.get("potions_used"),
        "fight_s": sum(cont.get("attempt_s", [])) or None,  # time in boss runs (sum of `elapsed`), not the whole run
    }


def collect(root, boss, pool=True):
    root = os.path.abspath(root)
    night = os.path.exists(os.path.join(root, "MANIFEST.json"))
    ctx = {"ledger": seed_ledger(), "blocks": heldout_blocks(), "night_seeds": {}, "arm_of_seed": {}, "tsv": {}, "pin": None,
           "manifest": "none (door bench)"}
    layout = "door bench"
    pending = []
    if night:
        layout = "manifest night"
        man = jload(os.path.join(root, "MANIFEST.json")) or {}
        ctx["pin"] = man.get("pin")
        h = read(os.path.join(root, "MANIFEST.sha256")).split()
        ctx["manifest"] = h[0][:12] if h else "none (MANIFEST.sha256 missing)"
        sj = (jload(os.path.join(root, "seeds.json")) or {}).get("andyrecert_g1", {}).get("seeds", {})
        for name, lst in sj.items():
            for s in lst:
                ctx["night_seeds"][s] = name
        for b in arm_blocks(os.path.join(root, "ARM.txt")):
            try:
                ctx["arm_of_seed"][int(b.get("seed"))] = b["arm"]
            except (TypeError, ValueError):
                pass
    else:
        for ln in read(os.path.join(root, "results.tsv")).splitlines():
            f = ln.split("\t")
            if len(f) > 4 and f[3].isdigit():
                ctx["tsv"][(f[0], f[2], int(f[3]))] = f[4]
    dirs = sorted(p for p in glob.glob(os.path.join(root, "*")) if os.path.isdir(p)
                  and (os.path.exists(os.path.join(p, "RUN.txt")) or os.path.isdir(os.path.join(p, "out"))))
    rows = [run_row(d, ctx, boss, not night, pool) for d in dirs]
    if night:
        have = {r["seed"] for r in rows}
        for s, arm in sorted(ctx["arm_of_seed"].items()):
            if s not in have:
                pending.append({"group": arm, "seed": s, "verdict": "not started"})
    return {"dir": root, "layout": layout, "manifest": ctx["manifest"], "boss": boss, "rows": rows, "pending": pending}


def groups(rep):
    g = {}
    for r in rep["rows"]:
        e = g.setdefault(r["group"], {"runs": 0, "done": 0, "running": 0, "kills": 0, "deaths": 0, "attempts": 0,
                                      "attempt_kills": 0, "cancels": {}, "hp": [], "fight_s": [], "potions": [], "att": [], "ttd": []})
        e["runs"] += 1
        if r["verdict"] in ("running", "no result"):
            e["running"] += 1
            continue
        e["done"] += 1
        e["kills"] += 1 if r["kill"] else 0
        e["deaths"] += 1 if r["died"] else 0
        e["attempts"] += r["attempts"]
        e["attempt_kills"] += r["attempt_kills"]
        e["hp"].append(r["boss_hp_end"])
        e["fight_s"].append(r["fight_s"])
        e["potions"].append(r["potions_used"])
        e["att"].append(r["attempts"])
        e["ttd"] += r["ttd_s"]
        for c, n in r["cancels"].items():
            e["cancels"][c] = e["cancels"].get(c, 0) + n
    return g


def f1(x):
    return "-" if x is None else "%.1f" % x


def iv(k, n):
    lo, hi = rowmetrics.wilson(k, n)
    return "-" if lo is None else "%.0f%%-%.0f%%" % (100 * lo, 100 * hi)


def render(rep):
    L = ["%s: %s" % (rep["layout"], rep["dir"]), "manifest hash %s, boss %s" % (rep["manifest"], rep["boss"]), ""]
    hdr = "%-44s %-10s %-10s %-7s %-14s %-40s %-6s %-30s %s"
    L.append(hdr % ("run", "label", "pin", "seed", "group", "seed source", "writes", "runner verdict", "markers"))
    for r in rep["rows"]:
        v = r["verdict"] + (" (%s)" % r["reason"] if r["reason"] else "")
        L.append(hdr % (r["dir"][-44:], r["label"], r["pin"], r["seed"], r["group"][:14], r["seed_source"][:40], r["writes"], v[:30],
                        ",".join(r["markers"]) or "-"))
    for p in rep["pending"]:
        L.append("%-44s %-10s %-10s %-7s %-14s %s" % ("(no folder)", "-", "-", p["seed"], p["group"][:14], "not started"))
    L += ["", "by group (kill/run over finished runs; Wilson 95%; attempts = boss run lines of the bot log)"]
    L.append("%-34s %5s %5s %5s %9s %-10s %6s %8s %8s  %s" % ("group", "runs", "done", "kills", "kill/run", "95%", "deaths", "attempts",
                                                              "a-kills", "cancel causes per run"))
    for name, e in sorted(groups(rep).items()):
        rate = "%.0f%%" % (100.0 * e["kills"] / e["done"]) if e["done"] else "-"
        cc = ", ".join("%s %.2f" % (c, n / e["done"]) for c, n in sorted(e["cancels"].items())) if e["done"] else "-"
        L.append("%-34s %5d %5d %5d %9s %-10s %6d %8d %8d  %s" % (name[:34], e["runs"], e["done"], e["kills"], rate,
                                                                    iv(e["kills"], e["done"]), e["deaths"], e["attempts"],
                                                                    e["attempt_kills"], cc))
        for lab, key in (("boss HP left at end of last attempt, %", "hp"), ("fight duration, s", "fight_s"), ("potions used per fight", "potions"),
                         ("attempts per fight", "att")):
            m, lo, hi = bootstrap_median(e[key])
            L.append("%-34s   %-40s median %s (95%% boot %s to %s) over %d fights" % ("", lab, f1(m), f1(lo), f1(hi),
                                                                                    len([x for x in e[key] if x is not None])))
        if e["ttd"]:
            L.append("%-34s   %-40s median %s over %d deaths" % ("", "time into attempt at death, s", f1(statistics.median(e["ttd"])), len(e["ttd"])))
        if e["running"]:
            L.append("%-34s %d running" % ("", e["running"]))
    return "\n".join(L) + "\n"


def evaluate(path):
    """Assert evaluator as a nice 19 subprocess; the per-card verdict counts."""
    cmd = ["nice", "-n", "19", sys.executable, "-I", os.path.join(PG, "asserts", "evaluate.py"), "--json", path]
    try:
        p = subprocess.run(cmd, capture_output=True, text=True, timeout=1800)
    except (OSError, subprocess.TimeoutExpired) as e:
        return {"error": str(e)}
    try:
        d = json.loads(p.stdout)
    except ValueError:
        return {"error": (p.stderr or p.stdout).strip()[:300] or "no output (rc %d)" % p.returncode}
    by = {}
    for r in d.get("results", []):
        c = by.setdefault(r["card"], {"PASS": 0, "FAIL": 0, "NOT-EXERCISED": 0})
        c[r["verdict"]] = c.get(r["verdict"], 0) + 1
    return {"arms": d.get("arms"), "cards": [dict(card=c["card"], verdict=c["verdict"], **by.get(c["card"], {})) for c in d.get("cards", [])]}


def render_eval(ev):
    if "error" in ev:
        return "\nevaluator: %s\n" % ev["error"]
    L = ["", "evaluator (tools/provingground/asserts/evaluate.py)"]
    for c in ev["cards"]:
        L.append("  %-14s %-14s %d PASS, %d FAIL, %d NOT-EXERCISED" % (c["card"], c["verdict"], c.get("PASS", 0), c.get("FAIL", 0),
                                                                        c.get("NOT-EXERCISED", 0)))
    return "\n".join(L) + "\n"


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("dir")
    ap.add_argument("--boss", default="Andariel")
    ap.add_argument("--evaluate", action="store_true")
    ap.add_argument("--json", action="store_true")
    ap.add_argument("--by-block", action="store_true", help="group door bench VARIANT@BLOCK runs per block (default: pooled per variant)")
    a = ap.parse_args(argv)
    if not os.path.isdir(a.dir):
        print("expreport: %s is not a folder" % a.dir, file=sys.stderr)
        return 2
    rep = collect(a.dir, a.boss, not a.by_block)
    if not rep["rows"] and not rep["pending"]:
        print("expreport: no run folder under %s" % a.dir, file=sys.stderr)
        return 2
    rep["groups"] = groups(rep)
    ev = evaluate(a.dir) if a.evaluate else None
    if a.json:
        if ev is not None:
            rep["evaluator"] = ev
        json.dump(rep, sys.stdout, indent=1)
        print()
    else:
        sys.stdout.write(render(rep))
        if ev is not None:
            sys.stdout.write(render_eval(ev))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
