#!/usr/bin/env python3
"""Derive the priority of OPEN cards from their lane and tier (docs/backlog-howto.md, "Labels and fields").

  python3 -I tools/backlog/prio_sync.py [--write] [--root DIR]

Open = Proposed, To Do, In Progress, Queued, Deferred (Dark, Verify and Done cards are never touched). Rules, first match wins:
  lane parked, or status Deferred -> low   (howto: low = parked or nice to have)
  tier label T0 or T1             -> high
  tier label T2 or T3             -> medium
  tier label T4 or T5             -> low
  lane now                        -> high
  lane later                      -> low
  anything else                   -> the card keeps its priority (a hand-set `high` = blocks a gate stays)
Dry run by default; --write rewrites the one `priority:` line (no CLI noise). The assignee set is closed
(pro-runner, credit-runner, live-agent, user; check.py), so agent names stay in `agent:` and `branch:`; open cards with no
assignee are listed, not filled. Standard library only.
"""
import argparse
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
OPEN = {"Proposed", "To Do", "In Progress", "Queued", "Deferred"}
TIER = {"T0": "high", "T1": "high", "T2": "medium", "T3": "medium", "T4": "low", "T5": "low"}
LANE = {"parked": "low", "now": "high", "later": "low"}


def fields(text):
    m = re.match(r"---\n(.*?\n)---\n", text, re.S)
    fm = m.group(1) if m else ""
    g = lambda k: (re.search(rf"^{k}: *(.*)$", fm, re.M) or [None, ""])[1].strip().strip("'\"")
    return {
        "id": g("id"), "status": g("status"), "lane": g("lane"), "priority": g("priority"), "card": g("card"),
        "tiers": re.findall(r"^  - (T[0-5])$", fm, re.M),
        "assignee": bool(re.search(r"^assignee:\n  - ", fm, re.M)),
    }


def wanted(c):
    """The derived priority, or None to keep."""
    if c["status"] == "Deferred" or c["lane"] == "parked":
        return "low"
    for t in c["tiers"]:
        return TIER[t]
    return LANE.get(c["lane"])


def plan(root):
    changes, unassigned = [], []
    for f in sorted((root / "backlog" / "tasks").glob("task-*.md")):
        text = f.read_text()
        c = fields(text)
        if c["status"] not in OPEN:
            continue
        if not c["assignee"]:
            unassigned.append(c["card"] or c["id"])
        w = wanted(c)
        if w and w != c["priority"]:
            changes.append((f, c["card"] or c["id"], c["priority"] or "-", w))
    return changes, unassigned


def set_priority(text, value):
    if re.search(r"^priority:.*$", text, re.M):
        return re.sub(r"^priority:.*$", f"priority: {value}", text, count=1, flags=re.M)
    return re.sub(r"^(ordinal:)", rf"priority: {value}\n\1", text, count=1, flags=re.M)


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--write", action="store_true")
    ap.add_argument("--root", default=str(ROOT))
    a = ap.parse_args(argv)
    changes, unassigned = plan(Path(a.root))
    for f, card, old, new in changes:
        print(f"{card}: {old} -> {new}")
        if a.write:
            f.write_text(set_priority(f.read_text(), new))
    if unassigned:
        print("open cards without an assignee: " + ", ".join(unassigned))
    print(f"prio_sync: {len(changes)} priority change(s)" + ("" if a.write else " (dry run; --write applies)"))
    return 0


if __name__ == "__main__":
    sys.exit(main())
