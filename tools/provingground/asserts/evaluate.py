#!/usr/bin/env python3
"""Assert table evaluator: one long arm closes many Verify cards (docs/research/test-scope-plan-2026-12-25.md section 3.2, card tsasserts).

  python3 -I tools/provingground/asserts/evaluate.py [--table FILE] [--repo DIR] [--arms-file FILE] [--card ID] [--json] DIR ...

DIR is a night folder, an arm folder or a run folder; every folder that holds a ledger.jsonl is one arm (RED, GREEN, VOID and
BLOCKED alike: the evaluator never drops an arm by verdict, the table prints arms started, judged, VOID and cut). Read-only,
stdlib only, offline; one streaming pass over each arm's bot.log (.zst by stream through `zstd -dc`), SIGNALS.json when beside it.

The table (asserts.jsonl) holds one JSON object per line: card, name, merge, class, row, knob, label, min_arms, assert, trigger,
note. Lines starting with # are comments. An assert is one of
  {"kind":"count","pattern":RE,"op":">=","n":1}       lines of the bot.log matching RE (regex over the raw JSON line)
  {"kind":"metric","path":"stalls.paused_min","op":">=","value":0}   a SIGNALS.json value (virtual time only)
  {"kind":"vs_control","path":"deaths.per_1000_min","worse":"higher","band":0.5}   treatment arm (knob on) not worse than the
                                                       control arm (knob off, same class, row and pin) by more than band
Verdicts per card and arm: PASS, FAIL, NOT-EXERCISED. NOT-EXERCISED is never PASS and says why:
  - the card's merge commit is not an ancestor of the arm's pin (git merge-base --is-ancestor), or pin or commit unknown;
  - the card's knob does not read on in the arm's effcfg.json;
  - a == 0 assert whose trigger count (count(trigger) >= n, the path was reachable) is not met (a table line with a == 0 assert
    and no trigger is refused when loaded);
  - the arm's run_label is not Earned (table field "label":"any" relaxes it) or writes after start is not 0;
  - an outcome metric on a bundle arm (the arm carries other knobs than the card's own, or the card's knob is not on it) prints
    "bundle, not attributed": it never closes the card;
  - a count >= n shortfall without a trigger that shows the path was reachable.
Wall-time asserts (unit "wall", or a path under wall, elapsed, pace, load1, ledger) are refused when the table is loaded: virtual
time only. A card is PASS when at least min_arms arms PASS and none FAILs; FAIL when any arm FAILs; else NOT-EXERCISED.
"""
import argparse
import glob
import json
import operator
import os
import re
import statistics
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
PG = os.path.dirname(HERE)
sys.path.insert(0, PG)
import rowmetrics as rm  # noqa: E402  (read-only reuse: log opener, identity, signals)

OPS = {">=": operator.ge, ">": operator.gt, "<=": operator.le, "<": operator.lt, "==": operator.eq, "!=": operator.ne}
WALL_SEGMENTS = {"wall", "wall_s", "wall_min", "wall_sec", "elapsed", "pace", "load1", "ledger", "real", "realtime"}
AGE_RE = re.compile(r'"age":(\d+)')
PRUNE = {"snaps", "pg", "scratch", "lab-notes"}


class TableError(Exception):
    pass


# ---------------------------------------------------------------- the table

def _check_assert(a, where):
    kind = a.get("kind")
    if a.get("unit", "virtual") != "virtual":
        raise TableError("%s: wall-time asserts are refused (virtual time only), unit=%r" % (where, a.get("unit")))
    if kind == "count":
        try:
            re.compile(a["pattern"])
        except (KeyError, re.error) as e:
            raise TableError("%s: bad count pattern: %s" % (where, e))
        if a.get("op") not in OPS or not isinstance(a.get("n"), int):
            raise TableError("%s: count needs op in %s and integer n" % (where, "/".join(OPS)))
    elif kind in ("metric", "vs_control"):
        path = a.get("path")
        if not isinstance(path, str) or not path:
            raise TableError("%s: %s needs a path" % (where, kind))
        segs = path.split(".")
        if WALL_SEGMENTS & set(segs) or any(s.endswith("_wall") or s.startswith("wall_") for s in segs):
            raise TableError("%s: wall-time asserts are refused (virtual time only), path %s" % (where, path))
        if kind == "metric" and (a.get("op") not in OPS or "value" not in a):
            raise TableError("%s: metric needs op and value" % where)
        if kind == "vs_control":
            if a.get("worse") not in ("higher", "lower") or not isinstance(a.get("band"), (int, float)):
                raise TableError("%s: vs_control needs worse (higher|lower) and numeric band" % where)
    else:
        raise TableError("%s: unknown assert kind %r" % (where, kind))


