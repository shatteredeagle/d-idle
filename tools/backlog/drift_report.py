#!/usr/bin/env python3
"""Read-only balance report: share of MERGED work and of open NOW/NEXT cards by class. Always exits 0 (a report, not a gate).

  python3 -I tools/backlog/drift_report.py [--repo DIR] [--ref origin/main] [--weeks 8]

Classes: player-facing, pilot+evidence, infra, other.
Class of a card:
  1. its `serves:` key when present (TASK-76000): player:* -> player-facing; evidence, bot-pilot -> pilot+evidence;
     infra -> infra; upstream -> other; any other value -> other. A missing key is absent, not an error.
  2. else the lane label + keyword rule below. [U] The ADR 0036 audit's own rule is not written down in the repo
     (docs/adr/0036 and docs/research have no 51% / 11% method), so this is derived from the lane labels:
       lane-ui                                  -> player-facing
       lane-bot/hero/lab/decomp                 -> pilot+evidence, unless a title keyword (player, app, ui, release,
                                                   installer, tutorial, onboarding, vault, shop) says player-facing
       lane-ops/ship/api/core                   -> infra
       no lane label                            -> other
Merged work [U choice]: a first-parent merge on --ref whose subject is "Merge agent/<branch>"; the branch maps to cards
through their `branch:` (or `card:`) key; each card counts once, in the ISO week of its first merge. Open work: cards
with status not Done/Deferred/Dark/Verify and `lane: now` or `lane: next`.
ALERT: lines when the pilot+evidence share of merges (per week and over all weeks shown) or of NOW/NEXT exceeds
`pilot_evidence_max_percent` in tools/backlog/drift-thresholds.json (placeholder, the owner sets it).

Wiring (proposed, not in this lane): the coordinator tick, ~/code/d2lod-ops/tools/tickcore.py, has a command table
(line ~39, key "drift"). Add next to it:
  "balance": f"test -f {BOT}/tools/backlog/drift_report.py && python3 -I {BOT}/tools/backlog/drift_report.py --repo {BOT} | grep '^ALERT:'; echo BALANCE-END",
and print the ALERT lines like the DRIFT block (tickcore.py ~line 226 and ~282).
Standard library only.
"""
import argparse
import json
import re
import subprocess
import sys
from collections import defaultdict
from datetime import date
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from check import parse  # noqa: E402

CLASSES = ["player-facing", "pilot+evidence", "infra", "other"]
PLAYER_KW = re.compile(r"(?i)\b(player|app|ui|release|installer|tutorial|onboarding|vault|shop)\b")
CLOSED = {"done", "deferred", "dark", "verify"}


def serves_class(v):
    v = str(v).strip().strip("\"'").lower()
    if v.startswith("player"):
        return "player-facing"
    if v in ("evidence", "bot-pilot"):
        return "pilot+evidence"
    if v == "infra":
        return "infra"
    return "other"


def classify(fm):
    if fm.get("serves"):
        return serves_class(fm["serves"])
    labels = {str(x) for x in fm["_lists"].get("labels", [])}
    if "lane-ui" in labels:
        return "player-facing"
    if labels & {"lane-bot", "lane-hero", "lane-lab", "lane-decomp"}:
        return "player-facing" if PLAYER_KW.search(str(fm.get("title", ""))) else "pilot+evidence"
    if labels & {"lane-ops", "lane-ship", "lane-api", "lane-core"}:
        return "infra"
    return "other"


def load_cards(repo):
    cards = []
    for f in sorted((Path(repo) / "backlog" / "tasks").glob("*.md")):
        fm = parse(f)
        if fm:
            cards.append(fm)
    return cards


def merges(repo, ref):
    r = subprocess.run(["git", "-C", str(repo), "log", ref, "--first-parent", "--format=%cs\t%s"],
                       capture_output=True, text=True)
    out = []
    for ln in r.stdout.splitlines():
        d, _, s = ln.partition("\t")
        m = re.match(r"Merge (?:branch )?'?agent/([\w.\-]+)", s)
        if m:
            out.append((d, m.group(1)))
    return out


def lane_of(fm):
    return str(fm.get("lane", "")).strip("\"'")


def weekly(cards, merge_list):
    by_branch = defaultdict(list)
    for fm in cards:
        for key in ("branch", "card"):
            v = str(fm.get(key, "")).strip("\"'")
            v = v[len("agent/"):] if v.startswith("agent/") else v
            if v:
                by_branch[v].append(fm)
    seen, weeks = set(), defaultdict(lambda: dict.fromkeys(CLASSES, 0))
    for d, br in reversed(merge_list):  # oldest first, so the first merge wins
        y, w, _ = date.fromisoformat(d).isocalendar()
        for fm in by_branch.get(br, []):
            tid = fm.get("id")
            if tid in seen:
                continue
            seen.add(tid)
            weeks[f"{y}-W{w:02d}"][classify(fm)] += 1
    return weeks


def open_split(cards):
    c = dict.fromkeys(CLASSES, 0)
    for fm in cards:
        if lane_of(fm) in ("now", "next") and str(fm.get("status", "")).strip("\"'").lower() not in CLOSED:
            c[classify(fm)] += 1
    return c


def pct(n, tot):
    return 100.0 * n / tot if tot else 0.0


def row(label, c):
    tot = sum(c.values())
    return f"{label:<10} {tot:>5} " + " ".join(f"{c[k]:>4} {pct(c[k], tot):>3.0f}%" for k in CLASSES)


def report(repo, ref, nweeks, thr_path):
    cards = load_cards(repo)
    weeks = weekly(cards, merges(repo, ref))
    keys = sorted(weeks)[-nweeks:]
    thr = 50
    try:
        thr = float(json.loads(Path(thr_path).read_text())["pilot_evidence_max_percent"])
    except (OSError, ValueError, KeyError):
        print(f"note: no usable {thr_path}, using {thr}")
    out = [f"{'week':<10} {'total':>5} " + " ".join(f"{k[:10]:>9}" for k in CLASSES)]
    allw = dict.fromkeys(CLASSES, 0)
    alerts = []
    for k in keys:
        out.append(row(k, weeks[k]))
        for c in CLASSES:
            allw[c] += weeks[k][c]
        t = sum(weeks[k].values())
        if t and pct(weeks[k]["pilot+evidence"], t) > thr:
            alerts.append(f"ALERT: pilot+evidence is {pct(weeks[k]['pilot+evidence'], t):.0f}% of merges in {k} (max {thr:.0f}%)")
    out.append(row("merged", allw))
    op = open_split(cards)
    out.append(row("NOW/NEXT", op))
    if sum(allw.values()) and pct(allw["pilot+evidence"], sum(allw.values())) > thr:
        alerts.append(f"ALERT: pilot+evidence is {pct(allw['pilot+evidence'], sum(allw.values())):.0f}% of merges over {len(keys)} weeks (max {thr:.0f}%)")
    if sum(op.values()) and pct(op["pilot+evidence"], sum(op.values())) > thr:
        alerts.append(f"ALERT: pilot+evidence is {pct(op['pilot+evidence'], sum(op.values())):.0f}% of open NOW/NEXT cards (max {thr:.0f}%)")
    return out + alerts


def main():
    here = Path(__file__).resolve().parent
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", default=str(here.parent.parent))
    ap.add_argument("--ref", default="origin/main")
    ap.add_argument("--weeks", type=int, default=8)
    ap.add_argument("--thresholds", default=str(here / "drift-thresholds.json"))
    a = ap.parse_args()
    print("\n".join(report(a.repo, a.ref, a.weeks, a.thresholds)))
    return 0


if __name__ == "__main__":
    sys.exit(main())
