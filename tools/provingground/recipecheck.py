#!/usr/bin/env python3
"""Night recipe launcher checks (card tsrecipe): offline dry-run, no game, no slot.

  recipecheck.py check  RECIPE [--ledger FILE ...] [--seed-ledger FILE] [--tree DIR] [--arms FILE] [--scenarios DIR]
  recipecheck.py report RECIPE [--ledger FILE ...] [--tree DIR]

--tree is the pin's checkout (default: the repo of this script); the seed register is read from it. Format: recipes/README.md.
A recipe naming seeds of a weekly pool (data/seeds/heldout.d/labpool-*.json) must carry `manifest` (the hash of its seedpool.py
draw); a pool seed that was not drawn, or was drawn under another manifest, is refused.
"""
import argparse
import glob
import json
import os
import re
import subprocess
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import seedpool  # noqa: E402  (weekly pool and its spent ledger, card labpool)

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.abspath(os.path.join(HERE, "..", ".."))
FRESH_LIMIT = 6000
REGISTER = "data/seeds/heldout.json"


def collect_seeds(node, out, key=None):
    """Every integer under a `seeds` key (list, or dict of lists) of the register."""
    if isinstance(node, dict):
        for k, v in node.items():
            collect_seeds(v, out, k)
    elif isinstance(node, list):
        if key == "seeds":
            out.update(x for x in node if isinstance(x, int) and not isinstance(x, bool))
        else:
            for v in node:
                collect_seeds(v, out, key if key == "seeds" else None)
    if isinstance(node, dict) and key == "seeds":
        for v in node.values():
            if isinstance(v, list):
                out.update(x for x in v if isinstance(x, int) and not isinstance(x, bool))


def load_register(tree):
    """-> (set of registered seeds, error or None)."""
    base = os.path.join(tree, REGISTER)
    if not os.path.isfile(base):
        return set(), "seed register %s is not in the pin's checkout" % REGISTER
    seeds = set()
    files = [base] + sorted(glob.glob(os.path.join(os.path.dirname(base), "heldout.d", "*.json")))
    for f in files:
        try:
            collect_seeds(json.load(open(f)), seeds)
        except ValueError as e:
            return set(), "seed register %s is not valid JSON (%s)" % (os.path.relpath(f, tree), e)
    return seeds, None


def load_spent(ledgers):
    """-> {row: {seed: n lines}} from ledger.jsonl files."""
    spent = {}
    for fn in ledgers:
        for line in open(fn, errors="replace"):
            try:
                r = json.loads(line)
            except ValueError:
                continue
            if isinstance(r, dict) and r.get("scenario") and isinstance(r.get("seed"), int):
                d = spent.setdefault(r["scenario"], {})
                d[r["seed"]] = d.get(r["seed"], 0) + 1
    return spent


def parse_arms(path):
    arms = {}
    for line in open(path):
        f = line.split("#", 1)[0].split()
        if len(f) >= 4 and f[0] == "arm":
            knobs = {}
            for part in f[3].split(","):
                if part.strip():
                    k, _, v = part.partition("=")
                    knobs[k.strip()] = v.strip()
            arms[f[1]] = knobs
    return arms


def knobs3way_check(arms_file, scen_dir):
    cmd = ["bash", os.path.join(HERE, "knobs3way.sh"), "check", "--arms", arms_file]
    if scen_dir:
        cmd += ["--scenarios", scen_dir]
    r = subprocess.run(cmd, capture_output=True, text=True)
    return [l[len("FAIL: "):] for l in r.stdout.splitlines() if l.startswith("FAIL: ")] if r.returncode else []


def group_seed_need(g):
    s = g.get("seeds")
    if isinstance(s, list):
        return len(s)
    return s if isinstance(s, int) and not isinstance(s, bool) else 0


def pool_state(a):
    """-> (pool seeds, pool ledger {seed: record}, error or None) for the weekly pools of the pin's checkout (card labpool)."""
    files = seedpool.pool_files(a.tree)
    if not files:
        return set(), {}, None
    try:
        pool = {s for _, s in seedpool.load_pools(files)}
        return pool, seedpool.load_ledger(getattr(a, "seed_ledger", None) or seedpool.default_ledger()), None
    except seedpool.Refused as e:
        return set(), {}, "seed pool: %s" % e