def load_table(path):
    rows, seen = [], set()
    with open(path) as f:
        for i, ln in enumerate(f, 1):
            ln = ln.strip()
            if not ln or ln.startswith("#"):
                continue
            where = "%s:%d" % (os.path.basename(path), i)
            try:
                r = json.loads(ln)
            except ValueError as e:
                raise TableError("%s: not JSON: %s" % (where, e))
            for k in ("card", "name", "assert"):
                if k not in r:
                    raise TableError("%s: missing %s" % (where, k))
            if r["card"] in seen:
                raise TableError("%s: duplicate card %s" % (where, r["card"]))
            seen.add(r["card"])
            a = r["assert"]
            _check_assert(a, where)
            if a["kind"] == "count" and a["op"] in ("==", "<=", "<") and a["n"] <= (1 if a["op"] == "<" else 0):
                t = r.get("trigger")
                if not t:
                    raise TableError("%s: a == 0 assert needs a companion trigger (count(trigger) >= n), or absence proves nothing" % where)
            if r.get("trigger"):
                t = r["trigger"]
                try:
                    re.compile(t["pattern"])
                except (KeyError, re.error) as e:
                    raise TableError("%s: bad trigger pattern: %s" % (where, e))
                t.setdefault("n", 1)
            for k in ("class", "row"):
                if k == "row" and r.get(k):
                    re.compile(r[k])
            r.setdefault("label", "Earned")
            r.setdefault("min_arms", 1)
            r["outcome"] = bool(r.get("outcome") or a["kind"] == "vs_control")
            rows.append(r)
    return rows


# ---------------------------------------------------------------- arms

def _ledger(path):
    led = {}
    with open(path) as f:
        for ln in f:
            if ln.strip().startswith("{"):
                try:
                    led = json.loads(ln)
                except ValueError:
                    continue
    return led


def find_arms(paths):
    """One dict per folder that holds a ledger.jsonl (in out/ or beside RUN.txt)."""
    arms, seen = [], set()
    for root in paths:
        for dp, dns, fns in os.walk(os.path.abspath(root)):
            dns[:] = sorted(d for d in dns if d not in PRUNE)
            if "ledger.jsonl" not in fns or dp in seen:
                continue
            seen.add(dp)
            out_dir = dp
            rundir = os.path.dirname(dp) if os.path.basename(dp) == "out" else dp
            logs = sorted(glob.glob(os.path.join(out_dir, "*bot.log*")))
            botlog = logs[0] if logs else None
            ident = rm.signals_identity(botlog or os.path.join(out_dir, "x.bot.log"))
            led = _ledger(os.path.join(out_dir, "ledger.jsonl"))
            eff = {}
            for p in sorted(glob.glob(os.path.join(out_dir, "*.effcfg.json"))):
                eff = rm._json_file(p)
                break
            arms.append({"dir": dp, "rundir": rundir, "botlog": botlog, "ident": ident, "eff": eff,
                         "verdict": led.get("verdict"), "reason": led.get("reason") or "",
                         "id": ident.get("arm") or os.path.basename(rundir)})
    return arms


def arm_stats(arms):
    c = {"started": len(arms), "judged": 0, "green": 0, "red": 0, "void": 0, "cut": 0, "blocked": 0, "other": 0}
    for a in arms:
        v = a["verdict"]
        if v in ("GREEN", "RED"):
            c["judged"] += 1
            c["green" if v == "GREEN" else "red"] += 1
        elif v == "VOID":
            c["void"] += 1
            if "stopped by request" in a["reason"]:
                c["cut"] += 1
        elif v == "BLOCKED":
            c["blocked"] += 1
        else:
            c["other"] += 1
    return c


