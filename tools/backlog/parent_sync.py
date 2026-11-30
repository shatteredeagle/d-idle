#!/usr/bin/env python3
"""Link the cards of a multi-slice family to a parent card (Backlog.md subtasks).

  python3 -I tools/backlog/parent_sync.py [--write] [--root DIR]

backlog/families.json maps a parent card key (`card:`) to a regex over the child card keys. A child gets the native
front matter line `parent_task_id: TASK-<parent>` (what `backlog task create --parent` writes; the CLI cannot re-parent
an existing card, so this edits the one line). Dry run by default. Cards already pointing at the right parent are left
alone; a child whose parent differs is reported and fixed with --write. Standard library only.
"""
import argparse
import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]


def front(text):
    m = re.match(r"---\n(.*?\n)---\n", text, re.S)
    return m.group(1) if m else ""


def key(fm, name):
    m = re.search(rf"^{name}: *(.*)$", fm, re.M)
    return m.group(1).strip().strip("'\"") if m else ""


def load(root):
    cards = {}
    for f in sorted((root / "backlog" / "tasks").glob("task-*.md")):
        fm = front(f.read_text())
        cards[f] = {"id": key(fm, "id"), "card": key(fm, "card"), "parent": key(fm, "parent_task_id")}
    return cards


def set_parent(text, parent_id):
    if re.search(r"^parent_task_id:", text, re.M):
        return re.sub(r"^parent_task_id:.*$", f"parent_task_id: {parent_id}", text, count=1, flags=re.M)
    m = re.match(r"---\n(.*?\n)---\n", text, re.S)
    fm = m.group(1)
    new = re.sub(r"^(ordinal:)", rf"parent_task_id: {parent_id}\n\1", fm, count=1, flags=re.M)
    if new == fm:
        new = fm + f"parent_task_id: {parent_id}\n"
    return "---\n" + new + "---\n" + text[m.end():]


def plan(root):
    """[(path, card, parent_id)] changes needed, [problems]."""
    fams = json.loads((root / "backlog" / "families.json").read_text())["families"]
    cards = load(root)
    by_card = {c["card"]: c["id"] for c in cards.values() if c["card"]}
    changes, problems = [], []
    for pkey, rx in fams.items():
        pid = by_card.get(pkey)
        if not pid:
            problems.append(f"parent card {pkey} not found")
            continue
        pat = re.compile(rx)
        for f, c in cards.items():
            if c["card"] != pkey and pat.fullmatch(c["card"] or "") and c["parent"] != pid:
                changes.append((f, c["card"], pid))
    return changes, problems


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--write", action="store_true")
    ap.add_argument("--root", default=str(ROOT))
    a = ap.parse_args(argv)
    root = Path(a.root)
    changes, problems = plan(root)
    for p in problems:
        print("PROBLEM", p)
    for f, card, pid in changes:
        print(f"{card} -> parent {pid}")
        if a.write:
            f.write_text(set_parent(f.read_text(), pid))
    print(f"parent_sync: {len(changes)} child link(s)" + ("" if a.write else " (dry run; --write applies)"))
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main())
