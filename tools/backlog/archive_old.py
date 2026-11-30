#!/usr/bin/env python3
"""Move old Done cards of a closed milestone into the Backlog.md archive (reversible: `backlog task restore`).

  python3 -I tools/backlog/archive_old.py [--write] [--days 14] [--root DIR] [--now YYYY-MM-DD]

A card is archived when ALL hold:
  - status Done and its `updated_date` (else `created_date`) is more than --days old;
  - its milestone is closed: no card of that milestone is Proposed, To Do, In Progress, Queued, Dark or Verify (Deferred is
    parked on purpose and does not keep a milestone open); a card without a milestone is never archived;
  - no card that stays on the board lists it in `dependencies`, and it is not a parent whose children stay;
  - no hand-written doc under docs/ (not the generated BACKLOG, INDEX, MILESTONES, CHANGELOG, STATUS pages, not docs/archive/)
    names it as `TASK-<n>`.
Dry run by default; --write runs `backlog task archive <n>` per card (never delete). Standard library only.
"""
import argparse
import re
import subprocess
import sys
from datetime import datetime
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
ACTIVE = {"Proposed", "To Do", "In Progress", "Queued", "Dark", "Verify"}
GENERATED = {"BACKLOG.md", "INDEX.md", "MILESTONES.md", "CHANGELOG.md", "STATUS.md", "QUEUE.md"}


def key(fm, name):
    m = re.search(rf"^{name}: *(.*)$", fm, re.M)
    return m.group(1).strip().strip("'\"") if m else ""


def load(root):
    out = []
    for f in sorted((root / "backlog" / "tasks").glob("task-*.md")):
        m = re.match(r"---\n(.*?\n)---\n", f.read_text(), re.S)
        if not m:
            continue
        fm = m.group(1)
        deps = re.findall(r"TASK-[\d.]+", (re.search(r"^dependencies:(.*?)(?=^\S)", fm, re.M | re.S) or [0, ""])[1], re.I)
        out.append({
            "path": f, "id": key(fm, "id").upper(), "status": key(fm, "status"), "milestone": key(fm, "milestone"),
            "parent": key(fm, "parent_task_id").upper(), "deps": [d.upper() for d in deps] + re.findall(r"TASK-[\d.]+", key(fm, "dependencies"), re.I),
            "date": (key(fm, "updated_date") or key(fm, "created_date"))[:10],
        })
    return out


def doc_mentions(root):
    seen = set()
    for f in (root / "docs").rglob("*.md"):
        rel = f.relative_to(root / "docs")
        if f.name in GENERATED or rel.parts[0] == "archive":
            continue
        seen.update(t.upper() for t in re.findall(r"\bTASK-[\d.]+", f.read_text(errors="ignore"), re.I))
    return seen


def plan(root, days, now):
    cards = load(root)
    open_ms = {c["milestone"] for c in cards if c["status"] in ACTIVE}
    mentioned = doc_mentions(root)
    candidates = []
    for c in cards:
        if c["status"] != "Done" or not c["milestone"] or c["milestone"] in open_ms:
            continue
        try:
            age = (now - datetime.strptime(c["date"], "%Y-%m-%d")).days
        except ValueError:
            continue
        if age > days:
            candidates.append(c)
    ids = {c["id"] for c in candidates}
    keep_ids = {c["id"] for c in cards if c["id"] not in ids}  # what stays on the board
    stay_refs = {d for c in cards if c["id"] in keep_ids for d in c["deps"]}
    stay_parents = {c["parent"] for c in cards if c["id"] in keep_ids and c["parent"]}
    archive, kept = [], []
    for c in candidates:
        why = ("depended on" if c["id"] in stay_refs else "parent of a card that stays" if c["id"] in stay_parents
               else "named in docs/" if c["id"] in mentioned else "")
        (kept if why else archive).append((c, why))
    return archive, kept


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--write", action="store_true")
    ap.add_argument("--days", type=int, default=14)
    ap.add_argument("--root", default=str(ROOT))
    ap.add_argument("--now", default="")
    a = ap.parse_args(argv)
    now = datetime.strptime(a.now, "%Y-%m-%d") if a.now else datetime.now()
    archive, kept = plan(Path(a.root), a.days, now)
    for c, why in kept:
        print(f"keep {c['id']} ({why})")
    rc = 0
    for c, _ in archive:
        print(f"archive {c['id']} {c['milestone']} done {c['date']}")
        if a.write:
            n = c["id"].split("-", 1)[1]
            r = subprocess.run(["backlog", "task", "archive", n], cwd=a.root, capture_output=True, text=True)
            if r.returncode:
                print(f"  failed: {r.stderr.strip()}", file=sys.stderr)
                rc = 1
    print(f"archive_old: {len(archive)} to archive, {len(kept)} kept" + ("" if a.write else " (dry run; --write applies)"))
    return rc


if __name__ == "__main__":
    sys.exit(main())