def baseline_knobs(arms_file):
    out = set()
    try:
        with open(arms_file) as f:
            for ln in f:
                p = ln.split()
                if len(p) == 2 and p[0] == "allow":
                    out.add(p[1])
    except OSError:
        pass
    return out


def knob_names(arm):
    return {k.split("=")[0] for k in arm["ident"].get("knobs") or []}


def knob_on(arm, knob):
    k = (arm["eff"].get("knobs") or {}).get(knob)
    if not isinstance(k, dict):
        return False
    return k.get("value") not in (0, "0", False, "", None, "off")


def is_ancestor(repo, merge, pin, cache):
    key = (merge, pin)
    if key not in cache:
        if not merge or not pin:
            cache[key] = None
        else:
            r = subprocess.run(["git", "-C", repo, "merge-base", "--is-ancestor", merge, pin], capture_output=True)
            cache[key] = True if r.returncode == 0 else (False if r.returncode == 1 else None)
    return cache[key]


# ---------------------------------------------------------------- scanning

def scan_counts(botlog, patterns):
    """{pattern: [count, first_age]} in one pass; the age of a line is the age of the last `minute` line before it."""
    pats = sorted(set(patterns))
    res = {p: [0, None] for p in pats}
    if not pats or not botlog:
        return res
    rx = {p: re.compile(p) for p in pats}
    comb = re.compile("|".join("(?:%s)" % p for p in pats))
    age = 0
    with rm._open_log(botlog) as f:
        for line in f:
            if '"msg":"minute"' in line:
                m = AGE_RE.search(line)
                if m:
                    age = int(m.group(1))
            if comb.search(line):
                for p in pats:
                    if rx[p].search(line):
                        r = res[p]
                        r[0] += 1
                        if r[1] is None:
                            r[1] = age
    return res


def arm_signals(arm, read="end"):
    key = "_sig_" + read
    if key not in arm:
        sig = None
        name = "SIGNALS.json" if read == "end" else "SIGNALS.min600.json"
        p = os.path.join(arm["rundir"], name)
        if os.path.isfile(p):
            sig = rm._json_file(p)
        elif arm["botlog"]:
            sig = rm.signals_row(arm["botlog"]).get(read)
        arm[key] = sig
    return arm[key]


# ---------------------------------------------------------------- evaluation

def _res(row, arm, verdict, note="", count=None, first=None):
    i = arm["ident"]
    return {"card": row["card"], "name": row["name"], "verdict": verdict, "count": count, "first_min": first, "arm": arm["id"],
            "pin": i.get("pin"), "seed": i.get("seed"), "label": i.get("label"), "writes_after_start": i.get("writes_after_start"),
            "note": note, "outcome": row["outcome"], "arm_verdict": arm["verdict"]}


def applies(row, arm):
    i = arm["ident"]
    cls = row.get("class")
    if cls and i.get("class") not in ([cls] if isinstance(cls, str) else cls):
        return False
    if row.get("row") and not re.search(row["row"], i.get("row") or ""):
        return False
    return True


def guard(row, arm, repo, cache, baseline):
    """Reason string when the arm cannot exercise the row, else None."""
    i = arm["ident"]
    if arm["botlog"] is None and row["assert"]["kind"] == "count":
        return "no bot log in the arm folder (verdict %s)" % arm["verdict"]
    if row["label"] != "any":
        if i.get("label") != "Earned":
            return "run label %s, not Earned" % (i.get("label") or "none")
        if i.get("writes_after_start") != 0:
            return "writes after start %s, not 0" % i.get("writes_after_start")
    anc = is_ancestor(repo, row.get("merge"), i.get("pin"), cache)
    if anc is None:
        return "pin %s or merge %s not known to the repo" % ((i.get("pin") or "?")[:10], (row.get("merge") or "?")[:10])
    if not anc:
        return "merge %s is not an ancestor of pin %s" % (row["merge"][:10], (i.get("pin") or "")[:10])
    if row.get("knob") and not knob_on(arm, row["knob"]):
        return "knob %s does not read on in effcfg.json" % row["knob"]
    return None