def pool_check(rec, pool, drawn):
    """Refusals for explicit seeds of the pool: each must be drawn, with the manifest hash this recipe carries."""
    bad, manifest = [], rec.get("manifest")
    for g in rec.get("groups", []):
        s = g.get("seeds")
        for x in (s if isinstance(s, list) else []):
            if x not in pool:
                continue
            r = drawn.get(x)
            if r is None:
                bad.append("%s: pool seed %s was not drawn (seedpool.py draw EXPERIMENT MANIFEST --n N first)" % (g.get("id"), x))
            elif manifest != r["manifest"]:
                bad.append("%s: pool seed %s was drawn by experiment %s with manifest %s; this recipe carries manifest %s"
                           % (g.get("id"), x, r["experiment"], r["manifest"], manifest))
    return bad


def seed_report(rec, registered, spent, pool=frozenset()):
    """-> (report lines, refusal list). Explicit seeds are checked, counts are drawn from what is left; pool seeds are
    handed out only by seedpool.py, never by a count."""
    lines, bad = [], []
    by_row = {}
    for g in rec.get("groups", []):
        by_row.setdefault(g.get("row"), []).append(g)
    for row, gs in sorted(by_row.items(), key=lambda x: str(x[0])):
        used = spent.get(row, {})
        unspent = registered - set(used) - set(pool)
        explicit, seen = [], set()
        for g in gs:
            s = g.get("seeds")
            if isinstance(s, list):
                for x in s:
                    if x not in registered:
                        bad.append("%s: seed %s is not in the register (Unverified)" % (g.get("id"), x))
                    elif x in used:
                        bad.append("%s: seed %s already spent on row %s (%d ledger line(s))" % (g.get("id"), x, row, used[x]))
                    if x in seen:
                        bad.append("%s: seed %s used twice on row %s; a seed is spent once" % (g.get("id"), x, row))
                    seen.add(x)
                    explicit.append(x)
        wanted = sum(g["seeds"] for g in gs if isinstance(g.get("seeds"), int) and not isinstance(g.get("seeds"), bool))
        free = len(unspent - seen)
        lines.append("seeds row %s: registered %d, spent %d, unspent %d, night wants %d explicit + %d drawn"
                     % (row, len(registered), len(used), len(unspent), len(explicit), wanted))
        if wanted > free:
            bad.append("row %s: night needs %d unspent seed(s) beyond the explicit ones, only %d exist" % (row, wanted, free))
    return lines, bad


