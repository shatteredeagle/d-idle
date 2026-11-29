#!/usr/bin/env python3
"""Backfill: give every card without a `milestone:` key the milestone the keyword map picks (milestone_map.classify).

  python3 -I tools/backlog/milestone_fill.py [--write] [--tasks DIR]

Without --write it prints `TASK-N card -> m-K title` per card it would change and a count per milestone. It adds only
the one key (no other front matter is rewritten) and never moves a card that already has a milestone. A card the map
calls `unassigned` is listed and left alone. Standard library only.
"""
import argparse
import sys
from collections import Counter
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from check import parse  # noqa: E402
from milestone_map import UNASSIGNED, classify, load_milestones, set_milestone  # noqa: E402

ROOT = Path(__file__).resolve().parents[2]


def plan(tasks_dir):
    """-> [(path, task id, card, milestone id or None, milestone title)] for the cards without a milestone."""
    by_title = {t: i for i, t in load_milestones(Path(tasks_dir).parent / "milestones").items()}
    out = []
    for f in sorted(Path(tasks_dir).glob("task-*.md")):
        fm = parse(f)
        if not fm or fm.get("milestone"):
            continue
        card = fm.get("card") or fm.get("title", "").split(":", 1)[0].strip()
        name = classify(card, fm.get("title", ""), fm["_lists"].get("labels", []))
        if name != UNASSIGNED and name not in by_title:
            raise SystemExit(f"milestone_map names {name!r}, which has no file in backlog/milestones")
        out.append((f, fm.get("id", f.name).upper(), card, by_title.get(name), name))
    return out


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--write", action="store_true")
    ap.add_argument("--tasks", default=str(ROOT / "backlog" / "tasks"))
    a = ap.parse_args(argv)
    rows = plan(a.tasks)
    counts = Counter()
    for f, tid, card, mid, name in rows:
        counts[name] += 1
        if mid is None:
            print(f"{tid} {card} -> unassigned")
        elif a.write:
            f.write_text(set_milestone(f.read_text(), mid))
        else:
            print(f"{tid} {card} -> {mid} {name}")
    for name, n in counts.most_common():
        print(f"{n:5d} {name}")
    print(f"milestone_fill: {len(rows)} card(s) without a milestone" + (" filled" if a.write else " (dry run, --write to apply)"))
    return 0


if __name__ == "__main__":
    sys.exit(main())