def attributed(row, arm, baseline):
    k = row.get("knob")
    return bool(k) and (knob_names(arm) - baseline) == {k}


def judge_count(row, arm, counts):
    a, t = row["assert"], row.get("trigger")
    n, first = counts[a["pattern"]]
    tn = counts[t["pattern"]][0] if t else None
    trig = tn is not None and tn >= t["n"]
    ok = OPS[a["op"]](n, a["n"])
    zero = a["op"] in ("==", "<=", "<") and a["n"] <= (1 if a["op"] == "<" else 0)
    if t and not trig:
        return _res(row, arm, "NOT-EXERCISED", "trigger %r count %d < %d: path not reached" % (t["pattern"], tn, t["n"]), n, first)
    if ok:
        return _res(row, arm, "PASS", "", n, first)
    if t or zero:
        return _res(row, arm, "FAIL", "" if not t else "trigger met (%d)" % tn, n, first)
    return _res(row, arm, "NOT-EXERCISED", "count %d < %d and no trigger shows the path was reachable" % (n, a["n"]), n, first)


def judge_metric(row, arm, baseline):
    a = row["assert"]
    sig = arm_signals(arm, a.get("read", "end"))
    v = rm._dig(sig, a["path"].split(".")) if sig else None
    if v is None:
        return _res(row, arm, "NOT-EXERCISED", "metric %s not in SIGNALS" % a["path"])
    if row["outcome"] and not attributed(row, arm, baseline):
        return _res(row, arm, "NOT-EXERCISED", "bundle, not attributed (%s = %s)" % (a["path"], v), v)
    return _res(row, arm, "PASS" if OPS[a["op"]](v, a["value"]) else "FAIL", "%s = %s" % (a["path"], v), v)


def judge_vs_control(row, treat, ctrls, baseline):
    a = row["assert"]
    if not attributed(row, treat, baseline):
        return _res(row, treat, "NOT-EXERCISED", "bundle, not attributed")
    vals = lambda arms: [rm._dig(arm_signals(x, a.get("read", "end")) or {}, a["path"].split(".")) for x in arms]
    tv = [v for v in vals([treat]) if v is not None]
    cv = [v for v in vals(ctrls) if v is not None]
    if not tv:
        return _res(row, treat, "NOT-EXERCISED", "metric %s not in SIGNALS" % a["path"])
    if not cv:
        return _res(row, treat, "NOT-EXERCISED", "no control arm (same class, row, pin, knob off) with metric %s" % a["path"], tv[0])
    c = statistics.median(cv)
    diff = tv[0] - c if a["worse"] == "higher" else c - tv[0]
    ok = diff <= a["band"]
    return _res(row, treat, "PASS" if ok else "FAIL", "%s = %s vs control median %s of %d arm(s), band %s" % (a["path"], tv[0], c, len(cv), a["band"]), tv[0])


def evaluate(rows, arms, repo, baseline=frozenset()):
    cache, results = {}, []
    for arm in arms:
        todo = []
        for row in rows:
            if not applies(row, arm):
                continue
            if row["assert"]["kind"] == "vs_control" and row.get("knob") not in knob_names(arm):
                continue  # a control arm of the pair: it is the baseline, never judged
            why = guard(row, arm, repo, cache, baseline)
            if why:
                results.append(_res(row, arm, "NOT-EXERCISED", why))
            else:
                todo.append(row)
        pats = []
        for row in todo:
            if row["assert"]["kind"] == "count":
                pats.append(row["assert"]["pattern"])
                if row.get("trigger"):
                    pats.append(row["trigger"]["pattern"])
        counts = scan_counts(arm["botlog"], pats) if pats else {}
        for row in todo:
            k = row["assert"]["kind"]
            if k == "count":
                results.append(judge_count(row, arm, counts))
            elif k == "metric":
                results.append(judge_metric(row, arm, baseline))
            else:
                key = (arm["ident"].get("class"), arm["ident"].get("row"), arm["ident"].get("pin"))
                ctrls = [x for x in arms if x is not arm and (x["ident"].get("class"), x["ident"].get("row"), x["ident"].get("pin")) == key
                         and row["knob"] not in knob_names(x) and x["ident"].get("label") == "Earned"
                         and x["ident"].get("writes_after_start") == 0]
                results.append(judge_vs_control(row, arm, ctrls, baseline))
    return results