def check(rec, a):
    bad, info = [], []
    if rec.get("version") != "didle.recipe/1":
        bad.append("version must be didle.recipe/1")
    pin = rec.get("pin")
    if not (isinstance(pin, str) and re.fullmatch(r"[0-9a-f]{7,40}", pin)):
        bad.append("pin must be one commit hash (7 to 40 hex)")
    groups = rec.get("groups")
    if not isinstance(groups, list) or not groups:
        return ["groups must be a non-empty list"], info
    pins = {pin} if isinstance(pin, str) else set()
    for g in groups:
        if "pin" in g:
            pins.add(g["pin"])
    if len(pins) > 1:
        bad.append("mixed pins in one night (%d: %s); one pin per night" % (len(pins), ", ".join(sorted(map(str, pins)))))
    window, pace = rec.get("window_min"), rec.get("pace", 10.0)
    if not (isinstance(window, (int, float)) and window > 0):
        bad.append("window_min must be a positive number")
        window = 0
    ids = {}
    arms = parse_arms(a.arms)
    for g in groups:
        gid = g.get("id")
        if not gid or gid in ids:
            bad.append("group id missing or repeated: %r" % gid)
        ids[gid] = g
        kind = g.get("kind")
        if kind not in ("control", "dark"):
            bad.append("%s: kind must be control or dark" % gid)
        for k in ("class", "row", "arm"):
            if not g.get(k):
                bad.append("%s: %s is required" % (gid, k))
        n = group_seed_need(g)
        if n < 1:
            bad.append("%s: seeds must be a count or a list of at least one" % gid)
        cap, read, sent = g.get("cap_virtual_min"), g.get("stop_at_read"), g.get("sentinels")
        if not all(isinstance(x, (int, float)) and not isinstance(x, bool) for x in (cap, read, sent)):
            bad.append("%s: cap_virtual_min, stop_at_read and sentinels are required numbers" % gid)
            continue
        if read > cap:
            bad.append("%s: stop_at_read %s is beyond cap_virtual_min %s" % (gid, read, cap))
        if not 1 <= sent <= max(n, 1):
            bad.append("%s: sentinels must be 1..seeds (one sentinel per group runs on)" % gid)
        fresh = g.get("start", "fresh") != "earned-save"
        if fresh and cap >= FRESH_LIMIT:
            bad.append("%s: fresh arm of %s virtual min cannot finish in a window (6000-minute rows need an earned save: start=earned-save, S2)" % (gid, cap))
        elif window and cap > window * pace:
            bad.append("%s: cap %s virtual min exceeds window %s x pace %s = %s" % (gid, cap, window, pace, window * pace))
        elif window:
            info.append("budget %s: cap %s <= %s virtual min (window %s x pace %s); at the median pace 13.6 it ends in %.0f wall min"
                        % (gid, cap, window * pace, window, pace, cap / 13.6))
        knobs = arms.get(g.get("arm"))
        if knobs is None:
            bad.append("%s: arm %r is not declared in arms.txt" % (gid, g.get("arm")))
        if kind == "dark":
            k = g.get("knob")
            if not (isinstance(k, str) and k and "," not in k):
                bad.append("%s: a dark group names exactly one knob" % gid)
            elif knobs is not None and k not in knobs:
                bad.append("%s: arm %s does not carry knob %s" % (gid, g.get("arm"), k))
            c = ids.get(g.get("control")) or next((x for x in groups if x.get("id") == g.get("control")), None)
            if not c or c.get("kind") != "control" or (c.get("class"), c.get("row")) != (g.get("class"), g.get("row")):
                bad.append("%s: control must name a control group of the same class and row (shared control)" % gid)
        elif kind == "control" and g.get("knob"):
            bad.append("%s: a control group carries no knob" % gid)
    bad += knobs3way_check(a.arms, a.scenarios)
    registered, err = load_register(a.tree)
    if err:
        bad.append("UNVERIFIED: " + err)
    pool, drawn, perr = pool_state(a)
    if perr:
        bad.append("UNVERIFIED: " + perr)
    lines, sb = seed_report(rec, registered, load_spent(a.ledger), pool)
    info += lines
    bad += sb
    bad += pool_check(rec, pool, drawn)
    info.append("arms %d over %d group(s), slots %s" % (sum(group_seed_need(g) for g in groups), len(groups), rec.get("slots", 12)))
    return bad, info


def main():
    p = argparse.ArgumentParser()
    p.add_argument("mode", choices=["check", "report"])
    p.add_argument("recipe")
    p.add_argument("--ledger", action="append", default=[])
    p.add_argument("--seed-ledger", default=None, help="pool spent ledger (default env SEEDPOOL_LEDGER or ~/.cache/andyrecert/seed-ledger.jsonl)")
    p.add_argument("--tree", default=REPO)
    p.add_argument("--arms", default=os.path.join(HERE, "arms.txt"))
    p.add_argument("--scenarios", default=None)
    a = p.parse_args()
    try:
        rec = json.load(open(a.recipe))
    except (OSError, ValueError) as e:
        sys.exit("recipecheck: %s: %s" % (a.recipe, e))
    if a.mode == "report":
        registered, err = load_register(a.tree)
        print("\n".join(seed_report(rec, registered, load_spent(a.ledger))[0]))
        print(("UNVERIFIED: " + err) if err else "register present")
        return 0
    bad, info = check(rec, a)
    for l in info:
        print(l)
    for b in bad:
        print("REFUSED: " + b)
    print("recipecheck: %s: %s (%d refusal(s))" % (rec.get("night", "?"), "REFUSED" if bad else "ok", len(bad)))
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main())