def card_verdicts(rows, results):
    out = []
    for row in rows:
        rs = [r for r in results if r["card"] == row["card"]]
        n_pass = sum(1 for r in rs if r["verdict"] == "PASS")
        if any(r["verdict"] == "FAIL" for r in rs):
            v = "FAIL"
        elif n_pass >= row["min_arms"]:
            v = "PASS"
        else:
            v = "NOT-EXERCISED"
        out.append({"card": row["card"], "name": row["name"], "verdict": v, "arms_pass": n_pass, "arms_fail": sum(1 for r in rs if r["verdict"] == "FAIL"),
                    "arms_ne": sum(1 for r in rs if r["verdict"] == "NOT-EXERCISED"), "min_arms": row["min_arms"],
                    "outcome_card": row["outcome"]})
    return out


# ---------------------------------------------------------------- output

def render(stats, results, cards):
    L = ["arms started %d, judged %d (GREEN %d, RED %d), VOID %d (cut by request %d), BLOCKED %d, other %d"
         % (stats["started"], stats["judged"], stats["green"], stats["red"], stats["void"], stats["cut"], stats["blocked"], stats["other"]), ""]
    by = {}
    for r in results:
        by.setdefault(r["card"], []).append(r)
    for c in cards:
        L.append("%-13s %-14s %s (%d PASS, %d FAIL, %d NOT-EXERCISED over %d arm(s); needs %d)"
                 % (c["card"], c["name"], c["verdict"], c["arms_pass"], c["arms_fail"], c["arms_ne"], len(by.get(c["card"], [])), c["min_arms"]))
        for r in by.get(c["card"], []):
            cnt = "-" if r["count"] is None else r["count"]
            fm = "-" if r["first_min"] is None else r["first_min"]
            L.append("    %-13s count=%s first_min=%s arm=%s pin=%s seed=%s label=%s writes=%s [%s]%s"
                     % (r["verdict"], cnt, fm, r["arm"], (r["pin"] or "?")[:10], r["seed"], r["label"] or "none", r["writes_after_start"],
                        r["arm_verdict"], (" " + r["note"]) if r["note"] else ""))
    return "\n".join(L)


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("paths", nargs="+")
    ap.add_argument("--table", default=os.path.join(HERE, "asserts.jsonl"))
    ap.add_argument("--repo", default=os.path.abspath(os.path.join(PG, "..", "..")))
    ap.add_argument("--arms-file", default=os.path.join(PG, "arms.txt"))
    ap.add_argument("--card", action="append", help="evaluate only this card id (repeatable)")
    ap.add_argument("--json", action="store_true")
    a = ap.parse_args(argv)
    try:
        rows = load_table(a.table)
    except TableError as e:
        print("asserts: %s" % e, file=sys.stderr)
        return 2
    if a.card:
        rows = [r for r in rows if r["card"] in a.card]
    arms = find_arms(a.paths)
    if not arms:
        print("asserts: no arm (ledger.jsonl) under %s" % a.paths, file=sys.stderr)
        return 2
    results = evaluate(rows, arms, a.repo, baseline_knobs(a.arms_file))
    stats, cards = arm_stats(arms), card_verdicts(rows, results)
    if a.json:
        json.dump({"arms": stats, "cards": cards, "results": results}, sys.stdout, indent=1)
        print()
    else:
        print(render(stats, results, cards))
    return 1 if any(c["verdict"] == "FAIL" for c in cards) else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
